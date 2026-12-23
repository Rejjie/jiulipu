# 就离谱（jiulipu）

选一个数字档位，摇一串数字，点「就离谱」，得到一段必须以这串数字为主角的荒诞小故事。

- 前端 `apps/web`：Vite + React + TypeScript + Tailwind
- 后端 `apps/api`：Go 1.23 + Gin + GORM + MySQL 8 + Redis 7，`net/http` 流式调用 DeepSeek（`stream=true`），SSE 回推前端
- 规格文档 `docs/`：产品边界、接口契约、提示词规格、数据库结构

## 目录结构

```
jiulipu/
├── apps/
│   ├── api/              # Go 后端（尚未搭建）
│   └── web/              # React 前端（尚未搭建）
├── docs/
│   ├── SPEC.md           # 产品规格：边界、交互、三档数字、L1–L3、限额
│   ├── API_CONTRACT.md   # 接口契约：6 个端点与 SSE 事件、错误码
│   ├── PROMPT_SPEC.md    # 提示词规格：约束、档位与等级指令、few-shot、拼接规则
│   └── SCHEMA.sql        # 建表语句：devices、generations、daily_usage
├── .env.example          # 环境变量样例
├── AGENT-PROMPT.md       # 编码 Agent 工作规则
└── README.md
```

## 环境变量

| 变量 | 必填 | 说明 |
| --- | --- | --- |
| `DEEPSEEK_API_KEY` | 生产必填 | 仅后端持有；留空时使用 mock provider |
| `MYSQL_DSN` | 是 | MySQL 连接串，MySQL 是唯一真相源 |
| `REDIS_URL` | 是 | Redis 连接串，仅用于配额预占、限流、生成锁、quota 短缓存 |
| `DAILY_LIMIT` | 否 | 每设备每日免费次数，默认 5 |
| `CORS_ORIGIN` | 是 | 允许的前端来源，逗号分隔 |

复制样例文件后填写：`cp .env.example .env`。

## 本地启动

待后续阶段补齐（当前仅有骨架与规格文档，无可运行代码）。

## 阶段进度

| 阶段 | 内容 | 状态 |
| --- | --- | --- |
| 0 | 仓库骨架与四份规格文档 | 已完成 |
| 1 | 后端骨架：配置、DB/Redis 连接、`/health` | 待开始 |
| 2 | 配额：`/api/quota`、预占与失败回滚 | 待开始 |
| 3 | 提示词拼装与 DeepSeek 流式生成、SSE | 待开始 |
| 4 | 历史与分享：`/api/history`、`/api/story/:id`、`/api/share` | 待开始 |
| 5 | 前端首页：三档数字生成、摇号交互、流式故事渲染 | 待开始 |
| 6 | 联调、E2E 验收、限额与失败不扣次数验证 | 待开始 |

## 文档

- 产品口径以 [docs/SPEC.md](docs/SPEC.md) 为唯一准绳
- 前后端联调以 [docs/API_CONTRACT.md](docs/API_CONTRACT.md) 为准
- 提示词与验收阈值见 [docs/PROMPT_SPEC.md](docs/PROMPT_SPEC.md)
- 表结构见 [docs/SCHEMA.sql](docs/SCHEMA.sql)
