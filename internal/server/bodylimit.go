package server

import (
	nethttp "net/http"
	"strings"

	khttp "github.com/go-kratos/kratos/v3/transport/http"
)

// maxRequestBodyBytes 表示请求体大小的最大值，单位为字节。
const maxRequestBodyBytes = 1 << 20

// limitBody 用于限制请求体的大小，如果请求体的大小超过了 maxBytes，则返回 413 状态码。
func limitBody(maxBytes int64) khttp.FilterFunc {
	return func(next nethttp.Handler) nethttp.Handler {
		return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
			limit := maxBytes
			// 管理员录题的用例合计可达 3 MiB，传输上限与 Nginx 对齐。
			slug, patch := strings.CutPrefix(r.URL.Path, "/v1/admin/problems/")
			if (r.Method == nethttp.MethodPost && r.URL.Path == "/v1/admin/problems") ||
				(r.Method == nethttp.MethodPatch && patch && slug != "" && !strings.Contains(slug, "/")) {
				limit = 4 << 20
			}
			if r.ContentLength > limit {
				nethttp.Error(w, "request body too large", nethttp.StatusRequestEntityTooLarge)
				return
			}
			if r.Body != nil {
				r.Body = nethttp.MaxBytesReader(w, r.Body, limit)
			}
			next.ServeHTTP(w, r)
		})
	}
}
