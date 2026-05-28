package main

import (
	"bytes"
	"io"
	"net/http"
	"testing"
)

type captureTransport struct {
	request *http.Request
}

func (t *captureTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	t.request = req
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       io.NopCloser(bytes.NewBufferString(`{}`)),
		Request:    req,
	}, nil
}

func TestDoUpstreamRequestUsesJSONAccept(t *testing.T) {
	transport := &captureTransport{}
	originalClient := httpClient
	httpClient = &http.Client{Transport: transport}
	t.Cleanup(func() {
		httpClient = originalClient
	})

	resp, err := doUpstreamRequest("https://example.test/v1/chat/completions", "test-key", []byte(`{}`))
	if err != nil {
		t.Fatalf("doUpstreamRequest returned error: %v", err)
	}
	resp.Body.Close()

	if got := transport.request.Header.Get("Accept"); got != "application/json" {
		t.Fatalf("Accept = %q, want application/json", got)
	}
}

func TestDoUpstreamStreamRequestUsesEventStreamAccept(t *testing.T) {
	transport := &captureTransport{}
	originalClient := httpClient
	httpClient = &http.Client{Transport: transport}
	t.Cleanup(func() {
		httpClient = originalClient
	})

	resp, err := doUpstreamStreamRequest("https://example.test/v1/chat/completions", "test-key", []byte(`{}`))
	if err != nil {
		t.Fatalf("doUpstreamStreamRequest returned error: %v", err)
	}
	resp.Body.Close()

	if got := transport.request.Header.Get("Accept"); got != "text/event-stream" {
		t.Fatalf("Accept = %q, want text/event-stream", got)
	}
}
