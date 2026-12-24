# 接口契约 · 就离谱（jiulipu）

版本：v1.0（MVP 冻结版）
Base URL：`http://localhost:3001`（本地）；所有业务接口前缀 `/api`。
字符编码：`UTF-8`；请求/响应体：`application/json`，流式接口为 `text/event-stream`。

本文件是前后端唯一联调依据。字段名、错误码、事件名一旦冻结，任一侧不得单方面改动。

---

## 0. 通用约定

### 0.1 请求头

| 头 | 必填 | 说明 |
| --- | --- | --- |
| `X-Device-Id` | 业务接口必填 | 匿名设备 ID（UUID v4，前端生成并存 localStorage） |
| `Content-Type` | POST 必填 | `application/json` |
| `Accept` | 流式接口必填 | `text/event-stream` |

- `X-Device-Id` 缺失或格式非法（非 UUID v4）→ `400 INVALID_DEVICE_ID`
- 后端以 `X-Device-Id` 建立/更新 `devices` 记录，不接收请求体中的设备身份字段

### 0.2 响应包装（非流式接口统一）

成功：

```json
{ "code": "OK", "message": "ok", "data": {} }
```

失败：

```json
{ "code": "QUOTA_EXCEEDED", "message": "今日免费次数已用完，明天再来", "data": null }
```

- `code`：机器可读错误码，见第 7 节
- `message`：面向用户的中文提示，前端可直接展示，禁止出现技术黑话
- `data`：成功时承载业务数据，失败时为 `null`

### 0.3 跨域

- 允许来源取自 `CORS_ORIGIN`（逗号分隔白名单），不支持通配 `*`
- 允许方法：`GET, POST, OPTIONS`
- 允许头：`Content-Type, X-Device-Id`
- 暴露头：`X-Request-Id`
- 预检 `OPTIONS` 返回 `204`

### 0.4 时间与分页

- 时间统一 RFC3339（`2026-12-24T10:00:00+08:00`）
- 计数日按 `Asia/Shanghai` 自然日划分
- 历史列表使用游标分页：`cursor` 为上一页返回的不透明字符串，空表示第一页；`limit` 默认 20，最大 50

### 0.5 限流

- 所有 `/api` 接口按「IP + 设备」双维度固定窗口限流，窗口 60 秒，阈值取 `RATE_LIMIT_PER_MINUTE`（默认 60）
- 任一维度超限返回 `429 RATE_LIMITED`，响应头带 `Retry-After: 60`
- `/health` 不参与限流
- Redis 不可用时限流放行，不阻塞业务

---

## 1. GET /health

存活探针。无需 `X-Device-Id`。

**响应 200**

```json
{
  "code": "OK",
  "message": "ok",
  "data": {
    "status": "ok",
    "mysql": "ok",
    "redis": "ok",
    "provider": "mock",
    "version": "0.1.0",
    "time": "2026-12-24T10:00:00+08:00"
  }
}
```

- `mysql` / `redis`：`ok` | `down`
- `provider`：`deepseek`（配置了 `DEEPSEEK_API_KEY`）| `mock`（未配置，走本地模拟流）
- 依赖不可用时仍返回 200，但对应字段为 `down`，`status` 为 `degraded`（仅用于观测，不做业务降级）

---

## 2. GET /api/quota

查询当前设备今日剩余次数。

**请求头**：`X-Device-Id`

**响应 200**

```json
{
  "code": "OK",
  "message": "ok",
  "data": {
    "date": "2026-12-24",
    "limit": 5,
    "used": 2,
    "remaining": 3,
    "reserved": 0
  }
}
```

- `used`：MySQL `daily_usage` 中当日已成功次数（真相源）
- `reserved`：Redis 当前有效预占数（用于说明"正在生成中"的占用）
- `remaining = max(limit - used - reserved, 0)`
- 读路径允许使用 Redis 短缓存（TTL ≤ 5s），写路径必须回源 MySQL

---

## 3. POST /api/story/stream

生成故事，SSE 流式返回。这是唯一消耗配额的接口。

**请求头**：`X-Device-Id`、`Accept: text/event-stream`

**请求体**

