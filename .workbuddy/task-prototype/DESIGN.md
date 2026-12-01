# task 微服务设计说明

## 定位

task 是全新独立应用「任务积分」的专属微服务，与 admin、kids 平级，完全隔离：

- 端口：8003
- 数据库：rslytics_task（独立账号、独立业务数据）
- 启动：`go run ./cmd/task -e dev`
- 响应格式：统一 `code/message/data` 信封（不沿用 kids 的 Clearwave v1 契约信封）
- 鉴权：JWT（task 自己的 auth.jwt.secret）+ 会话表双重校验

## 领域划分

| 领域 | 核心表 | 职责 |
|---|---|---|
| 账号与鉴权 | task_account、task_account_binding、task_identity_session | 游客/Google/Apple/邀请码登录，JWT 会话 |
| 圈子与成员 | task_circle、task_circle_member、task_circle_selection、task_invitation | 群组创建、成员角色、邀请码、当前圈子 |
| 任务 | task_tag、task_definition、task_assignment、task_occurrence、task_completion、task_cancellation | 任务定义、成员分配、按重复规则展开实例、完成/取消 |
| 星星 | task_star_balance、task_star_ledger | 追加式账本 + 余额投影，手工增减 |
| 奖励 | task_reward_definition、task_reward_assignment、task_reward_exchange | 奖励配置、兑换、兑现状态流转 |
| 通知与设置 | task_notification、task_user_setting | 通知、主题/语言/每周起始日 |
| 幂等 | task_request_deduplication | 写操作去重 |

## 关键设计决策

1. 采用「定义-分配-实例」三层任务模型：task_definition 存静态配置，task_assignment 存成员分配，task_occurrence 存按日期展开的实例，完成/取消作为审计事实单独建表。
2. 星星余额与流水分离：task_star_ledger 是事实来源，task_star_balance 是带版本号的余额投影，所有变动在事务里同时写流水和更新余额。
3. 奖励兑换状态机：pending -> redeemed / cancelled，兑换时校验余额、重复周期与冷却期，扣减星星写流水在事务内完成。
4. 所有表统一 task_ 前缀，DAO 由 `gf gen dao -c hack/config.yaml` 生成，业务注释全部中文。
5. 数据边界：task 服务不访问 rslytics_kids / rslytics_admin，不 import 其他应用 logic。

## API 路由清单

公开：`GET /v1/health`、`POST /v1/task/users/login`

需 JWT：

| 领域 | 路由 |
|---|---|
| 圈子 | GET/POST /v1/circles、PUT /v1/circles/{circleId}/selection |
| 成员 | GET/POST /v1/circles/{circleId}/members |
| 邀请码 | GET /v1/invitations/{inviteCode}/preview、POST /v1/invitations/{inviteCode}/join |
| 任务 | POST/PUT/GET /v1/tasks、POST /v1/tasks/{occurrenceId}/complete、POST /v1/tasks/{occurrenceId}/cancel |
| 星星 | GET /v1/stars/balance、GET /v1/stars/ledger、POST /v1/stars/adjust、GET /v1/stars/ranking |
| 奖励 | POST/GET /v1/rewards、POST /v1/rewards/{rewardId}/redeem、GET /v1/rewards/exchanges、PUT /v1/rewards/exchanges/{exchangeId}/status |
| 通知 | GET /v1/notifications、POST /v1/notifications/{id}/read |
| 设置 | GET/PUT /v1/settings |
| 数据 | GET /v1/analytics/summary、GET /v1/analytics/tasks/completed、GET /v1/analytics/compare |

## 当前实现状态

