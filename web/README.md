# LeetGo Web

LeetGo 前端 SPA（React 19 + Vite + TypeScript + TanStack Router / Query + Tailwind CSS 4）。
具体依赖、路由与页面实现直接以 [`package.json`](package.json) 和 `src/` 为准，本文只保留不可违反的边界与校验命令。

## 硬约束（给 AI 与维护者）

* **技术边界**：保持纯 SPA，不做 SSR、不上 Next.js、不换路由库（见 [`AGENTS.md`](../AGENTS.md)）。
* **接口约定**：只调用 `/v1` 公开 HTTP 接口，载荷遵循 protobuf JSON 映射（lowerCamelCase、RFC3339 时间、枚举名）；严禁调用内部契约。
* **开发代理**：Vite 默认将 `/v1`（开启 `xfwd`）代理到 `http://127.0.0.1:8000`（后端不配 CORS，自定义目标见 [`.env.example`](.env.example)）；后端启动见 [`docs/guide/deploy.md`](../docs/guide/deploy.md)。
* **会话刷新语义**：跨标签页刷新依赖 `IndexedDB`（原子选定 `nextSecret`）+ `Web Locks`（合并并发），改动 `src/features/auth/session.ts` 时不要退回纯 `localStorage` 竞态刷新；改密旧密码错误返回 `400 AUTH_PASSWORD_MISMATCH`，不可当作 `401` 触发令牌刷新。
* **题面 Markdown 安全**：题面使用 `react-markdown` + `remark-gfm` 渲染，严禁启用原始 HTML（不接入 `rehype-raw`）；数学公式（`remark-math` + `rehype-katex` + `katex`）仅在题面包含 `$` 时按需懒加载。

## 命令

```bash
pnpm dev        # 启动开发服务器（http://localhost:5173）
pnpm typecheck  # tsc -b 类型检查
pnpm test       # Vitest 单元测试与流程测试
pnpm lint       # Oxlint 静态检查
pnpm build      # 类型检查并构建 dist/
```

改动前端代码后必须跑通 `pnpm typecheck`、`pnpm test` 和 `pnpm lint`。
