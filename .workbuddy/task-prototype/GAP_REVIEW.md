# 原型图 × 后端实现 差异核对清单（待过目）

> 对照 121 张蓝湖原型图与当前 task 服务实现。仅整理，未改代码。
> 分类：**A 缺失接口** / **B 字段已存但无逻辑** / **C 缺字段** / **D 纯前端或订阅侧** / **E 待确认**

---

## 一、A 类：原型有界面，后端缺接口（重要）

| # | 原型界面 | 缺失的接口 | 说明 | 优先级 |
|---|---|---|---|---|
| A1 | `083_切换群组`、`032_管理员个人资料`、`092_成员个人资料` | 更新圈子、删除圈子、移除成员/管理员 | ✅ **已实现**：5个接口（更新/解散/退出圈子、更新/移除成员），权限矩阵端到端验证通过 | 已完成 |
| A2 | `104_清空资料`、`111_设置` | 账号注销 / 清空全部资料 | ✅ **已实现**：DELETE /v1/account，软删账号+解散owner圈子+移除成员关系+撤销会话+清绑定 | 已完成 |
| A3 | `068_邀请码加入` 等 | `POST /v1/invitations/{inviteCode}/join` | ✅ **已修复**：实现 JoinInvitation，路由已注册，端到端验证通过（加入成功/重复无效/幂等） | 已完成 |
| A4 | `028/027_添加成员` | 更新成员资料（改名/头像/虚拟形象/性别） | 成员资料页有姓名输入框和虚拟形象入口，后端只有添加 | 中 |
| A5 | `064_拍照完成`、`015_上传奖励照片`、`020_自定义奖励图标` | 文件上传接口 | ✅ **已实现**：客户端直传 OSS + POST /v1/files/register 登记方案，基础校验+归属校验，完成后返回真实URL | 已完成 |
| A6 | `048_增加星星`、`049_星星详情-历史` | 星星流水时间筛选 | 界面有 "All time" 下拉，后端 LedgerList 只有 changeType，无 startDate/endDate | 中 |
| A7 | `012_兑换历史详情` | 兑换总数统计 | 界面有 "Total Exchanges 24"，后端 ExchangeListOutput 只有 list，无 total | 低 |
| A8 | `005_数据对比` | 按小时对比数据 | 对比页有两张图（按天曲线 + 按小时曲线），后端 CompareAnalytics 只返回 daily，无 hourly | 中 |

---

## 二、B 类：字段存了，但没有任何业务逻辑（重要）

| # | 字段 | 原型依据 | 现状 | 说明 |
|---|---|---|---|---|
| B1 | `penaltyStars` 星星惩罚 | `059_新增惩罚`："在当天规定的时间内未完成，将获得惩罚星星" | ✅ **已实现**：cron 每分钟扫描超时未完成任务，原子扣惩罚星并写流水 | 已完成 |
| B2 | `timeLimit` 时间限制 | `078_时间限制`：设置当天某个时间点（如12:00） | ✅ **已实现**：time_limit_time(HH:mm) 仅作展示；超时判断用 deadline_at 秒级时间戳；超时任务禁止完成 | 已完成 |
| B3 | `reminderConfig` 提醒 | `051_自定义提醒`、`052_没有设置时间限制的提醒`：None/当天/提前1天/3天/1周/自定义时间 | 只存库，没有发通知/推送 | 需确认是客户端本地提醒还是服务端推送 |
| B4 | `repeatConfig` 自定义重复 | `056_自定义重复`：按星期多选（Tue/Wed/Fri） | 存 JSON 字符串，展开 occurrence 时是否解析 weekday 多选？需确认 JSON 结构约定 | 待确认 |

---

## 三、C 类：原型有字段，后端 DTO 缺

