# 冒泡社区幻想三国协议本 半成品

基于 Go、Vue 3 和 PostgreSQL 的非官方实验项目。当前版本 **0.4.4**，保留了多用户工作台、任务计划、展示数据解析和浏览器角色小窗。

> **项目进度**　暂未接入冒泡社区登录和游戏服务器。小窗展示的是离线示例，任务进度由用户手动确认。工作台显示的「实时连接」只表示浏览器已连接本地 Go 服务。体验时请使用虚构资料。

![公开版的许昌小窗，依次为人物、设施、移动和功能](docs/xuchang.png)

## 已完成与待完成

| 模块 | 当前可用 | 尚未实现 |
| --- | --- | --- |
| 多用户管理 | 管理员、代理商、普通用户，套餐与配额、操作记录、备份与恢复 | 自动异地备份 |
| 角色档案 | 添加账号、区服检索、角色资料、静态展示数据解析 | 游戏登录、自动获取在线角色 |
| 任务中控 | 路线查询、任务组合、执行顺序、手动进度和战斗试算 | 在线执行、自动同步游戏任务 |
| 小窗 | 许昌场景、设施、物品、任务详情、地图索引、跑环查询 | 实时移动、聊天、交易与战斗 |
| 网络代理 | 每用户独立配置 SOCKS5，检测代理出口 | 游戏流量转发 |

## 本地启动

以下步骤面向 Windows x64 和 PowerShell。准备 Go 1.24 或更高版本、Node.js 24、npm 及 PostgreSQL。仓库保留源码和依赖锁文件，不包含编译产物、数据库程序或原桌面项目。

### 1. 构建前端和 Go 服务

~~~powershell
git clone https://github.com/SunXAbc/maopao-huansan-protocol.git
Set-Location maopao-huansan-protocol
npm.cmd --prefix web ci
npm.cmd --prefix web run build
$env:CGO_ENABLED = '0'
go build -trimpath -o HuansanCloud.exe .
~~~

Go 会嵌入 `web/dist`，首次编译 Go 和每次修改前端后都需要先构建网页。

### 2. 启动本机数据库和网页

将示例路径改为本机包含 `initdb.exe`、`pg_ctl.exe` 和 `postgres.exe` 的目录。程序会在自己的数据目录初始化独立的 PostgreSQL 实例，默认使用本机端口 27541。

~~~powershell
$env:HUANSAN_PGBIN = 'C:\Program Files\PostgreSQL\17\bin'
.\HuansanCloud.exe
~~~

已有独立空库时，也可以通过环境变量 `HUANSAN_DATABASE_URL` 指定连接串。两种方式选一种。服务默认监听 `127.0.0.1:18762`。

### 3. 体验角色小窗

1. 打开 [本机管理员入口](http://127.0.0.1:18762/admin)，用首次启动生成的 `private/activation.txt` 开通管理员，然后创建普通用户。
2. 从 [普通用户入口](http://127.0.0.1:18762/) 登录，按提示修改临时密码。进入「账号管理」，使用虚构资料添加一条演示账号，点击「小窗」。
3. 未添加角色时会直接进入许昌。已有档案时可从「快捷键 → 许昌实机版演示」进入。按左右键切换页签，按 `2` 看物品，按 `4` 看排行，按 `5` 看任务，按 `Esc` 返回。
4. 进入「功能 → 攻略 → 跑环任务怪物分布」，搜索「地痞」，可以查看许昌郊外的地图索引。

## 测试与开发

先完成网页构建，再从仓库根目录执行以下命令。

~~~powershell
node --test web/src/*.test.js
go test -count=1 ./...
go vet ./...
~~~

数据库集成测试默认跳过。需要运行时，先确认 `HUANSAN_DATABASE_URL` 未设置，配置 `HUANSAN_PGBIN` 和独立空目录 `HS_TEST_HOME`，并预留端口 27542。请勿使用业务数据库。完整的操作说明见 [使用与运维](docs/guide.md)。

| 路径 | 用途 |
| --- | --- |
| [main.go](main.go)、[database.go](database.go)、[migrations](migrations/) | HTTP、WebSocket、PostgreSQL 初始化与数据表 |
| [rules.go](rules.go)、[data/catalog.json](data/catalog.json) | 任务规则、地图与路线参考数据 |
| [scene.go](scene.go)、[示例数据](web/src/scene-example.json) | 离线角色和场景展示数据解析 |
| [web/src](web/src/) | Vue 3 工作台与 Canvas 小窗 |
| [default-skin.js](web/src/default-skin.js) | 通过 Canvas 绘制公开版默认图形 |

## 数据与许可

运行数据、开通码、密钥和备份保存在 `private/`，请始终留在本机。提交问题时请使用脱敏示例。不要上传真实账号密码、通信记录或服务器配置。

Copyright © 2026 SunXAbc。本项目代码按 [GNU GPL 版本 3](LICENSE)（`GPL-3.0-only`）发布。第三方依赖保留各自许可，见 [THIRD_PARTY.txt](THIRD_PARTY.txt)。

本仓库不包含游戏客户端、原游戏位图、原生 DLL 或实机截图。展示图由公开版程序使用示例数据绘制。平台插画为项目单独生成。冒泡社区、幻想三国等名称仅用于标识项目所涉及的产品，本项目与官方无隶属关系。
