# rslytics-app-api

基于 GoFrame v2 的多应用程序微服务基础架构。这里的多个 APP 指多个独立应用程序，例如管理后台、儿童端、小程序、商家端等；每个应用程序由一个独立微服务提供接口。

## 架构定位

- 一个应用程序对应一个微服务：例如 `admin` 应用对应 `admin` 服务，`kids` 应用对应 `kids` 服务。
- 每个微服务独立启动、独立端口、独立配置、独立部署。
- 每个微服务只暴露该应用程序需要的接口，不把多个应用的接口混在同一个进程里。
- 多个微服务可以共享通用能力，例如统一响应、中间件、基础设施 client、工具包等。
- 微服务之间不直接引用彼此的 `logic`，如需协作通过 HTTP/gRPC/MQ/RPC client 等方式通信。
- 目录保持 GoFrame CLI 默认规范，`gf gen service` 可以从 `internal/logic` 扫描并生成/更新 `internal/service`。

## 示例映射

| 应用程序 | 微服务 | 启动入口 | 默认端口 | 业务目录 |
| --- | --- | --- | --- | --- |
| 管理后台 Admin App | admin | `cmd/admin` | `:8001` | `internal/controller/admin`, `internal/logic/admin` |
| 儿童端 Kids App | kids | `cmd/kids` | `:8002` | `internal/controller/kids`, `internal/logic/kids` |

## 目录结构

```text
.
├── cmd/
│   ├── admin/main.go            # 管理后台应用的微服务入口
│   └── kids/main.go             # 儿童端应用的微服务入口
├── config/
│   ├── admin/                   # admin 服务配置
│   │   ├── config.dev.yaml
│   │   ├── config.test.yaml
│   │   └── config.prod.yaml
│   └── kids/                    # kids 服务配置
│       ├── config.dev.yaml
│       ├── config.test.yaml
│       └── config.prod.yaml
├── internal/
│   ├── api/
│   │   ├── admin/v1/            # admin 请求/响应 DTO
│   │   └── kids/v1/             # kids 请求/响应 DTO
│   ├── controller/
│   │   ├── admin/               # admin HTTP 控制器与路由注册
│   │   └── kids/                # kids HTTP 控制器与路由注册
│   ├── logic/
│   │   ├── admin/               # admin 业务实现
│   │   └── kids/                # kids 业务实现
│   ├── service/                 # GoFrame service 接口层
│   ├── common/response/         # 多个微服务共享的统一响应
│   ├── middleware/              # 多个微服务共享的中间件
│   └── server/
│       ├── admin/cmd.go         # admin 的 GoFrame Server 组装
│       └── kids/cmd.go          # kids 的 GoFrame Server 组装
├── manifest/                    # 部署、镜像、脚本等清单
├── resource/                    # 静态资源、模板等
├── go.mod
└── go.sum
```

## 运行

安装依赖：

```bash
go mod tidy
```

启动管理后台应用微服务：

```bash
go run ./cmd/admin
```

启动儿童端应用微服务：

```bash
go run ./cmd/kids
```

默认使用 `dev` 配置，也可以通过命令行参数切换环境：

```bash
go run ./cmd/admin --env dev
go run ./cmd/admin --env test
go run ./cmd/admin --env prod
```

短参数也支持：

```bash
go run ./cmd/kids -e test
```

也可以通过环境变量切换，优先级为 `--env/-e` > `APP_ENV` > `GF_ENV` > `GO_ENV` > `dev`：

```bash
APP_ENV=prod go run ./cmd/kids
```

## Task 设备推送

Task 使用 Firebase Admin SDK 发送 iOS、Android 和 Web 通知。在当前环境的 task 配置中设置 `push.firebase.enabled: true` 和 `push.firebase.projectId`。服务使用 Google 应用默认凭据，可为运行环境绑定具有 FCM 发送权限的服务账号，或将 `GOOGLE_APPLICATION_CREDENTIALS` 指向挂载到运行环境中的服务账号 JSON 文件。

本地开发可将服务账号 JSON 保存为 `config/task/firebase-service-account.json`，并在 `config/task/config.dev.yaml` 中设置 `push.firebase.credentialsFile: "firebase-service-account.json"`。相对路径以当前环境配置文件所在目录为基准，也可填写绝对路径。已设置 `GOOGLE_APPLICATION_CREDENTIALS` 时由 SDK 优先读取该变量。Git 和 Docker 构建上下文均忽略上述默认文件名。

