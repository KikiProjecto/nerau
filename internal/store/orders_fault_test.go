package store

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"net"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"nerau/internal/model"
)

// faultCommitConn withholds the server's response only after consuming actual
// CommandComplete(COMMIT) and ReadyForQuery(idle) frames. No server error or
// missing COMMIT is accepted as proof that the transaction committed.
type faultCommitConn struct {
	net.Conn
	armed     atomic.Bool
	drop      atomic.Bool
	committed atomic.Bool
	readMu    sync.Mutex
}

func faultSimpleCommit(p []byte) bool {
	return len(p) >= 7 && p[0] == 'Q' && int(binary.BigEndian.Uint32(p[1:5])) == len(p)-1 && p[len(p)-1] == 0 && strings.EqualFold(strings.TrimSpace(string(p[5:len(p)-1])), "commit")
}
func (c *faultCommitConn) Write(p []byte) (int, error) {
	if faultSimpleCommit(p) && c.armed.CompareAndSwap(true, false) {
		c.drop.Store(true)
	}
	return c.Conn.Write(p)
}
func (c *faultCommitConn) Read(p []byte) (int, error) {
	c.readMu.Lock()
	defer c.readMu.Unlock()
	var response io.Reader = c.Conn
	if !c.drop.Load() {
		n, err := c.Conn.Read(p)
		if n == 0 || !c.drop.Load() {
			return n, err
		}
		// pgx may already have a background read pending when COMMIT is
		// written. Keep those bytes inside the fixture instead of leaking
		// the response to the caller after the fault becomes armed.
		response = io.MultiReader(bytes.NewReader(p[:n]), c.Conn)
	}
	complete := false
	for {
		var h [5]byte
		if _, err := io.ReadFull(response, h[:]); err != nil {
			return 0, err
		}
		n := int(binary.BigEndian.Uint32(h[1:]))
		if n < 4 || n > 1<<20 {
			_ = c.Conn.Close()
			return 0, errors.New("fault fixture invalid server frame")
		}
		body := make([]byte, n-4)
		if _, err := io.ReadFull(response, body); err != nil {
			return 0, err
		}
		if h[0] == 'C' && string(body) == "COMMIT\x00" {
			complete = true
		}
		if h[0] == 'E' {
			_ = c.Conn.Close()
			return 0, errors.New("fault fixture server rejected commit")
		}
		if h[0] == 'Z' {
			c.committed.Store(complete && len(body) == 1 && body[0] == 'I')
			_ = c.Conn.Close()
			return 0, io.ErrUnexpectedEOF
		}
	}
}

func TestJournalCommitFaultWire(t *testing.T) {
	for _, sql := range []string{"commit", " COMMIT "} {
		p := make([]byte, len(sql)+6)
		p[0] = 'Q'
		binary.BigEndian.PutUint32(p[1:5], uint32(len(p)-1))
		copy(p[5:], sql)
		if !faultSimpleCommit(p) {
			t.Fatal("simple COMMIT not recognized")
		}
		p[0] = 'P'
		if faultSimpleCommit(p) {
			t.Fatal("non-query message matched COMMIT")
		}
	}
	for _, p := range [][]byte{nil, {'Q'}, {'Q', 0, 0, 0, 5, 0}, []byte("commit"), {'Q', 0, 0, 0, 10, 'a', 'b', 'o', 'r', 't', 0}} {
		if faultSimpleCommit(p) {
			t.Fatal("malformed or non-COMMIT message matched")
		}
	}
	for _, serverCommit := range []bool{false, true} {
		client, server := net.Pipe()
		_ = client.SetDeadline(time.Now().Add(3 * time.Second))
		_ = server.SetDeadline(time.Now().Add(3 * time.Second))
		wrapped := &faultCommitConn{Conn: client}
		wrapped.armed.Store(true)
		done := make(chan error, 1)
		go func() {
			defer server.Close()
			query := make([]byte, 12)
			if _, err := io.ReadFull(server, query); err != nil {
				done <- err
				return
			}
			response := []byte{'Z', 0, 0, 0, 5, 'I'}
			if serverCommit {
				response = append([]byte{'C', 0, 0, 0, 11, 'C', 'O', 'M', 'M', 'I', 'T', 0}, response...)
			}
			_, err := server.Write(response)
			done <- err
		}()
		if _, err := wrapped.Write([]byte{'Q', 0, 0, 0, 11, 'c', 'o', 'm', 'm', 'i', 't', 0}); err != nil {
			t.Fatal("fault query write failed")
		}
		var received [128]byte
		if n, err := wrapped.Read(received[:]); n != 0 || !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatal("commit response was not completely withheld")
		}
		if err := <-done; err != nil {
			t.Fatal("fault server response failed")
		}
		if wrapped.committed.Load() != serverCommit {
			t.Fatal("fault fixture fabricated successful COMMIT")
		}
	}
}

