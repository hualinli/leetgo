# 鉴权、会话轮换与限流复盘

> 面向自我理解与面试口述的专题笔记（对应已落地的 `internal/auth/` 与 `web/src/features/auth/`）。

---

## 1. 一分钟怎么讲清楚

LeetGo 的鉴权部署在公网 `api` 层，核心目标是**兼顾低延迟验权与会话可吊销、抗并发刷新竞态、防密码爆破**：

* **双 Token 分层**：15 分钟无状态 JWT Access Token（`api` 本地验签，零 DB/Redis 往返）+ 30 天有状态不透明 Refresh Token（`sessionID.secret`，Redis 仅存 SHA-256 哈希与 `credential_version`）。
* **抗并发且防重放的令牌轮换**：客户端先在 `IndexedDB` 原子事务选定 `nextSecret`，提交 `(old, nextSecret)`；服务端用单段 Redis Lua 区分「正常轮换 / 网络丢包幂等重试 / 盗用重放（立刻吊销整条会话）/ 伪造旧令牌（直接拒绝不误杀）」。
* **防爆破与代理边界**：共 7 组 Redis 固定窗口限流（登录采用「来源 + 来源×账号」双层原子预扣 + 成功差异化退还），并严格只认 `trusted_proxies` 追加的最右侧 `trusted_proxy_hops` 跳 `X-Forwarded-For`。

---

## 2. 核心流程与状态机

### 2.1 双 Token 生命周期与刷新顺序

* **Access Token**：JWT（15 分钟），含用户 ID、签发/过期声明，受保护接口携带 `Authorization: Bearer <accessToken>`，本地验签不查 Redis。
* **Refresh Token**：`sessionID.secret`（各 32 字节安全随机数，base64url 43 字符），会话最长 30 天；**轮换保留原会话剩余 `PTTL`，不重新续期 30 天**。
* **防误消耗的刷新顺序**（先校验，最后才消耗旧令牌）：
  1. `Lookup(sid)` 查会话归属与 `version`（不改动 `current`）；
  2. 调 `core` 查用户并核对 `user.CredentialVersion == version`；
  3. 签发新 Access Token；
  4. **最后一步**才调 Redis Lua `Rotate` 消耗旧 secret。
  > 这样即使 `core` 临时抖动或超时，也不会把客户端手里的 Refresh Token 白白消耗掉，客户端可直接重试。

### 2.2 Refresh Token 轮换与重放状态表（Redis Lua 原子执行）

假设 Redis 中当前 `auth:session:<sid>` 的 `current = hash(B)`，且已有历史轮换记录 `auth:used:<sid>:<hash(A)> = hash(B)`：

| 请求提交 `(old, next)` | Redis 看到的事实 | 服务端行为 | 覆盖的真实场景 |
|---|---|---|---|
| `(B, C)` | `old == current` | **正常轮换**：写 `used[B] = C`（沿用原剩余 TTL），更新 `current = C` | 正常刷新 |
| `(A, B)` | `next == current` 且 `used[A] == B` | **幂等重试**：不改会话，直接返回新 Access Token 与 `sid.B` | 响应丢包重试 / 多标签页并发抢跑 |
| `(A, C)`（`C ≠ B`） | `old ≠ current`，但 `used[A]` 存在 | **判定重放**：立刻 `DEL` 会话并从 `auth:user:<uid>` 移除，返回 401 | 令牌被盗后，攻击者或受害者复用旧令牌 |
| `(X, C)` 或 `(X, B)` | `X` 既非 `current` 也无 `used[X]` 记录 | **直接拒绝**：返回 401，**不撤销原会话** | 伪造旧令牌（防止攻击者仅凭猜测踢掉正常用户） |

### 2.3 多标签页并发配合（前后端协同）

