# 接口契约 · 就离谱（jiulipu）

版本：v1.0（MVP 冻结版）
Base URL：`http://localhost:19765`（本地）；所有业务接口前缀 `/api`。
字符编码：`UTF-8`；请求/响应体：`application/json`，流式接口为 `text/event-stream`。

本文件是前后端唯一联调依据。字段名、错误码、事件名一旦冻结，任一侧不得单方面改动。

---

## 0. 通用约定

### 0.1 请求头

| 头 | 必填 | 说明 |
| --- | --- | --- |
| `X-Device-Id` | 业务接口必填 |
| `Content-Type` | POST 必填 |
| `Accept` | 流式接口必填 |

- `X-Device-Id` 缺失或格式非法（非 UUID v4）→ `400 INVALID_DEVICE_ID`
- 后端以 `X-Device-Id` 建立/更新 `devices` 记录，不接收请求体中的设备身份字段

### 0.2 响应包装（非流式接口统一）

成功：

```json
{ "code": "OK", "message": "ok", "data": {} }
```

失败：

```json
{ "code": "RATE_LIMITED", "message": "请求太频繁了，歇一会儿再试", "data": null }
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

## 2. POST /api/story/stream

生成故事，SSE 流式返回。

**请求头**：`X-Device-Id`、`Accept: text/event-stream`

**请求体**

```json
{
  "digits": [23, 7, 40, 88, 99, 12, 52, 1, 66, 30],
  "totalShakes": 6
}
```

| 字段 | 类型 | 必填 | 校验 |
| --- | --- | --- | --- |
| `digits` | int[] | 是 | 长度 7–12；取值 0–9999；同一个值最多出现 2 次 |
| `totalShakes` | int | 是 | 本次摇号次数，累加到设备快照 |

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
data: {"storyId":"aB3dK9mQ2xY7","digitCount":10}

event: delta
data: {"text":"那天 233 号楼的"}

event: delta
data: {"text":"电梯在 7 点整"}

event: done
data: {"storyId":"aB3dK9mQ2xY7","coverage":1,"chars":228,"createdAt":"2026-12-24T10:00:12+08:00","story":"那天 23 号楼的电梯在 7 点整……","segments":[{"type":"text","text":"那天 "},{"type":"num","text":"23"},{"type":"text","text":" 号楼的电梯在 "},{"type":"num","text":"7"},{"type":"text","text":" 点整……"}]}
```

**SSE 事件（失败）**

```
event: error
data: {"code":"UPSTREAM_ERROR","message":"生成服务暂时不可用，请重试"}
```

- 流开始前即失败（参数非法/并发锁冲突）：**不建立 SSE 流**，直接返回对应 HTTP 状态码与 JSON 包装体
- 流建立后失败：发送 `event: error` 后关闭连接

**字段说明**

| 事件 | 字段 | 说明 |
| --- | --- | --- |
| `meta` | `storyId` |
| `meta` | `digitCount` |
| `delta` | `text` |
| `done` | `coverage` |
| `done` | `chars` |
| `done` | `story` |
| `done` | `segments` |
| `error` | `code` |

- 正文格式：模型返回 JSON 信封（`beats`/`meme_used`），`beats` 条数必须等于下发的句表行数（一行一条），每条 1–2 个占位符 `※`（全篇合计等于数字个数），数字由服务端按顺序注入，正文里不出现任何数字；90–320 字、4–14 句，不得解释或升华。后端强校验，任一条不满足直接返回 `CONTENT_INVALID`，不做修补、不做重试。

**客户端断开**：后端检测到连接断开须主动取消上游请求，不写成功记录。

---

## 3. GET /api/history

当前设备的历史生成记录，按记录倒序游标分页，并附带累计统计。

**请求头**：`X-Device-Id`

**查询参数**

| 参数 | 类型 | 默认 | 说明 |
| --- | --- | --- | --- |
| `deviceKey` | string | 空 |
| `cursor` | string | 空 |
| `limit` | int | 20 |

**响应 200**

