# LeetGo 网页前端

LeetGo 在线判题平台的前端，提供公开题库、鉴权（注册、登录、重置密码、恢复与刷新会话、登出）、登录后的账户页（资料和密码管理），以及使用题目样例试跑 Python 和 Go 代码的功能。

浏览器仅使用公开 HTTP API。正式提交、隐藏用例判题、排行榜和竞赛尚未实现。

## 技术栈

- **React 19**，搭配 Vite React 插件（使用 Oxc 转换）
- **Vite 8** 和 **TypeScript 7**
- **TanStack Router** 管理类型安全的代码式路由和鉴权守卫
- **TanStack Query** 负责会话初始化、重试和缓存失效
- **Tailwind CSS 4**，通过 `@tailwindcss/vite` 引入
- **React Hook Form** 和 **Zod 4** 负责表单及校验
- **Sonner**、**Lucide** 和 **class-variance-authority** 提供基础 UI 能力
- **Vitest** 和 **Testing Library** 用于单元测试及界面流程测试

## 本地运行

按仓库 README 启动 PostgreSQL、Redis、RabbitMQ 和 Go API。需要试跑代码时，还要启动 go-judge 并让 API 连接它：

```bash
docker compose up -d --build go-judge
GO_JUDGE_ADDR=127.0.0.1:5051 go run ./cmd/api -conf configs/api/config.yaml
```

前端预期公开 HTTP API 运行在 `http://127.0.0.1:8000`，通过代理将 `/v1` 请求转发过去，无需配置 CORS。

```bash
cd web
pnpm install
pnpm dev
```

打开 <http://localhost:5173>。验证码随机生成，API 不会返回验证码。开发环境的邮件 worker 等待 10 秒后，将包含验证码的模拟邮件写到标准输出。可在运行 `mail-worker` 的终端或其容器日志中查看验证码。前端仍提示用户查收邮件，接入真实邮件发送后无需改动前端。

代理启用了 `xfwd`。API 通过 `X-Forwarded-For` 获取浏览器实际地址，避免把所有请求都记在 `127.0.0.1` 上。用 `pnpm dev --host` 开放开发服务器时，登录限流仍可按客户端地址区分。

`session.ts` 会发送下一次轮换要使用的 secret。响应丢失后，使用同一个 secret 重试是幂等的，可避免被当作令牌重放。该 secret 在 IndexedDB 事务中选定（跨标签页原子执行，`localStorage` 不支持比较并交换），同时在内存中保留一份。这样既能让并发标签页重试同一次轮换，也能在写入失败后复用原 secret。Web Locks 仅用来合并重复的刷新请求。如果 IndexedDB 也不可用，只有同一页面内的重试受保护，多个标签页真正并发时，一次刷新仍可能被当作重放。

要修改开发代理的目标地址，将 `.env.example` 复制为 `.env` 并设置 `VITE_DEV_API_TARGET`。`VITE_API_BASE_URL` 适用于 API 与前端不同源的部署。Go 服务未配置 CORS 中间件，建议通过反向代理让前端和 API 同源。

## 功能

- **鉴权**：登录使用弹窗，旧 `/login` 链接会在首页打开弹窗。注册和重置密码入口分别是 `/register` 和 `/forgot-password`。受保护页面保留原始跳转目标。
- **账户页**（登录后访问 `/account`）：查看个人资料，局部更新昵称和头像 URL，修改密码，登出。
- **题库**：首页 `/` 公开展示题目，支持分页和按标签筛选。旧列表入口 `/problems` 跳转到首页并保留筛选、分页参数。`/problems/$slug` 展示题面、运行限制和样例。
- **代码试跑**：访客可以编辑 Python 和 Go 源码。试跑与正式提交需要登录，题目页登录后保留当前草稿。试跑支持单个样例、以空 stdin 自由运行，以及用 Go 运行全部样例。页面隐藏或组件卸载时会中止试跑请求。结果展示判定、stdout/stderr、期望输出和编译耗时。

## 开发命令

| 命令 | 用途 |
| --- | --- |
| `pnpm dev` | 启动带 `/v1` 代理的 Vite 开发服务器 |
| `pnpm build` | 执行类型检查并构建到 `dist/` |
| `pnpm typecheck` | 仅运行 `tsc -b` |
| `pnpm test` | 在 jsdom 环境运行 Vitest |
| `pnpm lint` | 运行 Oxlint |
| `pnpm preview` | 预览生产构建 |

## 目录结构

```text
src/
  components/            品牌标识、按钮、输入框和表单字段
  features/auth/         会话与令牌轮换、接口数据转换、鉴权页面
  features/account/      个人资料和密码管理
  features/problem/      题库列表、题目详情和样例试跑
  lib/                   fetch 封装、查询客户端和工具函数
  routes/                路由外壳、加载中页面、错误页面和 404 页面
  router.tsx             路由树和鉴权守卫
  styles.css             Tailwind v4 主题变量和基础样式
```

## 鉴权行为

- `POST /v1/auth/login` 和 `/register` 返回有效期为 15 分钟的访问 JWT，以及有效期为 30 天、支持轮换的刷新令牌。
- API 注册了官方 contrib JSON 编解码器 `contrib/encoding/json/v3`。接口字段使用 lowerCamelCase，时间戳使用 RFC3339 字符串，`openapi.yaml` 与运行时请求和响应格式一致。浏览器和 OpenAPI 使用 `application/json`，Kratos 生成的客户端使用 `application/protojson`，两者的消息体采用同一套 protobuf JSON 映射。鉴权 DTO 转换在 `features/auth/wire.ts` 中实现。编解码器在 `internal/server/officialjson.go` 中注册，对应测试确保 Kratos 核心的标准库 JSON 编解码器不会因注册顺序覆盖它。
- 后端目前在 JSON 响应中返回刷新令牌，因此前端把令牌保存在 `localStorage` 的 `leetgo.auth.session.v1` 键下。这是 API 带来的 XSS 安全权衡。生产环境应改用 HttpOnly Cookie，并加上 CSRF 防护。
- 访问令牌距离过期不足 30 秒时，请求会先主动刷新。收到 `401` 后会重试一次。当前密码输入错误返回 `400`（`AUTH_PASSWORD_MISMATCH`），避免把输错密码当作会话过期而重发请求。
- 同一标签页内的并发刷新合并为一次，跨标签页通过 **Web Locks API** 串行刷新。轮换后的令牌在原请求继续前写回。如果其他标签页在刷新期间登录或登出，正在返回的旧响应不会覆盖较新的会话。
- 其他标签页登录或登出时，`storage` 事件会使会话缓存失效，路由守卫和账户页也会随之更新。
- 登出时会尽力调用 `POST /v1/auth/logout`（带 `refreshToken`），并始终清除本地会话状态。

## 功能范围

浏览器仅调用 `/v1` 下的公开 HTTP 接口（`auth.v1` 和 `problem.v1`），内部 `user.v1` gRPC 契约仅供服务之间调用。

正式提交及判题历史、隐藏用例判题、排行榜和竞赛、录题与管理界面尚未实现。开发环境的邮件 worker 仍使用模拟发送，验证码在其标准输出中查看。
