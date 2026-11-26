# TODO

> 需求清单：一条一句。完成项保留一行证据（commit + 测试数）。
> 新账起始 2026-11-21（用户令「解封D24并另立新账」）；旧账封存于 docs/review/todo-ledger-archive-20261121.md。

## 待用户操作
- [ ] 【BLOCKED·需真实 Stripe 凭据 sk_test_*/whsec_*】D24 生产环境端到端支付验收：代码面已交付并勾行（见已交付区），凭据到位后做真实 PaymentIntent + webhook 签名握手验收（2026-11-21 解封时另立）

## 待清（新账基线 2026-11-21）
- [x] LAY-002 [P2] 拆分 `internal/marketplace/service.go`（680 行）：入圈费状态机（start / confirm / rejectWhileCharging / methods / auditCharge + shareEstimate 系）下沉独立 `gate.go`（386 行，`chargeGate` 边界，onDecided 回调保留通知文案于请求生命周期侧），Service 瘦身至 354 行仅留目录 + join-request + 委托面；`Methods()` 无外部调用面随之下沉；行为不变 — 176002d，go test -race ./... 26 包全绿 0 FAIL 0 SKIP（docker 在，testcontainers 实跑）
- [x] LAY-003 [P2] `internal/audit` 读写两面显式命名：`service.go`→`read.go`（读门面：属主/管理校验 + `validAction` 收敛三处重复 action 校验）、`record.go`→`write.go`（Input/Record/snapshot 事务内写面，D17 回滚纪律不变），文件头注释互指两面契约，包语义零改动 — 5a3bc64，go test -race ./... 26 包全绿 0 FAIL 0 SKIP
- [ ] LAY-004 [P2] `apps/web/src/lib/api.ts` 传输层与中文审计标签 UI 字典分离：字典迁出到独立模块，API helper 只留传输 + 会话 + 类型
- [ ] LAY-005 [P2] `internal/marketplace/service.go` 同包内拆路由面板后评估：圈详情页子域下沉组件/hooks（如尚未随 LAY-001 完成，补齐）

## 已交付（新账勾行证据；旧账见存档）
- [x] D24 Stripe 支付渠道（解封关账 2026-11-21）：适配器 `f8bb782`（async Charge + 公 webhook + pending/failed）、分支测试 `6d1dbde`、签名 fail-closed `1ba7a0f`、compose 透传 `2ca86a5`、smoke 覆盖 `4348277`；生产端到端验收待凭据（见待用户操作区）— go test ./... 26 包 0 FAIL 0 SKIP（解封日核验）