客户端通过 `PUT /v1/devices/notification` 登记对应 Firebase 项目的 FCM 注册令牌，并在令牌刷新后重新提交。旧版 iOS 客户端切换后也需要重新登记。iOS 推送需要在 Firebase 控制台为对应应用配置 APNs 凭据。收到的推送附带字符串类型的 `notifyType`、`circleId` 和 `referenceId`。`code` 是供移动端分支处理的稳定推送业务码：`1001` 表示任务即将过期（`notifyType=task_due_soon`），`1002` 表示新任务通知（`notifyType=task_added`）；通知记录 ID 仍通过 `notificationId` 单独传递，不能把通知 ID 当作业务码。

## 示例接口

`admin` 默认监听 `:8001`：

- `GET http://127.0.0.1:8001/v1/health`
- `GET http://127.0.0.1:8001/v1/users/1`
- `GET http://127.0.0.1:8001/swagger`

`kids` 默认监听 `:8002`：

- `GET http://127.0.0.1:8002/v1/health`
- `GET http://127.0.0.1:8002/v1/kids/profile`
- `POST http://127.0.0.1:8002/v1/kids/users/login`
- `GET http://127.0.0.1:8002/v1/kids/tasks`
- `GET http://127.0.0.1:8002/v1/kids/rewards`
- `GET http://127.0.0.1:8002/swagger`
- `GET http://127.0.0.1:8002/api.json`（Swagger/OpenAPI JSON 文档）

统一响应格式：

```json
{
  "code": 0,
  "message": "OK",
  "data": {}
}
```

## 使用 GoFrame CLI

生成或更新 service 接口：

```bash
gf gen service
```

本项目已保留 GoFrame 默认扫描目录：

- 扫描源目录：`internal/logic`
- 生成目标目录：`internal/service`

## 新增一个应用程序的微服务

以新增商家端应用 `merchant` 为例：

1. 创建启动入口：`cmd/merchant/main.go`。
2. 创建三套服务配置：`config/merchant/config.dev.yaml`、`config/merchant/config.test.yaml`、`config/merchant/config.prod.yaml`。
3. 创建服务组装：`internal/server/merchant/cmd.go`。
4. 创建协议定义：`internal/api/merchant/v1`。
5. 创建控制器：`internal/controller/merchant`。
6. 创建业务实现：`internal/logic/merchant`。
7. 运行 `gf gen service` 更新 `internal/service`。
8. 如需访问其他微服务，封装独立 client，不跨应用直接引用对方 `logic`。

## 多环境配置

每个微服务都有独立的三套配置：

```text
config/<service>/config.dev.yaml
config/<service>/config.test.yaml
config/<service>/config.prod.yaml
```

环境选择规则：

1. 命令行参数：`--env` 或 `-e`
2. 环境变量：`APP_ENV`
3. 环境变量：`GF_ENV`
4. 环境变量：`GO_ENV`
5. 默认值：`dev`

示例：

```bash
go run ./cmd/admin -e dev
go run ./cmd/admin -e test
go run ./cmd/admin -e prod
APP_ENV=test go run ./cmd/kids
```

## 数据库迁移

迁移工具按服务定位迁移文件，并按 `000001_说明.sql` 文件名的六位编号顺序执行，在目标库的 `schema_migrations` 表记录版本与文件内容校验值。

服务与目录的对应关系：

- 迁移文件严格按服务放在 `manifest/sql/<服务名>/`；工具只读取 `-a` 对应的目录，不合并根目录或其他目录。
- `-a task`（默认）：读取 `manifest/sql/task/`，其中已包含 000010–000019 历史迁移的同内容副本。
- `-a <其他服务>`：读取 `manifest/sql/<服务名>/`，目录不存在时直接报错，避免误执行别的服务的脚本。
- 显式传 `--dir` 可覆盖为单个迁移目录，但工具始终只读取一个目录。

