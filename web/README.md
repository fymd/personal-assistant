# Web 端

轻量静态页，复用 Go 后端 API。本阶段按 [Web 优先计划](../docs/WEB_FIRST_PLAN.md) 推进功能验收。

## 已实现能力

### W1 备忘录

- 手机号 + 验证码登录（JWT）
- 备忘录列表筛选（全部 / 未完成 / 已完成 / 星标）
- 新建后进入编辑；详情编辑（标题 / 正文 / 标签）+ 防抖自动保存
- 完成状态、星标、删除

### W2 AI + 导航

- 顶栏导航：备忘录 / AI / 运维（占位）
- AI 对话（`POST /api/v1/ai/chat`），快捷动作：对话 / 总结 / 润色 / 生成待办
- 助手回复「写入备忘录」并打开编辑
- 演示模式提示（未配置 `AI_API_KEY` 时）

### 通用

- 会员等级展示、API Base 设置、401 统一退出

## 启动方式

```bash
cd backend
go run ./cmd/server
```

打开 http://127.0.0.1:8080/  
开发验证码见 mock / `SMS_FIXED_CODE`。真实 AI 需配置 `AI_API_KEY` 等环境变量。

## 下一步

阶段 **W3**：运维远程桌面配置 CRUD + 运维历史列表。详见 `docs/WEB_FIRST_PLAN.md`。
