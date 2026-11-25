package server

import (
	nethttp "net/http"

	khttp "github.com/go-kratos/kratos/v3/transport/http"
)

// maxRequestBodyBytes 表示请求体大小的最大值，单位为字节。
const maxRequestBodyBytes = 1 << 20

// limitBody 用于限制请求体的大小，如果请求体的大小超过了 maxBytes，则返回 413 状态码。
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
