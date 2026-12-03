# task 服务部署说明

通用约定见 [部署总览](../README.md)。task 服务监听 `127.0.0.1:18003`（测试）/ `127.0.0.1:8003`（生产），本身不直接暴露公网，如需对外提供 API 请参照 `manifest/deploy/kids/` 下的 Nginx 模板自行配置。

## 初始化测试服务器

以下命令适用于 Alibaba Cloud Linux 4 LTS，默认目标架构 `linux/amd64`（ARM64 服务器需在 GitHub Environment 设置 `RSZ_DEPLOY_GOARCH=arm64`）。

```bash
sudo useradd --system --create-home --shell /usr/sbin/nologin rsz-task

sudo install -d -o rsz-deploy -g rsz-deploy -m 0755 /opt/rsz/task/releases
sudo install -d -o root -g rsz-task -m 0750 /etc/rsz/task
sudo install -o root -g rsz-task -m 0640 \
  manifest/deploy/task/config.test.yaml.example \
  /etc/rsz/task/config.test.yaml

sudo install -o root -g root -m 0644 \
  manifest/deploy/task/rsz-task-test.service \
  /etc/systemd/system/rsz-task-test.service
sudo systemctl daemon-reload
sudo systemctl enable rsz-task-test
```

编辑 `/etc/rsz/task/config.test.yaml`，填入测试数据库、独立 JWT 密钥与 OSS 参数。该文件不能提交 Git，也不能由 GitHub Actions 覆盖。

`rsz-deploy` 不应读取 `/etc/rsz/task` 下的私有配置；发布脚本只切换版本并重启服务，配置由 `rsz-task` 服务账号在启动时读取。

为部署用户添加最小 sudo 权限（`sudo visudo -f /etc/sudoers.d/rsz-deploy`）：

```sudoers
rsz-deploy ALL=(root) NOPASSWD: /usr/bin/systemctl restart rsz-task-test, /usr/bin/systemctl status rsz-task-test
```

## 初始化生产服务器

沿用测试环境的目录、用户与权限模型，使用独立数据库与配置：

```bash
sudo install -o root -g rsz-task -m 0640 \
  manifest/deploy/task/config.prod.yaml.example \
  /etc/rsz/task/config.prod.yaml

sudo install -o root -g root -m 0644 \
  manifest/deploy/task/rsz-task-prod.service \
  /etc/systemd/system/rsz-task-prod.service
sudo systemctl daemon-reload
sudo systemctl enable rsz-task-prod
```

追加仅针对生产服务的最小 sudo 权限：

```sudoers
rsz-deploy ALL=(root) NOPASSWD: /usr/bin/systemctl restart rsz-task-prod, /usr/bin/systemctl status rsz-task-prod
```

## OSS 配置

task 的图片上传使用阿里云国际版 OSS 后端代理上传。在服务器私有配置中填写：

```yaml
oss:
  region: "ap-southeast-1"
  bucket: "<bucket-name>"
  endpoint: "https://<bucket>.ap-southeast-1.aliyuncs.com"
  accessKeyId: "<RAM 用户 AK>"
  accessKeySecret: "<RAM 用户 SK>"
```

RAM 用户只需对 bucket 的 `task/` 前缀具备 `oss:PutObject` 权限。上传目录按服务名隔离为 `task/`，不会与其他服务冲突。

**不要把 OSS 密钥写入仓库内的 `config/task/config.*.yaml`**——那些文件会进入发布包。

## 回滚

```bash
sudo -u rsz-deploy ln -sfn /opt/rsz/task/releases/<旧提交SHA> /opt/rsz/task/releases/current
sudo systemctl restart rsz-task-test   # 生产改为 rsz-task-prod
curl --fail http://127.0.0.1:18003/v1/health
```

## 每日上传次数限制

配置项在 `features` 段：`uploadLimitEnabled`（默认 true）、`maxUploadsPerUserPerDay`（默认 100，UTC 自然日）。如需调整，在服务器私有配置中修改，无需改代码。
