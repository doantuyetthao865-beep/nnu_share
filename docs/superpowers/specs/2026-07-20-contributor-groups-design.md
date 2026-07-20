# 共建分组与实时分润设计

## 1. 目标与已确认规则

普通用户可以创建 AI 共建分组，邀请其他用户贡献资源。资源包括现有订阅账号池（Claude、OpenAI、Gemini、Grok 等 OAuth/订阅凭证）和 API 渠道账号（`base_url + api_key`）。管理员审核分组后，分组对全站用户公开可用。

已确认的业务规则：

- 分润基数是调用者成功请求后的实际扣费 `actual_cost`，不是上游成本或毛利。
- 全局默认贡献者比例为 90%，管理员可对单个分组覆盖。
- 请求命中的具体资源决定收益归属；资源所有者获得该请求的分润。
- 返利在扣费成功时实时进入资源所有者的可用余额。
- 失败、免费或未扣费请求不产生分润。
- 退款、人工冲正或计费纠错产生反向分润流水；余额不足时形成待扣回债务。
- 分组由创建者邀请成员，成员只能管理自己拥有的资源。
- 成员被移除后，其资源继续运行，收益仍归原所有者；管理员可以停用或转移。
- 资源审核模式按分组配置：始终审核，或分组首次审核通过后信任成员。默认后者。
- 管理员和资源所有者可以查看明文凭证；查看行为写入审计日志，不强制二次验证。数据库仍需加密存储，接口默认脱敏。

## 2. 现有代码复用边界

- `groups`：继续作为调度分组、售价倍率和公开可用性的主体。
- `accounts` + `account_groups`：继续作为号池及 URL/Key 上游资源。API 渠道不是当前定价用的 `channels` 表。
- `usage_logs`：继续记录 `user_id`、`group_id`、`account_id`、`actual_cost`，新增归属快照字段以支持审计。
- `UsageBillingRepository.Apply`：扩展同一数据库事务，在扣款后写入分润流水并增加贡献者余额；保留已有 request/API key 幂等键。
- 现有 `affiliate` 仅作为流水和转账审计实现的参考，不复用其邀请返利语义。

## 3. 数据模型

### 3.1 `contributor_groups`

扩展分组共建配置，或以独立表保存，避免污染管理员分组字段：

- `group_id`（唯一）
- `creator_user_id`
- `review_mode`：`always_review` / `trusted_after_approval`
- `review_status`：`draft` / `pending` / `approved` / `rejected` / `suspended`
- `proposed_rate_multiplier`
- `approved_rate_multiplier`
- `rebate_rate_percent`（默认从全局 90% 复制，可被管理员覆盖）
- `approved_at`、`approved_by`、`rejection_reason`
- `created_at`、`updated_at`

### 3.2 `contributor_group_members`

- `group_id`、`user_id`（联合唯一）
- `role`：`owner` / `member`
- `status`：`invited` / `active` / `removed`
- `invited_by`、`joined_at`、`removed_at`

移除只改变成员管理权限，不删除资源或所有权。

### 3.3 `contributor_resources`

资源与现有 `accounts` 一对一关联：

- `account_id`、`group_id`、`owner_user_id`
- `review_status`：`pending` / `approved` / `rejected` / `disabled`
- `resource_version`
- `submitted_at`、`reviewed_at`、`reviewed_by`
- `disabled_reason`

只有 `review_status=approved` 且账号本身可调度时，调度器才能使用资源。资源敏感字段变化递增版本并按组的审核模式处理。

### 3.4 `contributor_revenue_ledger`

只追加、不可更新的分润账本：

- `id`
- `usage_log_id`（可在异步 usage log 写入后回填）、`request_id`、`api_key_id`
- `group_id`、`account_id`、`owner_user_id`
- `entry_type`：`rebate` / `reversal` / `debt_recovery`
- `gross_amount`、`rebate_rate_percent`、`rebate_amount`
- `balance_before`、`balance_after`
- `reversal_of`
- 唯一键：`(request_id, api_key_id, owner_user_id, entry_type)`，防止重复发放；不能依赖异步写入的 usage log 自增 ID
- `created_at`

