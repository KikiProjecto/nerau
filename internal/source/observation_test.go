package source

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const obsTestMint = "CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3"

type obsRoundTripper func(*http.Request) (*http.Response, error)

func (f obsRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func obsTestBodies() []string {
	return []string{
		`{"jsonrpc":"2.0","id":1,"result":"` + obsGenesis + `"}`,
		`{"jsonrpc":"2.0","id":2,"result":{"context":{"slot":100},"value":{"owner":"` + obsTokenProgram + `","data":{"parsed":{"type":"mint","info":{"isInitialized":true,"mintAuthority":null,"freezeAuthority":null,"supply":"1000","decimals":0}}}}}}`,
		`{"jsonrpc":"2.0","id":3,"result":101}`,
		`[{"chainId":"solana","pairAddress":"fixture-pair-001","baseToken":{"address":"` + obsTestMint + `"},"priceUsd":"0.5","liquidity":{"usd":100},"volume":{"m5":20},"txns":{"m5":{"buys":1,"sells":0}},"pairCreatedAt":1}]`,
	}
}

func obsFixture(t *testing.T, bodies []string, statusAt, status int) (ObservationCapture, int, []time.Duration) {
	t.Helper()
	calls := 0
	var pauses []time.Duration
	client := &http.Client{Transport: obsRoundTripper(func(req *http.Request) (*http.Response, error) {
		i := calls
		calls++
		if i >= len(bodies) {
			t.Fatalf("unexpected call %d", calls)
		}
		if req.Header.Get("Authorization") != "" || req.Header.Get("Cookie") != "" || req.URL.User != nil {
			t.Fatal("credential-bearing request")
		}
		if i < 3 {
			if req.URL.String() != obsRPCEndpoint || req.Method != http.MethodPost {
				t.Fatal("RPC method/endpoint drift")
			}
			var request map[string]json.RawMessage
			if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
				t.Fatal(err)
			}
			if string(request["id"]) != strconv.Itoa(i+1) {
				t.Fatal("request identity")
			}
		} else if req.URL.String() != obsDEXEndpoint+obsTestMint || req.Method != http.MethodGet {
			t.Fatal("market endpoint drift")
		}
		code := 200
		if i == statusAt {
			code = status
		}
		return &http.Response{StatusCode: code, Header: http.Header{"Retry-After": []string{"9999"}}, Body: io.NopCloser(strings.NewReader(bodies[i])), Request: req}, nil
	})}
	capture, err := obsCapture(context.Background(), obsTestMint, client, func() time.Time { return time.Unix(1, 0) }, func(_ context.Context, duration time.Duration) error { pauses = append(pauses, duration); return nil }, "SYNTHETIC_CAPTURE_FIXTURE")
	if err != nil {
		t.Fatal(err)
	}
	return capture, calls, pauses
}

func TestPaperObservationPositiveMockedBranch(t *testing.T) {
	capture, calls, pauses := obsFixture(t, obsTestBodies(), -1, 0)
	if calls != 4 || capture.DataMode != "SYNTHETIC_CAPTURE_FIXTURE" || capture.Status != "OBSERVED_HOLD" {
		t.Fatalf("calls=%d capture=%+v", calls, capture)
	}
	if !reflect.DeepEqual(capture.ReasonCodes, obsDefaultReasons()) || len(capture.RequestSlots) != 4 || len(capture.NormalizedFacts) != 16 {
		t.Fatal("closed transcript shape/reasons")
	}
	if len(pauses) != 2 || pauses[0] < 500*time.Millisecond || pauses[1] < 500*time.Millisecond {
		t.Fatalf("origin pacing: %v", pauses)
	}
	for i, raw := range obsTestBodies() {
		slot := capture.RequestSlots[i].([]any)
		if len(slot) != 15 || slot[5] != "COMPLETED" || slot[11] != true || !reflect.DeepEqual(slot[12], obsSome(obsHash([]byte(raw)))) || !reflect.DeepEqual(slot[13], obsNone()) {
			t.Fatalf("slot %d %#v", i, slot)
		}
		body, err := base64.StdEncoding.DecodeString(slot[10].([]any)[1].(string))
		if err != nil || string(body) != raw {
			t.Fatal("raw bytes not retained")
		}
		if len(slot[6].([]any)) != 2 || len(slot[7].([]any)) != 2 || len(slot[8].([]any)) != 2 {
			t.Fatal("separate wall/monotonic timing unavailable")
		}
	}
	if !reflect.DeepEqual(capture.NormalizedFacts[3], obsSome("1")) || !reflect.DeepEqual(capture.NormalizedFacts[8], []any{"REVOKED_KNOWN"}) || !reflect.DeepEqual(capture.NormalizedFacts[11:14], []any{obsNone(), obsNone(), obsNone()}) || capture.NormalizedFacts[15] != false {
		t.Fatal("unknowns, authorities or slot units drift")
	}
}

func TestPaperObservationRPCFailuresStopSequence(t *testing.T) {
	tests := []struct {
		name    string
		at      int
		replace string
		calls   int
	}{
		{"wrong_genesis", 0, `{"jsonrpc":"2.0","id":1,"result":"wrong"}`, 1},
		{"wrong_id", 0, `{"jsonrpc":"2.0","id":2,"result":"` + obsGenesis + `"}`, 1},
		{"missing_jsonrpc", 0, `{"id":1,"result":"` + obsGenesis + `"}`, 1},
		{"rpc_error", 0, `{"jsonrpc":"2.0","id":1,"error":{"code":-1},"result":"` + obsGenesis + `"}`, 1},
		{"account_absent", 1, `{"jsonrpc":"2.0","id":2,"result":{"context":{"slot":100},"value":null}}`, 2},
		{"tip_behind", 2, `{"jsonrpc":"2.0","id":3,"result":99}`, 3},
		{"tip_missing", 2, `{"jsonrpc":"2.0","id":3}`, 3},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			bodies := obsTestBodies()
			bodies[test.at] = test.replace
			capture, calls, _ := obsFixture(t, bodies, -1, 0)
			if capture.Status != "UNKNOWN_HOLD" || calls != test.calls {
				t.Fatalf("%+v calls%d", capture, calls)
			}
			for i := calls; i < 4; i++ {
				if capture.RequestSlots[i].([]any)[5] != "NOT_ATTEMPTED" {
					t.Fatal("invented request")
				}
			}
		})
	}
}

func TestPaperObservationMintPresenceAndUnits(t *testing.T) {
	for _, test := range []struct{ name, from, to string }{
		{"missing_authority", `"mintAuthority":null,`, ``},
		{"malformed_authority", `"freezeAuthority":null`, `"freezeAuthority":false`},
		{"unknown_supply", `"supply":"1000"`, `"supply":null`},
		{"rounded_supply", `"supply":"1000"`, `"supply":"1e3"`},
		{"overflow_supply", `"supply":"1000"`, `"supply":"18446744073709551616"`},
		{"missing_slot", `"slot":100`, `"other":100`},
		{"decimals_overflow", `"decimals":0`, `"decimals":256`},
		{"uninitialized", `"isInitialized":true`, `"isInitialized":false`},
		{"unsupported_owner", obsTokenProgram, `11111111111111111111111111111111`},
	} {
		t.Run(test.name, func(t *testing.T) {
			bodies := obsTestBodies()
			bodies[1] = strings.Replace(bodies[1], test.from, test.to, 1)
			capture, calls, _ := obsFixture(t, bodies, -1, 0)
			if capture.Status != "UNKNOWN_HOLD" || calls != 2 {
				t.Fatalf("%+v calls%d", capture, calls)
			}
			if test.name == "missing_authority" && !reflect.DeepEqual(capture.NormalizedFacts[8], []any{"UNKNOWN"}) {
				t.Fatal("missing authority became revoked")
			}
		})
	}
	for _, owner := range []string{obsTokenProgram, obsToken2022Program} {
		t.Run(owner, func(t *testing.T) {
			bodies := obsTestBodies()
			bodies[1] = strings.Replace(bodies[1], obsTokenProgram, owner, 1)
			bodies[1] = strings.Replace(bodies[1], `"supply":"1000"`, `"supply":"9007199254740993"`, 1)
			bodies[1] = strings.Replace(bodies[1], `"decimals":0`, `"decimals":255`, 1)
			capture, calls, _ := obsFixture(t, bodies, -1, 0)
			if capture.Status != "OBSERVED_HOLD" || calls != 4 || !reflect.DeepEqual(capture.NormalizedFacts[6], obsSome("9007199254740993")) || !reflect.DeepEqual(capture.NormalizedFacts[7], obsSome("255")) {
				t.Fatal("exact raw supply/decimals unsupported")
			}
		})
	}
}

