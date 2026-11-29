package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"nerau/internal/paperjournal"
	"nerau/internal/source"
)

type observationCollector func(context.Context, string, string) (source.ObservationCapture, error)

type observationRuntime struct {
	collect observationCollector
	load    func() (string, bool, error)
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, source.CaptureObservation))
}

func run(args []string, out io.Writer, collect observationCollector) int {
	return runWith(args, out, observationRuntime{collect: collect, load: func() (string, bool, error) {
		value, present := os.LookupEnv("HELIUS_API_KEY")
		return value, present, nil
	}})
}

func runWith(args []string, out io.Writer, runtime observationRuntime) int {
	started := time.Now()
	timings := make(map[string]int64)
	measurement := "LOCAL_OFFLINE"
	var parsed *paperjournal.Input
	write := func(report paperjournal.Report, err error) int {
		if err != nil {
			report = parsed.ErrorReport(err)
		}
		if report == nil {
			report = parsed.ErrorReport(errors.New("paper CLI: unavailable result"))
			err = errors.New("paper CLI: unavailable result")
		}
		report["measurement_mode"] = measurement
		timings["total_before_output"] = time.Since(started).Microseconds()
		report["elapsed_us"] = timings
		if encodeErr := json.NewEncoder(out).Encode(report); encodeErr != nil {
			return 30
		}
		return paperjournal.ExitCode(report, err)
	}
	invalid := func() int {
		timings["input_parse"] = time.Since(started).Microseconds()
		return write(nil, errors.New("paper CLI: invalid command or flags"))
	}
	if len(args) == 0 {
		return invalid()
	}
	command := args[0]
	if command != "run" && command != "capture-hold" && command != "reconcile" {
		return invalid()
	}
	seen := make(map[string]bool)
	for i := 1; i < len(args); i++ {
		name := args[i]
		if !strings.HasPrefix(name, "--") {
			return invalid()
		}
		if eq := strings.IndexByte(name, '='); eq >= 0 {
			name = name[:eq]
		}
		if seen[name] {
			return invalid()
		}
		seen[name] = true
		if name == "--input" || name == "--journal-dir" {
			if !strings.Contains(args[i], "=") {
				i++
				if i == len(args) || strings.HasPrefix(args[i], "--") {
					return invalid()
				}
			}
		}
	}
	flags := flag.NewFlagSet("nerau-paper", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	inputPath := flags.String("input", "", "")
	journalDir := flags.String("journal-dir", "", "")
	var create, resume bool
	if command != "reconcile" {
		flags.BoolVar(&create, "new", false, "")
		if command == "run" {
			flags.BoolVar(&resume, "resume", false, "")
		}
	}
	if flags.Parse(args[1:]) != nil || flags.NArg() != 0 || *inputPath == "" || *journalDir == "" {
		return invalid()
	}
	if command == "run" && create == resume || command == "capture-hold" && !create {
		return invalid()
	}
	raw, err := readInput(*inputPath)
	if err != nil {
		timings["input_parse"] = time.Since(started).Microseconds()
		return write(nil, err)
	}
	input, err := paperjournal.ParseInput(raw)
	timings["input_parse"] = time.Since(started).Microseconds()
	if err != nil {
		return write(nil, err)
	}
	if command == "capture-hold" && input.Mode != "OBSERVATION_ONLY" || command == "run" && create && input.Mode != "PAPER_ONLY" {
		return invalid()
	}
	parsed = input
	credential := ""
	if command == "capture-hold" {
		if !input.ObservationV2() {
			return write(nil, paperjournal.LegacyCaptureError())
		}
		if runtime.collect == nil || runtime.load == nil {
			return write(nil, errors.New("paper CLI: collector unavailable"))
		}
		preflight := time.Now()
		value, present, loadErr := runtime.load()
		timings["credential_preflight"] = time.Since(preflight).Microseconds()
		if loadErr != nil {
			return write(nil, paperjournal.CredentialInvalidError())
		}
		if !present {
			return write(nil, paperjournal.CredentialMissingError())
		}
		if !source.ValidObservationCredential(value) {
			return write(nil, paperjournal.CredentialInvalidError())
		}
		credential = value
	}
	stage := time.Now()
	if command == "reconcile" {
		report, reconcileErr := paperjournal.Reconcile(raw, *journalDir)
		timings["journal_open_replay"] = time.Since(stage).Microseconds()
		return write(report, reconcileErr)
	}
	var journal *paperjournal.Journal
	if resume {
		journal, err = paperjournal.Resume(raw, *journalDir)
	} else {
		journal, err = paperjournal.New(raw, *journalDir)
	}
	timings["journal_open_replay"] = time.Since(stage).Microseconds()
	if err != nil {
		return write(nil, err)
	}
	closeJournal := func(report paperjournal.Report, operationErr error) int {
		if closeErr := journal.Close(); closeErr != nil {
			return write(nil, closeErr)
		}
		return write(report, operationErr)
	}
	if command == "capture-hold" {
		stage = time.Now()
		measurement = "ACTUAL_CAPTURE"
		observation, captureErr := runtime.collect(context.Background(), input.Mint, credential)
		timings["capture"] = time.Since(stage).Microseconds()
		if observation.DataMode == "SYNTHETIC_CAPTURE_FIXTURE" {
			measurement = "SYNTHETIC_CAPTURE_FIXTURE"
		} else if observation.DataMode == "LIVE_CAPTURE" {
			measurement = "ACTUAL_CAPTURE"
		}
		if captureErr != nil {
			return closeJournal(nil, errors.New("paper CLI: capture unavailable"))
		}
		if source.ObservationSecretCollision(observation, credential) && (len(observation.ReasonCodes) == 0 || observation.ReasonCodes[0] != "SECRET_COLLISION") {
			return closeJournal(nil, errors.New("paper CLI: capture outside credential boundary"))
		}
		stage = time.Now()
		err = journal.RecordObservation(paperjournal.Observation{
			DataMode:        observation.DataMode,
			Status:          observation.Status,
			ReasonCodes:     observation.ReasonCodes,
			RequestSlots:    observation.RequestSlots,
			NormalizedFacts: observation.NormalizedFacts,
		})
		if err != nil {
			timings["decision_journal_completion"] = time.Since(stage).Microseconds()
			return closeJournal(nil, err)
		}
	} else {
		stage = time.Now()
	}
	report, err := journal.Complete()
	timings["decision_journal_completion"] = time.Since(stage).Microseconds()
	return closeJournal(report, err)
}

func readInput(name string) ([]byte, error) {
	const maximum = 1 << 20
	fd, err := openInputPath(name)
	if err != nil {
		return nil, errors.New("paper CLI: input unavailable")
	}
	f := os.NewFile(uintptr(fd), "paper-input")
	defer f.Close()
	before, err := f.Stat()
	if err != nil || !before.Mode().IsRegular() || before.Size() <= 0 || before.Size() > maximum {
		return nil, errors.New("paper CLI: input must be a bounded regular file")
	}
	pre, ok := before.Sys().(*syscall.Stat_t)
	if !ok || pre.Nlink != 1 || pre.Uid != uint32(os.Geteuid()) || pre.Mode&0022 != 0 {
		return nil, errors.New("paper CLI: unsafe input identity")
	}
	data, err := io.ReadAll(io.LimitReader(f, maximum+1))
	if err != nil || len(data) > maximum {
		return nil, errors.New("paper CLI: input read failed")
	}
	after, err := f.Stat()
	if err != nil {
		return nil, errors.New("paper CLI: input identity unavailable")
	}
	post, ok := after.Sys().(*syscall.Stat_t)
	if !ok || len(data) != int(before.Size()) || !sameInputFile(pre, post) {
		return nil, errors.New("paper CLI: input changed while reading")
	}
	return data, nil
}

func openInputPath(name string) (int, error) {
	abs, err := filepath.Abs(name)
	if err != nil {
		return -1, err
	}
	parts := strings.Split(strings.TrimPrefix(abs, string(filepath.Separator)), string(filepath.Separator))
	if len(parts) == 0 || parts[len(parts)-1] == "" {
		return -1, errors.New("invalid input path")
	}
	dir, err := syscall.Open("/", syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return -1, err
	}
	for _, part := range parts[:len(parts)-1] {
		next, openErr := syscall.Openat(dir, part, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
		syscall.Close(dir)
		if openErr != nil {
			return -1, openErr
		}
		dir = next
	}
	fd, err := syscall.Openat(dir, parts[len(parts)-1], syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	syscall.Close(dir)
	return fd, err
}

func sameInputFile(a, b *syscall.Stat_t) bool {
	return a.Dev == b.Dev && a.Ino == b.Ino && a.Mode == b.Mode && a.Nlink == b.Nlink && a.Uid == b.Uid && a.Gid == b.Gid && a.Size == b.Size && a.Mtim == b.Mtim && a.Ctim == b.Ctim
}