### 3.5 `contributor_revenue_debts`

当冲正金额超过贡献者可用余额时记录未偿债务，后续充值或新分润优先抵扣：

- `user_id`
- `source_ledger_id`
- `remaining_amount`
- `status`：`open` / `settled`
- `settled_at`

## 4. 请求结算流程

1. API Key 认证解析出调用者、目标分组和请求。
2. 调度器只从审核通过且可调度的 `contributor_resources` 中选择具体 `account`。
3. 现有计费逻辑计算 `actual_cost`。
4. 在 `UsageBillingRepository.Apply` 的事务中，以现有幂等键 claim 请求。
5. 扣除调用者余额；若请求未产生实际扣费，跳过分润。
6. 写入 `usage_logs`，保存命中的 `account_id`、`group_id` 和计费快照。
7. 查询命中资源的 `owner_user_id` 和分组当时的分润比例。
8. 计算 `rebate = actual_cost * rate / 100`，增加贡献者余额。
9. 写入 `contributor_revenue_ledger`，记录余额前后快照；异步 usage log 落库后按 `(request_id, api_key_id)` 回填 `usage_log_id`。
10. 提交事务；缓存余额和 dashboard 数据按现有机制失效/刷新。

任何一步失败都回滚扣费、使用日志和分润，不能出现“扣了调用者但未发分润”或“重复发分润”。

## 5. 审核与权限

- 普通用户：创建草稿、提交分组建议、邀请成员、提交自己的资源、查看自己的资源状态和收益。
- 分组创建者：管理成员和分组非敏感配置，不能查看其他成员凭证。
- 资源贡献者：查看/编辑/停用自己资源，查看自己的凭证明文和收益。
- 管理员：审核分组和资源、修改售价及分润比例、停用/转移任意资源、查看任意凭证明文；每次明文读取写审计日志。
- 公开调用者：只能看到审核通过的分组和公开模型/价格，不看到任何凭证或贡献者隐私信息。

建议 API 分为 `/contributor/groups`、`/contributor/groups/:id/members`、`/contributor/resources`、`/contributor/revenue` 和 `/admin/contributor-groups`；凭证明文接口单独使用显式 `show-secret` 动作并默认返回脱敏值。

## 6. 冲正与异常

- 原始请求扣费成功后发生退款/纠错：写 `reversal` 负向账本，原始流水通过 `reversal_of` 关联。
- 贡献者余额足够：立即扣回并记录余额快照。
- 余额不足：扣到零，差额写入 `contributor_revenue_debts`；后续入账先偿债。
- 资源被停用：新请求不再命中，历史流水不受影响。
- 成员被移除：资源保持原所有权和收益归属，但只有管理员可管理。
- 重试请求：依赖现有 request/API key 幂等键和分润流水唯一键双重防重。

## 7. 前端范围

- 普通用户新增“共建分组”：草稿、成员邀请、资源提交、审核状态、收益概览。
- 资源表显示平台、类型、状态、所有者、最近使用和累计消费，不默认显示完整凭证。
- 分组详情显示公开售价、审核状态、成员列表和资源汇总。
- 管理员新增审核队列、分组分润比例、审核模式、资源停用/转移和分润流水页面。
- 收益页面显示 gross、比例、返利、冲正、待扣回债务，不能只显示余额变化。

## 8. 测试与上线策略

后端重点测试：权限越权、审核状态调度过滤、资源所有权、扣费与返利原子性、幂等重试、并发余额更新、冲正和债务回收。前端测试覆盖审核队列、资源状态和收益明细。

分阶段上线：

1. 先启用数据表、管理员配置和只读收益统计。
2. 再启用审核通过资源的实际调度，但默认关闭普通用户创建入口。
3. 灰度开放创建、邀请和资源提交，观察重复结算、失败率和债务数据。
4. 稳定后开启全量共建入口。
