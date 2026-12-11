package repo //nolint:testpackage // reason: exercises unexported latestURL

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type statusTransport struct{ status int }

func (s statusTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: s.status,
		Body:       io.NopCloser(strings.NewReader(`{"url":"` + host + `markdown-9.9.9.wasm"}`)),
		Header:     http.Header{},
		Request:    req,
	}, nil
}

func TestLatestURLReportsARefusedRegistry(t *testing.T) { //nolint:paralleltest // reason: swaps http.DefaultClient.Transport
	saved := http.DefaultClient.Transport
	t.Cleanup(func() { http.DefaultClient.Transport = saved })
	http.DefaultClient.Transport = statusTransport{status: http.StatusForbidden}
	_, err := latestURL(context.Background(), "dprint/markdown")
	if !errors.Is(err, errLatestStatus) {
		t.Fatalf("a 403 must return errLatestStatus, got %v", err)
	}
	http.DefaultClient.Transport = statusTransport{status: http.StatusOK}
	url, err := latestURL(context.Background(), "dprint/markdown")
	if err != nil || url != host+"markdown-9.9.9.wasm" {
		t.Fatalf("a 200 must return the url, got %q %v", url, err)
	}
}
