# WeeklyReport

WeeklyReport 帮助团队按周记录进展和计划。员工可以按模板或用 Markdown 填写和补交周报，管理员可以按部门连续阅读、查看个人历史、对照上周计划与本周进展，并将周报批量导出到 NAS。

## 下发周报模板

管理员打开「系统设置 → 周报模板」，选择全公司或指定部门和生效周一。分别编辑本周工作总结和下周工作预计，点击「下发模板」并确认。可从下发记录载入已有版本，调整后重新发布。未下发时默认使用 Markdown。

- 每个栏目可配置 1 至 20 列，支持文本、文件地址或编号、日期和下拉选择。文件地址为单行文字，不上传附件。每个栏目最多 200 行，生成的 Markdown 仍受每栏 60000 字节限制。
- 按填报周次匹配已生效的最新版本，同一生效周按最后下发的版本执行。账号所属部门的配置优先，周报中选填的部门不影响匹配。选择「跟随全公司」可解除部门覆盖，选择「自由填写」可恢复 Markdown。已排期的后续版本仍按各自生效周执行。
- 已提交周报保留原有内容。表格草稿按用户、周次和模板版本保存在本地浏览器，新版本不会带入旧草稿。建议选择尚未开始填写的周次生效。
- 导出包含表格周报时，Excel 增加「模板明细」工作表。JSONL 中的 `tables` 保存模板版本和两个栏目各自的二维数组，首行为列名。

## 本地开发构建

在仓库根目录运行以下命令，使用当前源码和 Dockerfile 构建并启动应用。修改代码后重新执行即可更新容器。

```bash
docker compose -f docker-compose.dev.yml up -d --build
```

打开 <http://127.0.0.1:3001>，同一可信网络内也可通过 `http://服务器地址:3001` 访问。默认监听所有网卡，可用环境变量 `WEEKLYREPORT_DEV_HOST=127.0.0.1` 限制为仅本机访问，用 `WEEKLYREPORT_DEV_PORT` 更换本机端口。开发环境使用独立项目 `weeklyreport-dev` 和独立数据卷，首次启动需要创建管理员。

```bash
# 查看日志
docker compose -f docker-compose.dev.yml logs -f
# 停止并保留开发数据
docker compose -f docker-compose.dev.yml down
```

## 后端测试与提交检查

本地需要 Go 1.25 或更高版本、支持 CGO 的 C 编译器、Git、Make、awk 和 tar。
每个新克隆执行一次 `make install-hooks`，将当前仓库的 `core.hooksPath` 设为 `.githooks`。如果已有自定义钩子，请先合并配置。

| 命令 | 用途 |
| --- | --- |
| `make test-backend` | 运行 Go 测试，不复用测试结果 |
| `make check-backend` | 运行测试并检查语句覆盖率 |
| `make coverage` | 生成 coverage.out 和可在浏览器打开的 coverage.html |
| `make test-race` | 运行 Go 并发竞争检测 |
| `make test` | 执行后端检查并构建前端，需要 Bun 和前端依赖 |

后端测试通过 `backendtest` 构建标签使用内存静态资源，不需要先构建前端。正式构建仍嵌入 `web/dist`。测试使用临时 SQLite 和本地模拟共享目录，不需要 NAS 账号。

提交前检查暂存区，推送前检查每个待推送分支或标签指向的代码快照，相同快照只检查一次，删除引用跳过。两者均在临时目录执行 `make check-backend`。测试失败、全局覆盖率低于 85% 或业务包低于 80% 会阻止操作。入口包计入全局，不单设门槛。跨包调用按代码块合并，以最后的汇总表为准。

GitHub Actions 在分支推送和拉取请求时复查，并发检测通过后才算成功。标签推送和手动发布会对目标版本执行相同检查，Docker Hub 只发布通过检查的提交。可在工作流摘要查看分包覆盖率，下载 backend-coverage 获取详细报告。GitHub 收到推送后才运行工作流，若要强制限制合并，请在分支规则中将后端测试设为必需检查。

