# Personal Assistant（个人助理）

> 个人效率 + 运维工具一体化的私有助理 App  
> 客户端：Flutter（移动端） | 后端：Go | Web：静态轻量页 | UI：多主题（默认 Notion 风格）

## 当前开发策略（Web 优先）

本阶段优先完成 **后端 API + Web 端** 功能开发与验收，再推进移动端对齐与补缺。  
详见 **[docs/WEB_FIRST_PLAN.md](./docs/WEB_FIRST_PLAN.md)**（阶段 W1–W4、验收清单、协作约定）。

- **进行中**：Web 补齐备忘录 / AI / 运维配置与历史  
- **暂缓**：移动端新业务功能（紧急 bug 除外）  
- **原则**：新功能路径为「后端（如需）→ Web 验收 → 移动端对齐」

## 项目定位

- 备忘录 / 待办事项管理
- AI 任务辅助（总结、生成待办、润色、对话）
- 运维工具集合（远程桌面、Ping、扫码 + Excel 导出）
- 自建后端多设备同步
- 账号体系 + 预留订阅会员接口
- Web 端（本阶段主验收界面）
- 后期扩展：工作信息归集（邮件/微信/飞书）

## 技术栈

| 层级 | 技术 |
|------|------|
| 客户端 | Flutter (iOS + Android) |
| Web | 静态 HTML/JS（由后端托管） |
| 后端 | Go |
| 数据库 | SQLite（本地开发）→ 可迁移 PostgreSQL/MySQL |
| 认证 | 手机号 + 验证码（JWT） |
| 同步 | 自建后端 |
| UI 风格 | **多主题支持**（用户可切换，主要在移动端） |

## 仓库结构

```
personal-assistant/
├── README.md
├── docs/
│   ├── WEB_FIRST_PLAN.md   # Web 优先开发计划
│   ├── ARCHITECTURE.md
│   ├── REMOTE_DESKTOP.md
│   └── OPS_TOOLS.md
├── backend/          # Go 后端
├── mobile/           # Flutter 客户端（W4 前以对齐为主）
├── web/              # Web 端（本阶段主战场）
└── scripts/
```

## 快速开始（本地开发）

### 后端 + Web（推荐先跑通）

```bash
cd backend
go mod tidy
go run ./cmd/server
```

- API：http://127.0.0.1:8080  
- Web：http://127.0.0.1:8080/ （自动挂载仓库内 `web/`）

开发环境验证码默认见 `SMS_FIXED_CODE`（mock 下多为 `123456`）。

### 客户端

```bash
cd mobile
flutter pub get
flutter run
```

> 首次请在 `mobile/` 执行 `flutter create . --org com.fymd.personalassistant` 补全平台文件。

## MVP 功能清单（第一阶段）

> 下列项主要已在 **后端 + 移动端** 落地；Web 侧完整能力见 [WEB_FIRST_PLAN](./docs/WEB_FIRST_PLAN.md) 阶段进度。

- [x] 手机号 + 验证码登录 / 注册
- [x] 备忘录 & 待办（增删改查、完成状态）— 移动端完整；Web 骨架待 W1 补齐
- [x] AI 任务辅助（调用云端 API）— 移动端完整；Web 待 W2
- [x] 远程桌面入口（配置同步 + 外置客户端）— 移动端完整；Web 待 W3
- [x] Ping 工具
- [x] 扫码（二维码/条形码）+ 导出 Excel
- [x] 基础账号与数据同步
- [x] 多主题支持（默认 Notion 风格）+ 深色模式（移动端）
- [x] Web 端简单查看（骨架）

## 后续规划

**本阶段（Web 优先）** — 见 [docs/WEB_FIRST_PLAN.md](./docs/WEB_FIRST_PLAN.md)

1. W1 备忘录完整闭环（Web）
2. W2 AI + 导航骨架（Web）
3. W3 运维配置与历史（Web）
4. W4 打磨与 API 契约冻结
5. M 移动端对齐与设备能力补缺

**更长期**

- 工作信息归集（邮件 / 微信 / 飞书）
- 会员真实支付对接
- 远程桌面 native（WebRTC + 主机 Agent）
- 更多运维工具

## License

Private
