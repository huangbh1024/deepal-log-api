# deepal-log-api

`deepal-log`（智行能耗）App 的后端 API 服务。接口契约来自 `deepal-log` 仓库的
`docs/api-contract.md`，本仓库按契约逐接口实现。

- 语言：Go 1.27（用 mise 安装）
- 存储：MySQL 9.7（用 mise 安装，本地配置见 `mise.toml` / `my.ini`）
- 依赖：仅 `net/http` 标准库路由 + `github.com/go-sql-driver/mysql`

## 快速开始

```powershell
# 1. 安装工具链（Go + MySQL）
mise install

# 2. 启动本地 MySQL（数据目录在用户目录，脚本在 scripts/ 下）
#    已有计划任务时直接： schtasks /Run /TN MySQL-mise
#    或手工前台启动： mysqld --defaults-file=D:\Codes\deepal-log-api\my.ini
#    （重新注册计划任务的脚本会读取环境变量 DEEPAL_MYSQL_ROOT_PASSWORD）

# 2.5 本机 MySQL root 有口令时，用环境变量传入 DSN（口令不要写进仓库）
$env:DEEPAL_DSN = 'root:你的口令@tcp(127.0.0.1:3306)/deepal_log?charset=utf8mb4'

# 3. 启动 API 服务（默认 :8080）
go run ./cmd/server

# 4. 探活
curl http://127.0.0.1:8080/healthz
```

首次启动会自动：创建数据库 `deepal_log` → 执行 `internal/store/migrations/*.sql` →
在空库里写入一套演示数据（数值与客户端 mock 仓库一致）。库里已有数据时不会重复写入。

### 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `DEEPAL_ADDR` | `:8080` | HTTP 监听地址 |
| `DEEPAL_DSN` | `root@tcp(127.0.0.1:3306)/deepal_log?charset=utf8mb4` | MySQL DSN；`parseTime`/`loc=UTC`/`multiStatements` 由程序统一设置，无需手写。本地 root 有口令时用环境变量覆盖，例如 `root:你的口令@tcp(127.0.0.1:3306)/deepal_log?charset=utf8mb4` |
| `DEEPAL_AUTO_SEED` | `true` | 启动时是否在空库写入演示数据 |
| `DEEPAL_INGEST_KEY` | 空 | deepal-lsp 上报车况接口（`POST /api/vehicle/condition`）的共享密钥，请求头 `X-Deepal-Log-Key` 要与之相等；留空 = 不开放上报（返回 503）。值要和 deepal-lsp 的 `Const.CONDITION_API_KEY` 一致 |
| `DEEPAL_AMAP_KEY` | 空 | 高德 Web 服务 key；车况快照带经纬度时异步逆地理编码并更新 `vehicles.location`（如「厦门市湖里区」）；留空 = 关闭 |
| `DEEPAL_VDP_POLL_INTERVAL` | `10m` | 服务端**直连 VDP(MQTT) 轮询**实时车况的间隔（Go duration，如 `10m`）；`0` = 关闭轮询。只有库里已有凭据（`POST /api/vehicle/credentials`）时才会真的去连 |
| `DEEPAL_LOG_LEVEL` | `info` | `debug` / `info` / `warn` / `error` |

## Docker 部署

仓库自带 `Dockerfile` 与 `docker-compose.yml`，一条命令即可拉起 `api` + `mysql` 两个容器
（MySQL 只在 compose 内部网络可达，不映射宿主机端口）。

```bash
# 1. 准备环境变量（.env 已被 .gitignore 忽略，不要提交）
cp .env.example .env
# 编辑 .env：DEEPAL_MYSQL_ROOT_PASSWORD 换成随机串（openssl rand -hex 16），DEEPAL_API_PORT 默认 18080

# 2. 构建并启动（首次启动自动建库 → 迁移 → 写入演示数据）
docker compose up -d --build

# 3. 查看状态与日志
docker compose ps
docker compose logs -f api

# 4. 探活
curl http://127.0.0.1:18080/healthz
```

- 数据持久化在命名卷 `deepal-log-api_mysql-data`；`docker compose down` 不会删数据，加 `-v` 才会清空。
- 容器时区固定 `Asia/Shanghai`，保证「今天 / 昨天」分组与界面显示一致。
- 升级：`git pull && docker compose up -d --build`。

## 接口一览

