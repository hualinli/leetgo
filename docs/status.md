# 实现进度

> 本文只追踪**当前已完成状态、正在推进的任务与手头发现的问题**；分阶段 Feature 规划见 [`roadmap.md`](roadmap.md)，原理与面试复盘笔记见 [`notes/`](notes/)。

---

## 当前焦点：M1 正式判题最小闭环

设计见 [`design/judge.md`](design/judge.md#2-正式判题主链路)（当前提交停留在 `queued`）：

* [ ] **隐藏测试用例支持**：`test_case` 支持 `hidden / edge` 用例存储与维护
* [ ] **`core` 内部判题契约**：扩展 `InternalSubmissionService`（`GetJudgeTask`、`GetProblemTestCases`、`ReportJudgeResult` 条件原子幂等落终态 + 耗时/内存/失败用例字段）
* [ ] **`cmd/judge-worker` 进程**：消费 `judge.submit.normal` 瘦消息、按 `problem_version_id` 本地 LRU 缓存用例、调 `go-judge` 首个失败即停、落库确认后 ACK
* [ ] **前端结果展示**：题目页短轮询 `GET /v1/submissions/{id}`，展示终态裁决与首个失败用例

---

## 发现的问题与待优化

* [x] 注册发邮件时不检查账户是否存在就发，拿到验证码才显示可能用过或账户已经存在
* [x] 登录页没法重置密码
* [ ] 管理员页前端优化（M2）
* [ ] 正式提交接口限流（M2）

---

## 模块进度总览

### 1. 用户与鉴权

* [x] **注册与邮箱验证**：发码前检查邮箱是否已注册；随机 6 位验证码哈希存 Redis（10 分钟、一次性消费），邮件任务投递 RabbitMQ；本地 `mail-worker` 模拟输出到 stdout
* [x] **登录、登出与双 Token 轮换**：JWT Access Token（15 分钟）+ 不透明 Refresh Token（30 天，支持幂等重试与重放吊销）
* [x] **修改密码 / 忘记重置密码**：改密或验证码重置后递增凭证版本并吊销全部刷新会话
* [x] **防爆破限流**：注册、登录、改密等共 7 组 Redis 固定窗口限流（含可信代理 XFF 校验）
* [x] **个人资料管理**：查看与局部更新昵称、头像 URL
* [x] **管理员角色**：用户表 `role` 字段，`/v1/admin/access` 与题目管理接口校验 `admin`
* [ ] **用户管理后台**（远期）：管理员查看和管理用户

### 2. 题库管理

* [x] **公开题库列表与筛选**：按 `no` 升序游标分页（每页 30 条）、单标签筛选，草稿与下架不出现
* [x] **题目详情**：按 `slug` 查看题面、限制与公开样例
* [x] **管理员题目后台**：`/admin` 发布题目、编辑生成不可变新版本、下架（保留历史版本与提交）
* [ ] **AI 自动化出题与边界样例**（M3）：管理员后台异步触发，详见 [`design/ai.md`](design/ai.md)

### 3. 试跑与正式提交

* [x] **代码编辑与同步试跑（Run）**：访客可用 CodeMirror 6 编辑 Python / Go；登录后经 `go-judge` 沙箱执行公开样例或空 stdin（Go 预热 `GOCACHE` 并一次编译复用跑全部样例），受 Redis 限流与并发槽保护
* [x] **正式提交与 Outbox 发布**：`core` 同事务保存 `submission`（固定 `problem_version_id`）与 `judge_job`，优先同步发布 `{"job_id":"..."}` 到 `judge.submit.normal` 并异步记录 `published_at`，失败按 `FOR UPDATE SKIP LOCKED` 补投
* [ ] **正式判题闭环**（M1）：见上方「当前焦点」
* [ ] **提交历史、重试/DLQ、SSE 推送与判题器自测**（M2）：详见 [`roadmap.md`](roadmap.md)

### 4. AI 特色能力（M3，未开始）

* [ ] 渐进式提示 FSM、辅助 Debug、自动化出题与边界样例、LLM Hack 复核（详见 [`design/ai.md`](design/ai.md)）