```json
{
  "tier": 1,
  "digits": [233, 7, 404, 88, 999, 12, 520, 0, 666, 301, 42, 888],
  "totalShakes": 6,
  "totalGenerations": 3
}
```

| 字段 | 类型 | 必填 | 校验 |
| --- | --- | --- | --- |
| `tier` | int | 是 | 只能是 1/2/3 |
| `digits` | int[] | 是 | 元素为 0–999 整数；长度必须等于档位对应数量（12/20/32） |
| `totalShakes` | int | 是 | ≥1；仅作参考，后端以自身累计值为准 |
| `totalGenerations` | int | 是 | ≥0；仅作参考，后端以 MySQL 为准 |

> 兼容别名：`deviceKey`（`X-Device-Id` 缺失时回落）、`numbers`（`digits` 别名）、`shakeCount`（`totalShakes` 别名）。`format` 为保留字段，当前不改变响应结构。

**响应头（成功建立流）**

```
Content-Type: text/event-stream; charset=utf-8
Cache-Control: no-cache
Connection: keep-alive
X-Accel-Buffering: no
```

**SSE 事件序列（正常）**

1. `meta` — 首个事件，回传后端裁决结果
2. `delta` — 0..N 个，增量文本
3. `done` — 终止事件，携带完整结果与落库 ID

```
event: meta
data: {"storyId":"aB3dK9mQ2xY7","level":2,"levelName":"开始失控","absurdValue":42,"tier":1,"digitCount":12,"remaining":2}

event: delta
data: {"text":"那天 233 号楼的"}

event: delta
data: {"text":"电梯在 7 点整"}

event: done
data: {"storyId":"aB3dK9mQ2xY7","level":2,"levelName":"开始失控","absurdValue":42,"coverage":1,"chars":612,"remaining":2,"createdAt":"2026-12-24T10:00:12+08:00","story":"那天 233 号楼的电梯在 7 点整……","segments":[{"type":"text","text":"那天 "},{"type":"num","text":"233"},{"type":"text","text":" 号楼的电梯在 "},{"type":"num","text":"7"},{"type":"text","text":" 点整……"}]}
```

**SSE 事件（失败）**

```
event: error
data: {"code":"UPSTREAM_ERROR","message":"生成服务暂时不可用，请重试","quotaRefunded":true}
```

- 流开始前即失败（额度不足/参数非法/并发锁冲突）：**不建立 SSE 流**，直接返回对应 HTTP 状态码与 JSON 包装体，不预占、不扣次
- 流建立后失败：发送 `event: error` 后关闭连接，`quotaRefunded: true` 表示已释放预占

**字段说明**

| 事件 | 字段 | 说明 |
| --- | --- | --- |
| `meta` | `storyId` | 对外故事 ID（`generations.public_id`），用于详情/分享 |
| `meta` | `level` / `levelName` | L1–L3 及中文名，后端计算 |
| `meta` | `absurdValue` | 后端计算的离谱值 |
| `meta` | `remaining` | 预占后的剩余次数 |
| `delta` | `text` | 增量文本片段，前端按序拼接 |
| `done` | `coverage` | 数字覆盖率（0–1），成功恒为 1 |
| `done` | `chars` | 故事字符数（≤1500） |
| `done` | `story` | 完整正文；前端以本字段覆盖 `delta` 拼接结果（重试成功时尤为必要） |
| `done` | `segments` | 正文按数字切分后的片段数组，`type` 为 `text` / `num` |
| `error` | `code` | 错误码，见第 7 节 |
| `error` | `quotaRefunded` | 是否已释放预占（恒为 true） |

- 正文格式：段数等于数字个数，每段包含对应数字与第一人称“我”，段间空行；后端强校验，任一条不满足按 `CONTENT_INVALID` 处理。

**客户端断开**：后端检测到连接断开须主动取消上游请求并释放预占，不写成功记录。

---

## 4. GET /api/history

当前设备的历史生成记录，按记录倒序游标分页，并附带累计统计。

**请求头**：`X-Device-Id`

**查询参数**

| 参数 | 类型 | 默认 | 说明 |
| --- | --- | --- | --- |
| `deviceKey` | string | 空 | 设备 ID；缺省时回落 `X-Device-Id` |
| `cursor` | string | 空 | 上一页返回的 `nextCursor`，空表示第一页 |
| `limit` | int | 20 | 每页条数，最大 50；非法值按 20 处理 |

