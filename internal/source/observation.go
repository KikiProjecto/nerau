package source

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gagliardetto/solana-go"
)

const (
	obsRPCEndpoint      = "https://api.mainnet-beta.solana.com"
	obsDEXEndpoint      = "https://api.dexscreener.com/tokens/v1/solana/"
	obsGenesis          = "5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2N9d"
	obsTokenProgram     = "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA"
	obsToken2022Program = "TokenzQdBNbLqP5VEhdkAS6EPFLC1PHnBqCXEpPxuEb"
	obsBodyLimit        = 1 << 20
)

type ObservationCapture struct {
	DataMode        string
	Status          string
	ReasonCodes     []string
	RequestSlots    []any
	NormalizedFacts []any
}

func CaptureObservation(ctx context.Context, mint, credential string) (ObservationCapture, error) {
	transport := &http.Transport{DisableKeepAlives: true, DisableCompression: true, Proxy: nil, ForceAttemptHTTP2: false, TLSHandshakeTimeout: 4 * time.Second, ResponseHeaderTimeout: 4 * time.Second}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return obsCaptureV2(ctx, mint, obsV2Runtime{credential, client, time.Now, obsPause, "LIVE_CAPTURE"})
}

const obsV2RPCEndpoint = "https://mainnet.helius-rpc.com/"

type obsV2Runtime struct {
	credential string
	client     *http.Client
	now        func() time.Time
	pause      func(context.Context, time.Duration) error
	mode       string
}

func ValidObservationCredential(credential string) bool {
	if len(credential) == 0 || len(credential) > 256 {
		return false
	}
	for index := range credential {
		if credential[index] < 0x21 || credential[index] > 0x7e {
			return false
		}
	}
	return true
}

// The scanner covers closed projected strings, not arbitrary provider encodings or side channels.
func ObservationSecretCollision(value any, credential string) bool {
	if credential == "" {
		return false
	}
	encoded := []string{credential, url.QueryEscape(credential), base64.StdEncoding.EncodeToString([]byte(credential)), base64.RawStdEncoding.EncodeToString([]byte(credential)), base64.URLEncoding.EncodeToString([]byte(credential)), base64.RawURLEncoding.EncodeToString([]byte(credential))}
	var visit func(any) bool
	visit = func(value any) bool {
		switch item := value.(type) {
		case string:
			for _, form := range encoded {
				if strings.Contains(item, form) {
					return true
				}
			}
		case []any:
			for _, child := range item {
				if visit(child) {
					return true
				}
			}
		case []string:
			for _, child := range item {
				if visit(child) {
					return true
				}
			}
		case map[string]any:
			for _, child := range item {
				if visit(child) {
					return true
				}
			}
		case ObservationCapture:
			return visit([]any{item.DataMode, item.Status, item.ReasonCodes, item.RequestSlots, item.NormalizedFacts})
		}
		return false
	}
	return visit(value)
}

func obsV2UnknownFacts() []any {
	return []any{obsNone(), obsNone(), obsNone(), obsNone(), obsNone(), obsNone(), obsNone(), obsNone(), []any{"UNKNOWN"}, []any{"UNKNOWN"}, obsNone(), obsNone(), obsNone(), obsNone(), "RETURNED_SUBSET_UNKNOWN_COMPLETENESS", false}
}

func obsV2Empty(mint, mode string) ObservationCapture {
	capture := ObservationCapture{DataMode: mode, Status: "UNKNOWN_HOLD", ReasonCodes: obsDefaultReasons(), NormalizedFacts: obsV2UnknownFacts()}
	for ordinal := 1; ordinal <= 4; ordinal++ {
		id, method, endpoint := obsNone(), "GET", obsDEXEndpoint+mint
		if ordinal < 4 {
			id, method, endpoint = obsSome(strconv.Itoa(ordinal)), "POST", obsV2RPCEndpoint
		}
		capture.RequestSlots = append(capture.RequestSlots, []any{strconv.Itoa(ordinal), id, method, endpoint, "NOT_ATTEMPTED", obsNone(), obsNone(), obsNone(), obsNone(), "NO_RESPONSE", "NORMALIZED_ONLY", obsNone()})
	}
	return capture
}

