# Personal Assistant（个人助理）

> 个人效率 + 运维工具一体化的私有助理 App  
> 客户端：Flutter（移动端） | 后端：Go | Web：静态轻量页 | UI：多主题（默认 Notion 风格）

## 当前开发策略

**Web 优先（W1–W4）已完成**，进入 **阶段 M：移动端对齐与补缺**。  
详见 [docs/WEB_FIRST_PLAN.md](./docs/WEB_FIRST_PLAN.md)、契约 [docs/API.md](./docs/API.md)。

- **原则**：新功能路径「后端（如需）→ Web 验收 → 移动端对齐」
- **契约**：对外 API 以 `docs/API.md` 为准，避免双端分叉

## 项目定位

- 备忘录 / 待办、AI 任务辅助
- 运维工具（远程桌面配置、Ping、扫码 + Excel 等）
- 自建后端同步、账号与会员预留
- Web 端完整验收界面（备忘录 / AI / 运维）
- 后期：工作信息归集（邮件 / 微信 / 飞书）

## 技术栈

| 层级 | 技术 |
|------|------|
| 客户端 | Flutter (iOS + Android) |
| Web | 静态 HTML/JS（后端托管） |
| 后端 | Go + SQLite |
| 认证 | 手机号 + 验证码（JWT） |

## 仓库结构

```
personal-assistant/
├── README.md
├── docs/
│   ├── API.md              # API 契约（冻结参考）
│   ├── WEB_FIRST_PLAN.md
│   ├── ARCHITECTURE.md
│   ├── REMOTE_DESKTOP.md
│   └── OPS_TOOLS.md
├── backend/
├── mobile/
└── web/
```

## 快速开始

### 后端 + Web

```bash
cd backend
go mod tidy
go run ./cmd/server
```

- Web：http://127.0.0.1:8080/  
- 开发验证码：见 `SMS_FIXED_CODE`（mock 常见 `123456`）

### 移动端

```bash
cd mobile
flutter pub get
flutter run
```

## MVP / Web 进度

| 能力 | 后端 | Web | 移动端 |
|------|------|-----|--------|
| 登录 JWT | ✅ | ✅ | ✅ |
| 备忘录完整 | ✅ | ✅ | ✅ |
| AI 对话 | ✅ | ✅ | ✅ |
| 远程桌面配置 | ✅ | ✅ | ✅ |
| 运维历史 | ✅ | ✅ | ✅ |
| Ping / 扫码等 | — | — | ✅ |

## 后续规划

1. **阶段 M**：移动端按 `API.md` 对齐；设备能力补缺  
2. 远程桌面 native（WebRTC + Agent）  
3. 会员真实支付、工作信息归集  

## License

Private
