# Claude Code 项目指引

本仓库的开发规范统一维护在 [`AGENTS.md`](AGENTS.md)。开始修改代码前请先阅读该文件，尤其是分层与依赖规则、生成文件约定和提交规范。

不要手改 `*.pb.go`、`*_grpc.pb.go`、`*_http.pb.go`、`wire_gen.go` 等生成文件；使用 `make api`、`make config` 或 `make all` 重新生成。