* **为什么不能只靠 `localStorage`**：`localStorage` 没有跨标签页原子 CAS，两个标签页同时刷新会各自生成不同的 `nextSecret`，后到者立刻触发重放吊销。
* **当前方案**：
  * 前端用 **`IndexedDB` 读写事务**（跨标签页原子）为当前旧令牌选定并持久化唯一的 `nextSecret`，同时在内存保留一份兜底；
  * 用 **`Web Locks API`** 把并发刷新合并成一次请求（即使浏览器不支持 Web Locks，并发发出的也是同一对 `(old, nextSecret)`，服务端按幂等重试处理，不会误杀会话）；
  * 登出 `RevokeSession` 只要出示的 secret 是该会话签发过的（`current` 或存在于 `auth:used`）就吊销整个会话，避免另一标签页刚抢先轮换导致登出漏网，同时也防止仅知道 `sid` 就踢掉他人。

### 2.4 邮箱验证码与改密吊销

* **验证码**：`crypto/rand` 拒绝采样生成均匀 6 位码，Redis 存 `auth:code:<purpose>:<email> = SHA-256(code)`（10 分钟 TTL），Lua 原子校验并 `DEL` 一次性消费；发码前注册用途会先查邮箱是否已注册，邮件任务投递 RabbitMQ quorum queue 交由 `mail-worker` 异步发送（本地模拟输出到 stdout）。
* **改密 / 重置密码**：`core` 持久化新 bcrypt 哈希并递增 `credential_version`，`api` 调用 `RevokeAll` 删除 `auth:user:<uid>` 下全部 `auth:session:<sid>`；即使 Redis 某条漏删，下次刷新校验 `credential_version` 仍会强制吊销。
* **旧密码错误码区分**：改密旧密码错误返回 `400 AUTH_PASSWORD_MISMATCH`（不返回 `401`），防止前端拦截器把输错密码误当会话过期而触发自动刷新重放。

### 2.5 7 组 Redis 固定窗口限流与防击穿设计

| 限流维度（Redis Key 逻辑名） | 阈值 / 窗口 | 保护目标 |
|---|---|---|
| `send-source:<peer>` | 60 次 / 1 小时 | 防脚本批量轰炸大量不同邮箱 |
| `send:<email>` | 5 次 / 1 小时 | 保护单个目标邮箱不被验证码轰炸 |
| `register:<email>` | 10 次 / 15 分钟 | 限制注册验证码暴力猜测 |
| `login-failures:source:<peer>` | 20 次 / 15 分钟 | 按来源防撞库（password spraying） |
| `login-failures:account:<peer>\|<email>` | 5 次 / 15 分钟 | 按来源 + 目标账号防单账号爆破 |
| `reset:<email>` | 10 次 / 15 分钟 | 限制重置密码验证码猜测 |
| `change:<uid>` | 10 次 / 15 分钟 | 限制已登录状态下暴力试探旧密码 |

* **并发防击穿**：`ReserveLogin` 在查库与 `bcrypt` **之前**用单段 Lua 同时原子 `INCR` 两层计数（而不是「先查计数再累加」），杜绝并发请求瞬间穿透。
* **差异化退还与故障恢复**：
  * 登录成功时 `RefundLogin` **清空 `source|account` 计数**，但对 `source` 仅**退还本次 1 次额度**（不清空，防攻击者每试错 19 次就登一次自己的小号来重置猜测预算）；
  * 下游故障（如 `core` 不可用、发信入队失败）时自动 `refundAllow` / `RefundLogin` / `restoreCode`，不让系统抖动消耗用户额度或作废验证码；
  * 重置密码成功后 `ClearLoginFailures` 清理当前来源对该账号的登录失败计数，避免改完密码仍被旧错误锁住。
* **代理 IP 防伪造**：只信任 `server.http.trusted_proxies` 中反代发来的 `X-Forwarded-For`，并只取由代理追加的最右侧第 `trusted_proxy_hops` 跳（默认 1）；不在白名单的连接一律取 TCP 对端地址。
* **防定时侧信道枚举**：登录查不到用户时，仍执行一次合法 dummy hash 的 `bcrypt` 校验，缩小「用户不存在」与「密码错误」的耗时差异。

---

## 3. 面试高频追问与已知局限