func obsV2Hold(capture ObservationCapture, reason string) ObservationCapture {
	capture.NormalizedFacts = obsV2UnknownFacts()
	return obsHold(capture, reason)
}

func obsV2Plain(value string) (string, bool) {
	_, ratio, ok := obsDecimal(value, true)
	if !ok || ratio.Sign() < 0 {
		return "", false
	}
	plain := strings.TrimRight(strings.TrimRight(ratio.FloatString(512), "0"), ".")
	return plain, len(plain) <= 512
}

func obsV2Project(capture *ObservationCapture, value any, ordinal int, mint string) string {
	if ordinal < 4 {
		if code := obsReadRPC(capture, value, ordinal); code != "" {
			return code
		}
		if ordinal == 2 {
			for _, index := range []int{8, 9} {
				status := capture.NormalizedFacts[index].([]any)[0]
				capture.NormalizedFacts[index] = []any{status}
			}
		}
		return ""
	}
	if code := obsReadMarket(capture, value, mint); code != "" {
		return code
	}
	market := capture.NormalizedFacts[10].([]any)[1].([]any)[1:]
	for _, index := range []int{0, 1, 2} {
		plain, ok := obsV2Plain(market[index].(string))
		if !ok {
			return "MARKET_DATA_UNKNOWN"
		}
		market[index] = plain
	}
	for _, index := range []int{6, 7} {
		option := market[index].([]any)
		if len(option) == 2 {
			plain, ok := obsV2Plain(option[1].(string))
			if !ok {
				market[index] = obsNone()
			} else {
				market[index] = obsSome(plain)
			}
		}
	}
	capture.NormalizedFacts[10] = obsSome(market)
	return ""
}