```bash
# 查看各文件状态（只读，不建表）
go run ./cmd/migrate status -e dev

# 演练：打印将要执行的 SQL，不写库
go run ./cmd/migrate up -e dev --dry-run

# 执行全部待执行迁移（默认 task 服务，读取 config/task/config.<env>.yaml）
go run ./cmd/migrate up -e dev

# 明确指定服务：同时切换配置、数据库和迁移目录
go run ./cmd/migrate status -a task -e dev
go run ./cmd/migrate up -a kids -e test

# 只执行到某个版本 / 只执行前 N 个待执行迁移
go run ./cmd/migrate up -e dev --to 000017
go run ./cmd/migrate up -e dev --steps 1

# 已有数据库此前手工执行过迁移时，先标记基线（只写记录，不执行 SQL）
go run ./cmd/migrate baseline -e dev
```

常用参数：

| 参数 | 说明 |
| --- | --- |
| `-e, --env` | 环境：dev / test / prod，默认 dev |
| `-a, --app` | 服务名，同时决定配置 `config/<app>/config.<env>.yaml` 与迁移目录 `manifest/sql/<app>`，默认 task |
| `-d, --dir` | 显式指定单个迁移目录，覆盖 `manifest/sql/<app>` 默认路径 |
| `--dsn` | 覆盖数据库连接，例如 `mysql:root:pwd@tcp(127.0.0.1:3306)/db?loc=UTC&parseTime=true` |
| `--table` | 迁移记录表名，默认 `schema_migrations` |
| `--to` / `--steps` | 限制本次 up / baseline 覆盖的版本范围 |
| `--dry-run` | 仅打印 up 将要执行的 SQL |

约定与限制：

- 已执行迁移的文件内容不可修改：工具会校验 SHA256，发现变更即拒绝执行，需新增下一个编号的迁移文件修复。
- MySQL 的 DDL 会隐式提交，单个迁移文件内的多条语句不具备事务原子性；失败后请先排查现场，再追加新迁移，不要回改旧文件。
- 不提供 `down`：项目 migration 均为前向变更。
- `manifest/sql/` 根目录的 000010–000019 仅为历史归档，迁移工具不再读取；执行和新增迁移都使用 `manifest/sql/<服务名>/`，通过 `-a <服务名>` 指定。

## Kubernetes 部署（阿里云国际版 ACK）

![ACK 生产环境网络流程图](manifest/k8s/ack-network.svg)

当前只有 `task` 服务接入 K8s，采用「共享 base + 各服务 overlay」结构，后续其他后端服务按同样方式扩展：

```text
manifest/k8s/
├── base/                    # 集群级共享资源，所有服务复用
│   ├── kustomization.yaml
│   ├── namespace.yaml       # rsz
│   └── albconfig.yaml.example
└── task/                    # task 服务专属资源
    ├── kustomization.yaml   # resources 引用 ../base
    ├── serviceaccount.yaml
    ├── deployment.yaml
    ├── service.yaml
    ├── ingress.yaml
    ├── hpa.yaml
    ├── pdb.yaml
    ├── migrate-job.yaml
    ├── secret.example.yaml
    └── imagepull-secret.example.yaml
```

镜像构建文件按服务拆分，位于各自的 `cmd/<service>/Dockerfile`，构建上下文仍为仓库根目录：

| Dockerfile | 镜像内容 |
|---|---|
| `cmd/task/Dockerfile` | task 二进制 + `manifest/i18n`、`manifest/static` |
| `cmd/kids/Dockerfile` | kids 二进制 + `manifest/i18n` |
| `cmd/admin/Dockerfile` | admin 二进制 |
| `cmd/migrate/Dockerfile` | migrate 二进制 + `manifest/sql`（迁移 Job 独立镜像，不再复用 task 镜像） |

### 1. 前置条件

- ACK 集群已安装 **ALB Ingress Controller** 和 **metrics-server**（HPA 依赖）。
- 已创建 ACR 镜像仓库，并可用 `docker login <ACR_REGISTRY>` 登录。
- `kubectl` 已切换到目标集群。
- 数据库已可从集群内网访问；日志建议接入 SLS（应用 `logger.stdout: true`）。

### 2. 构建并推送镜像

```bash
export REGISTRY=<ACR_REGISTRY>
export TAG=<GIT_SHA>

docker buildx build --platform linux/amd64 -f cmd/task/Dockerfile \
  -t "$REGISTRY/rsz/task:$TAG" --push .

# 迁移 Job 使用独立镜像，需要迁移时再构建推送
docker buildx build --platform linux/amd64 -f cmd/migrate/Dockerfile \
  -t "$REGISTRY/rsz/migrate:$TAG" --push .
```