| # | 方法与路径 | 说明 | 契约状态 |
| --- | --- | --- | --- |
| 1 | `GET /api/energy/overview` | 首页「智行能耗」 | 已实现 |
| 2 | `GET /api/bills/overview?month=YYYY-MM` | 账单页（`month` 缺省当月） | 已实现 |
| 3 | `GET /api/stats/overview` | 统计页（一次返回 4 个周期） | 已实现 |
| 4 | `GET /api/profile/overview` | 「我的」页 | 已实现 |
| 5 | `POST /api/records` | 「记一笔」保存 | 已实现 |
| 6 | `POST /api/ocr/receipt` | 记一笔弹层「选图识别」 | 已实现（见下方说明） |
| 7 | `PATCH /api/profile/preferences` | 我的页三个开关 | 已实现 |
| 8 | `GET /api/notifications` | 顶栏未读铃铛 | 待确认项 · 提案实现 |
| 9 | `GET /api/vehicles` | 首页「切换车辆」 | 待确认项 · 提案实现 |
| 10 | `GET /api/records?page=&size=&month=&category=` | 「全部记录」分页 | 待确认项 · 提案实现 |
| 11 | `POST /api/vehicle/condition` | deepal-lsp 上报实时车况（写 `vehicle_conditions` + 更新 `vehicles`） | 附加（模块 → 服务端） |
| 12 | `GET /api/vehicle/condition` | 最近一次上报的车况快照 | 附加 |
| 13 | `POST /api/vehicle/credentials` | 上传 VDP 直连凭据（`vcsToken` / `carId` / `tboxDeviceId` / `deviceId`） | 附加（模块 → 服务端） |
| — | `GET /healthz` | 存活探针（会 ping 数据库） | 附加 |

### 通用约定

- 金额：整数「分」，字段以 `Cents` 结尾；百分比 0~100；时间：UTC，ISO-8601（如 `2026-12-27T02:25:00Z`）。
- 枚举：固定英文 code（与客户端 `domain` 模型一致），中文文案由客户端映射。
- 错误：非 2xx 统一 `{ "code": "…", "message": "…" }`，`message` 可直接展示。
  目前 code 有 `invalid_request`(400)、`unauthorized`(401)、`not_found`(404)、`method_not_allowed`(405)、
  `payload_too_large`(413)、`unsupported_media_type`(415)、`service_unavailable`(503)、`internal_error`(500)。

### 1. `GET /api/energy/overview`

首页整屏数据。数据来源：`vehicles`、`records`（当月开销/趋势/最近记录）、`driving_daily`（今日/当月里程电耗）、
`notifications`（未读数）。

- `trendPeriods` 按**滚动窗口**汇总：7 天 / 30 天 / 近 6 个月 / 近 1 年；`savedVsPreviousCents` = 上一个同长度周期总额 − 当前周期总额（负数表示比上期多花）。
- `expenses.items` 固定 6 项、顺序固定，`totalCents == sum(items) == cost.monthCostCents`。
- `recentRecords` 取最近 3 条 `charge` / `parking` 流水（`RecentRecord.kind` 只定义了 supercharge/charging/parking 三种语义）。
- `cost.costPerKmCents = round(当月花费 / 当月里程)`；`electricityCostPerKmCents = round(当月充电花费 / 当月里程)`；
  `monthOverMonthPercent = (当月花费 − 上月花费) / 上月花费 × 100`。

### 2. `GET /api/bills/overview?month=YYYY-MM`

返回当月**全量**明细（筛选计数、分组小计、日均支出由客户端计算）。

- `month` 缺省为当月；格式非法返回 400。
- `summary.categories` 固定 3 项：`充电补能`（charge）、`维保检测`（maintenance）、`停车/高速`（parking+toll+carWash+other）。
- 当月分组：`今天 · M月D日` / `昨天 · M月D日` / `本月更早记录`；其它月份按自然日分组（标题 `M月D日`）。

### 3. `GET /api/stats/overview`

一次返回 `week` / `month` / `halfYear` / `year` 四个快照（顺序即周期切换条顺序），切周期不需要再发请求。
每个快照包含主卡分数、7 根每日电耗柱、4 项能耗拆解、3 项补能结构（含 `savedCents`）。

### 4. `GET /api/profile/overview`

车主名片、标定、预算（`spentCents` 取当月流水合计）、电价档位、偏好开关、管理项（静态文案）与应用信息。

### 5. `POST /api/records`

```json
{"type": "charge", "station": "南山科技园超充站", "kwh": 54.2, "costCents": 6840}
```