func obsCaptureV2(ctx context.Context, mint string, runtime obsV2Runtime) (ObservationCapture, error) {
	capture := obsV2Empty(mint, runtime.mode)
	publicKey, err := solana.PublicKeyFromBase58(mint)
	if ctx == nil || err != nil || publicKey == (solana.PublicKey{}) || publicKey.String() != mint || !ValidObservationCredential(runtime.credential) || runtime.client == nil || runtime.now == nil || runtime.pause == nil || (runtime.mode != "LIVE_CAPTURE" && runtime.mode != "SYNTHETIC_CAPTURE_FIXTURE") {
		return capture, errors.New("observation: invalid collector configuration")
	}
	bounded, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	client := *runtime.client
	client.Timeout, client.Jar = 4*time.Second, nil
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	requests := []any{
		map[string]any{"id": 1, "jsonrpc": "2.0", "method": "getGenesisHash", "params": []any{}},
		map[string]any{"id": 2, "jsonrpc": "2.0", "method": "getAccountInfo", "params": []any{mint, map[string]any{"commitment": "confirmed", "encoding": "jsonParsed"}}},
		map[string]any{"id": 3, "jsonrpc": "2.0", "method": "getSlot", "params": []any{map[string]any{"commitment": "confirmed"}}},
		nil,
	}
	var lastRPC time.Time
	for index, definition := range requests {
		if bounded.Err() != nil {
			return obsV2Hold(capture, "CAPTURE_CANCELLED"), nil
		}
		if index > 0 && index < 3 {
			if delay := lastRPC.Add(500 * time.Millisecond).Sub(runtime.now()); delay > 0 {
				if runtime.pause(bounded, delay) != nil {
					return obsV2Hold(capture, "CAPTURE_CANCELLED"), nil
				}
			}
		}
		if bounded.Err() != nil {
			return obsV2Hold(capture, "CAPTURE_CANCELLED"), nil
		}
		slot := capture.RequestSlots[index].([]any)
		endpoint := slot[3].(string)
		var body []byte
		if index < 3 {
			endpoint += "?api-key=" + url.QueryEscape(runtime.credential)
			body, err = json.Marshal(definition)
			if err != nil {
				return obsV2Hold(capture, "REQUEST_INVALID"), nil
			}
		}
		requestCtx, requestCancel := context.WithTimeout(bounded, 4*time.Second)
		request, err := http.NewRequestWithContext(requestCtx, slot[2].(string), endpoint, bytes.NewReader(body))
		if err != nil {
			requestCancel()
			return obsV2Hold(capture, "REQUEST_INVALID"), nil
		}
		request.Header.Set("Accept", "application/json")
		request.Header.Set("Accept-Encoding", "identity")
		if index < 3 {
			request.Header.Set("Content-Type", "application/json")
		}
		wallStart, monotonicStart := runtime.now().UTC(), time.Now()
		if index < 3 {
			lastRPC = wallStart
		}
		slot[5] = obsMicros(wallStart)
		response, requestErr := client.Do(request)
		code := ""
		if requestErr != nil {
			slot[4], slot[9], code = "TRANSPORT_ERROR", "NO_RESPONSE", "TRANSPORT_ERROR"
		} else {
			slot[8] = obsSome(strconv.Itoa(response.StatusCode))
			encodings := response.Header.Values("Content-Encoding")
			if len(encodings) > 1 || len(encodings) == 1 && encodings[0] != "identity" {
				code = "CONTENT_ENCODING_UNSUPPORTED"
				slot[4], slot[9] = "REJECTED_BODY", "UNSUPPORTED_ENCODING_DISCARDED"
				// Encoding refusal precedes body processing; close errors cannot override it.
				_ = response.Body.Close()
			} else {
				raw, readErr := io.ReadAll(io.LimitReader(response.Body, obsBodyLimit+1))
				closeErr := response.Body.Close()
				slot[4], slot[9] = "REJECTED_BODY", "COMPLETE_DISCARDED"
				switch {
				case readErr != nil || closeErr != nil:
					code, slot[9] = "BODY_READ_FAILED", "READ_FAILED_DISCARDED"
				case len(raw) > obsBodyLimit:
					code, slot[9] = "BODY_LIMIT", "INCOMPLETE_DISCARDED"
				case response.StatusCode/100 != 2:
					code, slot[4] = "HTTP_ERROR", "HTTP_ERROR"
				default:
					value, parseErr := obsStrictJSON(raw)
					if parseErr != nil {
						code = "BODY_SCHEMA"
					} else {
						code = obsV2Project(&capture, value, index+1, mint)
						if code == "" {
							slot[4] = "COMPLETED"
						}
					}
				}
			}
		}
		wallEnd := runtime.now().UTC()
		slot[6], slot[7] = obsMicros(wallEnd), obsSome(strconv.FormatInt(time.Since(monotonicStart).Microseconds(), 10))
		requestCancel()
		if wallStart.UnixMicro() <= 0 || wallEnd.Before(wallStart) {
			slot[5], slot[6], slot[7] = obsNone(), obsNone(), obsNone()
			code, slot[4] = "LOCAL_CLOCK_UNKNOWN", "REJECTED_BODY"
		}
		if code == "" && ObservationSecretCollision(capture, runtime.credential) {
			code, slot[4] = "SECRET_COLLISION", "REJECTED_BODY"
		}
		if code != "" {
			slot[11] = obsSome(code)
			return obsV2Hold(capture, code), nil
		}
	}
	capture.Status, capture.ReasonCodes = "OBSERVED_HOLD", obsDefaultReasons()
	if ObservationSecretCollision(capture, runtime.credential) {
		last := capture.RequestSlots[3].([]any)
		last[4], last[11] = "REJECTED_BODY", obsSome("SECRET_COLLISION")
		return obsV2Hold(capture, "SECRET_COLLISION"), nil
	}
	return capture, nil
}

