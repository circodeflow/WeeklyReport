# 开发与发布

前后端一体的团队周报系统。前端使用 React + 小米 HIUI，后端使用 Go + Gin，数据存储使用 SQLite。

## 开发

安装 Go 1.25、Bun 1.4 和 Node.js 后，在两个终端中分别运行以下命令。

```bash
make dev-api
make dev-web
```

打开 <http://localhost:5173>。空数据库首次访问会进入初始化向导，首位用户自动成为管理员。

## 发布到 Docker Hub

1. 在 Docker Hub 的个人或组织命名空间下创建 `weeklyreport` 仓库。公开仓库支持匿名拉取，私有仓库需要在部署机上先运行 `docker login`。
2. 使用对该仓库有写权限的账号，在 Account settings → Personal access tokens 创建具有 Read & Write 权限的令牌。
3. 在 GitHub 仓库 Settings → Secrets and variables → Actions 中，将令牌保存为仓库 Secret `DOCKERHUB_TOKEN`，将登录用户名保存为仓库 Variable `DOCKERHUB_USERNAME`。
4. 默认发布到 `circodeflow/weeklyreport`。如果仓库归其他用户或组织所有，将 GitHub 仓库 Variable 和部署目录 `.env` 中的 `DOCKERHUB_NAMESPACE` 都设为实际命名空间。

迁移时旧镜像不会自动同步。工作流合入默认分支后，在 Actions → Publish image to Docker Hub → Run workflow 选择默认分支，输入已有 Git 标签（如 `v0.1.0`），从该标签重新构建并发布。确认镜像可拉取后再更新部署机上的 Compose 文件。

推送 Git 标签后，GitHub Actions 会用仓库根目录的 Dockerfile 构建包含前后端的 Linux/amd64 镜像，并发布到 Docker Hub。标签建议使用 `v1.2.3` 这样的 Docker 兼容名称，避免特殊字符被转换后发生重名。工作流不会额外生成 `latest` 标签。

```bash
git tag v1.2.3
git push origin v1.2.3
```

使用默认命名空间时，可执行 `docker pull circodeflow/weeklyreport:v1.2.3` 验证发布结果。
