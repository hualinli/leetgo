package server

import (
	"io"
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLimitBodyRejectsOversizedContentLength(t *testing.T) {
	called := false
	handler := limitBody(8)(nethttp.HandlerFunc(func(nethttp.ResponseWriter, *nethttp.Request) {
		called = true
	}))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(nethttp.MethodPost, "/v1/runs", strings.NewReader("0123456789"))

	handler.ServeHTTP(recorder, request)

	if recorder.Code != nethttp.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", recorder.Code)
	}
	if called {
		t.Fatal("handler ran for an oversized body")
	}
}

func TestLimitBodyCapsChunkedReads(t *testing.T) {
	var readErr error
	handler := limitBody(8)(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		_, readErr = io.ReadAll(r.Body)
		w.WriteHeader(nethttp.StatusOK)
	}))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(nethttp.MethodPost, "/v1/runs", strings.NewReader("0123456789"))
	request.ContentLength = -1 // chunked / unknown length

	handler.ServeHTTP(recorder, request)

	if readErr == nil {
		t.Fatal("expected the capped reader to fail")
	}
}

func TestLimitBodyAllowsBodiesWithinLimit(t *testing.T) {
	var body string
	handler := limitBody(8)(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		body = string(data)
		w.WriteHeader(nethttp.StatusOK)
	}))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(nethttp.MethodPost, "/v1/runs", strings.NewReader("12345678"))

	handler.ServeHTTP(recorder, request)

	if recorder.Code != nethttp.StatusOK || body != "12345678" {
		t.Fatalf("status = %d, body = %q", recorder.Code, body)
	}
}
