# Web 端

轻量静态页，由 Go 后端托管。能力对应 [Web 优先计划](../docs/WEB_FIRST_PLAN.md) **W1–W4 已完成**。

## 功能

- 登录（JWT）+ API Base 设置 + 401 处理
- 备忘录：筛选、编辑、星标、删除、防抖保存
- AI：对话、快捷动作、写入备忘录
- 运维：远程桌面配置 CRUD、连接、运维历史

API 契约见 [docs/API.md](../docs/API.md)。

## 启动

```bash
cd backend && go run ./cmd/server
# http://127.0.0.1:8080/
```

开发验证码：`SMS_FIXED_CODE` / mock 日志。真实 AI：`AI_API_KEY`。
