# 共建分组上线与运维说明

## 数据库

启动服务前应用 `backend/migrations/185_contributor_groups.sql`。迁移创建成员、资源、分润流水和待扣回债务表；流水表以 `(request_id, api_key_id, owner_user_id, entry_type)` 做第二层幂等保护。

## 上线顺序

1. 先执行迁移并确认 `contributor_groups`、`contributor_resources` 和 `contributor_revenue_ledger` 存在。
2. 部署后端，确认管理员可以打开 `/api/v1/admin/contributor-groups` 审核队列。
3. 先创建测试分组和 API Key 资源，审核分组及资源后用测试 API Key 发起一笔有余额扣费的请求。
4. 检查调用者余额减少、贡献者余额增加、平台留存差额以及唯一一条 `rebate` 流水；用量日志异步写入后，流水的 `usage_log_id` 应回填。
5. 冲正测试流水，确认余额足够时全额扣回，余额不足时生成 `open` 债务；下一笔分润优先抵扣债务。

## 运行约束

- 调度器只允许 `contributor_groups.review_status=approved` 且 `contributor_resources.review_status=approved` 的资源进入对应底层组；普通全局池会排除所有共建资源。
- 资源列表和分组详情默认只返回脱敏凭证。明文凭证必须通过独立 `show-secret` 动作读取，并写入审计日志。
- 被移除成员的资源不删除，历史所有权和收益仍归原贡献者；管理员可停用或转移资源。
- 修改分润比例只影响后续扣费；每笔流水保存当时的比例快照。

## 监控与处置

- 重点监控 `contributor_revenue_ledger` 与 `usage_logs` 的回填延迟、开放债务金额、重复请求冲突和资源审核积压。
- 发现上游退款或计费错误时只通过管理员冲正接口处理，不直接修改余额或删除流水。
- 删除用户前应先处理其开放债务；财务表对用户使用 `ON DELETE RESTRICT`，删除失败属于预期保护。
