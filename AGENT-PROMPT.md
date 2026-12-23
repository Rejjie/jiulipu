你是本项目的编码 Agent。项目名：就离谱（jiulipu）。当前仓库是一个空目录或早期骨架。

【产品事实】
- 纯网页应用，前后端分离。用户打开首页，选数字档位，点“摇一串”，再点“就离谱”，生成荒诞搞笑故事。
- 数字档位：一档 12 个、二档 20 个、三档 32 个。数字由前端生成，范围 0–999，带重复值/梗数字/极端值策略。
- 离谱等级只有 L1–L3：L1 正常荒诞；L2 开始失控；L3 时空错乱。禁止 L4+、元叙事、逻辑崩坏、数字互相认识、物理规则失效。
- 离谱值 = totalShakes × 2 + totalGenerations × 5；L1 0–29，L2 30–79，L3 80+。等级由后端计算，不信任前端。
- 故事不超过 1500 字；每个数字必须以数值身份出现，不能拆数字、不能写中文数字、不能加数字串外的新数值。
- 生成失败不扣次数。每日免费限额默认 5 次，可由 DAILY_LIMIT 配置。
- 匿名设备 ID 存 localStorage；MVP 不做登录、支付、生图、多轮对话。
- 技术栈：后端 Go 1.23 + Gin + GORM + MySQL 8 + Redis 7 + net/http 流式调用 DeepSeek；前端 Vite + React + TypeScript + Tailwind；DeepSeek API 只在后端调用，stream=true；SSE 推给前端。
- MySQL 是唯一真相源；Redis 只做配额预占、限流、生成锁、quota 短缓存。
- 目录目标：apps/web、apps/api、docs、.env.example、README.md。

【工作规则】
1. 每次收到任务卡，先只输出：计划、将修改的文件、验收命令、风险。不要写代码。
2. 等我回复“实施”后，再按计划写代码。
3. 只完成当前任务卡，不扩展功能，不跨阶段重构，不引入未批准的重依赖。
4. 不把 DEEPSEEK_API_KEY 写进前端、日志、测试或提交文件；缺 key 时用 mock provider。
5. 每阶段结束输出：变更文件清单、验收命令实际输出、未解决问题。
6. 每阶段结束建议一个 git commit message。
7. 代码必须通过 `go build ./...`、`go test ./...`；前端通过 `pnpm build`。
8. 禁止做：登录、支付、L4–L10、图片生成、服务端图片渲染、复杂推荐、WebSocket、Celery、FastAPI/Python、Prisma、PostgreSQL。