- 校验与客户端 `validateRecordInput` 一致：`costCents > 0`；`type=charge` 还要求 `kwh > 0`；非充电类型 `kwh` 必须为 0。
- 可选扩展字段（契约备注里提到、落库需要）：`unitPriceCentsPerKwh`、`odometerKm`、`occurredAt`（RFC3339，缺省当前时间）。
- 成功返回 `201` + `{"id":"15","type":"charge","station":"…","kwh":54.2,"costCents":6840,"occurredAt":"…","createdAt":"…"}`。
- 写入后四个 overview 立即反映新流水；若 `odometerKm` 大于当前车辆总里程会同步更新。

### 6. `POST /api/ocr/receipt`

`multipart/form-data`，字段名 `file`，上限 10 MB，仅接受 JPG / PNG / WEBP / HEIC。
返回契约里的 `OcrReceiptSample` 结构（`title` / `summary` / `station` / `kwhText` / `costText` / `unitPriceText` / `confidencePercent`）。

> 目前没有接入真实 OCR 引擎：`internal/ocr.DemoRecognizer` 校验完文件后，按文件内容哈希**确定性**地返回
> 客户端 mock 里的三张示例票据之一（同一张图永远同一结果）。接入真实服务时替换 `ocr.Recognizer` 实现即可。

### 7. `PATCH /api/profile/preferences`

入参为三个开关的任意子集（`autoValleyRecognition` / `highPriceAlert` / `ocrAutoClassify`），返回最新 `preferences`。
空对象或非布尔值返回 400。管理列表里的「OCR 票据自动归类」也走同一个开关。

### 8~10. 契约「待确认」项的提案实现

契约第 8 节只给了入口与建议路径，下面是本次落地时的设计（字段可再调整）：

- `GET /api/notifications` → `{ "unreadCount": 12, "items": [{ "id", "title", "body", "kind", "occurredAt", "read" }] }`
- `GET /api/vehicles` → `{ "activeVehicleId": "1", "vehicles": [{ "id", "name", "modelName", "plate", "powertrain", "online", "active" }] }`
- `GET /api/records` → `{ "items": [{ "id", "type", "category", "kind", "title", "station", "meta", "amountCents", "kwh", "occurredAt", "badge?", "note?" }], "page": 1, "size": 20, "total": 136 }`
  - 查询参数：`page`（≥1，默认 1）、`size`（1~100，默认 20）、`month`（YYYY-MM，可选）、`category`（`charge` / `parking` / `maintenance` / `other`，可选）。

### 11~12. 实时车况上报（deepal-lsp 模块 → 服务端）

`deepal-lsp`（LSPosed 模块）从深蓝 App 的 MQTT(VDP) 里解出 `car_condition` 后 POST 过来，
不需要客户端（Flutter）参与 —— 服务端把最新值写回 `vehicles`，所以 `GET /api/energy/overview`
的 `vehicle.batteryPercent / rangeKm / updatedAt` 直接变成真实车况。

- `POST /api/vehicle/condition`，请求头 `X-Deepal-Log-Key: <DEEPAL_INGEST_KEY>`
- 请求体：`{ "soc": 80, "rangeKm": 360, "odometerKm": 5330.3, "carStatus": 2, "lat": 24.63, "lng": 118.03, "capturedAt": "2026-12-28 21:53:40", "raw": { …car_condition 原样 184 个字段… } }`
  - `capturedAt` 是车上时间（北京时间 `YYYY-MM-DD HH:MM:SS`，也接受 RFC3339），缺省用服务端当前时间
  - `raw` 原样存 `vehicle_conditions.raw_json`
- 响应：`200` + 保存后的快照 `{ soc, rangeKm, odometerKm, carStatus, lat, lng, capturedAt, receivedAt }`
- 去重：`(vehicle_id, captured_at)` 唯一，重复上报同一 `capturedAt` 只更新不新增
- `vehicles.updated_at` 只会前进：旧快照不会把新数据盖回去
- `GET /api/vehicle/condition` → 最近一次快照（没有则 404）

**App 要展示、而 `car_condition` 里也有的字段**（服务端从 `raw` 里抠，lsp 上报和 vdp 轮询两条入口都会填）：

| App（`/api/energy/overview`） | `car_condition` 字段 | 落库（`vehicles` / `vehicle_conditions`） |
| --- | --- | --- |
| `vehicle.batteryPercent` | `soc` | `battery_percent` |
| `vehicle.rangeKm` | `remainedPowerMile` | `range_km` |
| `vehicle.updatedAt` | `latestDate` | `updated_at` |
| `quickMetrics.tirePressureBar` | `lfTyrePressure` / `rfTyrePressure` / `lrTyrePressure` / `rrTyrePressure` 的平均，kPa → bar（两位小数） | `tire_pressure_bar`（两表都有） |
| `vehicle.maintenanceDaysLeft` | `leaveMaintainDay` | `maintenance_days_left`（两表都有） |
| `vehicle.maintenanceKmLeft` | `maintainMileageRemaind` | `maintenance_km_left`（两表都有） |
| `quickMetrics.nextMaintenanceKm` | `maintainMileageRemaind` | `next_maintenance_km`（`vehicles`） |
| `profile.owner.totalKm` | `totalOdometer` | `odometer_km` |