func TestJournalPostgresLostCommitResponse(t *testing.T) {
	for index, stage := range []string{"submission fence", "atomic accounting"} {
		t.Run(stage, func(t *testing.T) {
			p, ctx := journalIntegrationStore(t, true)
			cfg := p.pool.Config()
			cfg.MaxConns = 1
			var wrapped atomic.Pointer[faultCommitConn]
			cfg.ConnConfig.AfterNetConnect = func(_ context.Context, _ *pgconn.Config, conn net.Conn) (net.Conn, error) {
				c := &faultCommitConn{Conn: conn}
				wrapped.Store(c)
				return c, nil
			}
			pool, err := pgxpool.NewWithConfig(ctx, cfg)
			if err != nil {
				t.Fatal("fault pool initialization failed")
			}
			t.Cleanup(pool.Close)
			faultStore := &Postgres{pool: pool}
			i, projection := journalIntegrationIntent(t, model.SideBuy, "lost-commit", byte(110+index), byte(120+index))
			j, err := faultStore.OpenOrderJournal(ctx, i.Identity)
			if err != nil {
				t.Fatal("fault owner acquisition failed")
			}
			t.Cleanup(func() {
				closeCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				defer cancel()
				_ = j.Close(closeCtx)
			})
			rec, err := j.CreateIntent(ctx, i, projection)
			if err != nil {
				t.Fatal("fault intent creation failed")
			}
			if index == 0 {
				rec, err = j.Prepare(ctx, i.Identity.OrderID, rec.Revision, journalPreparation(t, i, 130))
				if err != nil {
					t.Fatal("fault preparation failed")
				}
			} else {
				rec = journalAdvanceToEvidence(t, ctx, j, rec, 131, false)
			}
			wire := wrapped.Load()
			if wire == nil {
				t.Fatal("fault transport wrapper missing")
			}
			wire.armed.Store(true)
			if index == 0 {
				_, decision, err := j.FenceBeforeSend(ctx, i.Identity.OrderID, rec.Revision)
				if !errors.Is(err, ErrJournalCommitUnknown) || decision != "" {
					t.Fatal("lost fence response granted send permission or hid uncertainty")
				}
			} else if _, err := j.ApplyOutcome(ctx, i.Identity.OrderID, rec.Revision); !errors.Is(err, ErrJournalCommitUnknown) {
				t.Fatal("lost accounting response hid commit uncertainty")
			}
			if !wire.committed.Load() || !j.closed {
				t.Fatal("fixture did not observe real COMMIT or uncertain owner remained usable")
			}
			if _, err := j.Load(ctx, i.Identity.OrderID); !errors.Is(err, ErrJournalOwner) {
				t.Fatal("discarded owner remained usable")
			}
			faultOwnerReleaseBarrier(t, ctx, p.pool, j.lockKey)
			reopened, err := p.OpenOrderJournal(ctx, i.Identity)
			if err != nil {
				t.Fatal("owner reopen after lost response failed")
			}
			defer reopened.Close(ctx)
			if reopened.generation <= j.generation {
				t.Fatal("owner generation did not advance")
			}
			restored, err := reopened.Load(ctx, i.Identity.OrderID)
			if err != nil || !restored.Attempt.SubmissionFenced {
				t.Fatal("committed fence was lost")
			}
			if _, decision, err := reopened.FenceBeforeSend(ctx, i.Identity.OrderID, restored.Revision); err != nil || decision != FenceAlreadyFenced {
				t.Fatal("replayed fence granted another send")
			}
			if index == 0 {
				if restored.Attempt.State != model.OrderStateSubmitting {
					t.Fatal("lost-response fence did not persist SUBMITTING")
				}
				restored, err = reopened.RecordEvidence(ctx, i.Identity.OrderID, restored.Revision, journalEvidence(t, restored, false), time.Now().UTC().Truncate(time.Microsecond))
				if err != nil {
					t.Fatal("recovered evidence recording failed")
				}
			} else if restored.Attempt.State != model.OrderStateAccounted || restored.TradeID == 0 || restored.PositionID == 0 {
				t.Fatal("committed accounting effects not recovered")
			}
			accounted, err := reopened.ApplyOutcome(ctx, i.Identity.OrderID, restored.Revision)
			if err != nil {
				t.Fatal("recovered accounting failed")
			}
			replay, err := reopened.ApplyOutcome(ctx, i.Identity.OrderID, accounted.Revision)
			if err != nil || replay.TradeID != accounted.TradeID || replay.PositionID != accounted.PositionID || replay.Revision != accounted.Revision {
				t.Fatal("replayed accounting changed durable effects")
			}
			var events, positions int
			if err := p.pool.QueryRow(ctx, `SELECT (SELECT COUNT(*) FROM trades WHERE journal_order_id=$1),(SELECT COUNT(*) FROM positions WHERE journal_entry_order_id=$1)`, i.Identity.OrderID).Scan(&events, &positions); err != nil || events != 1 || positions != 1 {
				t.Fatal("lost response produced missing or duplicate effects")
			}
		})
	}
}