func TestPaperObservationWireStrictnessAndBounds(t *testing.T) {
	for _, wire := range []string{
		`{"jsonrpc":"2.0","id":1,"id":1,"result":"` + obsGenesis + `"}`,
		`{"jsonrpc":"2.0","id":1,"\u0069d":1,"result":"` + obsGenesis + `"}`,
		obsTestBodies()[0] + ` {}`,
		strings.Repeat("[", 66) + `0` + strings.Repeat("]", 66),
		string([]byte{'"', 0xff, '"'}),
	} {
		t.Run(strconv.Itoa(len(wire)), func(t *testing.T) {
			bodies := obsTestBodies()
			bodies[0] = wire
			capture, calls, _ := obsFixture(t, bodies, -1, 0)
			if capture.Status != "UNKNOWN_HOLD" || calls != 1 || capture.RequestSlots[0].([]any)[5] != "REJECTED_BODY" {
				t.Fatal("wire ambiguity accepted")
			}
		})
	}
	bodies := obsTestBodies()
	bodies[0] = strings.Repeat("x", obsBodyLimit+1)
	capture, calls, _ := obsFixture(t, bodies, -1, 0)
	slot := capture.RequestSlots[0].([]any)
	if calls != 1 || capture.Status != "UNKNOWN_HOLD" || slot[11] != false || !reflect.DeepEqual(slot[12], obsNone()) || !reflect.DeepEqual(slot[13], obsSome(obsHash([]byte(bodies[0][:obsBodyLimit])))) {
		t.Fatal("prefix treated as full response")
	}
	decoded, _ := base64.StdEncoding.DecodeString(slot[10].([]any)[1].(string))
	if len(decoded) != obsBodyLimit {
		t.Fatal("retention limit")
	}
}

func TestPaperObservationHTTPErrorsNoRetry(t *testing.T) {
	for _, status := range []int{403, 429, 500, 503, 302} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			capture, calls, _ := obsFixture(t, obsTestBodies(), 0, status)
			if calls != 1 || capture.Status != "UNKNOWN_HOLD" || capture.RequestSlots[0].([]any)[5] != "HTTP_ERROR" {
				t.Fatal("HTTP failure retried/admitted")
			}
			if status == 429 && capture.RequestSlots[0].([]any)[14].([]any)[1] != "HTTP_429:RETRY_AFTER_SECONDS=60" {
				t.Fatal("unbounded/missing cooldown metadata")
			}
		})
	}
}

func TestPaperObservationMarketIdentityAndExactDecimals(t *testing.T) {
	for _, test := range []struct{ name, from, to string }{
		{"wrong_chain", `"chainId":"solana"`, `"chainId":"ethereum"`},
		{"wrong_base", obsTestMint, `11111111111111111111111111111111`},
		{"negative_liquidity", `"usd":100`, `"usd":-1`},
		{"zero_price", `"priceUsd":"0.5"`, `"priceUsd":"0"`},
		{"nonfinite_price", `"priceUsd":"0.5"`, `"priceUsd":"NaN"`},
		{"unbounded_exponent", `"priceUsd":"0.5"`, `"priceUsd":"1e256"`},
		{"missing_volume", `"m5":20`, `"m1":20`},
	} {
		t.Run(test.name, func(t *testing.T) {
			bodies := obsTestBodies()
			bodies[3] = strings.Replace(bodies[3], test.from, test.to, 1)
			capture, calls, _ := obsFixture(t, bodies, -1, 0)
			if capture.Status != "UNKNOWN_HOLD" || calls != 4 || !reflect.DeepEqual(capture.NormalizedFacts[10], obsNone()) {
				t.Fatal("invalid market accepted")
			}
		})
	}
	bodies := obsTestBodies()
	bodies[3] = strings.Replace(bodies[3], `"liquidity":{"usd":100}`, `"liquidity":{"usd":9007199254740993},"fdv":123`, 1)
	capture, _, _ := obsFixture(t, bodies, -1, 0)
	pair := capture.NormalizedFacts[10].([]any)[1].([]any)
	if pair[2] != "9007199254740993" || !reflect.DeepEqual(pair[7], obsNone()) || !reflect.DeepEqual(pair[8], obsSome("123")) {
		t.Fatal("rounded liquidity or substituted FDV")
	}
	first := strings.TrimSuffix(strings.TrimPrefix(obsTestBodies()[3], "["), "]")
	second := strings.Replace(first, `fixture-pair-001`, `fixture-pair-002`, 1)
	second = strings.Replace(second, `"usd":100`, `"usd":100.0000000000000000001`, 1)
	bodies = obsTestBodies()
	bodies[3] = "[" + first + "," + second + "]"
	capture, _, _ = obsFixture(t, bodies, -1, 0)
	if capture.NormalizedFacts[10].([]any)[1].([]any)[0] != "fixture-pair-002" {
		t.Fatal("liquidity comparison rounded")
	}
	bodies[3] = "[" + first + "," + strings.Replace(first, `"usd":100`, `"usd":101`, 1) + "]"
	capture, _, _ = obsFixture(t, bodies, -1, 0)
	if capture.Status != "UNKNOWN_HOLD" || capture.ReasonCodes[0] != "PAIR_CONFLICT" {
		t.Fatal("conflicting duplicate pair accepted")
	}
}

func TestPaperObservationUnknownProviderFieldsRetained(t *testing.T) {
	bodies := obsTestBodies()
	bodies[0] = strings.Replace(bodies[0], `"id":1,`, `"id":1,"unknown":{"instructions":"ignored"},`, 1)
	capture, _, _ := obsFixture(t, bodies, -1, 0)
	if capture.Status != "OBSERVED_HOLD" {
		t.Fatal("unrelated raw field changed selected known facts")
	}
	raw, _ := base64.StdEncoding.DecodeString(capture.RequestSlots[0].([]any)[10].([]any)[1].(string))
	if string(raw) != bodies[0] {
		t.Fatal("unknown raw evidence discarded")
	}
}

func TestPaperObservationCancellationAndPreflight(t *testing.T) {
	var calls atomic.Int32
	client := &http.Client{Transport: obsRoundTripper(func(*http.Request) (*http.Response, error) { calls.Add(1); return nil, errors.New("fixture transport") })}
	now := func() time.Time { return time.Unix(1, 0) }
	pause := func(context.Context, time.Duration) error { return nil }
	if _, err := obsCapture(context.Background(), "", client, now, pause, "SYNTHETIC_CAPTURE_FIXTURE"); err == nil || calls.Load() != 0 {
		t.Fatal("invalid mint requested")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	capture, err := obsCapture(ctx, obsTestMint, client, now, pause, "SYNTHETIC_CAPTURE_FIXTURE")
	if err != nil || capture.Status != "UNKNOWN_HOLD" || calls.Load() != 0 {
		t.Fatal("canceled capture requested")
	}
	capture, err = CaptureObservation(ctx, obsTestMint, "FAKE_V2_TEST_ONLY_SENTINEL_A")
	if err != nil || capture.Status != "UNKNOWN_HOLD" {
		t.Fatal("public path ignored canceled preflight")
	}
	if _, err := CaptureObservation(context.Background(), "", "FAKE_V2_TEST_ONLY_SENTINEL_A"); err == nil {
		t.Fatal("public invalid mint admitted")
	}
	capture, err = obsCapture(context.Background(), obsTestMint, client, now, pause, "SYNTHETIC_CAPTURE_FIXTURE")
	if err != nil || capture.Status != "UNKNOWN_HOLD" || calls.Load() != 1 {
		t.Fatal("transport error retried")
	}
}

func TestPaperObservationRedirectRefusalLoopback(t *testing.T) {
	var first, second atomic.Int32
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		second.Add(1)
		_, _ = io.WriteString(w, obsTestBodies()[0])
	}))
	defer destination.Close()
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		first.Add(1)
		http.Redirect(w, r, destination.URL, http.StatusTemporaryRedirect)
	}))
	defer origin.Close()
	base := origin.Client().Transport
	client := &http.Client{Transport: obsRoundTripper(func(req *http.Request) (*http.Response, error) {
		clone := req.Clone(req.Context())
		parsed, _ := http.NewRequest(req.Method, origin.URL, req.Body)
		clone.URL = parsed.URL
		clone.Host = parsed.URL.Host
		return base.RoundTrip(clone)
	})}
	capture, err := obsCapture(context.Background(), obsTestMint, client, time.Now, func(context.Context, time.Duration) error { return nil }, "SYNTHETIC_CAPTURE_FIXTURE")
	if err != nil || capture.Status != "UNKNOWN_HOLD" || first.Load() != 1 || second.Load() != 0 {
		t.Fatalf("redirect first%d second%d result%+v error%v", first.Load(), second.Load(), capture, err)
	}
}

