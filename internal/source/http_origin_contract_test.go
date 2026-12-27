package source

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"nerau/internal/model"
)

func TestFollowup20261223SourceHTTPDirectControl(t *testing.T) {
	const originURL = "https://source-origin-control.invalid/direct"
	const destinationURL = "https://source-destination-control.invalid/direct"
	const responseBody = `{"source":"direct-origin","sequence":14,"ready":true}`

	type responseObject struct {
		Source   string `json:"source"`
		Sequence int    `json:"sequence"`
		Ready    bool   `json:"ready"`
	}
	want := responseObject{Source: "direct-origin", Sequence: 14, Ready: true}
	var out responseObject
	var originEntries, destinationEntries, totalEntries int
	var reachedURLs []string

	c := NewAPIClient(time.Second)
	c.HTTP.Transport = cooldownRoundTripper(func(r *http.Request) (*http.Response, error) {
		// Record every entry before matching; no URL delegates to a real transport.
		totalEntries++
		endpoint := r.URL.String()
		reachedURLs = append(reachedURLs, endpoint)
		switch endpoint {
		case originURL:
			originEntries++
			return &http.Response{
				StatusCode: 200,
				Header:     http.Header{"Content-Type": {"application/json"}},
				Body:       io.NopCloser(strings.NewReader(responseBody)),
			}, nil
		case destinationURL:
			destinationEntries++
		}
		return nil, errors.New("unexpected source HTTP transport URL")
	})

	err := c.getJSON(context.Background(), originURL, nil, &out)
	if originEntries != 1 || destinationEntries != 0 || totalEntries != 1 {
		t.Fatalf("transport entries: origin=%d destination=%d total=%d URLs=%q error=%v; want origin=1 destination=0 total=1", originEntries, destinationEntries, totalEntries, reachedURLs, err)
	}
	if err != nil {
		t.Fatalf("direct 200 error=%v", err)
	}
	if out != want {
		t.Fatalf("direct 200 decoded=%+v, want %+v", out, want)
	}
}

func TestFollowup20261223SourceHTTPReachedRedirect(t *testing.T) {
	const marker = "source-origin-contract-marker-20261223"
	const originURL = "https://source-origin-redirect.invalid/" + marker + "?probe=" + marker
	const destinationURL = "https://source-destination-redirect.invalid/" + marker + "?probe=" + marker
	const responseBody = `{"source":"` + marker + `","sequence":302,"ready":true}`

	type responseObject struct {
		Source   string `json:"source"`
		Sequence int    `json:"sequence"`
		Ready    bool   `json:"ready"`
	}
	want := responseObject{Source: "not-decoded", Sequence: -1, Ready: false}
	out := want
	var originEntries, destinationEntries, totalEntries int
	var reachedURLs []string

	c := NewAPIClient(time.Second)
	c.HTTP.Transport = cooldownRoundTripper(func(r *http.Request) (*http.Response, error) {
		totalEntries++
		endpoint := r.URL.String()
		reachedURLs = append(reachedURLs, endpoint)
		switch endpoint {
		case originURL:
			originEntries++
			if r.Header.Get("Authorization") != "Bearer "+marker {
				return nil, errors.New("synthetic origin request header missing")
			}
			return &http.Response{
				StatusCode: 302,
				Header: http.Header{
					"Location":          {destinationURL},
					"Content-Type":      {"application/json"},
					"X-Origin-Contract": {marker},
				},
				Body: io.NopCloser(strings.NewReader(responseBody)),
			}, nil
		case destinationURL:
			destinationEntries++
		}
		return nil, errors.New("unexpected source HTTP transport URL")
	})

	err := c.getJSON(context.Background(), originURL, map[string]string{"Authorization": "Bearer " + marker}, &out)
	if originEntries != 1 || destinationEntries != 0 || totalEntries != 1 {
		t.Fatalf("transport entries: origin=%d destination=%d total=%d URLs=%q error=%v; want origin=1 destination=0 total=1", originEntries, destinationEntries, totalEntries, reachedURLs, err)
	}
	if !errors.Is(err, model.ErrUnavailable) {
		t.Fatalf("redirect error=%v, want model.ErrUnavailable", err)
	}
	if strings.Contains(err.Error(), marker) {
		t.Fatalf("redirect error echoed synthetic marker: %q", err.Error())
	}
	if wantErr := model.ErrUnavailable.Error() + ": HTTP 302"; err.Error() != wantErr {
		t.Fatalf("redirect error=%q, want %q", err.Error(), wantErr)
	}
	if out != want {
		t.Fatalf("redirect decoded output=%+v, want unchanged %+v", out, want)
	}
}