- 车机没给（缺字段或值为 0）的胎压 / 保养字段**不覆盖** `vehicles` 里的旧值（`IF(? > 0, ?, col)`），
  `vehicle_conditions` 里照实记 0。⚠️ 实测这台车的 `leaveMaintainDay` / `maintainMileageRemaind` 一直是 0，
  所以 overview 上的保养数字仍是种子值，等车机给了非 0 值会自动写进来。
- `car_condition` 里没有的 App 字段不接：`online`、`modeLabel`、`location` 文本（只有 `lat`/`lng`）、
  `todayDistanceKm`、`todayConsumptionKwhPer100Km` / `averageConsumptionKwhPer100Km`、`chargesThisMonth`。
- `GET /api/vehicle/condition` 的响应包含 `tirePressureBar` / `maintenanceDaysLeft` / `maintenanceKmLeft`。

### 13. 服务端直连 VDP(MQTT) 轮询（深蓝 App 被杀时也能拿车况）

`internal/vdp` 用 4 个凭据自己去连车厂 broker（就是 PC 探测脚本的 Go 版）：
`getConnConf` → `getAuthTokenByUserId` → TLS MQTT 3.1.1 → `loginout` 拿 `secretKey`
→ `events/down` + `properties/get/req`（AES-CBC + gzip）→ `properties/get/res` → 解 `car_condition` → 写 `vehicle_conditions`（`source='vdp'`）。

- **凭据从哪来**：`deepal-lsp` 导出的 `creds.json` 直接 POST 过来即可（多余字段忽略）：
  `curl -X POST http://<host>/api/vehicle/credentials -H "X-Deepal-Log-Key: <DEEPAL_INGEST_KEY>" -H "Content-Type: application/json" --data-binary @creds.json`
  （只取 `vcsToken` / `carId` / `tboxDeviceId` / `deviceId`，存 `vehicle_credentials` 表）
- **什么时候拉**：启动 5 秒后一次，之后每 `DEEPAL_VDP_POLL_INTERVAL`（默认 10 分钟）一次；`DEEPAL_VDP_POLL_INTERVAL=0` 关掉。
- **让位**：看最新一行车况的 `source` 和 `received_at`（该行**最后一次**被写入的时间，重复写同一个 `captured_at` 也会刷新）：`source='lsp'` 且 `received_at` 在 2 个周期内 → 这一轮跳过 ——
  **一个账号只允许一条 MQTT 连接**，服务端连上会顶掉手机深蓝 App 的连接（App 几秒后自己重连）。
- ⚠️ `vcsToken` 会过期：过期后轮询日志会出现 `getConnConf 没返回 MQTT 连接信息（vcsToken 过期？）`，
  重新在手机上登录深蓝 App，再 `POST /api/vehicle/credentials` 一次就行。

### 14. 车辆位置逆地理编码（高德，可选）

在高德开放平台创建应用并添加「Web服务」类型的 Key 后，把 Key 配到 `DEEPAL_AMAP_KEY`；
服务端在带 `lat` / `lng` 的车况快照成为最新快照后，异步调用高德 Web 服务逆地理编码，
把 `vehicles.location` 更新为「城市 + 区县」（如「厦门市湖里区」），
`GET /api/energy/overview` 的 `vehicle.location` 随即反映新位置。

- 只在快照真正更新 `vehicles` 时触发：旧快照、重复快照不会把位置回退；服务启动时会用库里最新快照补拉一次。
- 同一约 1km 网格（0.01°）24 小时内只请求一次高德；逆地理编码失败不影响车况入库，只记日志。
- `DEEPAL_AMAP_KEY` 留空则完全关闭。高德使用 GCJ-02 坐标系，若车端坐标不是 GCJ-02，需要先确认或转换。

## 数据模型

迁移脚本在 `internal/store/migrations/0001_init.sql`（MySQL，utf8mb4，`DATETIME` 一律存 UTC）：

