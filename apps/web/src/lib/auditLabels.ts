// Audit action list and their short Chinese tags (LAY-004). The list
// mirrors the migration's CHECK constraint; unknown actions fall back
// to the raw string at the call site. Transport stays in api.ts.

export const AUDIT_ACTIONS = [
  'coterie_created',
  'coterie_updated',
  'member_removed',
  'member_left',
  'seat_assigned',
  'seat_released',
  'seat_updated',
  'subscription_updated',
  'contribution_updated',
  'payment_recorded',
  'period_closed',
  'report_decided',
] as const

export const AUDIT_LABEL: Record<string, string> = {
  coterie_created: '建圈',
  coterie_updated: '圈更新',
  member_removed: '移除成员',
  member_left: '成员退出',
  seat_assigned: '席位分配',
  seat_released: '席位释放',
  seat_updated: '席位更新',
  subscription_updated: '订阅更新',
  contribution_updated: '分摊调整',
  payment_recorded: '收款登记',
  period_closed: '账期关闭',
  report_decided: '举报裁定',
}
