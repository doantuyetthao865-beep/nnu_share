-- Preserve contributor ownership and share-rate snapshots for deferred batch
-- image settlement. These values must survive resource transfers or removal.
ALTER TABLE batch_image_jobs
    ADD COLUMN IF NOT EXISTS contributor_group_id BIGINT REFERENCES groups(id) ON DELETE RESTRICT,
    ADD COLUMN IF NOT EXISTS contributor_owner_user_id BIGINT REFERENCES users(id) ON DELETE RESTRICT,
    ADD COLUMN IF NOT EXISTS contributor_share_rate_percent DECIMAL(10,4);

ALTER TABLE batch_image_jobs
    DROP CONSTRAINT IF EXISTS batch_image_jobs_contributor_share_rate_check;

ALTER TABLE batch_image_jobs
    ADD CONSTRAINT batch_image_jobs_contributor_share_rate_check
    CHECK (contributor_share_rate_percent IS NULL
        OR (contributor_share_rate_percent >= 0 AND contributor_share_rate_percent <= 100));

CREATE INDEX IF NOT EXISTS batch_image_jobs_contributor_group_idx
    ON batch_image_jobs (contributor_group_id)
    WHERE contributor_group_id IS NOT NULL;

COMMENT ON COLUMN batch_image_jobs.contributor_group_id IS '提交时快照的贡献者分组 ID';
COMMENT ON COLUMN batch_image_jobs.contributor_owner_user_id IS '提交时快照的贡献者所有者 ID';
COMMENT ON COLUMN batch_image_jobs.contributor_share_rate_percent IS '提交时快照的贡献者分成比例';