**响应 200**

```json
{
  "code": "OK",
  "message": "ok",
  "data": {
    "items": [
      {
        "storyId": "aB3dK9mQ2xY7abcdefghij",
        "tier": 1,
        "digitCount": 12,
        "digits": [233, 7, 404, 88, 999, 12, 520, 0, 666, 301, 42, 888],
        "level": 2,
        "levelName": "开始失控",
        "absurdValue": 42,
        "excerpt": "那天 233 号楼的电梯在 7 点整……",
        "chars": 612,
        "createdAt": "2026-12-24T10:00:12+08:00"
      }
    ],
    "nextCursor": "MTIz",
    "stats": {
      "totalShakes": 6,
      "totalGenerations": 3,
      "maxLevel": 2,
      "topDigit": { "value": 233, "count": 7 }
    }
  }
}
```

- 仅返回成功记录（`status = success`）
- `excerpt`：正文前 60 字，不返回全文；`digits`：本次数字串，顺序即展示顺序
- `nextCursor`：不透明游标，没有更多数据时为 `null`；游标非法 → `400 INVALID_CURSOR`
- `stats.totalShakes`：`devices.total_shakes`（仅在成功生成时累加，只摇不生成不计入）
- `stats.totalGenerations`：该设备成功生成记录数
- `stats.maxLevel`：成功记录中的最高等级，无记录为 0
- `stats.topDigit`：该设备全部成功记录中展开后出现次数最多的数字，次数降序、数值升序取第一条；无记录为 `null`
- 无记录时 `items` 为空数组、`nextCursor` 为 `null`，不返回错误

---

## 5. GET /api/story/:id

按对外故事 ID 取完整故事。

**请求头**：`X-Device-Id`

**路径参数**：`id` = `generations.public_id`

**响应 200**

```json
{
  "code": "OK",
  "message": "ok",
  "data": {
    "storyId": "aB3dK9mQ2xY7",
    "tier": 1,
    "digits": [233, 7, 404, 88, 999, 12, 520, 0, 666, 301, 42, 888],
    "level": 2,
    "levelName": "开始失控",
    "absurdValue": 42,
    "story": "那天 233 号楼的电梯在 7 点整……",
    "chars": 612,
    "coverage": 1,
    "createdAt": "2026-12-24T10:00:12+08:00",
    "segments": [
      { "type": "text", "text": "那天 " },
      { "type": "num", "text": "233" },
      { "type": "text", "text": " 号楼的电梯在 7 点整……" }
    ]
  }
}
```

**错误**

| 场景 | HTTP | code |
| --- | --- | --- |
| ID 不存在 | 404 | `STORY_NOT_FOUND` |
| 存在但不属于该设备 | 403 | `STORY_FORBIDDEN` |

---

## 6. 分享

分享图由前端用 html-to-image 生成，服务端不渲染图片、不存储图片；`shareId` 直接复用故事 ID（`generations.public_id`），不额外建表。

### 6.1 POST /api/share

生成分享文案与站内链接。只读，不产生新记录、不消耗配额。

**请求头**：`X-Device-Id`

**请求体**

```json
{ "storyId": "aB3dK9mQ2xY7abcdefghij" }
```

**响应 200**

```json
{
  "code": "OK",
  "message": "ok",
  "data": {
    "shareId": "aB3dK9mQ2xY7abcdefghij",
    "storyId": "aB3dK9mQ2xY7abcdefghij",
    "title": "就离谱 · L2 开始失控",
    "text": "摇出 12 个数字，得到一段 L2「开始失控」的故事：那天 233 号楼的电梯……",
    "url": "/#/s/aB3dK9mQ2xY7abcdefghij",
    "absurdValue": 42
  }
}
```

- 同一 `storyId` 重复调用结果一致（幂等）
- 故事不存在 → `404 STORY_NOT_FOUND`；非本人设备 → `403 STORY_FORBIDDEN`；请求体缺失/非法 → `400 INVALID_REQUEST`
- `url` 为站内相对路径（hash 路由），前端自行拼上站点域名

