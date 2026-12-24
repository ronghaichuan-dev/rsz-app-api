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
  endpoint: "https://<bucket>.oss-ap-southeast-1.aliyuncs.com"
  accessKeyId: "<RAM 用户 AK>"
  accessKeySecret: "<RAM 用户 SK>"
```

`oss.endpoint` 用于生成对外图片地址，可以配置 CDN 域名。上传与删除通过配置区域的 OSS 源站执行。为 RAM 用户授予 `task/` 对象前缀的 `oss:PutObject`、`oss:DeleteObject` 权限和当前桶的 `oss:GetBucketVersioning` 权限。开启或暂停过版本控制的桶还需要该前缀的 `oss:ListObjectVersions` 和 `oss:DeleteObjectVersion` 权限。

**不要把 OSS 密钥写入仓库内的 `config/task/config.*.yaml`**——那些文件会进入发布包。

## 回滚

```bash
sudo -u rsz-deploy ln -sfn /opt/rsz/task/releases/<旧提交SHA> /opt/rsz/task/releases/current
sudo systemctl restart rsz-task-test   # 生产改为 rsz-task-prod
curl --fail http://127.0.0.1:18003/v1/health
```

## 本地上传模式（provider=local）

当 `upload.provider` 设为 `local` 时，文件写入服务器本地目录（默认 `/opt/rsz/task/resource/uploads`），对象键按「服务名/用途」分层，格式为 `task/<usageType>/<uuid><扩展名>`，例如 `task/avatar/550e8400-e29b-41d4-a716-446655440000.jpg`。返回值是 `upload.local.urlPrefix + "/" + 对象键`。usageType 取值为 `avatar`、`task_photo`、`reward`。需要在 Nginx 增加静态映射，让该 URL 能访问到文件：

```nginx
location /uploads/ {
    alias /opt/rsz/task/resource/uploads/;
    add_header Cache-Control "no-cache, max-age=0, must-revalidate" always;
}
```

**本地开发环境无需配置 Nginx**：`config/task/config.dev.yaml` 已设为 `provider: local`、`urlPrefix: http://localhost:8003/uploads`。服务启动时会自动从 `urlPrefix` 解析出 `/uploads`，把 `upload.local.dir` 挂载为静态目录，上传后返回的 URL 可直接在浏览器打开且无需鉴权（静态路径不构成 `/v1/` API）。生产环境若由 Nginx 提供静态访问，服务端的自动挂载同样生效；若不想让 Go 服务承载图片流量，Nginx 配置会优先命中。

注意：

- `alias` 末尾的 `/` 不能省略，且 `urlPrefix` 的路径部分要与 `location` 一致。
- systemd 单元以 `rsz-task` 用户运行，需确保 `/opt/rsz/task/resource/uploads` 目录属主为 `rsz-task` 且可写；该目录位于发布目录 `releases/` 之外，发布切换 `current` 软链接不会丢失文件。
- 多实例须挂载相同的上传目录并使用一致的绝对路径，清理任务可能由任一实例领取。
- 从 local 切换到 OSS 时保留原本地存储配置和挂载，保证能够清理仍存放在本地的图片。

## 账号图片清理

上线前先执行 `manifest/sql/task/000029_task_image_cleanup.sql` 迁移。切换期间先停用旧实例的账号注销入口，避免旧逻辑在新流程接管前移除上传登记。新版本的头像清空、替换、`DELETE /v1/account` 和 Google 网页注销会在同一个数据库事务中登记清理。接口成功表示业务变更及清理登记已经提交。后台每 15 秒领取任务，有有效共享引用的图片延后检查，存储异常会重试。

如果图片经过阿里云 CDN，在私有配置中填写每个真实的 CDN 访问前缀。其路径应直接对应同一图片源的 `<对象键>`，例如下方配置会清理 `https://images.example.com/uploads/task/avatar/<UUID>.png` 及该地址的查询参数变体。RAM 用户还需具备 `cdn:RefreshObjectCaches` 和 `cdn:DescribeRefreshTasks` 权限。后台确认刷新完成后才标记图片清理完成。