## 用 Docker Compose 部署

准备一台安装了 Docker 和 Compose v2 的 Linux/amd64 主机。只需下载 [docker-compose.yml](docker-compose.yml)，无需克隆仓库或本地编译。应用内置 SQLite，未配置 NAS 也能填报和浏览。

**首次启动前，请将访问范围限制在可信网络内。** 首个完成初始化的人会成为管理员，之后其他人可以自行注册员工账号。

```bash
mkdir weeklyreport && cd weeklyreport
curl -fsSLO https://raw.githubusercontent.com/circodeflow/WeeklyReport/main/docker-compose.yml
docker compose up -d
```

打开 <http://localhost:3000> 创建管理员账号。远程部署时，将 `localhost` 换成服务器地址。如果页面无法打开，运行 `docker compose logs --tail=100 weeklyreport` 查看启动日志。

### 调整端口和镜像版本

Compose 默认从 [Docker Hub](https://hub.docker.com/r/circodeflow/weeklyreport) 拉取 `v0.1.0`，对外提供端口 `3000`。如需调整，在部署目录创建或编辑 `.env`，例如将访问端口改为 `8080`。

```dotenv
DOCKERHUB_NAMESPACE=circodeflow
WEEKLYREPORT_PORT=8080
WEEKLYREPORT_VERSION=v0.1.0
```

保存后执行 `docker compose up -d`，再访问 <http://localhost:8080>。

## 团队开始使用

1. **管理员配置团队**。在「系统设置」中添加部门，再邀请成员访问部署地址自行注册。新成员默认为员工，管理员可调整成员归属和权限。
2. **员工填写周报**。在「我的周报」中填写本周进展和下周计划。填写人固定为本人，部门可按周选填。系统按北京时间定位本周，周一至周日为一周，跨年按 ISO 周所属年份统计。点击周次可以补填过去的周报。**提交后无法修改或删除，请先核对内容。**
3. **管理员浏览周报**。在「周报浏览」选择周次，通过左侧目录跳转到部门或个人，查看未提交名单。切换到「跨周对照」可核对计划完成情况，切换到按人阅读可回顾个人全年记录。

管理员可在「系统设置 → 用户权限」开启「允许所有成员查看全部周报」并保存。默认关闭，开启后成员可通过「周报浏览」只读查看历史和后续提交的全部周报。成员刷新页面后可见入口，关闭设置会立即阻止后续浏览请求。导出和系统管理仍限管理员。

### 导出周报到 NAS

管理员在「系统设置」中配置 SMB3 共享、导出路径和文件名模板，再到「周报浏览」选择周次、年度或人员并导出。导出路径留空时使用 SMB 共享根目录，也可填写共享下的相对路径。在「导出设置」中可自定义批次文件夹模板，默认为 `{user}-周报-{start}至{end}`，系统自动追加 8 位批次号，例如 `张三-周报-2026-12-21至2026-12-27-a1b2c3d4`。每批导出会创建独立目录，包含 Excel、供自动分析的 `reports.jsonl` 和清单 `manifest.json`。清单最后写入，自动处理程序可等它出现后再读取该批数据。

### 自动导出周报

先在「系统设置 → SMB 服务」保存配置并测试读写，再打开「系统设置 → 自动导出 → 新建计划」。升级不会自动创建计划。新计划默认每周五 18:00（北京时间）合并导出全员本周的 Excel 和 JSONL，交齐可提前。计划保存在服务端，浏览器关闭后仍会运行。

- **时间与范围**：每周可选多天，导出本周、上周或最近 2–104 周。多周可选择是否包含本周。单周计划可在执行周内交齐后提前运行，每周只提前首个指定日，到点不会重复，其他指定日照常执行。预览按下一次定时时间计算，「立即执行」按点击时的周次计算，不影响定时任务。
- **人员**：选择全员、账号所属部门或指定人员，可排除管理员和个别人。筛选和按部门拆分都使用账号部门，明细保留周报提交时填写的部门。未注册时的历史周次不计缺交。到点导出已有周报，没有数据时记录为跳过。
- **文件**：可选 Excel、JSONL 或两者，可合并、按人或按部门拆分。无周报的分组不生成文件。拆分文件带序号以区分同名人员。所有文件共享批次目录，最后写入 `manifest.json`。仅选 Excel 时，超长正文受单元格长度限制，建议保留 JSONL。
- **命名**：NAS 子目录相对于全局导出目录，例如 `{task}/{year}/{weekly}`。批次文件夹和文件名留空继承全局模板。支持原有变量及 `{task}`（计划名）、`{time}`（时分秒）、`{version}`（版本号）。文件扩展名自动添加。目录变量按整批解析，文件名变量按拆分后的分组解析。
- **补交**：默认关闭。开启后，在定时时间后的 1–90 天内检测原名单和周次的新增周报。距最后一次补交达到设定等待时间（0–1440 分钟）后，重新导出完整批次，保留旧版。编辑或重新启用计划后从新的定时周期开始监听。
- **运行与排障**：服务每分钟检查计划，收到新周报也会检查。服务重启后补跑最近一次错过的定时任务。定时、提前和补交任务失败后分别等待 5、15、30 分钟重试，沿用原名单和周报范围，使用当前 SMB 连接。管理员可打开「执行记录」查看路径及错误、手动重试。暂停或删除计划不会删除 NAS 文件或中断已入队的任务。

## 备份与升级

管理员可以在「系统设置」中将 SQLite 数据库直接下载到浏览器，无需连接 NAS。**迁移或完整备份时还要保留加密密钥 `secret.key`**，否则将无法解密已保存的 NAS 凭据。

应用将数据库和密钥存放在容器的 `/data`，对应命名卷 `weeklyreport-data`。可在原部署目录执行以下命令，停服复制整个数据目录。请将备份保存在受限位置。

```bash
backup="./backup-$(date +%Y%m%d-%H%M%S)"
mkdir -m 700 "$backup"
docker compose stop weeklyreport
docker compose cp weeklyreport:/data/. "$backup/"
docker compose start weeklyreport
```

升级前先备份，再将 `.env` 中的 `WEEKLYREPORT_VERSION` 设为已发布的目标版本，在原部署目录执行以下命令。

```bash
docker compose pull
docker compose up -d
docker compose ps
```

从旧版源码构建方式迁移时，请先在原目录替换 Compose 文件，保持项目名不变以复用原数据卷。**不要执行 `docker compose down -v`，该命令会删除数据卷。**

[开发与维护文档](docs/maintenance.md)

### 运行日志与 SMB 排障

默认 `LOG_LEVEL=info`，日志输出到标准错误（Docker 中可通过 `docker compose logs -f weeklyreport` 查看）。支持 `debug`、`info`、`warn`、`error`；调整后需重启服务。`GIN_MODE` 不控制应用日志详细程度。

临时开启详细日志：

```bash
LOG_LEVEL=debug docker compose up -d --force-recreate weeklyreport
docker compose logs -f --tail=200 weeklyreport
```

本地运行可设置 `LOG_LEVEL=debug go run .`；开发 Compose 使用 `docker compose -f docker-compose.dev.yml`。排障结束后将 `LOG_LEVEL` 改回 `info` 并重建容器。

SMB 失败会在管理员界面及导出任务中显示具体错误；服务日志记录失败阶段、服务器、端口、共享路径、协议方言和耗时。debug 额外记录 TCP 建连、SMB 协商认证、共享挂载、读写探测和导出文件上传进度。可据此区分 DNS/网络连接、协议或身份认证、共享不存在、目录权限等问题。导出日志带有 `job_id`，方便关联任务。日志不输出 SMB 密码、请求正文或周报内容，也不启用 SQL 参数或协议报文转储。