### 6.2 GET /api/share/:shareId

公开读取分享数据，**不校验设备归属**：分享链接可被任何人打开。

**路径参数**：`shareId` = 故事 ID

**响应 200**

```json
{
  "code": "OK",
  "message": "ok",
  "data": {
    "shareId": "aB3dK9mQ2xY7abcdefghij",
    "storyId": "aB3dK9mQ2xY7abcdefghij",
    "tier": 1,
    "digitCount": 12,
    "digits": [233, 7, 404],
    "level": 2,
    "levelName": "开始失控",
    "absurdValue": 42,
    "story": "那天 233 号楼的电梯在 7 点整……",
    "chars": 612,
    "createdAt": "2026-12-24T10:00:12+08:00",
    "segments": [
      { "type": "text", "text": "那天 " },
      { "type": "num", "text": "233" },
      { "type": "text", "text": " 号楼的电梯在 7 点整……" }
    ]
  }
}
```

- 故事不存在 → `404 STORY_NOT_FOUND`
- 失败流水没有正文，对外一律按不存在处理

---

## 7. 错误码表

| code | HTTP | 含义 | 是否消耗配额 |
| --- | --- | --- | --- |
| `OK` | 200 | 成功 | — |
| `INVALID_DEVICE_ID` | 400 | 设备 ID 缺失或非 UUID v4 | 否 |
| `INVALID_TIER` | 400 | 档位不是 1/2/3 | 否 |
| `DIGITS_INVALID` | 400 | 数字数量/范围/类型不合法 | 否 |
| `QUOTA_EXCEEDED` | 429 | 今日免费次数已用完 | 否 |
| `RATE_LIMITED` | 429 | 请求过于频繁（IP/设备维度） | 否 |
| `GENERATION_IN_PROGRESS` | 409 | 该设备已有生成中的请求 | 否 |
| `STORY_NOT_FOUND` | 404 | 故事不存在 | 否 |
| `STORY_FORBIDDEN` | 403 | 故事不属于当前设备 | 否 |
| `INVALID_CURSOR` | 400 | 历史分页游标非法 | 否 |
| `INVALID_REQUEST` | 400 | 请求体缺失或格式非法 | 否 |
| `UPSTREAM_ERROR` | 502 | DeepSeek 调用失败/超时/限流 | 否（已释放预占） |
| `STREAM_ABORTED` | 499 | 客户端断开或上游流截断 | 否（已释放预占） |
| `CONTENT_INVALID` | 502 | 覆盖率不足、超长、含违规数值表达 | 否（已释放预占） |
| `INTERNAL_ERROR` | 500 | 后端内部错误/落库失败 | 否（已释放预占） |

- 流式接口在流建立后不再使用 HTTP 状态码表达业务失败，统一用 `event: error`
- 所有失败路径必须满足"失败不扣次数"：释放预占，不增加 `daily_usage.used_count`

---

## 8. 幂等与重试约定

- 生成接口非幂等，但同一设备串行：并发请求返回 `409 GENERATION_IN_PROGRESS`
- 客户端仅在收到 `error` 或网络中断时展示「重试」，重试使用同一 `digits` 与 `tier`
- 服务端对 `X-Request-Id`（若前端提供）仅做日志串联，不做请求去重
- 生成锁 TTL 必须大于最大生成时长，超时自动释放，避免设备被永久锁死

---

## 9. 埋点上报

### 9.1 POST /api/events

记录前端埋点，只写日志、不落库、不消耗配额。无需 `X-Device-Id`（`sendBeacon` 不便携带自定义头），按 IP 限流。

**请求体**

```json
{ "event": "shake", "tier": 1 }
```

| 字段 | 类型 | 必填 | 校验 |
| --- | --- | --- | --- |
| `event` | string | 是 | 仅允许 `shake`、`save_image` |
| `tier` | int | 否 | 1/2/3 |

**响应 200**

```json
{ "code": "OK", "message": "ok", "data": {} }
```

- 事件名不在白名单、`tier` 越界或请求体非法 → `400 INVALID_REQUEST`
- 以下事件由后端自行记录，前端不要重复上报：`generate_success`、`generate_failed`、`history_view`