把 `manifest/k8s/task/deployment.yaml` 中的 `<IMAGE>` 替换为 task 镜像地址，`manifest/k8s/task/migrate-job.yaml` 中的 `<MIGRATE_IMAGE>` 替换为 migrate 镜像地址。通过 GitHub Actions 发布时，这一步由工作流自动完成，无需手动改文件（勾选 `run_migration` 才会构建并推送 migrate 镜像）。

### 3. 创建 Secret

ACR 拉取凭据在 `rsz` 命名空间只创建一次，后续所有服务共用：

```bash
kubectl -n rsz create secret generic acr-registry \
  --from-file=.dockerconfigjson="$HOME/.docker/config.json" \
  --type=kubernetes.io/dockerconfigjson
```

task 私有配置按 `manifest/k8s/task/secret.example.yaml` 填写完整 `config.prod.yaml`，然后创建 Secret：

```bash
kubectl -n rsz create secret generic task-config \
  --from-file=config.prod.yaml=/path/to/config.prod.yaml
```

> GoFrame 当前实现不会把环境变量插值进配置文件，所以数据库连接串、JWT 密钥、OSS AK/SK 必须写在这个文件里，不能只配 Deployment 环境变量。真实密钥文件已被 `.gitignore` 忽略，不要提交仓库。

Ingress HTTPS 证书单独创建：

```bash
kubectl -n rsz create secret tls task-ingress-tls \
  --cert=/path/to/fullchain.pem --key=/path/to/privkey.pem
```

### 4. 集群共享 ALB（如创建集群时未自动创建）

替换 `manifest/k8s/base/albconfig.yaml.example` 中的两个 vSwitch ID，然后：

```bash
kubectl apply -f manifest/k8s/base/albconfig.yaml.example
```

`ingress.yaml` 使用 `ingressClassName: alb`，并把 `task.example.com` 改为真实域名。

### 5. 执行数据库迁移

迁移 Job 故意没有放进 `kustomization.yaml`，避免每次 `apply -k` 都触发。扩容到多副本前必须先执行：

```bash
kubectl -n rsz delete job task-migrate --ignore-not-found
kubectl -n rsz apply -f manifest/k8s/task/migrate-job.yaml
kubectl -n rsz logs -f job/task-migrate
```

其中 `000023_task_notification_due_soon_unique.sql` 为多副本下的通知幂等约束，惩罚逻辑本身已有 DB CAS 保证。

### 6. 部署 task 服务

```bash
kubectl apply -k manifest/k8s/task
kubectl -n rsz rollout status deployment/task
```

### 7. 验证

```bash
kubectl -n rsz get pods -l app.kubernetes.io/name=task
kubectl -n rsz get ingress task
curl -k https://task.example.com/v1/health
```

`task-config` 中 `server.address` 必须是 `:8003`（不能是 `127.0.0.1:8003`），否则 Service 与探针无法访问容器。

### 8. 日常更新与回滚

更新镜像：

```bash
kubectl -n rsz set image deployment/task \
  task="$REGISTRY/rsz/task:<NEW_TAG>"
kubectl -n rsz rollout status deployment/task
```

回滚上一次发布：

```bash
kubectl -n rsz rollout undo deployment/task
```

### 9. 新增其他后端服务

1. 复制 `manifest/k8s/task/` 为 `manifest/k8s/<服务名>/`。
2. 修改 Service / Deployment / Ingress / HPA / PDB / ServiceAccount / Secret 名称与镜像地址。
3. 保留 `kustomization.yaml` 中的 `resources: - ../base`，共享 namespace 与 ALB 配置。
4. 按该服务目录新建 `secret.example.yaml` 与 `migrate-job.yaml`（如需要迁移）。
5. 执行 `kubectl apply -k manifest/k8s/<服务名>`。

### 注意事项