func obsCapture(ctx context.Context, mint string, client *http.Client, now func() time.Time, pause func(context.Context, time.Duration) error, mode string) (ObservationCapture, error) {
	capture := obsEmptyCapture(mint, mode)
	key, err := solana.PublicKeyFromBase58(mint)
	if err != nil || key == (solana.PublicKey{}) || key.String() != mint {
		return capture, errors.New("observation: invalid target mint")
	}
	if ctx == nil || client == nil || now == nil || pause == nil || (mode != "LIVE_CAPTURE" && mode != "SYNTHETIC_CAPTURE_FIXTURE") {
		return capture, errors.New("observation: invalid collector configuration")
	}
	bounded, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	copyClient := *client
	copyClient.Timeout = 4 * time.Second
	copyClient.Jar = nil
	copyClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	requests := []any{
		map[string]any{"jsonrpc": "2.0", "id": 1, "method": "getGenesisHash", "params": []any{}},
		map[string]any{"jsonrpc": "2.0", "id": 2, "method": "getAccountInfo", "params": []any{mint, map[string]any{"encoding": "jsonParsed", "commitment": "confirmed"}}},
		map[string]any{"jsonrpc": "2.0", "id": 3, "method": "getSlot", "params": []any{map[string]any{"commitment": "confirmed"}}},
		nil,
	}
	next := make(map[string]time.Time)
	for i := range requests {
		if err := bounded.Err(); err != nil {
			return obsHold(capture, "CAPTURE_CANCELLED"), nil
		}
		origin := obsRPCEndpoint
		if i == 3 {
			origin = "https://api.dexscreener.com"
		}
		if delay := next[origin].Sub(now()); delay > 0 {
			if err := pause(bounded, delay); err != nil {
				return obsHold(capture, "CAPTURE_CANCELLED"), nil
			}
		}
		if err := bounded.Err(); err != nil {
			return obsHold(capture, "CAPTURE_CANCELLED"), nil
		}
		next[origin] = now().Add(500 * time.Millisecond)
		slot := capture.RequestSlots[i].([]any)
		var requestBody []byte
		method := http.MethodGet
		if i < 3 {
			method = http.MethodPost
			requestBody, _ = json.Marshal(requests[i])
			slot[4] = base64.StdEncoding.EncodeToString(requestBody)
		}
		requestCtx, requestCancel := context.WithTimeout(bounded, 4*time.Second)
		req, err := http.NewRequestWithContext(requestCtx, method, slot[3].(string), bytes.NewReader(requestBody))
		if err != nil {
			requestCancel()
			return obsHold(capture, "REQUEST_INVALID"), nil
		}
		req.Header.Set("Accept", "application/json")
		if i < 3 {
			req.Header.Set("Content-Type", "application/json")
		}
		wallStart := now().UTC()
		monotonicStart := time.Now()
		slot[6] = obsMicros(wallStart)
		res, requestErr := copyClient.Do(req)
		if requestErr != nil {
			slot[5] = "TRANSPORT_ERROR"
			slot[14] = obsSome("TRANSPORT_ERROR")
			obsEndTiming(slot, now, monotonicStart)
			requestCancel()
			return obsHold(capture, "TRANSPORT_ERROR"), nil
		}
		slot[9] = obsSome(strconv.Itoa(res.StatusCode))
		raw, readErr := io.ReadAll(io.LimitReader(res.Body, obsBodyLimit+1))
		closeErr := res.Body.Close()
		obsEndTiming(slot, now, monotonicStart)
		requestCancel()
		complete := len(raw) <= obsBodyLimit && readErr == nil && closeErr == nil
		if len(raw) > obsBodyLimit {
			raw = raw[:obsBodyLimit]
		}
		slot[10] = obsSome(base64.StdEncoding.EncodeToString(raw))
		slot[11] = complete
		if complete {
			slot[12] = obsSome(obsHash(raw))
		} else {
			slot[13] = obsSome(obsHash(raw))
		}
		if res.StatusCode/100 != 2 {
			slot[5] = "HTTP_ERROR"
			code := "HTTP_" + strconv.Itoa(res.StatusCode)
			if res.StatusCode == http.StatusTooManyRequests {
				if seconds := obsRetryAfter(res.Header.Get("Retry-After"), wallStart); seconds > 0 {
					code += ":RETRY_AFTER_SECONDS=" + strconv.Itoa(seconds)
				}
			}
			slot[14] = obsSome(code)
			return obsHold(capture, "HTTP_ERROR"), nil
		}
		if !complete {
			slot[5] = "REJECTED_BODY"
			slot[14] = obsSome("BODY_INCOMPLETE_OR_LIMIT")
			return obsHold(capture, "BODY_INCOMPLETE_OR_LIMIT"), nil
		}
		value, err := obsStrictJSON(raw)
		if err != nil {
			slot[5] = "REJECTED_BODY"
			slot[14] = obsSome("BODY_SCHEMA")
			return obsHold(capture, "BODY_SCHEMA"), nil
		}
		slot[5] = "COMPLETED"
		code := ""
		if i < 3 {
			code = obsReadRPC(&capture, value, i+1)
		} else {
			code = obsReadMarket(&capture, value, mint)
		}
		if code != "" {
			slot[5] = "REJECTED_BODY"
			slot[14] = obsSome(code)
			return obsHold(capture, code), nil
		}
		end := now().UTC()
		if wallStart.UnixMicro() <= 0 || end.Before(wallStart) {
			return obsHold(capture, "LOCAL_CLOCK_UNKNOWN"), nil
		}
	}
	capture.Status = "OBSERVED_HOLD"
	capture.ReasonCodes = obsDefaultReasons()
	return capture, nil
}

