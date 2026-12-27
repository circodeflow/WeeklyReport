# 开发与发布

前后端一体的团队周报系统。前端使用 React + 小米 HIUI，后端使用 Go + Gin，数据存储使用 SQLite。

## 开发

安装 Go 1.25、Bun 1.4 和 Node.js 后，在两个终端中分别运行以下命令。

```bash
make dev-api
make dev-web
```

打开 <http://localhost:5173>。空数据库首次访问会进入初始化向导，首位用户自动成为管理员。

## 发布到 GHCR

推送 Git 标签后，GitHub Actions 会用仓库根目录的 Dockerfile 构建包含前后端的 Linux/amd64 镜像，并通过内置的 `GITHUB_TOKEN` 发布到 GHCR。标签建议使用 `v1.2.3` 这样的 Docker 兼容名称，避免特殊字符被转换后发生重名。工作流不会额外生成 `latest` 标签。

```bash
git tag v1.2.3
git push origin v1.2.3
```

工作流成功后可执行 `docker pull ghcr.io/circodeflow/weeklyreport:v1.2.3`。如果包为私有，拉取前需先登录 GHCR 并具有该包的读取权限。
