package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"nerau/internal/config"
	"nerau/internal/model"
)

func envelope(status, text string) []byte {
	b, _ := json.Marshal(map[string]any{"status": status, "output": []any{map[string]any{"type": "message", "content": []any{map[string]any{"type": "output_text", "text": text}}}}})
	return b
}

func TestXingchiRequestIsToollessAndBounded(t *testing.T) {
	var calls atomic.Int32
	t.Setenv("TRADE_PRIVATE_KEY", "private-test-marker")
	t.Setenv("TELEGRAM_BOT_TOKEN", "telegram-test-marker")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != "POST" || r.URL.Path != "/responses" || r.Header.Get("Authorization") != "Bearer fixture-key" {
			t.Error("wrong Xingchi request")
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if body["store"] != false || body["stream"] != false || body["tool_choice"] != "none" || len(body["tools"].([]any)) != 0 || body["max_output_tokens"] != float64(600) {
			t.Errorf("unsafe request options=%v", body)
		}
		encoded, _ := json.Marshal(body)
		for _, value := range []string{"private-test-marker", "telegram-test-marker", "TRADE_PRIVATE_KEY", "TELEGRAM_BOT_TOKEN"} {
			if strings.Contains(string(encoded), value) {
				t.Error("secret/environment data in model payload")
			}
		}
		w.Write(envelope("completed", `{"summary":"The deterministic checks passed.","risk_notes":[]}`))
	}))
	defer srv.Close()
	x := &Xingchi{endpoint: srv.URL + "/responses", key: "fixture-key", model: "configured-model", http: srv.Client()}
	c := Candidate{Token: "So11111111111111111111111111111111111111112", Chain: model.ChainSolana, Score: 100}
	advice, err := x.Explain(context.Background(), c)
	if err != nil || advice == nil {
		t.Fatalf("advice=%v error=%v", advice, err)
	}
	if _, err = x.Explain(context.Background(), c); err == nil || calls.Load() != 1 {
		t.Fatal("advisor request budget not enforced")
	}
}

func TestAdvisorRejectsMalformedIncompleteAndActionOutputs(t *testing.T) {
	for _, text := range []string{`{}`, `{"summary":null,"risk_notes":[]}`, `{"summary":" ","risk_notes":[]}`, `{"summary":"ok","risk_notes":null}`, `{"summary":"ok","risk_notes":[],"approved":true}`, `{"summary":"ok","risk_notes":[]} {}`, `{"summary":"ok\u0000","risk_notes":[]}`, `{"summary":"ok","risk_notes":[null]}`} {
		if _, err := parseResponse(envelope("completed", text)); err == nil {
			t.Fatalf("accepted %s", text)
		}
	}
	if _, err := parseResponse(envelope("incomplete", `{"summary":"ok","risk_notes":[]}`)); err == nil {
		t.Fatal("accepted incomplete output")
	}
	if _, err := parseResponse([]byte(`{"status":"completed","output":[{"type":"function_call","name":"buy"}]}`)); err == nil {
		t.Fatal("accepted tool request")
	}
}

func TestAdvisorDisabledAndNoPaidFallbackHost(t *testing.T) {
	if a, err := New(config.AI{}); err != nil || a != nil {
		t.Fatal("disabled advisor attempted initialization")
	}
	for _, endpoint := range []string{"https://api.openai.com/v1", "http://api.xingchiapi.com/v1", "https://api.xingchiapi.com/v1?key=fixture", "https://api.xingchiapi.com.evil.invalid/v1"} {
		if _, err := New(config.AI{Enabled: true, BaseURL: endpoint, APIKey: "fixture-key", Model: "configured", Timeout: time.Second}); err == nil {
			t.Fatalf("accepted fallback/unsafe host %s", endpoint)
		}
	}
}