| 表 | 用途 |
| --- | --- |
| `vehicles` | 车辆档案与状态、标定参数、参考电耗、胎压、总里程、月预算 |
| `owner_profiles` | 车主称呼、连续记录天数、累计省钱/减碳 |
| `electricity_rates` | 谷电 / 平峰电价档位 |
| `preferences` | 我的页三个偏好开关（可被 PATCH 修改） |
| `records` | 账单/花销流水：能源总览开销、账单明细、趋势、最近记录、预算已用的唯一事实来源 |
| `driving_daily` | 每日里程与百公里电耗：今日里程/电耗、当月里程、平均电耗 |
| `stats_snapshots` + `stats_daily_points` / `stats_splits` / `stats_charging_items` | 统计页 4 个周期的聚合快照 |
| `notifications` | 未读提醒（未读数 = `read_at IS NULL` 的行数） |
| `vehicle_conditions` | 实时车况快照（`soc` / `range_km` / `odometer_km` / `car_status` / `lat` / `lng` / `captured_at` / `raw_json` / `source`（`lsp` 或 `vdp`） / `received_at`（最后一次写入时间）），由 `POST /api/vehicle/condition` 写入，`(vehicle_id, captured_at)` 唯一 |
| `vehicle_credentials` | 服务端直连 VDP(MQTT) 的 4 个凭据（`vcs_token` / `car_id` / `tbox_device_id` / `device_id`），`POST /api/vehicle/credentials` 写入 |
| `schema_migrations` | 迁移记录 |

`records` 表同时保存客户端需要的展示字段（`title` / `meta` / `note` / `detail` / `badge`）：契约里这些是拼好的中文文案，
服务端按契约原样返回，写接口（`POST /api/records`）会自动拼好。

## 演示数据（seed）

`internal/store/seed.go` 在空库首次启动时写入，日期**相对启动当天**生成，因此「今天 / 昨天」分组在任何一天首次启动都正确：

- 车辆「苍蝇一号」、车主「陈先生」、12 条未读提醒、122 条历史月度汇总流水 + 当月 14 条明细流水。
- 当月 14 笔合计 89600 分（充电 25600 / 保养 28000 / 停车 14800 / 过路费 11200 / 洗车 7000 / 其他 3000），
  与 mock 的账单汇总、开销构成完全一致；`driving_daily` 当月 2140 km、百公里 13.8 kWh。
- 过去 23 个月的总流水金额按 mock 的趋势数字反推，使 7 天 21800、30 天 89600、近半年 524000、近 1 年 1048000
  以及环比 −8.2% 在首次启动当天成立。
- 说明：契约 mock 里 `sixMonths.savedVsPreviousCents = 42000` 与其它数字数学上互相矛盾（半年总额 + 同比反推的去年同期
  与一年总额对不上），本实现以「自洽」为准：`savedVsPreviousCents` 一律由流水真实计算。

## 测试

```powershell
go test ./...                                  # 单测；MySQL 集成测试自动跳过
$env:DEEPAL_TEST_DSN='root:你的口令@tcp(127.0.0.1:3306)/deepal_log_test?charset=utf8mb4'
go test ./...                                  # 连本地 MySQL 跑集成测试（会重建 deepal_log_test 库）
```

CI（`.github/workflows/ci.yml`）在 GitHub 上起一个 MySQL 8.4 服务，跑 gofmt / vet / build / test。

## 目录结构

```
cmd/server/           入口：加载配置 → 连库/迁移/种子 → 启动 HTTP 服务（优雅停机）
internal/config/      环境变量配置
internal/httpapi/     路由分发、统一 JSON 错误体、中间件（恢复/访问日志/CORS）、全部 handler
internal/store/       MySQL 访问：连接/迁移/种子 + 各接口的聚合查询
internal/model/       与契约一一对应的 JSON 结构、枚举 code、入参校验
internal/format/      金额/电量/时间等展示文案格式化
internal/ocr/         Recognizer 接口 + DemoRecognizer（mock 示例票据）
internal/store/migrations/  SQL 迁移
scripts/, my.ini, mise.toml  本地 MySQL 启动脚本与配置
```

## 后续可做

- 鉴权（契约里还是「待定」；401 由客户端统一处理）。
- 通知已读接口、`GET /api/profile` 档案 PATCH、备份触发等契约里列出的其它待确认入口。
- 真实 OCR 引擎接入（替换 `ocr.Recognizer`）。
- 把「今天 / 昨天」等中文文案改为 `DateTime` + 枚举下发（契约「待确认 / 风险」第 1 条），需要客户端同步改造。
- 多车辆支持（目前 `vehicles` 取 id 最小的一辆为当前车辆）。
