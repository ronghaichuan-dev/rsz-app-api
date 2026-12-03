# rsz 微服务部署约定

本项目使用一套通用发布流程部署所有 Go 微服务。可替换发布包位于 `/opt/rsz/<服务名>`，服务器私有配置位于 `/etc/rsz/<服务名>`，二者分离，避免密码和密钥进入 Git 或发布包。

```text
/opt/rsz/<服务名>/
├── releases/
│   ├── <commit-sha>/
│   └── current -> <commit-sha>
└── data/                         # 可选：上传文件等持久化数据

/etc/rsz/<服务名>/
├── config.test.yaml
└── config.prod.yaml
```

`APP_CONFIG_DIR` 让服务优先从 `/etc/rsz/<服务名>/config.<环境>.yaml` 读取配置；本地开发未设置该环境变量时使用仓库内的 `config/<服务名>/config.<环境>.yaml`。

## 纳入自动部署的服务

| 服务 | 生产端口 | 测试端口 | systemd 单元 | 部署文档 |
|---|---|---|---|---|
| kids | 8002 | 18002 | `rsz-kids-{test,prod}` | [kids/README.md](kids/README.md) |
| task | 8003 | 18003 | `rsz-task-{test,prod}` | [task/README.md](task/README.md) |

`admin` 目前未纳入自动部署；如后续加入，按本文末"新增服务"步骤操作。

## 部署工作流与路径过滤

统一入口 `.github/workflows/deploy.yml`：

- 触发：推送 `main`（生产）或 `test`（测试）分支，也支持 `workflow_dispatch` 手动选择环境与服务。
- 先用 `dorny/paths-filter@v3` 检测改动路径，只对命中的服务调用 `_deploy-go-service.yml`。
- 同一服务目录改动只部署该服务；**公共代码改动会同时部署所有已纳入的服务**。

服务专属路径（以 `<服务名>` 为占位）：

```text
cmd/<服务名>/**, config/<服务名>/**, internal/api/<服务名>/**,
internal/controller/<服务名>/**, internal/logic/<服务名>/**,
internal/server/<服务名>/**, internal/model/<服务名>/**,
manifest/deploy/<服务名>/**
```

公共路径（命中即部署全部服务）：

```text
internal/common/**, internal/logic/common/**, internal/middleware/**,
internal/service/**, internal/consts/**, internal/utils/**,
internal/server/config/**, manifest/deploy/common/**,
go.mod, go.sum
```

基础工作流 `_deploy-go-service.yml` 固定流程：测试 → 构建 Linux 二进制 → 打包（二进制 + `manifest/i18n`）→ scp 到服务器 → 调用 `common/install-release.sh` 切换版本 → 重启 systemd → 健康检查。发布后只保留最近五个版本；回滚即切回旧 SHA 并重启。SQL migration 必须由人工在对应环境验证执行，自动部署不碰数据库。

## GitHub Environment 配置

生产用 `production`、测试用 `test` Environment，各自配置 Secrets：

| 名称 | 内容 |
| --- | --- |
| `RSZ_DEPLOY_HOST` | 该环境服务器的 IP 或域名 |
| `RSZ_DEPLOY_USER` | `rsz-deploy` |
| `RSZ_DEPLOY_SSH_KEY` | 完整 SSH 私钥文本 |
| `RSZ_DEPLOY_KNOWN_HOSTS` | `ssh-keyscan -H <服务器地址>` 的输出 |

ARM64 服务器在对应 Environment 添加 Variable `RSZ_DEPLOY_GOARCH=arm64`（默认 amd64）。kids 的部署 smoke 还需 `KIDS_DEPLOY_SMOKE_*` 系列变量，详见 kids/README.md。

## 新服务初始化通用步骤

以 `admin` 测试环境为例：

1. 创建系统用户 `rsz-admin` 与部署用户 `rsz-deploy`。
2. 创建 `/opt/rsz/admin/releases`（属主 `rsz-deploy`）与 `/etc/rsz/admin`（root 属主、`rsz-admin` 组、0750）。
3. 从 `config.<env>.yaml.example` 安装私有配置到 `/etc/rsz/admin/config.<env>.yaml`，填入真实值，禁止提交 Git。
4. 安装 systemd 单元（设置 `APP_CONFIG_DIR=/etc/rsz/admin`），`systemctl daemon-reload && enable`。
5. 在 sudoers 中仅允许 `rsz-deploy` 重启和查看 `rsz-admin-<env>`。
6. 在 `deploy.yml` 中增加该服务的路径过滤规则和部署 job。
7. 如服务需公网 HTTPS，参照 `kids/rsz-kids-test.nginx.conf` 配置 Nginx（服务本身只监听回环地址）。

通用发布脚本基于服务名自动推导 `/opt/rsz/<服务名>`、`/etc/rsz/<服务名>` 和 `rsz-<服务名>-<环境>`，无需复制发布脚本。

## task 服务特别说明

task 的私有配置除数据库和 JWT 外，还包含 `oss.accessKeyId` / `oss.accessKeySecret`（阿里云 OSS 上传密钥）。**这些密钥只能写在服务器的 `/etc/rsz/task/config.<环境>.yaml`，不能写进仓库的 `config/task/config.*.yaml`**——仓库内那几个文件只是空占位，会被打进发布包。上传目录按服务名自动隔离为 `task/`。