- 已完成：目录骨架、三套环境配置、21 张表的 migration、DAO/DO/Entity 生成、全部 API DTO、service 接口、controller 路由、鉴权中间件、server 组装。
- 订阅/付费：由 Apple/Google 订阅侧处理，task 服务不实现任何订阅逻辑。
- 已实现全部 29 个业务方法：
  - 登录：游客（同设备复用）、Google/Apple（identityToken 服务端验签）、邀请码（加入圈子并设为当前圈子），签发带 jti 的 JWT 并写入会话表。
  - 圈子：创建（事务同时建 owner 成员）、列表（含角色）、选择（校验成员身份）。
  - 成员与邀请码：成员列表、添加成员（管理员权限）、生成邀请码（6 位，72 小时有效）、预览邀请码。
  - 任务：创建（按 day/week/month/year/custom 规则展开 occurrence，最多 90 天）、更新（重建分配）、列表（多维筛选）、完成（事务写完成+加星）、取消（事务写取消+回滚星星）。
  - 星星：余额查询、流水列表、手工调整（事务写流水+更新余额）、排行榜。
  - 奖励：创建（含成员分配）、列表（可筛选成员）、兑换（校验余额与冷却期、事务扣星并给管理员发通知）、兑换历史、兑现状态处理（撤销时回滚星星）。
  - 通知：列表、标记已读（仅接收人可操作）。
  - 设置：查询（含默认值）、更新（首次自动创建）。
  - 数据统计：任务/星星统计汇总（weekly/monthly/custom，按天+按小时分桶）、已完成任务明细、成员数据对比（Tasks/Star 两种指标）。
- 验证：`go build ./...` 与 `go test ./...` 全部通过；端到端实测覆盖所有 29 个方法的核心链路，含星星加减回滚、奖励兑换与撤销、通知生成、设置读写、统计与成员对比。
- 专属中间件：`TaskJWT`（校验 JWT 签名 + 会话表）、`TaskResponse`（task 独立 code/message/data 信封，不复用 kids 的 response.Middleware，因其跳过所有 /v1/ 契约路由）。中间件顺序为 `Ctx → I18n → TaskResponse → TaskJWT`，响应中间件放在鉴权之前，保证鉴权失败也能输出统一错误信封。
- 多语言：已接入公共 i18n 体系，共 10 种语言：`zh-CN`、`zh-TW`、`en`、`ja`、`ko`、`fr`、`de`、`es`、`pt`、`it`（订阅/付费由 Apple/Google 处理，后端不涉及）。每种语言三套词条文件 `common.yaml`、`validation.yaml`、`task.yaml`，各 109 个 key，已校验 key 完全一致且可被 gjson 解析。
  - 请求头 `Language`（兼容 `Accept-Language`）切换响应 message；`Language: system` 表示跟随系统，回退到 `Accept-Language` 解析（如 `zh-HK → zh-TW`、`ja-JP → ja`）。
  - 写入数据库的星星流水标题、通知标题/内容按当前请求语言翻译后落库。
  - 用户设置 `language` 字段用 `v:"in:...,system"` 校验，支持保存 `system` 偏好。

## 时间与时区处理（全球上架）

- **存储**：所有 DATETIME 字段统一以 UTC 存储、精度 DATETIME(3) 毫秒；数据库默认值用 `DEFAULT (UTC_TIMESTAMP(3))`（MySQL 9.x 表达式默认值），避免依赖服务器时区；连接串 `loc=UTC`。DATE 字段（due_date/start_date/end_date）是业务日历日期，无时区语义保持原样。
- **对外**：所有时间戳字段统一为 Unix 毫秒（`createdAtMs`/`completedAtMs`/`exchangedAtMs`/`expiresAtMs`），客户端按本地时区渲染。`utils.ParseDBTimeMs` 统一转换。
- **统计**：三个 analytics 接口支持 `zoneId`（如 `Asia/Shanghai`、`America/Los_Angeles`，缺省 UTC），按用户时区解析日历日边界和按天/按小时分桶；bucket 带 `dateMs` UTC 毫秒锚点。
- **迁移**：000013_task_utc_datetime.sql 用 CONVERT_TZ 将历史 +08:00 墙上时间归一化为 UTC。
- 验证：数据库 created_at 与 UTC_TIMESTAMP 一致；毫秒时间戳对应正确绝对时间点；同一完成记录在上海时区落在 11:00 桶、洛杉矶时区查 11-29 落在 19:00 桶，双向正确。

## 并发安全与压测（50 万用户目标）