func obsEmptyCapture(mint, mode string) ObservationCapture {
	result := ObservationCapture{DataMode: mode, Status: "UNKNOWN_HOLD", ReasonCodes: obsDefaultReasons(), RequestSlots: make([]any, 4), NormalizedFacts: []any{obsNone(), obsNone(), obsNone(), obsNone(), obsNone(), obsNone(), obsNone(), obsNone(), []any{"UNKNOWN"}, []any{"UNKNOWN"}, obsNone(), obsNone(), obsNone(), obsNone(), "RETURNED_SUBSET_UNKNOWN_COMPLETENESS", false}}
	for i := 0; i < 4; i++ {
		id, method, endpoint := obsNone(), http.MethodGet, obsDEXEndpoint+mint
		if i < 3 {
			id, method, endpoint = obsSome(strconv.Itoa(i+1)), http.MethodPost, obsRPCEndpoint
		}
		result.RequestSlots[i] = []any{strconv.Itoa(i + 1), id, method, endpoint, "", "NOT_ATTEMPTED", obsNone(), obsNone(), obsNone(), obsNone(), obsNone(), false, obsNone(), obsNone(), obsNone()}
	}
	return result
}

func obsDefaultReasons() []string {
	return []string{"SOURCE_TIMESTAMP_UNKNOWN", "COSTS_UNKNOWN", "COVERAGE_UNKNOWN", "SLOT_POLICY_UNSET"}
}
func obsHold(c ObservationCapture, reason string) ObservationCapture {
	c.Status = "UNKNOWN_HOLD"
	c.ReasonCodes = append([]string{reason}, obsDefaultReasons()...)
	return c
}
func obsNone() []any          { return []any{false} }
func obsSome(v any) []any     { return []any{true, v} }
func obsHash(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func obsMicros(t time.Time) []any {
	if t.UnixMicro() <= 0 {
		return obsNone()
	}
	return obsSome(strconv.FormatInt(t.UnixMicro(), 10))
}
func obsEndTiming(slot []any, now func() time.Time, started time.Time) {
	slot[7] = obsMicros(now().UTC())
	elapsed := time.Since(started).Microseconds()
	if elapsed >= 0 {
		slot[8] = obsSome(strconv.FormatInt(elapsed, 10))
	}
}
func obsPause(ctx context.Context, delay time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
func obsRetryAfter(text string, at time.Time) int {
	if n, err := strconv.Atoi(text); err == nil && n > 0 {
		if n > 60 {
			return 60
		}
		return n
	}
	if until, err := http.ParseTime(text); err == nil && until.After(at) {
		n := int(until.Sub(at).Seconds())
		if n > 60 {
			return 60
		}
		return n
	}
	return 0
}

func obsStrictJSON(raw []byte) (any, error) {
	if !utf8.Valid(raw) {
		return nil, errors.New("invalid UTF8")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var read func(int) (any, error)
	read = func(depth int) (any, error) {
		if depth > 64 {
			return nil, errors.New("JSON depth")
		}
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		delim, ok := token.(json.Delim)
		if !ok {
			return token, nil
		}
		switch delim {
		case '{':
			out := make(map[string]any)
			for decoder.More() {
				keyToken, err := decoder.Token()
				if err != nil {
					return nil, err
				}
				key, ok := keyToken.(string)
				if !ok {
					return nil, errors.New("object key")
				}
				if _, exists := out[key]; exists {
					return nil, errors.New("duplicate key")
				}
				value, err := read(depth + 1)
				if err != nil {
					return nil, err
				}
				out[key] = value
			}
			end, err := decoder.Token()
			if err != nil || end != json.Delim('}') {
				return nil, errors.New("object end")
			}
			return out, nil
		case '[':
			out := make([]any, 0)
			for decoder.More() {
				value, err := read(depth + 1)
				if err != nil {
					return nil, err
				}
				out = append(out, value)
			}
			end, err := decoder.Token()
			if err != nil || end != json.Delim(']') {
				return nil, errors.New("array end")
			}
			return out, nil
		default:
			return nil, errors.New("unexpected delimiter")
		}
	}
	value, err := read(0)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, errors.New("trailing JSON")
	}
	return value, nil
}

func obsMap(v any) (map[string]any, bool) { m, ok := v.(map[string]any); return m, ok }
func obsUint(v any, stringOnly bool) (uint64, bool) {
	var text string
	if stringOnly {
		var ok bool
		text, ok = v.(string)
		if !ok {
			return 0, false
		}
	} else {
		n, ok := v.(json.Number)
		if !ok {
			return 0, false
		}
		text = string(n)
	}
	n, err := strconv.ParseUint(text, 10, 64)
	return n, err == nil && strconv.FormatUint(n, 10) == text
}
func obsAuthority(info map[string]any, name string) ([]any, bool) {
	v, exists := info[name]
	if !exists {
		return []any{"UNKNOWN"}, false
	}
	if v == nil {
		return []any{"REVOKED_KNOWN"}, true
	}
	text, ok := v.(string)
	if !ok {
		return []any{"UNKNOWN"}, false
	}
	key, err := solana.PublicKeyFromBase58(text)
	if err != nil || key.String() != text {
		return []any{"UNKNOWN"}, false
	}
	return []any{"PRESENT", text}, true
}

func obsReadRPC(c *ObservationCapture, raw any, id int) string {
	m, ok := obsMap(raw)
	_, errorPresent := m["error"]
	if !ok || m["jsonrpc"] != "2.0" || m["id"] != json.Number(strconv.Itoa(id)) || errorPresent {
		return "RPC_ENVELOPE"
	}
	result, exists := m["result"]
	if !exists || result == nil {
		return "RPC_RESULT_UNKNOWN"
	}
	f := c.NormalizedFacts
	switch id {
	case 1:
		genesis, ok := result.(string)
		if !ok {
			return "GENESIS_UNKNOWN"
		}
		f[0] = obsSome(genesis)
		if genesis != obsGenesis {
			return "GENESIS_MISMATCH"
		}
	case 2:
		r, ok := obsMap(result)
		if !ok {
			return "MINT_SCHEMA"
		}
		contextMap, ok := obsMap(r["context"])
		if !ok {
			return "CONTEXT_SLOT_UNKNOWN"
		}
		slot, known := obsUint(contextMap["slot"], false)
		if !known {
			return "CONTEXT_SLOT_UNKNOWN"
		}
		f[1] = obsSome(strconv.FormatUint(slot, 10))
		account, ok := obsMap(r["value"])
		if !ok {
			return "MINT_ABSENT"
		}
		owner, ok := account["owner"].(string)
		if !ok {
			return "MINT_OWNER_UNKNOWN"
		}
		f[4] = obsSome(owner)
		if owner != obsTokenProgram && owner != obsToken2022Program {
			return "MINT_OWNER_UNSUPPORTED"
		}
		data, ok := obsMap(account["data"])
		if !ok {
			return "MINT_SCHEMA"
		}
		parsed, ok := obsMap(data["parsed"])
		if !ok || parsed["type"] != "mint" {
			return "MINT_TYPE_UNSUPPORTED"
		}
		info, ok := obsMap(parsed["info"])
		if !ok {
			return "MINT_SCHEMA"
		}
		initialized, known := info["isInitialized"].(bool)
		if !known {
			return "INITIALIZED_UNKNOWN"
		}
		f[5] = obsSome(initialized)
		supply, supplyKnown := obsUint(info["supply"], true)
		if supplyKnown {
			f[6] = obsSome(strconv.FormatUint(supply, 10))
		}
		decimals, decimalKnown := obsUint(info["decimals"], false)
		if decimalKnown && decimals <= 255 {
			f[7] = obsSome(strconv.FormatUint(decimals, 10))
		} else {
			decimalKnown = false
		}
		mintAuthority, mintKnown := obsAuthority(info, "mintAuthority")
		f[8] = mintAuthority
		freezeAuthority, freezeKnown := obsAuthority(info, "freezeAuthority")
		f[9] = freezeAuthority
		if !initialized {
			return "MINT_UNINITIALIZED"
		}
		if !supplyKnown || !decimalKnown {
			return "MINT_UNITS_UNKNOWN"
		}
		if !mintKnown || !freezeKnown {
			return "AUTHORITY_UNKNOWN"
		}
	case 3:
		tip, known := obsUint(result, false)
		if !known {
			return "TIP_SLOT_UNKNOWN"
		}
		f[2] = obsSome(strconv.FormatUint(tip, 10))
		contextOption := f[1].([]any)
		if len(contextOption) != 2 {
			return "CONTEXT_SLOT_UNKNOWN"
		}
		contextSlot, err := strconv.ParseUint(contextOption[1].(string), 10, 64)
		if err != nil || tip < contextSlot {
			return "SLOT_GAP_UNKNOWN"
		}
		f[3] = obsSome(strconv.FormatUint(tip-contextSlot, 10))
	default:
		return "RPC_METHOD_UNSUPPORTED"
	}
	return ""
}

var obsDecimalPattern = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)

func obsDecimal(v any, stringOnly bool) (string, *big.Rat, bool) {
	var text string
	if stringOnly {
		var ok bool
		text, ok = v.(string)
		if !ok {
			return "", nil, false
		}
	} else {
		n, ok := v.(json.Number)
		if !ok {
			return "", nil, false
		}
		text = string(n)
	}
	if len(text) > 128 || !obsDecimalPattern.MatchString(text) {
		return "", nil, false
	}
	exponent := 0
	coefficient := text
	if at := strings.IndexAny(text, "eE"); at >= 0 {
		var err error
		exponent, err = strconv.Atoi(text[at+1:])
		if err != nil || exponent < -255 || exponent > 255 {
			return "", nil, false
		}
		coefficient = text[:at]
	}
	if point := strings.IndexByte(coefficient, '.'); point >= 0 {
		exponent -= len(coefficient) - point - 1
		coefficient = coefficient[:point] + coefficient[point+1:]
	}
	numerator, ok := new(big.Int).SetString(coefficient, 10)
	if !ok {
		return "", nil, false
	}
	denominator := big.NewInt(1)
	if exponent >= 0 {
		numerator.Mul(numerator, new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(exponent)), nil))
	} else {
		denominator.Exp(big.NewInt(10), big.NewInt(int64(-exponent)), nil)
	}
	ratio := new(big.Rat).SetFrac(numerator, denominator)
	return text, ratio, true
}