- 集群若使用 **Flannel** 网络插件，ALB Ingress 不支持 `ClusterIP`，需把 `service.yaml` 改为 `NodePort`（或 `LoadBalancer`）。
- HPA 目标为 3～10 副本，PDB 保证至少 2 个可用；节点规格和副本数按实际 QPS 调整。
- `HPA` 使用 CPU/内存指标；若后续要按 QPS 扩缩，需要先给应用暴露 `/metrics` 并接入自定义指标。

## GitHub Actions 部署到 ACK

已新增 `.github/workflows/deploy-k8s.yml`（手动入口）和 `.github/workflows/_deploy-go-k8s.yml`（可复用工作流）。它们与现有 `deploy.yml`（systemd 单服务器发布）并存；生产切换到 K8s 后，请停用或收紧 `deploy.yml`，避免同一分支推送触发两套发布。

### 需要配置的 Secrets

在 GitHub 仓库或对应的 Environment（`production` / `test`）中配置：

| Secret | 说明 |
| --- | --- |
| `ACR_REGISTRY` | ACR 域名，例如 `registry.ap-southeast-1.aliyuncs.com` |
| `ACR_USERNAME` | ACR 登录用户名 |
| `ACR_PASSWORD` | ACR 登录密码或访问令牌 |
| `ACK_KUBECONFIG` | ACK 集群 kubeconfig 的 base64 编码 |

生成 kubeconfig base64：

```bash
# Linux
base64 -w0 ~/.kube/config

# macOS
base64 -i ~/.kube/config | tr -d '\n'
```

建议使用专用 RAM 用户：只授予目标 ACR 仓库推送权限和 ACK 集群的部署权限，不要用主账号密钥。

### 部署模式切换开关

两套工作流通过仓库变量 `DEPLOY_MODE` 互斥：

| `DEPLOY_MODE` | `deploy.yml`（systemd） | `deploy-k8s.yml`（ACK/K8s） |
| --- | --- | --- |
| `systemd` 或未设置 | 生效，push 时自动发布 | 跳过 |
| `k8s` | 跳过 | 生效，可手动触发 |

设置位置：GitHub 仓库 → Settings → Secrets and variables → Actions → Variables → New repository variable，Name 填 `DEPLOY_MODE`，Value 填 `k8s`。

两个手动工作流都增加了 `force` 输入，可临时忽略开关执行单次发布，方便切换前后验证。

推荐切换顺序：

1. 先按上文配置 ACR / ACK Secrets，并手动触发一次 K8s 工作流（勾选 `force`）验证。
2. 在集群里准备好 `task-config`、`acr-registry` 两个 Secret。
3. 把 `DEPLOY_MODE` 改为 `k8s`。
4. 之后 `main` / `test` push 不再触发 systemd 发布，统一走 K8s 工作流。

### 发布步骤

1. 打开 Actions → **部署微服务到 ACK（K8s）** → Run workflow。
2. 选择环境 `test` / `prod`、服务 `task` / `all`，以及是否执行数据库迁移。
3. 工作流依次执行：
   - `go test ./...`
   - 构建并推送镜像到 ACR，tag 为 `${GITHUB_SHA}` 和 `${环境名}`
   - 写入 kubeconfig，连接目标 ACK 集群
   - 把 overlay 中的 `<IMAGE>` 占位符替换为本次镜像地址
   - `kubectl kustomize` 渲染检查
   - `kubectl apply -k` 并等待 Deployment rollout 完成
   - 检查 Service Endpoint 与 Pod
   - 任一步失败时自动 `kubectl rollout undo`

数据库迁移默认不执行；首次上线或新增迁移文件时勾选 `run_migration`，工作流会执行 `migrate-job.yaml` 并等待 Job 完成。

### 新增其他服务

复制 `deploy-k8s.yml` 中的 `deploy-task` job，改 `service_name`、`image_repo`、`k8s_dir` 即可；镜像构建、kubeconfig、部署和回滚逻辑都在可复用工作流里。

## 本地开发部署（OrbStack）

OrbStack 自带单节点 Kubernetes（默认 Flannel CNI），与本地 Docker 共用容器引擎：镜像 `docker build` 后可直接被 Pod 使用，不需要推送 ACR。本地 overlay 位于 `manifest/k8s/local/task/`，与生产 overlay 隔离：

