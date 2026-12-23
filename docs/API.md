# API 契约（v1）

> Web 优先阶段冻结说明。变更请同步本文与客户端。  
> Base：`http://127.0.0.1:8080`（生产替换为实际域名）  
> 前缀：`/api/v1`

## 统一响应

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

| 字段 | 说明 |
|------|------|
| `code` | `0` 成功；失败时通常等于 HTTP 状态码 |
| `message` | 人类可读说明 |
| `data` | 成功时的载荷；可为空 |

常见 HTTP：`400` 参数错误、`401` 未认证、`403` 禁止、`404` 不存在、`429` 限流、`500` / `502` 服务端或上游错误。

除登录与发码外，需请求头：

```http
Authorization: Bearer <jwt>
Content-Type: application/json
```

JWT 默认有效期约 **2 小时**（无 refresh）。过期返回 `401`，客户端应清 token 并回登录页。

---

## 健康检查

`GET /health` → `{"status":"ok"}`（非统一 envelope）。

---

## Auth

### 发送验证码

`POST /api/v1/auth/send-code`

```json
{ "phone": "13800138000" }
```

- 手机号：大陆 `1[3-9]\d{9}`
- 同号间隔 60s；同 IP 约 10 次/分钟
- mock 时 `data.hint` 可提示看服务端日志；验证码见 `SMS_FIXED_CODE` 或日志

### 登录

`POST /api/v1/auth/login`

```json
{ "phone": "13800138000", "code": "123456" }
```

成功 `data`：

```json
{
  "token": "<jwt>",
  "phone": "13800138000",
  "expires_in": 7200
}
```

---

## Memos

### 列表

`GET /api/v1/memos?filter=`

| filter | 含义 |
|--------|------|
| （空）/ 省略 | 全部 |
| `uncompleted` | 未完成 |
| `completed` | 已完成 |
| `starred` | 星标 |

`data`：`Memo[]`，按 `updated_at` 降序。

### 创建

`POST /api/v1/memos`

```json
{ "title": "标题", "content": "", "tag": "" }
```

`title` 必填。返回完整 `Memo`。

### 详情 / 更新 / 删除

- `GET /api/v1/memos/{id}`
- `PUT|PATCH /api/v1/memos/{id}` — 字段均可选指针语义：

```json
{
  "title": "...",
  "content": "...",
  "tag": "...",
  "completed": false,
  "starred": true
}
```

- `DELETE /api/v1/memos/{id}`

### 切换完成

`PATCH|POST /api/v1/memos/{id}/complete` — 无 body，返回更新后的 `Memo`。

### Memo 对象

```json
{
  "id": "hex",
  "title": "",
  "content": "",
  "tag": "",
  "completed": false,
  "starred": false,
  "created_at": "...",
  "updated_at": "..."
}
```

时间一般为固定宽度 UTC 字符串（可按 RFC3339 解析）。

---

## Membership

### 状态

`GET /api/v1/membership`

```json
{
  "phone": "...",
  "tier": "free",
  "expire_at": null,
  "active": false,
  "theme_preference": ""
}
```

### 开发期激活

`POST /api/v1/membership/activate`

```json
{ "tier": "pro", "days": 30 }
```

**仅非 production**（`APP_ENV` 非 prod）可用；生产返回 `403`。

---

## AI

`POST /api/v1/ai/chat`

```json
{
  "messages": [
    { "role": "user", "content": "帮我列待办" }
  ],
  "action": "general"
}
```

| action | 说明 |
|--------|------|
| `general` / 空 | 普通对话 |
| `summarize` | 总结 |
| `polish` | 润色 |
| `todos` | 生成待办 |

成功 `data`：

```json
{
  "reply": "...",
  "mock": true,
  "model": "gpt-4o-mini"
}
```

未配置 `AI_API_KEY` 时 `mock: true` 返回演示文案。

---

## Ops · 远程桌面

### 配置列表 / 创建

- `GET /api/v1/ops/remote-desktop` → `Profile[]`
- `POST /api/v1/ops/remote-desktop`

```json
{
  "name": "办公机",
  "protocol": "RDP",
  "host": "192.168.1.10",
  "port": 3389,
  "username": "",
  "note": "",
  "connect_mode": "external",
  "gateway_url": ""
}
```

| connect_mode | 说明 |
|--------------|------|
| `external` | 外置客户端（rdp/vnc/ssh 协议） |
| `gateway` | 打开 `gateway_url` |
| `native` | 内置 WebRTC（需 Agent） |

### 单条

- `GET /api/v1/ops/remote-desktop/{id}`
- `PUT|PATCH /api/v1/ops/remote-desktop/{id}`（字段可选）
- `DELETE /api/v1/ops/remote-desktop/{id}`

**不含密码**；密码不由本 API 存储。

### 信令会话（阶段 3 骨架）

- `POST /api/v1/ops/remote-desktop/sessions` — 创建会话（可空 body 或带 profile 提示）
- `GET|DELETE /api/v1/ops/remote-desktop/sessions/{id}` — 须为会话 owner
- `POST|GET /api/v1/ops/remote-desktop/sessions/{id}/signal?role=viewer|agent` — 交换 SDP/ICE

会话绑定创建者手机号，禁止水平越权。

---

## Ops · 历史

- `GET /api/v1/ops/history?tool=&limit=` — `limit` 默认 50，最大 100
- `POST /api/v1/ops/history`

```json
{
  "tool": "ping",
  "target": "1.1.1.1",
  "summary": "ok 12ms",
  "detail": "{}"
}
```

`tool` 常见：`ping` | `port_scan` | `dns` | `http_check` | `network_diag` | `inspect`

- `DELETE /api/v1/ops/history/{id}`

---

## 环境变量（摘要）

见 `backend/.env.example`：`APP_ENV`、`JWT_SECRET`、`CORS_ALLOW_ORIGIN`、`SMS_*`、`AI_*`、`DB_PATH`、`SERVER_PORT`。

生产：`APP_ENV=prod` 时弱 JWT 会拒绝启动；会员 activate 关闭。

---

## 兼容约定

1. 成功以 `code === 0` 为准，不要只看 HTTP 200。  
2. 布尔字段以 JSON boolean 传递。  
3. 更新类接口对未出现的字段保持原值（指针/可选语义）。  
4. Web 与移动端应对齐本契约；破坏性变更需升版本或发公告。