| # | 字段 | 原型依据 | 说明 |
|---|---|---|---|
| C1 | 奖励 `description` | `020_自定义奖励`：Description (optional) | ✅ 已补齐：DB字段+DTO+创建/列表读写 |
| C2 | 成员/管理员 `gender` | `027_角色形象`：男/女切换决定虚拟形象 | ✅ 已补齐：DB字段+DTO+创建/更新/列表读写 |
| C3 | 任务"结束重复-按次数" | `054_按次数结束`：End by count = 2 Times | ✅ 已补齐：repeat_end_count 字段 + expandTaskDates 按次数截断 |
| C4 | 任务"星星惩罚开关" | `059_新增惩罚`：绿色开关控制惩罚是否启用 | ✅ 已补齐：penalty_enabled 字段 + cron 据此跳过 |
| C5 | 通知类型细分 | `071_通知`：任务即将过期、重置任务、添加新任务、添加新奖励、兑换奖励 | ✅ 已搭框架：7类通知常量+通用通知函数+5类触发（task_added/reward_added/task_completed/reward_exchange/task_due_soon）；task_reset/task_reset_by_manager 依赖"重置任务"功能(E类待确认)未触发 |

---

## 四、D 类：纯前端 / 订阅侧（后端大概率不用做）

- 引导页、选身份 Online Mode（`001`）、主题切换（`088`）、语言切换（`118`）——客户端本地设置（language/theme 已存后端）
- FAQ / Contact Us / Rate us / About us（`003`、`002`、`121`）——静态内容
- 虚拟形象 3D 展示、表情键盘（`016`、`020`、`058`）——客户端
- 预设奖励列表（`103`）——可客户端静态，或后端提供模板接口（待确认）
- 订阅 Trial Premium / $9.99/week（`067`、`072`、`073`、`090`、`097`、`107`）——Apple/Google IAP，之前已确认后端不实现订阅逻辑
- ✅ 已定：后端不做订阅/IAP；免费版配额做成配置开关(features.quotaEnabled 默认false)，开启后按 maxCirclesPerUser/maxMembersPerCircle 校验；默认关闭不阻断现有用户

---

## 五、E 类：待确认的细节

| # | 问题 | 原型依据 |
|---|---|---|
| E1 | 任务卡片小图标（重复/提醒/照片/评价）是否要在列表接口返回对应状态字段？ | `063_点击过去的任务` | ✅ 已补：hasRepeat/hasReminder/hasPhoto/hasNotes 四字段 |
| E2 | "重置任务"是什么操作？把已完成的任务恢复为待完成？会退还星星吗？ | `071_通知`、`091` | ✅ 语义已定+已实现：POST /v1/tasks/{occurrenceId}/reset（管理员将finished回pending、退还星星写task_reset流水、通知成员task_reset_by_manager；成员CancelTask通知管理员task_reset） |
| E3 | 任务详情接口是否存在？`080_点击任务列表` 点进去有详情弹窗，后端只有列表 | `080`、`063` | ✅ 已补：GET /v1/tasks/{taskId} 返回完整配置+memberIds |
| E4 | 成员界面（完成者视角）的"我的任务"列表是否只按 memberId 筛选？ | `044_成员界面` | ✅ 已确认：memberId筛选可用+跨圈子校验 |
| E5 | 数据页"非会员"锁定状态（006_数据-非会员）由客户端根据订阅状态判断，还是要后端返回权限？ | `006` | ✅ 已定：后端不做订阅，analytics 返回 premiumRequired 标记(配置驱动默认false) |

---

## 六、建议优先处理顺序

1. ~~A3 邀请码 join 接口~~ ✅ 已完成
2. ~~B1+B2 惩罚星与时间限制~~ ✅ 已完成
3. ~~A1 圈子/成员管理~~ ✅ 已完成
4. ~~A5 文件上传方案确认~~ ✅ 已完成
5. ~~A2 账号注销~~ ✅ 已完成
6. 其余 C/D/E 类按产品优先级排

---

## 七、时间字段统一改造（2026-12-01，与前端约定）

