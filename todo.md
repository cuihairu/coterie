# TODO

## 对抗审查发现(2026-12-03)

> 2026-12-03 外部对抗审查(只读,结论:需返工)。逐条带 file:line 证据;报告在旗舰 scratch `audit-reports/coterie.md`。本区 4 条已闭环(2026-12-03:P1 注释普查 5961b02 / P2-1 目录写面管理员化 beddfc5 / P3-1 usage 配额行锁 9b8cb05 / P3-2 例外清单 63e27d5)。

- [x] AUDIT-IRON [P1] 全局铁律①注释语言 FAIL:5 个文件,9 行中文/混排注释(2026-12-03 对抗审查,发现 ①)— 5961b02，全仓注释普查复扫 0 CJK 命中；go test ./internal/coterie ok + web tsc 0 错 / vitest 48/48 / vite build 绿

- [x] AUDIT-P2-1 [P2] 公开目录(provider/product)写面完全无属主/无角色控制 — beddfc5，写面挂 RequireAdmin(D26)：provider/product http 写路由改 requireAdmin、app 复用 audit 的 admin 中间件；测试全链改种子用户先提权(testsupport.PromoteAdmin)；非管理员 403 断言入 provider/http_test 与 smoke；api.md/design.md/README(中英)口径对齐设计 §5.4；go test ./... 26 包全绿 0 FAIL 0 SKIP + smoke 131 ok 全程 PASS（含管理员目录写面）

- [x] AUDIT-P3-1 [P3] usage 配额执行的加锁不对称 — 9b8cb05，enforceUsageLimit 先锁 member 行（FOR UPDATE，同 SeatForUpdate 模式）、enforceQuotaLimit 先锁 subscription 行并从锁行重读 policy；并发回归测试钉死「超限对写恰好一 201 一 409」（去锁复跑确认测试有牙），go test ./... 26 包全绿 0 FAIL 0 SKIP + golangci-lint 0 issues

- [x] AUDIT-P3-2 [P3] README 公开路由例外清单漏了两个 webhook 端点 — 63e27d5，README/README.zh 鉴权段落补上两个签名鉴权的渠道 webhook（`POST /api/v1/payments/webhooks/{method}`、`POST /api/v1/marketplace/webhooks/{method}`，唯一鉴权为渠道签名、不挂会话）；design.md §6.1「Public endpoints」中英两行同一清单同步补全（该表同漏，口径一致）

> 需求清单：一条一句。完成项保留一行证据（commit + 测试数）。
> 新账起始 2026-11-21（用户令「解封D24并另立新账」）；旧账封存于 docs/review/todo-ledger-archive-20261121.md。

## 待用户操作
- [ ] 【BLOCKED·需真实 Stripe 凭据 sk_test_*/whsec_*】D24 生产环境端到端支付验收：代码面已交付并勾行（见已交付区），凭据到位后做真实 PaymentIntent + webhook 签名握手验收（2026-11-21 解封时另立）

## 待清（新账基线 2026-11-21）
- [x] LAY-002 [P2] 拆分 `internal/marketplace/service.go`（680 行）：入圈费状态机（start / confirm / rejectWhileCharging / methods / auditCharge + shareEstimate 系）下沉独立 `gate.go`（386 行，`chargeGate` 边界，onDecided 回调保留通知文案于请求生命周期侧），Service 瘦身至 354 行仅留目录 + join-request + 委托面；`Methods()` 无外部调用面随之下沉；行为不变 — 176002d，go test -race ./... 26 包全绿 0 FAIL 0 SKIP（docker 在，testcontainers 实跑）
- [x] LAY-003 [P2] `internal/audit` 读写两面显式命名：`service.go`→`read.go`（读门面：属主/管理校验 + `validAction` 收敛三处重复 action 校验）、`record.go`→`write.go`（Input/Record/snapshot 事务内写面，D17 回滚纪律不变），文件头注释互指两面契约，包语义零改动 — 5a3bc64，go test -race ./... 26 包全绿 0 FAIL 0 SKIP
- [x] LAY-004 [P2] `apps/web/src/lib/api.ts` 传输层与中文审计标签字典分离：`AUDIT_ACTIONS`/`AUDIT_LABEL` 迁出至 `apps/web/src/lib/auditLabels.ts`（api.ts 380→348 行，纯传输 + 会话 + 类型），两个消费方（AuditTab、admin.index）改 import — d03c138，tsc -b 0 错 + vitest 48/48 + vite build 绿
- [x] LAY-005 [P2] 圈详情页面板下沉评估（2026-11-22 实测）：路由文件 166 行、10 个面板均为 `components/coterie/` 独立组件（ReportBar 63 / LifecycleBar 75 / RequestsTab 240 / UsageTab 166 / SubscriptionTab 140 / DisputesTab 144 / AuditTab 103 / MembersTab 248 / SeatsTab 352 / PeriodsTab 475）——旧账 LAY-001（37fe282）已交付，本项无新增工作，核验后关闭

## 已交付（新账勾行证据；旧账见存档）
- [x] D24 Stripe 支付渠道（解封关账 2026-11-21）：适配器 `f8bb782`（async Charge + 公 webhook + pending/failed）、分支测试 `6d1dbde`、签名 fail-closed `1ba7a0f`、compose 透传 `2ca86a5`、smoke 覆盖 `4348277`；生产端到端验收待凭据（见待用户操作区）— go test ./... 26 包 0 FAIL 0 SKIP（解封日核验）