type journalCrashReady struct {
	Generation int64 `json:"generation"`
	Revision   int64 `json:"revision"`
	LockKey    int64 `json:"lock_key"`
}

func TestJournalPostgresCrashHelper(t *testing.T) {
	if os.Getenv("NERAU_JOURNAL_FAULT_HELPER") != "crash-v1" {
		t.Skip("subprocess-only crash fixture")
	}
	if flag.Lookup("test.run").Value.String() != "^TestJournalPostgresCrashHelper$" {
		t.Fatal("crash helper requires its exact isolated test selection")
	}
	dsn, schema := os.Getenv("NERAU_TEST_POSTGRES_DSN"), os.Getenv("NERAU_JOURNAL_FAULT_SCHEMA")
	u, err := url.Parse(dsn)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || !strings.HasPrefix(strings.TrimPrefix(u.Path, "/"), "nerau_test_") || !regexp.MustCompile(`^"nerau_journal_[0-9]+"$`).MatchString(schema) {
		t.Fatal("crash helper refuses missing disposable database or owned schema")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil || !strings.HasPrefix(cfg.ConnConfig.Database, "nerau_test_") {
		t.Fatal("crash helper refuses resolved non-disposable database")
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal("crash helper pool initialization failed")
	}
	defer pool.Close()
	p := &Postgres{pool: pool}
	i, projection := journalIntegrationIntent(t, model.SideBuy, "crash-owner", 140, 141)
	j, err := p.OpenOrderJournal(ctx, i.Identity)
	if err != nil {
		t.Fatal("crash helper ownership failed")
	}
	defer j.Close(ctx)
	rec, err := j.CreateIntent(ctx, i, projection)
	if err != nil {
		t.Fatal("crash helper intent failed")
	}
	rec, err = j.Prepare(ctx, i.Identity.OrderID, rec.Revision, journalPreparation(t, i, 142))
	if err != nil {
		t.Fatal("crash helper preparation failed")
	}
	rec, decision, err := j.FenceBeforeSend(ctx, i.Identity.OrderID, rec.Revision)
	if err != nil || decision != FenceRecorded {
		t.Fatal("crash helper durable fence failed")
	}
	tx, err := j.conn.Begin(ctx)
	if err != nil {
		t.Fatal("crash helper uncommitted transaction failed")
	}
	if _, err := tx.Exec(ctx, `UPDATE nerau_order_wallets SET owner_generation=owner_generation+1 WHERE scope_key=$1`, j.scope); err != nil {
		t.Fatal("crash helper uncommitted generation update failed")
	}
	ready, hold := os.NewFile(3, "journal-crash-ready"), os.NewFile(4, "journal-crash-hold")
	if ready == nil || hold == nil {
		t.Fatal("crash helper readiness or hold pipe missing")
	}
	defer ready.Close()
	defer hold.Close()
	if err := json.NewEncoder(ready).Encode(journalCrashReady{j.generation, rec.Revision, j.lockKey}); err != nil {
		t.Fatal("crash helper readiness failed")
	}
	var release [1]byte
	_, _ = hold.Read(release[:])
	t.Fatal("crash helper released without abrupt process death")
}

func TestJournalPostgresAbruptOwnerDeath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("crash fixture requires Unix inherited file descriptors")
	}
	p, ctx := journalIntegrationStore(t, true)
	readyRead, readyWrite, err := os.Pipe()
	if err != nil {
		t.Fatal("readiness pipe creation failed")
	}
	defer readyRead.Close()
	defer readyWrite.Close()
	holdRead, holdWrite, err := os.Pipe()
	if err != nil {
		t.Fatal("hold pipe creation failed")
	}
	defer holdRead.Close()
	defer holdWrite.Close()
	childCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(childCtx, os.Args[0], "-test.run=^TestJournalPostgresCrashHelper$", "-test.count=1", "-test.timeout=40s")
	var helperOutput bytes.Buffer
	cmd.Stdout, cmd.Stderr = &helperOutput, &helperOutput
	cmd.ExtraFiles = []*os.File{readyWrite, holdRead}
	cmd.Env = []string{
		"NERAU_TEST_POSTGRES_DSN=" + os.Getenv("NERAU_TEST_POSTGRES_DSN"),
		"NERAU_JOURNAL_FAULT_HELPER=crash-v1",
		"NERAU_JOURNAL_FAULT_SCHEMA=" + p.pool.Config().ConnConfig.RuntimeParams["search_path"],
	}
	if err := cmd.Start(); err != nil {
		t.Fatal("crash helper start failed")
	}
	waited := false
	defer func() {
		if !waited {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	_ = readyWrite.Close()
	_ = holdRead.Close()
	type result struct {
		value journalCrashReady
		err   error
	}
	got := make(chan result, 1)
	go func() { var r journalCrashReady; err := json.NewDecoder(readyRead).Decode(&r); got <- result{r, err} }()
	var ready journalCrashReady
	select {
	case r := <-got:
		if r.err != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			waited = true
			t.Fatalf("crash helper exited before readiness: %s", helperOutput.String())
		}
		ready = r.value
	case <-childCtx.Done():
		t.Fatal("crash helper readiness timed out")
	}
	i, _ := journalIntegrationIntent(t, model.SideBuy, "crash-owner", 140, 141)
	if j, err := p.OpenOrderJournal(ctx, i.Identity); !errors.Is(err, ErrJournalOwner) {
		if j != nil {
			_ = j.Close(ctx)
		}
		t.Fatal("live helper did not retain exclusive ownership")
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal("abrupt helper termination failed")
	}
	err = cmd.Wait()
	waited = true
	if err == nil || cmd.ProcessState.Success() {
		t.Fatal("helper exited successfully instead of being killed")
	}
	faultOwnerReleaseBarrier(t, ctx, p.pool, ready.LockKey)
	j, err := p.OpenOrderJournal(ctx, i.Identity)
	if err != nil {
		t.Fatal("owner recovery after abrupt death failed")
	}
	defer j.Close(ctx)
	if j.generation != ready.Generation+1 {
		t.Fatal("uncommitted owner-generation write survived abrupt death")
	}
	restored, err := j.Load(ctx, i.Identity.OrderID)
	if err != nil || restored.Revision != ready.Revision || restored.Attempt.State != model.OrderStateSubmitting || !restored.Attempt.SubmissionFenced {
		t.Fatal("abrupt death lost committed fence")
	}
	if _, decision, err := j.FenceBeforeSend(ctx, i.Identity.OrderID, restored.Revision); err != nil || decision != FenceAlreadyFenced {
		t.Fatal("abrupt owner death permitted another fence")
	}
	var events, positions int
	if err := p.pool.QueryRow(ctx, `SELECT (SELECT COUNT(*) FROM trades WHERE journal_order_id=$1),(SELECT COUNT(*) FROM positions WHERE journal_entry_order_id=$1)`, i.Identity.OrderID).Scan(&events, &positions); err != nil || events != 0 || positions != 0 {
		t.Fatal("unverified fenced attempt acquired accounting effects")
	}
}

// The blocking lock acquisition is a server-side teardown event barrier; it
// avoids sleeps and assumptions about when a closed session is reclaimed.
func faultOwnerReleaseBarrier(t *testing.T, ctx context.Context, pool *pgxpool.Pool, lockKey int64) {
	t.Helper()
	barrier, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatal("owner-release barrier acquisition failed")
	}
	_, lockErr := barrier.Exec(ctx, `SELECT pg_advisory_lock($1)`, lockKey)
	_, unlockErr := barrier.Exec(ctx, `SELECT pg_advisory_unlock($1)`, lockKey)
	if lockErr != nil || unlockErr != nil {
		_ = barrier.Conn().Close(ctx)
	}
	barrier.Release()
	if lockErr != nil || unlockErr != nil {
		t.Fatal("dead owner did not release server-session lock")
	}
}
