# Contributor Groups Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Let invited users contribute approved upstream accounts to public groups and receive an idempotent, real-time 90%-default share of successful user charges.

**Architecture:** Extend the existing `groups`, `accounts`, `usage_logs`, and transactional usage-billing path. Add a contributor domain for membership, resource ownership/review state, and an append-only revenue ledger; keep the existing pricing `channels` domain separate from upstream `base_url + api_key` accounts. Enforce authorization in services, expose user/admin handlers, and settle rebate inside the same SQL transaction as the user deduction.

**Tech Stack:** Go, Gin, Ent schema/repositories, PostgreSQL migrations, Vue 3 + TypeScript, Vitest, Go tests.

---

## File Map

- Create `backend/migrations/185_contributor_groups.sql`: contributor tables, indexes, constraints, and ledger uniqueness.
- Create `backend/ent/schema/contributor_group.go`, `contributor_group_member.go`, `contributor_resource.go`, `contributor_revenue_ledger.go`, `contributor_revenue_debt.go`: Ent schemas.
- Modify `backend/internal/service/contributor_group.go`: domain types, repository interfaces, authorization, review state transitions, ownership, and share calculation.
- Create `backend/internal/repository/contributor_group_repo.go`: persistence for membership, resources, review, revenue, and debt.
- Modify `backend/internal/service/usage_billing.go` and `backend/internal/repository/usage_billing_repo.go`: settle contributor revenue atomically with usage deduction.
- Create `backend/internal/handler/contributor_group_handler.go` and `backend/internal/handler/admin/contributor_group_handler.go`: user/admin HTTP endpoints.
- Modify `backend/internal/handler/handler.go`, `backend/internal/server/routes/user.go`, `backend/internal/server/routes/admin.go`, and `backend/internal/service/wire.go`.
- Create `frontend/src/api/contributorGroups.ts`, `frontend/src/views/user/ContributorGroupsView.vue`, and `frontend/src/views/admin/ContributorGroupsView.vue`; modify router, navigation, locale, and API exports.
- Create focused Go and Vue tests beside the changed components.

## Task 1: Database Migration and Ent Models

**Files:**
- Create: `backend/migrations/185_contributor_groups.sql`
- Create: `backend/ent/schema/contributor_group.go`
- Create: `backend/ent/schema/contributor_group_member.go`
- Create: `backend/ent/schema/contributor_resource.go`
- Create: `backend/ent/schema/contributor_revenue_ledger.go`
- Create: `backend/ent/schema/contributor_revenue_debt.go`
- Test: `backend/migrations/contributor_groups_migration_test.go`

- [ ] **Step 1: Write migration regression tests.** Assert the migration text contains the five tables, foreign keys to `groups`, `users`, and `accounts`, review-mode/status checks, ledger uniqueness `(usage_log_id, owner_user_id, entry_type)`, and indexes for group status, owner history, and open debts.
- [ ] **Step 2: Add the idempotent SQL migration.** Create `contributor_groups`, `contributor_group_members`, `contributor_resources`, `contributor_revenue_ledger`, and `contributor_revenue_debts` with `CREATE TABLE IF NOT EXISTS`, enum-like `CHECK` constraints, `NUMERIC(20,8)` amounts, and restrictive financial ownership references.
- [ ] **Step 3: Add Ent schemas.** Match migration fields, use existing time/soft-delete mixins where appropriate, and expose no update/delete mutation for financial ledger entities.
- [ ] **Step 4: Generate Ent code and run tests.** Run `cd backend; go generate ./ent/...; go test ./migrations ./ent/...`. Expected: generated builders compile and migration tests pass.
- [ ] **Step 5: Commit.** Run `git add backend/migrations backend/ent; git commit -m "feat: add contributor group persistence"`.

## Task 2: Contributor Domain and Authorization Service

**Files:**
- Create: `backend/internal/service/contributor_group.go`
- Create: `backend/internal/service/contributor_group_test.go`
- Modify: `backend/internal/service/wire.go`