- **约定**：所有时间点字段以 **Unix 秒级时间戳** 落库；前端从接口拿到时间戳后按手机时区自行转换。日历日期 `due_date/start_date/end_date` 保留 `yyyy-MM-dd` 字符串（业务日期不转时间戳，避免跨日错乱）；`time_limit_time` (HH:mm) 仅作展示回显。
- **DB**：`000018` 把 51 个 DATETIME(3) 字段全改为 BIGINT 秒（历史数据按 UTC 用 STR_TO_DATE 转换）；`000019` 加 `task_definition.deadline_at`（绝对秒级截止点）。
- **cron**：惩罚与"即将过期"提醒改用 `deadline_at` 直接比较秒，去掉圈子时区依赖。
- **时区字段清理（同日）**：前端尚未对接，已彻底移除圈子 `timezone`（入参/出参/DB列/生成代码/10语言i18n及遗留死代码）；迁移 `000020` 删列。统计接口 `zoneId` 保留——按本地日历日/小时分桶仍需要时区上下文。
- **deleted_at 语义**：统一为 `BIGINT NOT NULL DEFAULT 0`，0=未删除、>0=已删除（软删写入秒）。代码全部统一为 `Where("deleted_at", 0)`（无 IS NULL/WhereNull 残留）；000018 migration 同步修正定义并在顶部加 NULL→0 预处理；kids 库独立保持 DATETIME NULL 不变。
- **踩坑**：① DATETIME→BIGINT 必须先 MODIFY 再 `UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(col AS CHAR),14),...))`，不能直接写回 DATETIME 列；② 迁移后 DAO 的 `DeletedAt` 从指针变 any，新记录写入 0，`g.deleted_at IS NULL` 的 JOIN 条件会过滤掉所有无标签任务 → 改为应用层批量补标签信息，去掉 tag JOIN；③ `created_at/updated_at` 原由 DB utc_timestamp() 自动填充，改 BIGINT 后必须应用层显式写 `utils.NowUnix()`；④ analytics/reward 的时间范围比较要把 time.Time 改 `.Unix()`。
- **验证**：全链路接口时间字段均 10 位秒（deadlineAt/createdAt/completedAt/dateAt/expiresAt）；历史数据迁移正确；惩罚 cron 用 deadline_at 正确扣星；DB 残留 DATETIME=0。

---

## 八、首页当前圈子接口（2026-12-01）

- 原型 096/066 首页需要"当前选中的圈子"，原后端只有 `PUT /circles/{circleId}/selection` 写入，没有读取接口。
- 新增 `GET /v1/circles/selection`，返回 `{circleId,name,role,memberId}`；未选择、圈子已解散、用户已非有效成员时返回 `circleId=0`，前端回退到 `/circles` 列表。
- 修复既有缺陷：`CreateCircle` 原本不写 selection，创建圈子后首页拿不到当前圈子；已在创建事务内补 `saveCircleSelectionTx`，与邀请码加入行为一致。
- 首页其余元素均有现成接口（/circles、/members、/stars/balance、/tasks、/tags、/analytics、/notifications、/settings），无 /home 聚合接口。

---

## 九、时间戳入参校验（2026-12-01）

- 全部时间戳入参只有 `deadlineAt`（创建/更新任务）。原仅 `v:"min:0"`，毫秒13位会被当成遥远未来存入。
- DTO 改为 `v:"between:0,9999999999#deadlineAt must be Unix seconds"`；业务层 `validateTaskTimeLimit` 用 `utils.IsUnixSeconds` 二次防御，返回 `code:51` 中文提示。0 允许（all_day 无截止）。
- 验证：秒级成功、毫秒13位拒绝、负数拒绝、0 成功、custom 缺 deadlineAt 拒绝、更新传毫秒拒绝。10 语言各 148 key。

---

## 十、日期入参格式统一（2026-12-01）

- 约定：时间点字段用 Unix 秒级时间戳（已校验），日期字段用 `yyyy-MM-dd` 字符串。
- 盘点发现 8 个 Req 的日期字段（from/to/baseDate/date/startDate/endDate）无任何格式校验，TaskList/ExchangeList 直接进 SQL 比较。
- GoFrame 内置 `date` 规则过宽松（2026/13/01、时间戳都通过），自定义 `date-ymd` 规则（v1/validators.go）：空值通过（可选字段），非空必须恰好10位且 time.Parse 合法。
- 已给 AnalyticsSummaryReq/CompletedTaskListReq/AnalyticsCompareReq/ExchangeListReq/TaskCreateReq/TaskUpdateReq/TaskListReq 全部日期字段加 `v:"date-ymd#date must be yyyy-MM-dd"`。
- 验证：合法日期+秒级成功；斜杠日期/时间戳日期/非法月份全部 code:51 中文提示；空日期可选通过。i18n 10 语言各 150 key。
