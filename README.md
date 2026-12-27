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

## 发布到 GHCR

推送 Git 标签后，GitHub Actions 会用仓库根目录的 Dockerfile 构建包含前后端的 Linux/amd64 镜像，并通过内置的 `GITHUB_TOKEN` 发布到 GHCR。标签建议使用 `v1.2.3` 这样的 Docker 兼容名称，避免特殊字符被转换后发生重名。工作流不会额外生成 `latest` 标签。

```bash
git tag v1.2.3
git push origin v1.2.3
```

工作流成功后可执行 `docker pull ghcr.io/circodeflow/weeklyreport:v1.2.3`。如果包为私有，拉取前需先登录 GHCR 并具有该包的读取权限。

## 约束

- 周次使用北京时间 `Asia/Shanghai` 和 ISO 周。
- 周报提交后不可修改或删除。
- 员工注册默认是员工权限，管理员可以调整权限。
- 数据库备份直接下载到管理员浏览器。