- [ ] **Step 1: Define contracts and DTOs.** Add types for contributor groups, members, resources, review modes/statuses, and revenue summaries. Define service methods `CreateGroup`, `InviteMember`, `SubmitResource`, `ReviewResource`, `SetGroupReviewAndShare`, and `GetRevenue` with actor IDs explicit in every mutating signature.
- [ ] **Step 2: Write authorization tests first.** Cover owner-only invites, active invite acceptance, member-own-resource mutation, removed-member denial, retained resource ownership, admin review/disable/transfer, and public responses without credentials or pending resources.
- [ ] **Step 3: Implement state transitions.** Enforce `draft -> pending -> approved/rejected`, group `pending -> approved/suspended`, both review modes, and share rate `[0,100]` with new groups defaulting to 90%.
- [ ] **Step 4: Implement credential access.** Reuse existing account credential encryption. Mask by default; an explicit `show-secret` method may return plaintext only to the resource owner or an admin and must write audit metadata.
- [ ] **Step 5: Wire and test.** Register repository/service in `backend/internal/service/wire.go`; run `cd backend; go test ./internal/service -run Contributor -count=1`.

## Task 3: Repository and User/Admin APIs

**Files:**
- Create: `backend/internal/repository/contributor_group_repo.go`
- Create: `backend/internal/handler/contributor_group_handler.go`
- Create: `backend/internal/handler/admin/contributor_group_handler.go`
- Modify: `backend/internal/handler/handler.go`
- Modify: `backend/internal/server/routes/user.go`
- Modify: `backend/internal/server/routes/admin.go`
- Test: `backend/internal/handler/contributor_group_handler_test.go`

- [ ] **Step 1: Implement repository methods with parameterized SQL.** Implement group/member/resource CRUD, optimistic review transitions using the expected previous status, owner-scoped queries, masked/plain credential loading, revenue summaries, ledger listing, and debt listing.
- [ ] **Step 2: Add authenticated user routes.** Register `GET/POST /contributor-groups`, group detail, invite/accept/remove-member, resource create/update/show-secret/disable, and `GET /contributor-revenue` under the existing JWT user route group.
- [ ] **Step 3: Add admin routes.** Register queue/list/detail, approve/reject/suspend, review-mode/share-rate update, resource review/disable/transfer, revenue, and debt endpoints under `/api/v1/admin/contributor-groups`.
- [ ] **Step 4: Test HTTP boundaries.** Assert 401/403 behavior, owner/member boundaries, admin-only actions, masked responses, audit invocation for plaintext reads, and stale transition conflicts.
- [ ] **Step 5: Commit.** Run `git add backend/internal/repository/contributor_group_repo.go backend/internal/handler backend/internal/server/routes backend/internal/service/wire.go; git commit -m "feat: add contributor group APIs"`.

## Task 4: Scheduler Eligibility and Ownership Snapshots

**Files:**
- Modify: `backend/internal/repository/account_repo.go`
- Modify: `backend/internal/service/account_service.go`
- Modify: platform scheduler entry points under `backend/internal/service/`
- Modify: usage-record DTOs under `backend/internal/service/`
- Test: `backend/internal/service/contributor_resource_scheduler_test.go`

- [ ] **Step 1: Add failing scheduler tests.** Pending/rejected/disabled contributor resources are excluded; approved resources are eligible only in their approved group; removed members' resources remain eligible; selected accounts carry stable owner snapshots.
- [ ] **Step 2: Add approval/ownership filters.** Batch-load contributor resources with existing scheduler snapshots to avoid a per-account hot-path query. Leave ordinary administrator-created groups unchanged.
- [ ] **Step 3: Persist ownership snapshot.** Carry `group_id`, `account_id`, and `owner_user_id` through each gateway usage record. If ownership disappears before settlement, retain the usage log but fail closed for rebate and emit an audit/error event.
- [ ] **Step 4: Run tests.** Run `cd backend; go test ./internal/service ./internal/handler -run 'Contributor|Scheduler|Usage' -count=1`.

## Task 5: Atomic Real-Time Settlement and Reversal

**Files:**
- Modify: `backend/internal/service/usage_billing.go`
- Modify: `backend/internal/repository/usage_billing_repo.go`
- Modify: `backend/internal/service/gateway_usage_billing.go`
- Create: `backend/internal/service/contributor_revenue_service.go`
- Create: `backend/internal/repository/contributor_revenue_repo.go`
- Test: `backend/internal/service/contributor_settlement_test.go`, `backend/internal/repository/contributor_revenue_repo_test.go`

