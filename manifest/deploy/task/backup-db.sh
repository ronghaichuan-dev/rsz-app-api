#!/usr/bin/env bash
# 备份 task 数据库（MySQL），文件名带 UTC 时间戳，仅保留最近 N 天备份。
#
# 凭证优先读取环境变量 DB_USER / DB_PASSWORD / DB_HOST / DB_PORT / DB_NAME；
# 未设置时从服务器私有配置 CONFIG_FILE 的 database.default.link 解析，
# 避免把数据库密码写进代码仓库。
#
# 依赖：mysqldump、gzip、flock、GNU date（Linux 服务器默认具备）。
set -Eeuo pipefail

CONFIG_FILE="${CONFIG_FILE:-/etc/rsz/task/config.prod.yaml}"
BACKUP_DIR="${BACKUP_DIR:-/var/backups/rslytics-task}"
RETENTION_DAYS="${RETENTION_DAYS:-7}"

log()  { printf '[%s] %s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')" "$*"; }
die()  { log "ERROR: $*"; exit 1; }

for cmd in mysqldump gzip flock date; do
    command -v "$cmd" >/dev/null 2>&1 || die "缺少依赖命令: $cmd"
done

mkdir -p "$BACKUP_DIR"

# 防止上一次备份未结束时被再次触发（systemd timer 与 crontab 共用同一把锁）
exec 9>"$BACKUP_DIR/.backup.lock"
flock -n 9 || die "已有备份任务在运行，本次退出"

# ---------- 解析数据库连接信息 ----------
if [[ -z "${DB_NAME:-}" || -z "${DB_USER:-}" || -z "${DB_PASSWORD:-}" ]]; then
    [[ -r "$CONFIG_FILE" ]] || die "无法读取配置文件: $CONFIG_FILE"
    link="$(grep -E '^[[:space:]]*link:' "$CONFIG_FILE" \
            | head -n 1 \
            | sed -E 's/^[[:space:]]*link:[[:space:]]*"?([^"]*)"?[[:space:]]*$/\1/')"
    [[ -n "$link" ]] || die "配置文件中未找到 database.default.link: $CONFIG_FILE"

    # 形如 mysql:task:password@tcp(127.0.0.1:3306)/rslytics_task?loc=UTC&parseTime=true
    # 正则存入变量，避免括号在 [[ =~ ]] 中被 shell 解析
    dsn_re='^mysql:([^:]+):(.*)@tcp\(([^)]+)\)/([^?]+)'
    if [[ "$link" =~ $dsn_re ]]; then
        DB_USER="${DB_USER:-${BASH_REMATCH[1]}}"
        DB_PASSWORD="${DB_PASSWORD:-${BASH_REMATCH[2]}}"
        host_port="${BASH_REMATCH[3]}"
        DB_NAME="${DB_NAME:-${BASH_REMATCH[4]}}"
        DB_HOST="${DB_HOST:-${host_port%%:*}}"
        DB_PORT="${DB_PORT:-${host_port##*:}}"
    else
        die "无法解析数据库 DSN: $link"
    fi
fi

DB_HOST="${DB_HOST:-127.0.0.1}"
DB_PORT="${DB_PORT:-3306}"

# ---------- 执行备份 ----------
stamp="$(date -u '+%Y%m%dT%H%M%SZ')"
final="$BACKUP_DIR/${DB_NAME}_${stamp}.sql.gz"
tmp="$BACKUP_DIR/.${DB_NAME}_${stamp}.sql.gz.tmp"

log "开始备份 ${DB_USER}@${DB_HOST}:${DB_PORT}/${DB_NAME} -> ${final}"

# 密码用 MYSQL_PWD 传递，避免出现在命令行与 ps 输出中
if ! MYSQL_PWD="$DB_PASSWORD" mysqldump \
        --host="$DB_HOST" \
        --port="$DB_PORT" \
        --user="$DB_USER" \
        --single-transaction \
        --quick \
        --routines \
        --triggers \
        --events \
        --default-character-set=utf8mb4 \
        "$DB_NAME" | gzip -c > "$tmp"; then
    rm -f "$tmp"
    die "mysqldump 备份失败"
fi

mv "$tmp" "$final"
chmod 600 "$final"
log "备份完成: $(basename "$final") ($(du -h "$final" | cut -f1))"

# ---------- 清理过期备份 ----------
# 按文件名中的 UTC 时间戳判断，不受服务器本地时区与文件 mtime 影响。
# 删除早于「当前 UTC 时间 - RETENTION_DAYS 天」的备份，即保留最近 N 天。
cutoff="$(date -u -d "-${RETENTION_DAYS} days" '+%Y%m%dT%H%M%SZ')"
removed=0
for f in "$BACKUP_DIR"/"${DB_NAME}"_*T*.sql.gz; do
    [[ -f "$f" ]] || continue
    base="$(basename "$f")"
    fstamp="${base##*_}"
    fstamp="${fstamp%.sql.gz}"
    if [[ -n "$fstamp" && "$fstamp" < "$cutoff" ]]; then
        rm -f "$f"
        removed=$((removed + 1))
        log "已删除过期备份: $base"
    fi
done
log "清理完成：删除 ${removed} 个文件，保留最近 ${RETENTION_DAYS} 天"