```yaml
upload:
  cleanup:
    cdnURLPrefixes:
      - "https://images.example.com/uploads"
```

历史图片需要先用上传日志、存储侧记录或历史备份核实文件和账号归属。对于确认应删且没有其他使用方的图片，可直接删除 OSS 目标对象及历史版本或本地文件，并清理 CDN 后复测旧 URL。若需要纳入后台重试，可在经核验的登记行补录 `storage_provider`、`storage_location` 和 `object_key`，设为 `cleanup_status=2` 并填入当前 Unix 秒作为 `cleanup_after`。`storage_location` 使用 OSS 桶的原生 HTTPS 源站地址或本地上传目录的绝对路径。登记行已被旧版本移除时，可按同一核验流程补录对应文件及原上传账号，或逐个在存储侧删除。第三方图片由原提供方控制。

## 每日上传次数限制

配置项在 `features` 段：`uploadLimitEnabled`（默认 true）、`maxUploadsPerUserPerDay`（默认 100，UTC 自然日）。如需调整，在服务器私有配置中修改，无需改代码。

## 数据库定时备份

每天 **UTC 01:00** 备份 `rslytics_task` 库，输出 `rslytics_task_<UTC时间戳>.sql.gz` 到 `/var/backups/rslytics-task/`，自动删除超过 7 天的备份。脚本用 `date -u` 计算日期并按文件名中的 UTC 时间戳判断保留期，不受服务器本地时区影响。

**首次部署**（在部署服务器上执行）：

```bash
# 安装脚本（放在 releases 之外，避免发布切换丢失）
sudo install -d -o root -g rsz-task -m 0750 /opt/rsz/task/scripts
sudo install -o root -g rsz-task -m 0750 \
  manifest/deploy/task/backup-db.sh /opt/rsz/task/scripts/backup-db.sh

# 备份目录仅 rsz-task 可写
sudo install -d -o rsz-task -g rsz-task -m 0750 /var/backups/rslytics-task

# 安装 systemd 单元并启用定时器
sudo install -o root -g root -m 0644 \
  manifest/deploy/task/rsz-task-backup.service \
  /etc/systemd/system/rsz-task-backup.service
sudo install -o root -g root -m 0644 \
  manifest/deploy/task/rsz-task-backup.timer \
  /etc/systemd/system/rsz-task-backup.timer
sudo systemctl daemon-reload
sudo systemctl enable --now rsz-task-backup.timer
```

脚本从 `/etc/rsz/task/config.prod.yaml` 的 `database.default.link` 解析用户名/密码/地址，密码不会写入仓库或命令行。也可用环境变量 `DB_USER` / `DB_PASSWORD` / `DB_HOST` / `DB_PORT` / `DB_NAME` 覆盖；`BACKUP_DIR`、`RETENTION_DAYS`、`CONFIG_FILE` 同样支持覆盖（见 service 文件）。

**验证**：

```bash
systemctl list-timers rsz-task-backup.timer          # 查看下次触发时间（UTC 01:00）
sudo -u rsz-task /opt/rsz/task/scripts/backup-db.sh   # 手动跑一次
ls -lh /var/backups/rslytics-task/                    # 确认生成 .sql.gz
journalctl -u rsz-task-backup.service -n 50           # 查看备份/清理日志
```

**恢复**：

```bash
gunzip -c /var/backups/rslytics-task/rslytics_task_<UTC时间戳>.sql.gz \
  | mysql -u <用户> -p rslytics_task
```

**用 crontab 替代 systemd timer**（如果服务器没有 systemd）：

```cron
# /etc/crontab 或 crontab -e；CRON_TZ 让调度按 UTC 触发
CRON_TZ=UTC
0 1 * * * rsz-task /opt/rsz/task/scripts/backup-db.sh >> /var/log/rsz-task-backup.log 2>&1
```

> 注意：脚本依赖 GNU `date`（`-d` 参数），在 Alibaba Cloud Linux 等发行版上可用；macOS 自带的 BSD `date` 不支持，本机直接运行会因计算保留期而报错，但部署到 Linux 服务器无此问题。