- [ ] **Step 1: Write transaction tests first.** Cover a $10 charge at 90% producing exactly $9 once, duplicate request no-op, zero/failed cost no credit, concurrent updates, and rollback if ledger insertion fails.
- [ ] **Step 2: Extend `UsageBillingCommand`.** Add optional `GroupID`, `AccountID`, `OwnerUserID`, `ActualCost`, and frozen `ShareRatePercent`; include them in the request fingerprint so owner/rate changes conflict.
- [ ] **Step 3: Apply settlement inside the existing SQL transaction.** After user deduction, validate approved ownership, calculate `rebate = actual_cost * rate / 100`, apply open debt first, atomically update the owner balance, insert before/after ledger snapshots, and commit all effects together. Use `(request_id, api_key_id, owner_user_id, entry_type)` as the idempotency key because `usage_logs` is written asynchronously; keep `usage_log_id` nullable and add a later backfill by the same request/API-key pair. Use SQL `NUMERIC` arithmetic consistently with existing balances.
- [ ] **Step 4: Implement reversal/debt recovery.** Add idempotent admin reversal keyed by original ledger ID; write a negative ledger row, debit available balance, create open debt for any shortfall, and settle debt before later rebates.
- [ ] **Step 5: Integrate all billed gateway paths.** Pass contributor context through OpenAI, Anthropic, Gemini, Grok, image, video, and web-search paths wherever `actual_cost` is charged; subscription-only and zero-cost paths do not create balance rebates.
- [ ] **Step 6: Run billing tests.** Run `cd backend; go test ./internal/service ./internal/repository ./internal/handler -run 'Billing|Settlement|Revenue' -count=1`.

## Task 6: Frontend User/Admin Workflows

**Files:**
- Create: `frontend/src/api/contributorGroups.ts`
- Create: `frontend/src/views/user/ContributorGroupsView.vue`
- Create: `frontend/src/views/admin/ContributorGroupsView.vue`
- Test: `frontend/src/views/user/__tests__/ContributorGroupsView.spec.ts`, `frontend/src/views/admin/__tests__/ContributorGroupsView.spec.ts`
- Modify: `frontend/src/api/index.ts`, `frontend/src/router/index.ts`, navigation component, and locale files.

- [ ] **Step 1: Add typed API tests.** Mock the client and assert paths/payloads for group creation, invites, resources, show-secret, review actions, share-rate updates, and revenue/debt queries.
- [ ] **Step 2: Build user workflow.** Add draft creation, invitations, OAuth/API-key resource submission, review status, explicit own-secret reveal, and gross/share/reversal/debt rows; never show another member's secret.
- [ ] **Step 3: Build admin workflow.** Add filters and actions for approve/reject/suspend, review mode, share-rate override, resource disable/transfer, revenue, and debt inspection. Mask credentials by default.
- [ ] **Step 4: Run frontend tests.** Run `cd frontend; pnpm vitest run src/views/user/__tests__/ContributorGroupsView.spec.ts src/views/admin/__tests__/ContributorGroupsView.spec.ts`.

## Task 7: End-to-End Verification and Rollout

**Files:**
- Create: `backend/internal/integration/contributor_group_flow_test.go`
- Modify: `backend/internal/server/api_contract_test.go`
- Modify: `README_CN.md` or a focused operations document with migration/rollout notes.

- [ ] **Step 1: Add an integration flow.** Create owner/member/caller users, an invited group, one API-key account, approval, and a $10 request; assert caller -$10, owner +$9, platform +$1, one ledger row, and no public secret.
- [ ] **Step 2: Add negative cases.** Pending resources cannot schedule; removed members cannot mutate; duplicate request IDs do not double-credit; reversal creates a negative row; insufficient owner balance creates open debt.
- [ ] **Step 3: Run verification.** Run `cd backend; go test ./...; cd ..\frontend; pnpm test:unit --run; pnpm build`. Expected: existing and contributor tests pass, frontend builds.
- [ ] **Step 4: Commit completed feature.** Run `git add backend frontend README_CN.md; git commit -m "feat: add contributor groups with real-time revenue sharing"`.

## Self-Review

- The five new data concepts map to Task 1 and migration tests.
- Actual-cost basis, default/override rates, owner attribution, idempotency, real-time credit, reversal, and debt map to Tasks 2 and 5.
- Invitation-only membership, retained resources, public availability, two review modes, and secret visibility map to Tasks 2, 3, 4, and 6.
- Existing pricing `channels` remain separate from URL/Key `accounts`.
- No task depends on an unspecified worker or placeholder; existing cache invalidation remains after the committed transaction.
- Withdrawals, multi-level referral rewards, self-billing exceptions, and marketplace ranking remain out of scope.