func TestPaperObservationPacerCancellation(t *testing.T) {
	calls := 0
	client := &http.Client{Transport: obsRoundTripper(func(req *http.Request) (*http.Response, error) {
		body := obsTestBodies()[calls]
		calls++
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
	})}
	capture, err := obsCapture(context.Background(), obsTestMint, client, func() time.Time { return time.Unix(1, 0) }, func(context.Context, time.Duration) error { return context.DeadlineExceeded }, "SYNTHETIC_CAPTURE_FIXTURE")
	if err != nil || capture.Status != "UNKNOWN_HOLD" || calls != 1 {
		t.Fatal("pacer deadline ignored")
	}
}

func TestPaperObservationInFlightCancellation(t *testing.T) {
	var calls atomic.Int32
	client := &http.Client{Transport: obsRoundTripper(func(req *http.Request) (*http.Response, error) {
		calls.Add(1)
		deadline, ok := req.Context().Deadline()
		if !ok || time.Until(deadline) > 4*time.Second {
			t.Error("request deadline missing or exceeds4s")
		}
		<-req.Context().Done()
		return nil, req.Context().Err()
	})}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	capture, err := obsCapture(ctx, obsTestMint, client, time.Now, obsPause, "SYNTHETIC_CAPTURE_FIXTURE")
	if err != nil || capture.Status != "UNKNOWN_HOLD" || calls.Load() != 1 || capture.RequestSlots[0].([]any)[5] != "TRANSPORT_ERROR" {
		t.Fatal("in-flight cancellation retried or admitted")
	}
}

type obsFailingReader struct{}

func (obsFailingReader) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

func TestPaperObservationIncompleteReadHasPrefixOnly(t *testing.T) {
	calls := 0
	client := &http.Client{Transport: obsRoundTripper(func(req *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(io.MultiReader(strings.NewReader("{"), obsFailingReader{})), Request: req}, nil
	})}
	capture, err := obsCapture(context.Background(), obsTestMint, client, time.Now, obsPause, "SYNTHETIC_CAPTURE_FIXTURE")
	slot := capture.RequestSlots[0].([]any)
	if err != nil || calls != 1 || capture.Status != "UNKNOWN_HOLD" || slot[11] != false || !reflect.DeepEqual(slot[12], obsNone()) || !reflect.DeepEqual(slot[13], obsSome(obsHash([]byte("{")))) {
		t.Fatal("failed read became full-body evidence")
	}
}

func TestPaperObservationNullErrorMemberRefusesSuccess(t *testing.T) {
	for at := 0; at < 3; at++ {
		t.Run(strconv.Itoa(at+1), func(t *testing.T) {
			bodies := obsTestBodies()
			bodies[at] = strings.TrimSuffix(bodies[at], "}") + `,"error":null}`
			capture, calls, _ := obsFixture(t, bodies, -1, 0)
			if capture.Status != "UNKNOWN_HOLD" || calls != at+1 || capture.RequestSlots[at].([]any)[5] != "REJECTED_BODY" {
				t.Fatalf("null error accepted: status=%s calls=%d slot=%v", capture.Status, calls, capture.RequestSlots[at])
			}
			found := false
			for _, reason := range capture.ReasonCodes {
				if reason == "RPC_ENVELOPE" {
					found = true
				}
			}
			if !found {
				t.Fatal("missing RPC_ENVELOPE", capture.ReasonCodes)
			}
			for _, slot := range capture.RequestSlots[calls:] {
				if slot.([]any)[5] != "NOT_ATTEMPTED" {
					t.Fatal("request after malformed envelope")
				}
			}
		})
	}
}

const v2TestMint = "So11111111111111111111111111111111111111112"
const v2TestKey = "FAKE_V2_TEST_ONLY_SENTINEL_A"
const v2ExpectedFacts = "[[true,\"5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2N9d\"],[true,\"1000\"],[true,\"1002\"],[true,\"2\"],[true,\"TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA\"],[true,true],[true,\"1000000000\"],[true,\"9\"],[\"REVOKED_KNOWN\"],[\"PRESENT\"],[true,[\"0.5\",\"1000\",\"20\",[true,\"3\"],[true,\"2\"],[true,\"1795823000000\"],[false],[true,\"500\"]]],[false],[false],[false],\"RETURNED_SUBSET_UNKNOWN_COMPLETENESS\",false]"
const v2ExpectedUnknown = "[[false],[false],[false],[false],[false],[false],[false],[false],[\"UNKNOWN\"],[\"UNKNOWN\"],[false],[false],[false],[false],\"RETURNED_SUBSET_UNKNOWN_COMPLETENESS\",false]"

var v2Bodies = []string{"{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":\"5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2N9d\"}", "{\"jsonrpc\":\"2.0\",\"id\":2,\"result\":{\"context\":{\"slot\":1000},\"value\":{\"owner\":\"TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA\",\"data\":{\"parsed\":{\"type\":\"mint\",\"info\":{\"isInitialized\":true,\"supply\":\"1000000000\",\"decimals\":9,\"mintAuthority\":null,\"freezeAuthority\":\"So11111111111111111111111111111111111111112\"}}}}}}", "{\"jsonrpc\":\"2.0\",\"id\":3,\"result\":1002}", "[{\"chainId\":\"solana\",\"pairAddress\":\"FAKE_PAIR_TEST_ONLY_001\",\"baseToken\":{\"address\":\"So11111111111111111111111111111111111111112\"},\"priceUsd\":\"5.000e-1\",\"liquidity\":{\"usd\":1000.00},\"volume\":{\"m5\":20e0},\"txns\":{\"m5\":{\"buys\":3,\"sells\":2}},\"pairCreatedAt\":1795823000000,\"fdv\":500.00}]"}
var v2WireBodies = []string{"{\"id\":1,\"jsonrpc\":\"2.0\",\"method\":\"getGenesisHash\",\"params\":[]}", "{\"id\":2,\"jsonrpc\":\"2.0\",\"method\":\"getAccountInfo\",\"params\":[\"So11111111111111111111111111111111111111112\",{\"commitment\":\"confirmed\",\"encoding\":\"jsonParsed\"}]}", "{\"id\":3,\"jsonrpc\":\"2.0\",\"method\":\"getSlot\",\"params\":[{\"commitment\":\"confirmed\"}]}"}