- 用 **NodePort 30083** 暴露服务，无需安装 Ingress Controller，也不依赖 ALB Ingress 注解。
- 去掉 HPA / PDB（本地单节点、默认无 metrics-server）。
- 数据库直接连 macOS 本地 MySQL：Pod 内通过 `host.orb.internal:3306` 访问（已实测 DNS 与端口可达），不在集群内部署 MySQL。
- `upload.provider` 使用 `local`，文件写入 Pod 的 `emptyDir`，通过 `http://localhost:30083/uploads` 访问。

### 1. 启动集群

```bash
orb start k8s
kubectl config use-context orbstack
kubectl get nodes
```

### 2. 构建本地镜像

```bash
# Apple Silicon 用 linux/arm64；Intel Mac 改为 linux/amd64
docker buildx build --platform linux/arm64 -f cmd/task/Dockerfile \
  -t rslytics/task:dev --load .

# 本地迁移 Job 用独立镜像
docker buildx build --platform linux/arm64 -f cmd/migrate/Dockerfile \
  -t rslytics/migrate:dev --load .
```

镜像标签不能用 `:latest`（Kubernetes 默认每次都会重新拉取）；本地 overlay 已把 `imagePullPolicy` 设为 `IfNotPresent`。修改任意服务后，只需重建该服务镜像并对对应 Deployment 执行 `rollout restart`；migrate 镜像仅在 SQL 变更时重建。

### 3. 创建命名空间与本地 Secret

先创建 `rsz` 命名空间（后面的 Secret 都在这个命名空间下；执行 `kubectl apply -k` 也会创建它，但 Secret 步骤在前面，所以先建好）：

```bash
kubectl create namespace rsz --dry-run=client -o yaml | kubectl apply -f -
```

在 macOS 本地 MySQL 中创建业务库：

```bash
mysql -uroot -p -e 'CREATE DATABASE IF NOT EXISTS rslytics_task DEFAULT CHARACTER SET utf8mb4;'
```

复制 `manifest/k8s/local/task/secret-local.example.yaml` 为本地 `config.prod.yaml`，把 `<LOCAL_DB_PASSWORD>` 替换为本机 MySQL 密码（连接串中的主机保持 `host.orb.internal`），然后创建 Secret。模板文件名不需要改动——K8s Secret 名是 `task-config`，与文件名无关；若你习惯保存为 `secret-local.yaml`，该文件名也已被 `.gitignore` 忽略：

```bash
kubectl -n rsz create secret generic task-config \
  --from-file=config.prod.yaml=/path/to/config.prod.yaml
```

> 不要直接用 `config/task/config.dev.yaml` 作为这个 Secret 的内容：里面的数据库地址是 `127.0.0.1`，在 Pod 内指向 Pod 自己，连不到 Mac 上的 MySQL；`logger.path` 和上传 `urlPrefix` 也需要按本地 overlay 模板调整。真实配置文件已被 `.gitignore` 忽略，不要提交仓库。

### 4. 部署与迁移

```bash
kubectl apply -k manifest/k8s/local/task

# 确认 Mac 上 MySQL 已启动后执行迁移
kubectl -n rsz delete job task-migrate-local --ignore-not-found
kubectl -n rsz apply -f manifest/k8s/local/task/migrate-job-local.yaml
kubectl -n rsz logs -f job/task-migrate-local

kubectl -n rsz rollout status deployment/task
```

### 5. 验证

```bash
curl http://localhost:30083/v1/health
curl http://localhost:30083/api.json
curl http://localhost:30083/swagger
```

### 6. 常用运维

```bash
kubectl -n rsz logs -f deployment/task
kubectl -n rsz get pods,svc
mysql -h 127.0.0.1 -uroot -p rslytics_task
```

停止并清理本地环境：

```bash
kubectl delete -k manifest/k8s/local/task
orb stop k8s
```

### 7. 可选：用域名访问

若想更接近生产的 Ingress 体验，可安装 Ingress-NGINX：

```bash
kubectl apply -f https://raw.githubusercontent.com/kubernetes/ingress-nginx/controller-v1.8.1/deploy/static/provider/cloud/deploy.yaml
```

之后新增一个 `ingressClassName: nginx`、host 为 `task.k8s.orb.local` 的 Ingress 即可通过 `http://task.k8s.orb.local` 访问。OrbStack 的 LoadBalancer / Ingress 端口默认在 `*.k8s.orb.local` 下暴露。
