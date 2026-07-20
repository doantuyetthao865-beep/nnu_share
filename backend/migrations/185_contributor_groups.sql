-- Contributor-owned resources, review state, and real-time revenue ledger.
-- Rebate idempotency is keyed by request_id + api_key_id because usage_logs
-- are intentionally written by the existing asynchronous log pipeline.

CREATE TABLE IF NOT EXISTS contributor_groups (
    id                          BIGSERIAL PRIMARY KEY,
    group_id                    BIGINT NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    creator_user_id             BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    review_mode                 VARCHAR(32) NOT NULL DEFAULT 'trusted_after_approval',
    review_status               VARCHAR(20) NOT NULL DEFAULT 'draft',
    proposed_rate_multiplier    NUMERIC(10,4) NOT NULL DEFAULT 1.0,
    approved_rate_multiplier    NUMERIC(10,4) NOT NULL DEFAULT 1.0,
    rebate_rate_percent         NUMERIC(10,4) NOT NULL DEFAULT 90.0,
    approved_at                 TIMESTAMPTZ,
    approved_by                 BIGINT REFERENCES users(id) ON DELETE SET NULL,
    rejection_reason            TEXT NOT NULL DEFAULT '',
    created_at                  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT contributor_groups_review_mode_check
        CHECK (review_mode IN ('always_review', 'trusted_after_approval')),
    CONSTRAINT contributor_groups_review_status_check
        CHECK (review_status IN ('draft', 'pending', 'approved', 'rejected', 'suspended')),
    CONSTRAINT contributor_groups_rate_multiplier_check
        CHECK (proposed_rate_multiplier >= 0 AND approved_rate_multiplier >= 0),
    CONSTRAINT contributor_groups_rebate_rate_check
        CHECK (rebate_rate_percent >= 0 AND rebate_rate_percent <= 100),
    CONSTRAINT contributor_groups_group_unique UNIQUE (group_id)
);

CREATE INDEX IF NOT EXISTS idx_contributor_groups_status
    ON contributor_groups (review_status);
CREATE INDEX IF NOT EXISTS idx_contributor_groups_creator
    ON contributor_groups (creator_user_id);

CREATE TABLE IF NOT EXISTS contributor_group_members (
    id              BIGSERIAL PRIMARY KEY,
    group_id        BIGINT NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    user_id         BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    role            VARCHAR(20) NOT NULL DEFAULT 'member',
    status          VARCHAR(20) NOT NULL DEFAULT 'invited',
    invited_by      BIGINT REFERENCES users(id) ON DELETE SET NULL,
    joined_at       TIMESTAMPTZ,
    removed_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT contributor_group_members_role_check
        CHECK (role IN ('owner', 'member')),
    CONSTRAINT contributor_group_members_status_check
        CHECK (status IN ('invited', 'active', 'removed')),
    CONSTRAINT contributor_group_members_group_user_unique UNIQUE (group_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_contributor_group_members_user_status
    ON contributor_group_members (user_id, status);
CREATE INDEX IF NOT EXISTS idx_contributor_group_members_group_status
    ON contributor_group_members (group_id, status);

CREATE TABLE IF NOT EXISTS contributor_resources (
    id                  BIGSERIAL PRIMARY KEY,
    group_id            BIGINT NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    account_id          BIGINT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    owner_user_id       BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    review_status       VARCHAR(20) NOT NULL DEFAULT 'pending',
    resource_version    INTEGER NOT NULL DEFAULT 1,
    submitted_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    reviewed_at         TIMESTAMPTZ,
    reviewed_by         BIGINT REFERENCES users(id) ON DELETE SET NULL,
    disabled_reason     TEXT NOT NULL DEFAULT '',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT contributor_resources_review_status_check
        CHECK (review_status IN ('pending', 'approved', 'rejected', 'disabled')),
    CONSTRAINT contributor_resources_version_check
        CHECK (resource_version > 0),
    CONSTRAINT contributor_resources_account_unique UNIQUE (account_id)
);

CREATE INDEX IF NOT EXISTS idx_contributor_resources_group_status
    ON contributor_resources (group_id, review_status);
CREATE INDEX IF NOT EXISTS idx_contributor_resources_owner_status
    ON contributor_resources (owner_user_id, review_status);

CREATE TABLE IF NOT EXISTS contributor_revenue_ledger (
    id                  BIGSERIAL PRIMARY KEY,
    usage_log_id        BIGINT REFERENCES usage_logs(id) ON DELETE SET NULL,
    request_id          VARCHAR(128) NOT NULL,
    api_key_id          BIGINT NOT NULL REFERENCES api_keys(id) ON DELETE RESTRICT,
    group_id            BIGINT REFERENCES groups(id) ON DELETE SET NULL,
    account_id          BIGINT REFERENCES accounts(id) ON DELETE SET NULL,
    owner_user_id       BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    entry_type          VARCHAR(20) NOT NULL,
    gross_amount        NUMERIC(20,8) NOT NULL DEFAULT 0,
    rebate_rate_percent NUMERIC(10,4) NOT NULL DEFAULT 0,
    rebate_amount       NUMERIC(20,8) NOT NULL DEFAULT 0,
    balance_before      NUMERIC(20,8),
    balance_after       NUMERIC(20,8),
    reversal_of         BIGINT REFERENCES contributor_revenue_ledger(id) ON DELETE RESTRICT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT contributor_revenue_ledger_entry_type_check
        CHECK (entry_type IN ('rebate', 'reversal', 'debt_recovery')),
    CONSTRAINT contributor_revenue_ledger_amount_check
        CHECK (gross_amount >= 0 AND rebate_amount <> 0),
    CONSTRAINT contributor_revenue_ledger_request_unique
        UNIQUE (request_id, api_key_id, owner_user_id, entry_type)
);

CREATE INDEX IF NOT EXISTS idx_contributor_revenue_owner_created
    ON contributor_revenue_ledger (owner_user_id, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_contributor_revenue_group_created
    ON contributor_revenue_ledger (group_id, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_contributor_revenue_usage_log
    ON contributor_revenue_ledger (usage_log_id)
    WHERE usage_log_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS contributor_revenue_debts (
    id                  BIGSERIAL PRIMARY KEY,
    user_id             BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    source_ledger_id    BIGINT NOT NULL REFERENCES contributor_revenue_ledger(id) ON DELETE RESTRICT,
    amount              NUMERIC(20,8) NOT NULL,
    remaining_amount    NUMERIC(20,8) NOT NULL,
    status              VARCHAR(20) NOT NULL DEFAULT 'open',
    settled_at          TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT contributor_revenue_debts_status_check
        CHECK (status IN ('open', 'settled')),
    CONSTRAINT contributor_revenue_debts_amount_check
        CHECK (amount > 0 AND remaining_amount >= 0 AND remaining_amount <= amount),
    CONSTRAINT contributor_revenue_debts_source_unique UNIQUE (source_ledger_id)
);

CREATE INDEX IF NOT EXISTS idx_contributor_debts_open
    ON contributor_revenue_debts (user_id, created_at, id)
    WHERE status = 'open' AND remaining_amount > 0;