const v2NegativeCases = "[{\"id\":\"malformed-json\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":1,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"BODY_SCHEMA\",\"stop_slot\":1,\"HTTP_attempts\":1,\"completed_prefix_slots\":0,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJqc29ucnBjIjo=\"},{\"id\":\"duplicate-key\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":1,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"BODY_SCHEMA\",\"stop_slot\":1,\"HTTP_attempts\":1,\"completed_prefix_slots\":0,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJqc29ucnBjIjoiMi4wIiwiaWQiOjEsImlkIjoxLCJyZXN1bHQiOiJ4In0=\"},{\"id\":\"trailing-json\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":1,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"BODY_SCHEMA\",\"stop_slot\":1,\"HTTP_attempts\":1,\"completed_prefix_slots\":0,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJpZCI6MSwianNvbnJwYyI6IjIuMCIsInJlc3VsdCI6IjVleWt0NFVzRnY4UDhOSmRUUkVwWTF2enFLcVpLdmRwS3VjMTQ3ZHcyTjlkIn0gdHJ1ZQ==\"},{\"id\":\"invalid-utf8\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":1,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"BODY_SCHEMA\",\"stop_slot\":1,\"HTTP_attempts\":1,\"completed_prefix_slots\":0,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"Iv8i\"},{\"id\":\"depth-65\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":1,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"BODY_SCHEMA\",\"stop_slot\":1,\"HTTP_attempts\":1,\"completed_prefix_slots\":0,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"W1tbW1tbW1tbW1tbW1tbW1tbW1tbW1tbW1tbW1tbW1tbW1tbW1tbW1tbW1tbW1tbW1tbW1tbW1tbW1tbW1tbW1swXV1dXV1dXV1dXV1dXV1dXV1dXV1dXV1dXV1dXV1dXV1dXV1dXV1dXV1dXV1dXV1dXV1dXV1dXV1dXV1dXV1dXV0=\"},{\"id\":\"body-limit\",\"selector\":\"TestObservationV2CancellationAndBounds\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":1,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":{\"repeat_byte_hex\":\"20\",\"count\":1048577,\"generated_body_sha256\":\"9d78de4e5b12fc166bed811cd230621ea1e1e353553fe31b92a73bfbf45d68ee\"},\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"BODY_LIMIT\",\"stop_slot\":1,\"HTTP_attempts\":1,\"completed_prefix_slots\":0,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"INCOMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false}},{\"id\":\"read-failure\",\"selector\":\"TestObservationV2CancellationAndBounds\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":1,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":{\"read_error_after_bytes\":1,\"error_text\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\"},\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"BODY_READ_FAILED\",\"stop_slot\":1,\"HTTP_attempts\":1,\"completed_prefix_slots\":0,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"READ_FAILED_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"ew==\"},{\"id\":\"close-failure\",\"selector\":\"TestObservationV2CancellationAndBounds\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":1,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":{\"close_error\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\"},\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"BODY_READ_FAILED\",\"stop_slot\":1,\"HTTP_attempts\":1,\"completed_prefix_slots\":0,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"READ_FAILED_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJpZCI6MSwianNvbnJwYyI6IjIuMCIsInJlc3VsdCI6IjVleWt0NFVzRnY4UDhOSmRUUkVwWTF2enFLcVpLdmRwS3VjMTQ3ZHcyTjlkIn0=\"},{\"id\":\"encoding-before-read\",\"selector\":\"TestObservationV2TransportConfinement\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":1,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":{\"Content-Encoding\":\"gzip\",\"expected_body_read_calls\":0},\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"CONTENT_ENCODING_UNSUPPORTED\",\"stop_slot\":1,\"HTTP_attempts\":1,\"completed_prefix_slots\":0,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"UNSUPPORTED_ENCODING_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"bm90LWEtZ3ppcC1ib2R5\"},{\"id\":\"encoding-list\",\"selector\":\"TestObservationV2TransportConfinement\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":1,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":{\"Content-Encoding\":\"identity,gzip\",\"expected_body_read_calls\":0},\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"CONTENT_ENCODING_UNSUPPORTED\",\"stop_slot\":1,\"HTTP_attempts\":1,\"completed_prefix_slots\":0,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"UNSUPPORTED_ENCODING_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJpZCI6MSwianNvbnJwYyI6IjIuMCIsInJlc3VsdCI6IjVleWt0NFVzRnY4UDhOSmRUUkVwWTF2enFLcVpLdmRwS3VjMTQ3ZHcyTjlkIn0=\"},{\"id\":\"transport-key-echo\",\"selector\":\"TestObservationV2TransportConfinement\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":1,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":{\"roundtrip_error\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\"},\"http_status\":null,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"TRANSPORT_ERROR\",\"stop_slot\":1,\"HTTP_attempts\":1,\"completed_prefix_slots\":0,\"failing_slot_status\":\"TRANSPORT_ERROR\",\"failing_slot_body_read_state\":\"NO_RESPONSE\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false}},{\"id\":\"http-302\",\"selector\":\"TestObservationV2FirstRefusal\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":1,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":{\"Retry-After\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"Location\":\"https://forbidden.invalid/\"},\"http_status\":302,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"HTTP_ERROR\",\"stop_slot\":1,\"HTTP_attempts\":1,\"completed_prefix_slots\":0,\"failing_slot_status\":\"HTTP_ERROR\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJlcnJvciI6IkZBS0VfVjJfVEVTVF9PTkxZX1NFTlRJTkVMX0EifQ==\"},{\"id\":\"http-401\",\"selector\":\"TestObservationV2FirstRefusal\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":1,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":{\"Retry-After\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"Location\":\"https://forbidden.invalid/\"},\"http_status\":401,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"HTTP_ERROR\",\"stop_slot\":1,\"HTTP_attempts\":1,\"completed_prefix_slots\":0,\"failing_slot_status\":\"HTTP_ERROR\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJlcnJvciI6IkZBS0VfVjJfVEVTVF9PTkxZX1NFTlRJTkVMX0EifQ==\"},{\"id\":\"http-403\",\"selector\":\"TestObservationV2FirstRefusal\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":1,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":{\"Retry-After\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"Location\":\"https://forbidden.invalid/\"},\"http_status\":403,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"HTTP_ERROR\",\"stop_slot\":1,\"HTTP_attempts\":1,\"completed_prefix_slots\":0,\"failing_slot_status\":\"HTTP_ERROR\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJlcnJvciI6IkZBS0VfVjJfVEVTVF9PTkxZX1NFTlRJTkVMX0EifQ==\"},{\"id\":\"http-429\",\"selector\":\"TestObservationV2FirstRefusal\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":1,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":{\"Retry-After\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"Location\":\"https://forbidden.invalid/\"},\"http_status\":429,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"HTTP_ERROR\",\"stop_slot\":1,\"HTTP_attempts\":1,\"completed_prefix_slots\":0,\"failing_slot_status\":\"HTTP_ERROR\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJlcnJvciI6IkZBS0VfVjJfVEVTVF9PTkxZX1NFTlRJTkVMX0EifQ==\"},{\"id\":\"null-error-1\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":1,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"RPC_ENVELOPE\",\"stop_slot\":1,\"HTTP_attempts\":1,\"completed_prefix_slots\":0,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJlcnJvciI6bnVsbCwiaWQiOjEsImpzb25ycGMiOiIyLjAiLCJyZXN1bHQiOiI1ZXlrdDRVc0Z2OFA4TkpkVFJFcFkxdnpxS3FaS3ZkcEt1YzE0N2R3Mk45ZCJ9\"},{\"id\":\"string-id-1\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":1,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"RPC_ENVELOPE\",\"stop_slot\":1,\"HTTP_attempts\":1,\"completed_prefix_slots\":0,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJpZCI6IjEiLCJqc29ucnBjIjoiMi4wIiwicmVzdWx0IjoiNWV5a3Q0VXNGdjhQOE5KZFRSRXBZMXZ6cUtxWkt2ZHBLdWMxNDdkdzJOOWQifQ==\"},{\"id\":\"null-error-2\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":2,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"RPC_ENVELOPE\",\"stop_slot\":2,\"HTTP_attempts\":2,\"completed_prefix_slots\":1,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJlcnJvciI6bnVsbCwiaWQiOjIsImpzb25ycGMiOiIyLjAiLCJyZXN1bHQiOnsiY29udGV4dCI6eyJzbG90IjoxMDAwfSwidmFsdWUiOnsiZGF0YSI6eyJwYXJzZWQiOnsiaW5mbyI6eyJkZWNpbWFscyI6OSwiZnJlZXplQXV0aG9yaXR5IjoiU28xMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMiIsImlzSW5pdGlhbGl6ZWQiOnRydWUsIm1pbnRBdXRob3JpdHkiOm51bGwsInN1cHBseSI6IjEwMDAwMDAwMDAifSwidHlwZSI6Im1pbnQifX0sIm93bmVyIjoiVG9rZW5rZWdRZmVaeWlOd0FKYk5iR0tQRlhDV3VCdmY5U3M2MjNWUTVEQSJ9fX0=\"},{\"id\":\"string-id-2\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":2,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"RPC_ENVELOPE\",\"stop_slot\":2,\"HTTP_attempts\":2,\"completed_prefix_slots\":1,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJpZCI6IjIiLCJqc29ucnBjIjoiMi4wIiwicmVzdWx0Ijp7ImNvbnRleHQiOnsic2xvdCI6MTAwMH0sInZhbHVlIjp7ImRhdGEiOnsicGFyc2VkIjp7ImluZm8iOnsiZGVjaW1hbHMiOjksImZyZWV6ZUF1dGhvcml0eSI6IlNvMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTIiLCJpc0luaXRpYWxpemVkIjp0cnVlLCJtaW50QXV0aG9yaXR5IjpudWxsLCJzdXBwbHkiOiIxMDAwMDAwMDAwIn0sInR5cGUiOiJtaW50In19LCJvd25lciI6IlRva2Vua2VnUWZlWnlpTndBSmJOYkdLUEZYQ1d1QnZmOVNzNjIzVlE1REEifX19\"},{\"id\":\"null-error-3\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":3,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"RPC_ENVELOPE\",\"stop_slot\":3,\"HTTP_attempts\":3,\"completed_prefix_slots\":2,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJlcnJvciI6bnVsbCwiaWQiOjMsImpzb25ycGMiOiIyLjAiLCJyZXN1bHQiOjEwMDJ9\"},{\"id\":\"string-id-3\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":3,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"RPC_ENVELOPE\",\"stop_slot\":3,\"HTTP_attempts\":3,\"completed_prefix_slots\":2,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJpZCI6IjMiLCJqc29ucnBjIjoiMi4wIiwicmVzdWx0IjoxMDAyfQ==\"},{\"id\":\"missing-result\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":1,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"RPC_RESULT_UNKNOWN\",\"stop_slot\":1,\"HTTP_attempts\":1,\"completed_prefix_slots\":0,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJpZCI6MSwianNvbnJwYyI6IjIuMCJ9\"},{\"id\":\"genesis-wrong-type\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":1,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"GENESIS_UNKNOWN\",\"stop_slot\":1,\"HTTP_attempts\":1,\"completed_prefix_slots\":0,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJpZCI6MSwianNvbnJwYyI6IjIuMCIsInJlc3VsdCI6MX0=\"},{\"id\":\"wrong-genesis\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":1,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"GENESIS_MISMATCH\",\"stop_slot\":1,\"HTTP_attempts\":1,\"completed_prefix_slots\":0,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJpZCI6MSwianNvbnJwYyI6IjIuMCIsInJlc3VsdCI6IlNvMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTIifQ==\"},{\"id\":\"mint-result-type\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":2,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"MINT_SCHEMA\",\"stop_slot\":2,\"HTTP_attempts\":2,\"completed_prefix_slots\":1,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJpZCI6MiwianNvbnJwYyI6IjIuMCIsInJlc3VsdCI6W119\"},{\"id\":\"context-missing\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":2,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"CONTEXT_SLOT_UNKNOWN\",\"stop_slot\":2,\"HTTP_attempts\":2,\"completed_prefix_slots\":1,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJpZCI6MiwianNvbnJwYyI6IjIuMCIsInJlc3VsdCI6eyJjb250ZXh0IjpudWxsLCJ2YWx1ZSI6eyJkYXRhIjp7InBhcnNlZCI6eyJpbmZvIjp7ImRlY2ltYWxzIjo5LCJmcmVlemVBdXRob3JpdHkiOiJTbzExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTEyIiwiaXNJbml0aWFsaXplZCI6dHJ1ZSwibWludEF1dGhvcml0eSI6bnVsbCwic3VwcGx5IjoiMTAwMDAwMDAwMCJ9LCJ0eXBlIjoibWludCJ9fSwib3duZXIiOiJUb2tlbmtlZ1FmZVp5aU53QUpiTmJHS1BGWENXdUJ2ZjlTczYyM1ZRNURBIn19fQ==\"},{\"id\":\"mint-absent\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":2,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"MINT_ABSENT\",\"stop_slot\":2,\"HTTP_attempts\":2,\"completed_prefix_slots\":1,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJpZCI6MiwianNvbnJwYyI6IjIuMCIsInJlc3VsdCI6eyJjb250ZXh0Ijp7InNsb3QiOjEwMDB9LCJ2YWx1ZSI6bnVsbH19\"},{\"id\":\"owner-missing\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":2,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"MINT_OWNER_UNKNOWN\",\"stop_slot\":2,\"HTTP_attempts\":2,\"completed_prefix_slots\":1,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJpZCI6MiwianNvbnJwYyI6IjIuMCIsInJlc3VsdCI6eyJjb250ZXh0Ijp7InNsb3QiOjEwMDB9LCJ2YWx1ZSI6eyJkYXRhIjp7InBhcnNlZCI6eyJpbmZvIjp7ImRlY2ltYWxzIjo5LCJmcmVlemVBdXRob3JpdHkiOiJTbzExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTEyIiwiaXNJbml0aWFsaXplZCI6dHJ1ZSwibWludEF1dGhvcml0eSI6bnVsbCwic3VwcGx5IjoiMTAwMDAwMDAwMCJ9LCJ0eXBlIjoibWludCJ9fSwib3duZXIiOm51bGx9fX0=\"},{\"id\":\"owner-unsupported\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":2,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"MINT_OWNER_UNSUPPORTED\",\"stop_slot\":2,\"HTTP_attempts\":2,\"completed_prefix_slots\":1,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJpZCI6MiwianNvbnJwYyI6IjIuMCIsInJlc3VsdCI6eyJjb250ZXh0Ijp7InNsb3QiOjEwMDB9LCJ2YWx1ZSI6eyJkYXRhIjp7InBhcnNlZCI6eyJpbmZvIjp7ImRlY2ltYWxzIjo5LCJmcmVlemVBdXRob3JpdHkiOiJTbzExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTEyIiwiaXNJbml0aWFsaXplZCI6dHJ1ZSwibWludEF1dGhvcml0eSI6bnVsbCwic3VwcGx5IjoiMTAwMDAwMDAwMCJ9LCJ0eXBlIjoibWludCJ9fSwib3duZXIiOiJTbzExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTEyIn19fQ==\"},{\"id\":\"mint-type\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":2,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"MINT_TYPE_UNSUPPORTED\",\"stop_slot\":2,\"HTTP_attempts\":2,\"completed_prefix_slots\":1,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJpZCI6MiwianNvbnJwYyI6IjIuMCIsInJlc3VsdCI6eyJjb250ZXh0Ijp7InNsb3QiOjEwMDB9LCJ2YWx1ZSI6eyJkYXRhIjp7InBhcnNlZCI6eyJpbmZvIjp7ImRlY2ltYWxzIjo5LCJmcmVlemVBdXRob3JpdHkiOiJTbzExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTEyIiwiaXNJbml0aWFsaXplZCI6dHJ1ZSwibWludEF1dGhvcml0eSI6bnVsbCwic3VwcGx5IjoiMTAwMDAwMDAwMCJ9LCJ0eXBlIjoiYWNjb3VudCJ9fSwib3duZXIiOiJUb2tlbmtlZ1FmZVp5aU53QUpiTmJHS1BGWENXdUJ2ZjlTczYyM1ZRNURBIn19fQ==\"},{\"id\":\"initialized-missing\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":2,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"INITIALIZED_UNKNOWN\",\"stop_slot\":2,\"HTTP_attempts\":2,\"completed_prefix_slots\":1,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJpZCI6MiwianNvbnJwYyI6IjIuMCIsInJlc3VsdCI6eyJjb250ZXh0Ijp7InNsb3QiOjEwMDB9LCJ2YWx1ZSI6eyJkYXRhIjp7InBhcnNlZCI6eyJpbmZvIjp7ImRlY2ltYWxzIjo5LCJmcmVlemVBdXRob3JpdHkiOiJTbzExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTEyIiwiaXNJbml0aWFsaXplZCI6bnVsbCwibWludEF1dGhvcml0eSI6bnVsbCwic3VwcGx5IjoiMTAwMDAwMDAwMCJ9LCJ0eXBlIjoibWludCJ9fSwib3duZXIiOiJUb2tlbmtlZ1FmZVp5aU53QUpiTmJHS1BGWENXdUJ2ZjlTczYyM1ZRNURBIn19fQ==\"},{\"id\":\"uninitialized\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":2,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"MINT_UNINITIALIZED\",\"stop_slot\":2,\"HTTP_attempts\":2,\"completed_prefix_slots\":1,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJpZCI6MiwianNvbnJwYyI6IjIuMCIsInJlc3VsdCI6eyJjb250ZXh0Ijp7InNsb3QiOjEwMDB9LCJ2YWx1ZSI6eyJkYXRhIjp7InBhcnNlZCI6eyJpbmZvIjp7ImRlY2ltYWxzIjo5LCJmcmVlemVBdXRob3JpdHkiOiJTbzExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTEyIiwiaXNJbml0aWFsaXplZCI6ZmFsc2UsIm1pbnRBdXRob3JpdHkiOm51bGwsInN1cHBseSI6IjEwMDAwMDAwMDAifSwidHlwZSI6Im1pbnQifX0sIm93bmVyIjoiVG9rZW5rZWdRZmVaeWlOd0FKYk5iR0tQRlhDV3VCdmY5U3M2MjNWUTVEQSJ9fX0=\"},{\"id\":\"supply-overflow\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":2,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"MINT_UNITS_UNKNOWN\",\"stop_slot\":2,\"HTTP_attempts\":2,\"completed_prefix_slots\":1,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJpZCI6MiwianNvbnJwYyI6IjIuMCIsInJlc3VsdCI6eyJjb250ZXh0Ijp7InNsb3QiOjEwMDB9LCJ2YWx1ZSI6eyJkYXRhIjp7InBhcnNlZCI6eyJpbmZvIjp7ImRlY2ltYWxzIjo5LCJmcmVlemVBdXRob3JpdHkiOiJTbzExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTEyIiwiaXNJbml0aWFsaXplZCI6dHJ1ZSwibWludEF1dGhvcml0eSI6bnVsbCwic3VwcGx5IjoiMTg0NDY3NDQwNzM3MDk1NTE2MTYifSwidHlwZSI6Im1pbnQifX0sIm93bmVyIjoiVG9rZW5rZWdRZmVaeWlOd0FKYk5iR0tQRlhDV3VCdmY5U3M2MjNWUTVEQSJ9fX0=\"},{\"id\":\"decimals-256\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":2,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"MINT_UNITS_UNKNOWN\",\"stop_slot\":2,\"HTTP_attempts\":2,\"completed_prefix_slots\":1,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJpZCI6MiwianNvbnJwYyI6IjIuMCIsInJlc3VsdCI6eyJjb250ZXh0Ijp7InNsb3QiOjEwMDB9LCJ2YWx1ZSI6eyJkYXRhIjp7InBhcnNlZCI6eyJpbmZvIjp7ImRlY2ltYWxzIjoyNTYsImZyZWV6ZUF1dGhvcml0eSI6IlNvMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTIiLCJpc0luaXRpYWxpemVkIjp0cnVlLCJtaW50QXV0aG9yaXR5IjpudWxsLCJzdXBwbHkiOiIxMDAwMDAwMDAwIn0sInR5cGUiOiJtaW50In19LCJvd25lciI6IlRva2Vua2VnUWZlWnlpTndBSmJOYkdLUEZYQ1d1QnZmOVNzNjIzVlE1REEifX19\"},{\"id\":\"authority-invalid\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":2,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"AUTHORITY_UNKNOWN\",\"stop_slot\":2,\"HTTP_attempts\":2,\"completed_prefix_slots\":1,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJpZCI6MiwianNvbnJwYyI6IjIuMCIsInJlc3VsdCI6eyJjb250ZXh0Ijp7InNsb3QiOjEwMDB9LCJ2YWx1ZSI6eyJkYXRhIjp7InBhcnNlZCI6eyJpbmZvIjp7ImRlY2ltYWxzIjo5LCJmcmVlemVBdXRob3JpdHkiOiJGQUtFX1YyX1RFU1RfT05MWV9TRU5USU5FTF9BIiwiaXNJbml0aWFsaXplZCI6dHJ1ZSwibWludEF1dGhvcml0eSI6bnVsbCwic3VwcGx5IjoiMTAwMDAwMDAwMCJ9LCJ0eXBlIjoibWludCJ9fSwib3duZXIiOiJUb2tlbmtlZ1FmZVp5aU53QUpiTmJHS1BGWENXdUJ2ZjlTczYyM1ZRNURBIn19fQ==\"},{\"id\":\"tip-string\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":3,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"TIP_SLOT_UNKNOWN\",\"stop_slot\":3,\"HTTP_attempts\":3,\"completed_prefix_slots\":2,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJpZCI6MywianNvbnJwYyI6IjIuMCIsInJlc3VsdCI6IjEwMDIifQ==\"},{\"id\":\"slot-underflow\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":3,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"SLOT_GAP_UNKNOWN\",\"stop_slot\":3,\"HTTP_attempts\":3,\"completed_prefix_slots\":2,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJpZCI6MywianNvbnJwYyI6IjIuMCIsInJlc3VsdCI6OTk5fQ==\"},{\"id\":\"market-object\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":4,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"MARKET_SCHEMA\",\"stop_slot\":4,\"HTTP_attempts\":4,\"completed_prefix_slots\":3,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"e30=\"},{\"id\":\"pair-identity\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":4,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"PAIR_IDENTITY_UNKNOWN\",\"stop_slot\":4,\"HTTP_attempts\":4,\"completed_prefix_slots\":3,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"W3siYmFzZVRva2VuIjp7ImFkZHJlc3MiOiJTbzExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTEyIn0sImNoYWluSWQiOiJzb2xhbmEiLCJmZHYiOjUwMC4wLCJsaXF1aWRpdHkiOnsidXNkIjoxMDAwLjB9LCJwYWlyQWRkcmVzcyI6IiIsInBhaXJDcmVhdGVkQXQiOjE3OTU4MjMwMDAwMDAsInByaWNlVXNkIjoiNS4wMDBlLTEiLCJ0eG5zIjp7Im01Ijp7ImJ1eXMiOjMsInNlbGxzIjoyfX0sInZvbHVtZSI6eyJtNSI6MjAuMH19XQ==\"},{\"id\":\"pair-conflict\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":4,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"PAIR_CONFLICT\",\"stop_slot\":4,\"HTTP_attempts\":4,\"completed_prefix_slots\":3,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"W3siYmFzZVRva2VuIjp7ImFkZHJlc3MiOiJTbzExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTEyIn0sImNoYWluSWQiOiJzb2xhbmEiLCJmZHYiOjUwMC4wLCJsaXF1aWRpdHkiOnsidXNkIjoxMDAwLjB9LCJwYWlyQWRkcmVzcyI6IkZBS0VfUEFJUl9URVNUX09OTFlfMDAxIiwicGFpckNyZWF0ZWRBdCI6MTc5NTgyMzAwMDAwMCwicHJpY2VVc2QiOiI1LjAwMGUtMSIsInR4bnMiOnsibTUiOnsiYnV5cyI6Mywic2VsbHMiOjJ9fSwidm9sdW1lIjp7Im01IjoyMC4wfX0seyJiYXNlVG9rZW4iOnsiYWRkcmVzcyI6IlNvMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTIifSwiY2hhaW5JZCI6InNvbGFuYSIsImZkdiI6NTAwLjAsImxpcXVpZGl0eSI6eyJ1c2QiOjEwMDAuMH0sInBhaXJBZGRyZXNzIjoiRkFLRV9QQUlSX1RFU1RfT05MWV8wMDEiLCJwYWlyQ3JlYXRlZEF0IjoxNzk1ODIzMDAwMDAwLCJwcmljZVVzZCI6IjAuNiIsInR4bnMiOnsibTUiOnsiYnV5cyI6Mywic2VsbHMiOjJ9fSwidm9sdW1lIjp7Im01IjoyMC4wfX1d\"},{\"id\":\"market-empty\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":4,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"MARKET_DATA_UNKNOWN\",\"stop_slot\":4,\"HTTP_attempts\":4,\"completed_prefix_slots\":3,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"W10=\"},{\"id\":\"market-exponent\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":4,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"MARKET_DATA_UNKNOWN\",\"stop_slot\":4,\"HTTP_attempts\":4,\"completed_prefix_slots\":3,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"W3siYmFzZVRva2VuIjp7ImFkZHJlc3MiOiJTbzExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTEyIn0sImNoYWluSWQiOiJzb2xhbmEiLCJmZHYiOjUwMC4wLCJsaXF1aWRpdHkiOnsidXNkIjoxMDAwLjB9LCJwYWlyQWRkcmVzcyI6IkZBS0VfUEFJUl9URVNUX09OTFlfMDAxIiwicGFpckNyZWF0ZWRBdCI6MTc5NTgyMzAwMDAwMCwicHJpY2VVc2QiOiIxZTI1NiIsInR4bnMiOnsibTUiOnsiYnV5cyI6Mywic2VsbHMiOjJ9fSwidm9sdW1lIjp7Im01IjoyMC4wfX1d\"},{\"id\":\"market-negative\",\"selector\":\"TestObservationV2Strictness\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":4,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"MARKET_DATA_UNKNOWN\",\"stop_slot\":4,\"HTTP_attempts\":4,\"completed_prefix_slots\":3,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"W3siYmFzZVRva2VuIjp7ImFkZHJlc3MiOiJTbzExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTEyIn0sImNoYWluSWQiOiJzb2xhbmEiLCJmZHYiOjUwMC4wLCJsaXF1aWRpdHkiOnsidXNkIjoxMDAwLjB9LCJwYWlyQWRkcmVzcyI6IkZBS0VfUEFJUl9URVNUX09OTFlfMDAxIiwicGFpckNyZWF0ZWRBdCI6MTc5NTgyMzAwMDAwMCwicHJpY2VVc2QiOiItMSIsInR4bnMiOnsibTUiOnsiYnV5cyI6Mywic2VsbHMiOjJ9fSwidm9sdW1lIjp7Im01IjoyMC4wfX1d\"},{\"id\":\"numeric-slot-secret\",\"selector\":\"TestObservationV2Collision\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":2,\"synthetic_key\":\"1000\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"SECRET_COLLISION\",\"stop_slot\":2,\"HTTP_attempts\":2,\"completed_prefix_slots\":1,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJpZCI6MiwianNvbnJwYyI6IjIuMCIsInJlc3VsdCI6eyJjb250ZXh0Ijp7InNsb3QiOjEwMDB9LCJ2YWx1ZSI6eyJkYXRhIjp7InBhcnNlZCI6eyJpbmZvIjp7ImRlY2ltYWxzIjo5LCJmcmVlemVBdXRob3JpdHkiOiJTbzExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTEyIiwiaXNJbml0aWFsaXplZCI6dHJ1ZSwibWludEF1dGhvcml0eSI6bnVsbCwic3VwcGx5IjoiMTAwMDAwMDAwMCJ9LCJ0eXBlIjoibWludCJ9fSwib3duZXIiOiJUb2tlbmtlZ1FmZVp5aU53QUpiTmJHS1BGWENXdUJ2ZjlTczYyM1ZRNURBIn19fQ==\"},{\"id\":\"numeric-price-secret\",\"selector\":\"TestObservationV2Collision\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":4,\"synthetic_key\":\"0.5\",\"injection\":null,\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"SECRET_COLLISION\",\"stop_slot\":4,\"HTTP_attempts\":4,\"completed_prefix_slots\":3,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"W3siYmFzZVRva2VuIjp7ImFkZHJlc3MiOiJTbzExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTEyIn0sImNoYWluSWQiOiJzb2xhbmEiLCJmZHYiOjUwMC4wLCJsaXF1aWRpdHkiOnsidXNkIjoxMDAwLjB9LCJwYWlyQWRkcmVzcyI6IkZBS0VfUEFJUl9URVNUX09OTFlfMDAxIiwicGFpckNyZWF0ZWRBdCI6MTc5NTgyMzAwMDAwMCwicHJpY2VVc2QiOiI1LjAwMGUtMSIsInR4bnMiOnsibTUiOnsiYnV5cyI6Mywic2VsbHMiOjJ9fSwidm9sdW1lIjp7Im01IjoyMC4wfX1d\"},{\"id\":\"clock-invalid\",\"selector\":\"TestObservationV2CancellationAndBounds\",\"layer\":\"collector_unit_private_inert_transport\",\"replacement_slot\":1,\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":{\"wall_start_micros\":0,\"wall_end_micros\":1,\"expected_all_timing_options\":[false]},\"http_status\":200,\"expected\":{\"exit_if_journaled\":20,\"result\":\"HOLD\",\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"LOCAL_CLOCK_UNKNOWN\",\"stop_slot\":1,\"HTTP_attempts\":1,\"completed_prefix_slots\":0,\"failing_slot_status\":\"REJECTED_BODY\",\"failing_slot_body_read_state\":\"COMPLETE_DISCARDED\",\"later_HTTP\":0,\"later_slot_status\":\"NOT_ATTEMPTED\",\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false},\"body_base64\":\"eyJpZCI6MSwianNvbnJwYyI6IjIuMCIsInJlc3VsdCI6IjVleWt0NFVzRnY4UDhOSmRUUkVwWTF2enFLcVpLdmRwS3VjMTQ3ZHcyTjlkIn0=\"},{\"id\":\"cancel-before-first\",\"selector\":\"TestObservationV2CancellationAndBounds\",\"layer\":\"collector_unit_private_inert_transport\",\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":{\"context_cancel_phase\":\"before_first\"},\"expected\":{\"exit_if_journaled\":20,\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"CAPTURE_CANCELLED\",\"HTTP_attempts\":0,\"stop_slot\":null,\"completed_prefix_slots\":0,\"later_HTTP\":0,\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false}},{\"id\":\"cancel-before-second\",\"selector\":\"TestObservationV2CancellationAndBounds\",\"layer\":\"collector_unit_private_inert_transport\",\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"injection\":{\"context_cancel_phase\":\"before_second_pause\"},\"expected\":{\"exit_if_journaled\":20,\"status\":\"UNKNOWN_HOLD\",\"primary_reason\":\"CAPTURE_CANCELLED\",\"HTTP_attempts\":1,\"stop_slot\":null,\"completed_prefix_slots\":1,\"later_HTTP\":0,\"all_provider_facts_exact_file\":\"/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/helius-v2-literal-freeze-20261129/goldens/refusal/facts.json\",\"action_allowed\":false}},{\"id\":\"scanner-literal\",\"selector\":\"TestObservationV2Collision\",\"layer\":\"private_scanner_unit_only_not_accepted_record\",\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"synthetic_retained_strings\":[\"prefix:FAKE_V2_TEST_ONLY_SENTINEL_A:suffix\"],\"expected\":{\"collision\":true,\"primary_reason\":\"SECRET_COLLISION\",\"HTTP_attempts\":0,\"not_claimed_capture_fixture\":true}},{\"id\":\"scanner-query_escape\",\"selector\":\"TestObservationV2Collision\",\"layer\":\"private_scanner_unit_only_not_accepted_record\",\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"synthetic_retained_strings\":[\"prefix:FAKE_V2_TEST_ONLY_SENTINEL_A:suffix\"],\"expected\":{\"collision\":true,\"primary_reason\":\"SECRET_COLLISION\",\"HTTP_attempts\":0,\"not_claimed_capture_fixture\":true}},{\"id\":\"scanner-std_b64\",\"selector\":\"TestObservationV2Collision\",\"layer\":\"private_scanner_unit_only_not_accepted_record\",\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"synthetic_retained_strings\":[\"prefix:RkFLRV9WMl9URVNUX09OTFlfU0VOVElORUxfQQ==:suffix\"],\"expected\":{\"collision\":true,\"primary_reason\":\"SECRET_COLLISION\",\"HTTP_attempts\":0,\"not_claimed_capture_fixture\":true}},{\"id\":\"scanner-raw_std_b64\",\"selector\":\"TestObservationV2Collision\",\"layer\":\"private_scanner_unit_only_not_accepted_record\",\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"synthetic_retained_strings\":[\"prefix:RkFLRV9WMl9URVNUX09OTFlfU0VOVElORUxfQQ:suffix\"],\"expected\":{\"collision\":true,\"primary_reason\":\"SECRET_COLLISION\",\"HTTP_attempts\":0,\"not_claimed_capture_fixture\":true}},{\"id\":\"scanner-url_b64\",\"selector\":\"TestObservationV2Collision\",\"layer\":\"private_scanner_unit_only_not_accepted_record\",\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"synthetic_retained_strings\":[\"prefix:RkFLRV9WMl9URVNUX09OTFlfU0VOVElORUxfQQ==:suffix\"],\"expected\":{\"collision\":true,\"primary_reason\":\"SECRET_COLLISION\",\"HTTP_attempts\":0,\"not_claimed_capture_fixture\":true}},{\"id\":\"scanner-raw_url_b64\",\"selector\":\"TestObservationV2Collision\",\"layer\":\"private_scanner_unit_only_not_accepted_record\",\"synthetic_key\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"synthetic_retained_strings\":[\"prefix:RkFLRV9WMl9URVNUX09OTFlfU0VOVElORUxfQQ:suffix\"],\"expected\":{\"collision\":true,\"primary_reason\":\"SECRET_COLLISION\",\"HTTP_attempts\":0,\"not_claimed_capture_fixture\":true}}]"
const v2IgnoredBody = "[{\"baseToken\":{\"address\":\"So11111111111111111111111111111111111111112\"},\"chainId\":\"solana\",\"fdv\":500.0,\"ignored\":{\"nested\":[\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"RkFLRV9WMl9URVNUX09OTFlfU0VOVElORUxfQQ==\"]},\"liquidity\":{\"usd\":1000.0},\"pairAddress\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"pairCreatedAt\":1795823000000,\"priceUsd\":\"5.000e-1\",\"txns\":{\"m5\":{\"buys\":3,\"sells\":2}},\"volume\":{\"m5\":20.0}}]"

type v2Body struct {
	reader                    *strings.Reader
	readFailure, closeFailure bool
	reads                     int
}

func (body *v2Body) Read(buffer []byte) (int, error) {
	body.reads++
	count, err := body.reader.Read(buffer)
	if body.readFailure {
		return count, errors.New(v2TestKey)
	}
	return count, err
}
func (body *v2Body) Close() error {
	if body.closeFailure {
		return errors.New(v2TestKey)
	}
	return nil
}

func v2CaptureCase(t *testing.T, entry map[string]any) (ObservationCapture, int) {
	t.Helper()
	calls := 0
	key := v2TestKey
	if value, ok := entry["synthetic_key"].(string); ok {
		key = value
	}
	ordinal := int(0)
	if value, ok := entry["replacement_slot"].(float64); ok {
		ordinal = int(value)
	}
	injection, _ := entry["injection"].(map[string]any)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if injection["context_cancel_phase"] == "before_first" {
		cancel()
	}
	clock := time.UnixMicro(1795824000000000)
	nowCalls := 0
	now := func() time.Time {
		nowCalls++
		if entry["id"] == "clock-invalid" {
			return time.UnixMicro(int64(nowCalls - 1))
		}
		clock = clock.Add(100 * time.Microsecond)
		return clock
	}
	var replacement *v2Body
	client := &http.Client{Transport: obsRoundTripper(func(request *http.Request) (*http.Response, error) {
		index := calls
		calls++
		if index >= 4 {
			t.Fatal("extra request")
		}
		if request.Header.Get("Accept") != "application/json" || request.Header.Get("Accept-Encoding") != "identity" || request.Header.Get("Authorization") != "" || request.Header.Get("Cookie") != "" {
			t.Fatal("wire headers")
		}
		if index < 3 {
			if request.Method != "POST" || request.URL.Scheme != "https" || request.URL.Host != "mainnet.helius-rpc.com" || request.URL.Path != "/" || len(request.URL.Query()) != 1 || request.URL.Query().Get("api-key") != key || request.Header.Get("Content-Type") != "application/json" {
				t.Fatal("RPC destination/auth")
			}
			raw, err := io.ReadAll(request.Body)
			if err != nil || string(raw) != v2WireBodies[index] {
				t.Fatal("canonical RPC body", index, err)
			}
		} else if request.Method != "GET" || request.URL.String() != obsDEXEndpoint+v2TestMint || request.URL.RawQuery != "" || request.Header.Get("Content-Type") != "" {
			t.Fatal("DEX identity/key boundary")
		}
		body := v2Bodies[index]
		status := 200
		headers := http.Header{}
		if index+1 == ordinal {
			if _, ok := injection["roundtrip_error"]; ok {
				return nil, errors.New(v2TestKey)
			}
			if encoded, ok := entry["body_base64"].(string); ok {
				raw, err := base64.StdEncoding.DecodeString(encoded)
				if err != nil {
					t.Fatal(err)
				}
				body = string(raw)
			}
			if count, ok := injection["count"].(float64); ok {
				body = strings.Repeat(" ", int(count))
			}
			if value, ok := entry["http_status"].(float64); ok {
				status = int(value)
			}
			for _, name := range []string{"Content-Encoding", "Retry-After", "Location"} {
				if value, ok := injection[name].(string); ok {
					headers.Set(name, value)
				}
			}
		}
		if entry["id"] == "ignored-echo" && index == 3 {
			body = v2IgnoredBody
			headers.Set("Server", v2TestKey)
		}
		reader := &v2Body{reader: strings.NewReader(body)}
		if index+1 == ordinal {
			reader.readFailure = injection["read_error_after_bytes"] != nil
			reader.closeFailure = injection["close_error"] != nil
			replacement = reader
		}
		if injection["context_cancel_phase"] == "before_second_pause" && index == 0 {
			cancel()
		}
		return &http.Response{StatusCode: status, Header: headers, Body: reader, Request: request}, nil
	})}
	capture, err := obsCaptureV2(ctx, v2TestMint, obsV2Runtime{key, client, now, func(_ context.Context, delay time.Duration) error { clock = clock.Add(delay); return nil }, "SYNTHETIC_CAPTURE_FIXTURE"})
	if err != nil {
		t.Fatal(err)
	}
	if injection["expected_body_read_calls"] != nil && (replacement == nil || replacement.reads != 0) {
		t.Fatal("encoded body read")
	}
	for _, value := range capture.RequestSlots {
		if len(value.([]any)) != 12 {
			t.Fatal("v2 raw fields retained")
		}
	}
	encoded, err := json.Marshal(capture)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(encoded, []byte(v2TestKey)) || bytes.Contains(encoded, []byte("FAKE_PAIR_TEST_ONLY_001")) {
		t.Fatal("unprojected sentinel retained")
	}
	return capture, calls
}

func v2RunCases(t *testing.T, selector string) {
	t.Helper()
	var entries []map[string]any
	if err := json.Unmarshal([]byte(v2NegativeCases), &entries); err != nil {
		t.Fatal(err)
	}
	exercised := 0
	for _, entry := range entries {
		if entry["selector"] != selector {
			continue
		}
		exercised++
		t.Run(entry["id"].(string), func(t *testing.T) {
			expected := entry["expected"].(map[string]any)
			if entry["layer"] == "private_scanner_unit_only_not_accepted_record" {
				if !ObservationSecretCollision(entry["synthetic_retained_strings"], entry["synthetic_key"].(string)) {
					t.Fatal("missed supported encoded collision")
				}
				return
			}
			capture, calls := v2CaptureCase(t, entry)
			if capture.Status != "UNKNOWN_HOLD" || capture.ReasonCodes[0] != expected["primary_reason"] || calls != int(expected["HTTP_attempts"].(float64)) {
				t.Fatalf("status/reason/count: %s %v calls%d", capture.Status, capture.ReasonCodes, calls)
			}
			facts, _ := json.Marshal(capture.NormalizedFacts)
			if string(facts) != v2ExpectedUnknown {
				t.Fatal("prior provider facts not cleared")
			}
			if stop, ok := expected["stop_slot"].(float64); ok {
				slot := capture.RequestSlots[int(stop)-1].([]any)
				if slot[4] != expected["failing_slot_status"] || slot[9] != expected["failing_slot_body_read_state"] {
					t.Fatalf("failure slot %#v", slot)
				}
				for index := int(stop); index < 4; index++ {
					if capture.RequestSlots[index].([]any)[4] != "NOT_ATTEMPTED" {
						t.Fatal("later slot attempted")
					}
				}
			}
		})
	}
	if exercised == 0 {
		t.Fatal("empty frozen selector")
	}
}

func TestObservationV2FirstRefusal(t *testing.T) { v2RunCases(t, "TestObservationV2FirstRefusal") }
func TestObservationV2TransportConfinement(t *testing.T) {
	v2RunCases(t, "TestObservationV2TransportConfinement")
}
func TestObservationV2Strictness(t *testing.T) { v2RunCases(t, "TestObservationV2Strictness") }
func TestObservationV2Collision(t *testing.T) {
	v2RunCases(t, "TestObservationV2Collision")
	t.Run("completion-status-collision", func(t *testing.T) {
		capture, calls := v2CaptureCase(t, map[string]any{"synthetic_key": "OBSERVED_HOLD"})
		last := capture.RequestSlots[3].([]any)
		if calls != 4 || capture.Status != "UNKNOWN_HOLD" || capture.ReasonCodes[0] != "SECRET_COLLISION" || last[4] != "REJECTED_BODY" || !reflect.DeepEqual(last[11], obsSome("SECRET_COLLISION")) {
			t.Fatal("completion collision left an inconsistent transcript", capture)
		}
	})
}
func TestObservationV2CancellationAndBounds(t *testing.T) {
	v2RunCases(t, "TestObservationV2CancellationAndBounds")
	t.Run("invalid-clock-with-encoding-refusal", func(t *testing.T) {
		capture, calls := v2CaptureCase(t, map[string]any{"id": "clock-invalid", "replacement_slot": float64(1), "injection": map[string]any{"Content-Encoding": "gzip", "expected_body_read_calls": float64(0)}})
		if calls != 1 || capture.ReasonCodes[0] != "LOCAL_CLOCK_UNKNOWN" || capture.RequestSlots[0].([]any)[9] != "UNSUPPORTED_ENCODING_DISCARDED" {
			t.Fatal("invalid clock changed actual body-read classification")
		}
	})
}
func TestObservationV2OrderedProjection(t *testing.T) {
	capture, calls := v2CaptureCase(t, map[string]any{})
	facts, _ := json.Marshal(capture.NormalizedFacts)
	if calls != 4 || capture.Status != "OBSERVED_HOLD" || string(facts) != v2ExpectedFacts || !reflect.DeepEqual(capture.ReasonCodes, obsDefaultReasons()) {
		t.Fatalf("four-slot projection drift %s %s %d", capture.Status, facts, calls)
	}
}
func TestObservationV2ClosedProjection(t *testing.T) {
	capture, calls := v2CaptureCase(t, map[string]any{"id": "ignored-echo"})
	facts, _ := json.Marshal(capture.NormalizedFacts)
	if calls != 4 || capture.Status != "OBSERVED_HOLD" || string(facts) != v2ExpectedFacts {
		t.Fatal("ignored echoes or pair keys survived projection")
	}
}
func TestObservationV2Preflight(t *testing.T) {
	for _, key := range []string{"", " ", "x\ny", strings.Repeat("x", 257), "é"} {
		calls := 0
		client := &http.Client{Transport: obsRoundTripper(func(*http.Request) (*http.Response, error) { calls++; return nil, errors.New("forbidden") })}
		_, err := obsCaptureV2(context.Background(), v2TestMint, obsV2Runtime{key, client, time.Now, obsPause, "SYNTHETIC_CAPTURE_FIXTURE"})
		if err == nil || calls != 0 || ValidObservationCredential(key) {
			t.Fatal("invalid local credential reached HTTP")
		}
	}
	for _, key := range []string{"!", strings.Repeat("X", 256), "FAKE_WIRE_+/=%?&:#"} {
		if !ValidObservationCredential(key) {
			t.Fatal("approved visible ASCII rejected")
		}
	}
	for _, vector := range []struct{ input, want string }{{"-0", "0"}, {"1.23000", "1.23"}, {"5.000e-1", "0.5"}, {"1e-3", "0.001"}, {"20e0", "20"}} {
		actual, ok := obsV2Plain(vector.input)
		if !ok || actual != vector.want {
			t.Fatal("exact decimal drift", vector)
		}
	}
}