```json
{
  "code": "OK",
  "message": "ok",
  "data": {
    "items": [
      {
        "storyId": "aB3dK9mQ2xY7abcdefghij",
        "digitCount": 10,
        "digits": [23, 7, 40, 88, 99, 12, 52, 1, 66, 30],
        "excerpt": "那天 23 号楼的电梯在 7 点整……",
        "chars": 612,
        "createdAt": "2026-12-24T10:00:12+08:00"
      }
    ],
    "nextCursor": "MTIz",
    "stats": {
      "totalShakes": 6,
      "totalGenerations": 3,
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
- `stats.topDigit`：该设备全部成功记录中展开后出现次数最多的数字，次数降序、数值升序取第一条；无记录为 `null`
- 无记录时 `items` 为空数组、`nextCursor` 为 `null`，不返回错误

### 3.1 GET /api/history/trend

全站每日摇号与成功生成次数，按东八区自然日聚合，日期连续、无数据补零。
当前为全站口径，不按设备过滤，因此不需要设备标识。

**查询参数**

| 参数 | 类型 | 默认 | 说明 |
| --- | --- | --- | --- |
| `days` | int | 30 | 回溯天数（含今天），上限 90，非法值按默认 |

**响应 200**

```json
{
  "code": "OK",
  "message": "ok",
  "data": {
    "days": 7,
    "points": [
      { "date": "2026-12-23", "shakes": 0, "generations": 0 },
      { "date": "2026-12-24", "shakes": 3, "generations": 1 }
    ]
  }
}
```

- `points` 按日期升序且连续，长度等于 `days`
- `shakes` / `generations` 为全站当日合计；统计日由服务端按 `Asia/Shanghai` 计算，不依赖 MySQL 时区
- 数据来源 `device_daily_stats`，仅在成功生成事务内累加：失败生成与只摇不生成都不计入

---

## 4. GET /api/story/:id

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
    "digits": [23, 7, 40, 88, 99, 12, 52, 1, 66, 30],
    "story": "那天 23 号楼的电梯在 7 点整……",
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

## 5. 分享

分享图由前端用 html-to-image 生成，服务端不渲染图片、不存储图片；`shareId` 直接复用故事 ID（`generations.public_id`），不额外建表。

### 6.1 POST /api/share

生成分享文案与站内链接。只读，不产生新记录。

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
    "title": "就离谱 · 数字瞎编机",
    "text": "摇出一串数字，得到一段「数字瞎编机」的故事：那天 233 号楼的电梯……",
    "url": "/#/s/aB3dK9mQ2xY7abcdefghij"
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
    "digitCount": 10,
    "digits": [23, 7, 40, 88, 99, 12, 52, 1, 66, 30],
    "story": "那天 23 号楼的电梯在 7 点整……",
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

## 6. 错误码表

| code | HTTP | 含义 |
| --- | --- | --- |
| `OK` | 200 | 成功 |
| `INVALID_DEVICE_ID` | 400 | 设备 ID 缺失或非 UUID v4 |
| `DIGITS_INVALID` | 400 | 数字个数不在 7–12、取值不在 0–9999 或类型不合法 |
| `DIGITS_DUPLICATED` | 400 | 同一个数字出现超过 2 次 |
| `RATE_LIMITED` | 429 | 请求过于频繁（IP/设备维度） |
| `GENERATION_IN_PROGRESS` | 409 | 该设备已有生成中的请求 |
| `STORY_NOT_FOUND` | 404 | 故事不存在 |
| `STORY_FORBIDDEN` | 403 | 故事不属于当前设备 |
| `INVALID_CURSOR` | 400 | 历史分页游标非法 |
| `INVALID_REQUEST` | 400 | 请求体缺失或格式非法 |
| `UPSTREAM_ERROR` | 502 | DeepSeek 调用失败/超时/限流 |
| `STREAM_ABORTED` | 499 | 客户端断开或上游流截断 |
| `CONTENT_INVALID` | 502 | 占位符数量与输入数字个数不符、出现阿拉伯数字、字数或句数越界、含解释升华 |
| `INTERNAL_ERROR` | 500 | 后端内部错误/落库失败 |

- 流式接口在流建立后不再使用 HTTP 状态码表达业务失败，统一用 `event: error`
- MVP 阶段不限制生成次数，`QUOTA_EXCEEDED` 与 `/api/quota` 已移除

---

## 7. 幂等与重试约定

- 生成接口非幂等，但同一设备串行：并发请求返回 `409 GENERATION_IN_PROGRESS`
- 客户端仅在收到 `error` 或网络中断时展示「重试」，重试使用同一 `digits`
- 服务端对 `X-Request-Id`（若前端提供）仅做日志串联，不做请求去重
- 生成锁 TTL 必须大于最大生成时长，超时自动释放，避免设备被永久锁死

---

## 8. 埋点上报

### 8.1 POST /api/events

记录前端埋点，只写日志、不落库。无需 `X-Device-Id`（`sendBeacon` 不便携带自定义头），按 IP 限流。

**请求体**

```json
{ "event": "shake" }
```

| 字段 | 类型 | 必填 | 校验 |
| --- | --- | --- | --- |
| `event` | string | 是 |

**响应 200**

```json
{ "code": "OK", "message": "ok", "data": {} }
```

- 事件名不在白名单或请求体非法 → `400 INVALID_REQUEST`
- 以下事件由后端自行记录，前端不要重复上报：`generate_success`、`generate_failed`、`history_view`