func obsOptionalDecimal(v any) []any {
	text, ratio, ok := obsDecimal(v, false)
	if !ok || ratio.Sign() < 0 {
		return obsNone()
	}
	return obsSome(text)
}

func obsReadMarket(c *ObservationCapture, raw any, mint string) string {
	rows, ok := raw.([]any)
	if !ok || len(rows) > 4096 {
		return "MARKET_SCHEMA"
	}
	var best []any
	var bestLiquidity *big.Rat
	seen := make(map[string]string)
	for _, row := range rows {
		m, ok := obsMap(row)
		if !ok {
			return "MARKET_SCHEMA"
		}
		base, ok := obsMap(m["baseToken"])
		if !ok || m["chainId"] != "solana" || base["address"] != mint {
			continue
		}
		address, ok := m["pairAddress"].(string)
		if !ok || address == "" || len(address) > 128 {
			return "PAIR_IDENTITY_UNKNOWN"
		}
		for _, ch := range address {
			if ch < 33 || ch > 126 {
				return "PAIR_IDENTITY_UNKNOWN"
			}
		}
		encoded, _ := json.Marshal(m)
		if previous, exists := seen[address]; exists && previous != string(encoded) {
			return "PAIR_CONFLICT"
		}
		seen[address] = string(encoded)
		price, priceRatio, priceKnown := obsDecimal(m["priceUsd"], true)
		liquidityMap, liquidityKnown := obsMap(m["liquidity"])
		volumeMap, volumeKnown := obsMap(m["volume"])
		if !priceKnown || !liquidityKnown || !volumeKnown {
			continue
		}
		liquidity, liquidityRatio, lKnown := obsDecimal(liquidityMap["usd"], false)
		volume, volumeRatio, vKnown := obsDecimal(volumeMap["m5"], false)
		if !lKnown || !vKnown || priceRatio.Sign() <= 0 || liquidityRatio.Sign() < 0 || volumeRatio.Sign() < 0 {
			continue
		}
		buys, sells := obsNone(), obsNone()
		if txns, ok := obsMap(m["txns"]); ok {
			if m5, ok := obsMap(txns["m5"]); ok {
				if n, known := obsUint(m5["buys"], false); known {
					buys = obsSome(strconv.FormatUint(n, 10))
				}
				if n, known := obsUint(m5["sells"], false); known {
					sells = obsSome(strconv.FormatUint(n, 10))
				}
			}
		}
		created := obsNone()
		if n, known := obsUint(m["pairCreatedAt"], false); known {
			created = obsSome(strconv.FormatUint(n, 10))
		}
		candidate := []any{address, price, liquidity, volume, buys, sells, created, obsOptionalDecimal(m["marketCap"]), obsOptionalDecimal(m["fdv"])}
		if best == nil || liquidityRatio.Cmp(bestLiquidity) > 0 || (liquidityRatio.Cmp(bestLiquidity) == 0 && address < best[0].(string)) {
			best, bestLiquidity = candidate, liquidityRatio
		}
	}
	if best == nil {
		return "MARKET_DATA_UNKNOWN"
	}
	c.NormalizedFacts[10] = obsSome(best)
	return ""
}