- 压测工具：`hack/loadtest`（go build -o /tmp/loadtest ./hack/loadtest），4 个场景：同设备登录、并发完成同一任务、并发兑换奖励、多用户混合负载。
- 压测发现并修复的 3 个数据问题：
  1. **星星余额丢失更新**：changeStarBalance 原为 read-modify-write，20 并发兑换全成功、流水 -400 但余额仅 -20。改为原子 SQL：`INSERT ... ON DUPLICATE KEY` 初始化 + `UPDATE ... SET balance=balance+? WHERE balance+?>=minBalance` + 事务内读回；流水 balance_after 用真实余额。
  2. **兑换超扣**：余额校验从"先读后判"改为原子条件更新（minBalance=0），20 并发只 5 次成功、余额恰为 0。
  3. **并发游客登录重复账号**：20 同设备登录创建了 10 个账号。000014 migration 加条件唯一索引 `uk_guest_device ((CASE WHEN account_type='guest' THEN device_id ELSE NULL END))`，loginGuest 捕获 1062 后重试读取。
  - 另修：CancelTask 加 CAS（Where status=completed + RowsAffected），防并发重复取消重复扣星。
- 配置：task 三环境连接串加 `maxOpen:100 / maxIdle:30`，关闭 SQL debug。解决 300 并发下 MySQL 连接打满导致的事务 BEGIN 失败（code:52）。
- 压测结果（修复后）：100 并发全场景数据一致性零异常；兑换恰好 5 次成功余额 0；完成恰好 1 次成功；100 用户混合负载 300 请求全成功、每成员余额精确 15；吞吐 1300-2400 req/s，P99 < 200ms。

## 枚举文档（前端联调）

- 新增公开接口 `GET /v1/enums`（无需登录），返回 14 个分组、60 项枚举，每项含 value/meaning/description。
- 分组：loginType、accountType、role、taskStatus、changeType、exchangeStatus、repeatRule、timeLimit、theme、weekStart、language、analyticsMetric、analyticsRange、zoneId。
- 枚举值统一引用 consts / v1 包常量构造，避免与业务校验脱节。
- Swagger 页面顶部加联调提示条，引导前端先看 /v1/enums；各请求字段的 `v:"in:..."` 校验由 GoFrame 自动生成 OpenAPI enum（19 个字段带 enum 数组）。

## 手工调整星星契约变更

- `POST /v1/stars/adjust` 新增必传 `direction` 字段（plus/minus），`amount` 改为只传正数（1~10000），不再用正负号表示增减；旧负数传法不兼容（用户明确要求）。
- logic 中 minus 时取负值，并用 `changeStarBalanceWithFloor(minBalance=0)` 防超扣。
- 枚举文档新增 adjustDirection 分组；swagger 中 StarAdjustReq.direction 自动生成 enum=['plus','minus']。
- 压测工具中两处 adjust 调用同步加 direction:plus。

## 标签接口

- 新增 4 个接口（按 circleId 隔离，要求当前用户是圈子成员）：GET /v1/tags?circleId=、POST /v1/tags、PUT /v1/tags/{id}、DELETE /v1/tags/{id}。
- 操作 task_tag 表；删除为软删除（status=0 + deleted_at），且若仍有任务引用 tag_id 则拒绝删除（tag is in use）。
- 任务列表 GET /v1/tasks 增加 tagId/tagName/tagColor/tagIcon，通过 LEFT JOIN task_tag 一次查出，避免 N+1。
- 新增 3 条错误文案多语言（tag name is required / tag not found / tag is in use），10 语言各 113 key。

## 圈子列表筛选与分组

- GET /v1/circles 新增可选 role 查询参数（owner/administrator/member/managed，managed=owner+administrator）。
- 输出新增 managed（我管理的）与 joined（我加入的普通成员）分组；保留 list 字段兼容旧前端。
- 枚举文档新增 circleListRole 分组。
- **发现的既有缺口**：InvitationJoinReq（POST /v1/invitations/{inviteCode}/join）DTO 已定义，但 controller 与 logic 都没有实现，路由未注册（api.json 中无此路径），实际调用返回 404。用户加入别人圈子的链路不通，待补。
- 验证：`go build ./...` 与 `go test ./...` 全部通过；端到端实测 游客登录→同设备复用→创建圈子→列表→选择 全链路成功；非成员选择他人圈子被拒绝；无令牌访问被拦截。

## 原型资料

- 画板原始数据：`boards.json`（124 张画板，含名称与坐标）
- 设计稿图片：`images/`（121 张 750x1624 PNG）