### Q1：固定窗口限流有「临界突刺」问题，怎么看？
* **现象**：例如窗口 15 分钟限 20 次，攻击者在第 14:59 打满 20 次，第 15:01 窗口重置再打 20 次，2 秒内通过 40 次（2 倍突刺）。
* **为什么当前可接受**：鉴权接口伴随 `bcrypt` 几十毫秒的 CPU 成本且有单账号 5 次硬顶，2 倍瞬时突刺风险可控，而单 `INCR + PEXPIRE` 内存极省、Lua 极简。
* **怎么升级**：若要平滑限流，可把 Redis Lua 改为 **滑动窗口日志（ZSET `ZREMRANGEBYSCORE` + `ZCARD`）**、**滑动窗口近似计数（上一窗口剩余比例加权）** 或 **令牌桶**。

### Q2：Refresh Token 目前由 HTTP JSON 返回并存 `localStorage`，不怕 XSS 吗？
* **现状权衡**：当前为开发原型阶段，JSON 返回同时兼顾 HTTP 与 gRPC 客户端，前端将 Token 存在 `localStorage`（`leetgo.auth.session.v1`）确实存在 XSS 读取风险。
* **生产演进**：浏览器端改为后端 `Set-Cookie` 写入 `HttpOnly; Secure; SameSite=Lax`（或 `Strict`）Cookie，让 JS 无法读取 Refresh Token；同时对状态变更接口补齐 CSRF 防护（校验 `Origin/Referer` + Double Submit Cookie 或自定义请求头）。

### Q3：用户登出或改密后，已签发的 Access Token 最多还能用 15 分钟怎么办？
* **经典权衡**：这是无状态 JWT 用「短暴露窗口」换「每个 API 请求零 Redis/DB 查库」的必然代价；刷新接口已做 `credential_version` 校验，因此最长 15 分钟内必然失效。
* **若业务要求秒级踢人**：可在 Redis 存短 TTL（≤ 15 分钟）的 `user:revoked_before:<uid>` 时间戳，关键敏感接口或网关验签时比对 JWT `iat`；或者将 Access TTL 缩至 5 分钟。

### Q4：为什么把 `bcrypt` 放在 `api` 做而不是 `core`？
* **原因**：`bcrypt` 刻意设计得很慢（CPU 密集），卸载到无状态、可随公网登录流量横向扩容的 `api` 层，避免登录洪峰拖垮连接数据库的 `core`。
* **代价与约束**：`core` 的内部 `user.v1` 需要把密码哈希返回给 `api`，因此 `core` **必须永不出网**且跨主机部署时加 mTLS；若未来追求「密码哈希绝对不出 `core`」，可将 `VerifyPassword` 收归 `core`。

### Q5：为什么不直接把 Refresh Token 存 PostgreSQL，而放 Redis？
* 刷新与限流属于高频、带自动过期（TTL）的状态操作，且多标签页轮换需要单次原子判断 + 更新；Redis 内存读写 + 原生 `PEXPIRE` + 单线程 Lua 脚本天然契合，同时保护 PostgreSQL 不被登录/刷新流量打扰。

---

## 4. 源码锚点（复习速查）

* 鉴权业务用例（刷新顺序、7 组限流、dummy bcrypt、错误码）：[`internal/auth/biz/auth.go`](../../internal/auth/biz/auth.go)
* Redis Lua 原子脚本（`Create`/`Rotate`/`RevokeSession`/`ReserveLogin`/`RefundLogin`）：[`internal/auth/data/session.go`](../../internal/auth/data/session.go)
* JWT 签发与校验：[`internal/auth/data/jwt.go`](../../internal/auth/data/jwt.go)
* gRPC/HTTP 适配与 `X-Forwarded-For` 可信代理跳数解析：[`internal/auth/service/auth.go`](../../internal/auth/service/auth.go)
* 前端 `IndexedDB` + `Web Locks` 跨标签页并发刷新：[`web/src/features/auth/session.ts`](../../web/src/features/auth/session.ts)
* 邮件 RabbitMQ 发布与本地模拟消费者：[`internal/mail/mail.go`](../../internal/mail/mail.go)
