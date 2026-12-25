# WeeklyReport

前后端一体的团队周报系统。前端使用 React + 小米 HIUI，后端使用 Go + Gin，数据存储使用 SQLite。

## 开发

需要 Go 1.25、Bun 1.4 和 Node.js。

```bash
make dev-api
make dev-web
```

打开 <http://localhost:5173>。空数据库首次访问会进入初始化向导，首位用户自动成为管理员。

## 生产部署

```bash
docker compose up -d --build
```

应用默认监听 `3000`，数据和加密密钥保存在 `/data`。请同时备份 `weekly-report.db` 和 `secret.key`。

管理员可在系统设置中配置 SMB3 NAS。导出任务会在 NAS 下创建独立批次目录，其中包含 Excel、`reports.jsonl` 和 `manifest.json`。`manifest.json` 最后写入，Agent 可据此判断批次完整。

## 约束

- 周次使用北京时间 `Asia/Shanghai` 和 ISO 周。
- 周报提交后不可修改或删除。
- 员工注册默认是员工权限，管理员可以调整权限。
- 数据库备份直接下载到管理员浏览器。
