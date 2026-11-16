package server

import (
	nethttp "net/http"

	khttp "github.com/go-kratos/kratos/v3/transport/http"
)

// maxRequestBodyBytes bounds JSON request bodies before the Kratos decoder
// reads them. The largest legitimate body is a run submission capped at 64 KiB
// of source; 1 MiB leaves room for JSON escaping without letting an
// unauthenticated request buffer arbitrary memory.
const maxRequestBodyBytes = 1 << 20

// limitBody rejects oversized request bodies before any handler or rate
// limiter runs. Content-Length is checked eagerly; MaxBytesReader covers
// chunked bodies and the io.ReadAll inside the default decoder.
func limitBody(maxBytes int64) khttp.FilterFunc {
	return func(next nethttp.Handler) nethttp.Handler {
		return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
			if r.ContentLength > maxBytes {
				nethttp.Error(w, "request body too large", nethttp.StatusRequestEntityTooLarge)
				return
			}
			if r.Body != nil {
				r.Body = nethttp.MaxBytesReader(w, r.Body, maxBytes)
			}
			next.ServeHTTP(w, r)
		})
	}
}
