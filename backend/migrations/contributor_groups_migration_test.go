package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestContributorGroupsMigrationDefinesPersistenceContract(t *testing.T) {
	content, err := FS.ReadFile("185_contributor_groups.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")
	for _, table := range []string{
		"contributor_groups",
		"contributor_group_members",
		"contributor_resources",
		"contributor_revenue_ledger",
		"contributor_revenue_debts",
	} {
		require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS "+table)
	}
	require.Contains(t, sql, "REFERENCES groups(id)")
	require.Contains(t, sql, "REFERENCES users(id)")
	require.Contains(t, sql, "REFERENCES accounts(id)")
	require.Contains(t, sql, "trusted_after_approval")
	require.Contains(t, sql, "always_review")
	require.Contains(t, sql, "UNIQUE (request_id, api_key_id, owner_user_id, entry_type)")
	require.Contains(t, sql, "idx_contributor_resources_group_status")
	require.Contains(t, sql, "idx_contributor_revenue_owner_created")
	require.Contains(t, sql, "idx_contributor_debts_open")
}

func TestBatchImageContributorSnapshotMigrationDefinesSettlementColumns(t *testing.T) {
	content, err := FS.ReadFile("186_batch_image_contributor_snapshot.sql")
	require.NoError(t, err)
	sql := strings.Join(strings.Fields(string(content)), " ")
	for _, column := range []string{
		"contributor_group_id",
		"contributor_owner_user_id",
		"contributor_share_rate_percent",
	} {
		require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS "+column)
	}
	require.Contains(t, sql, "batch_image_jobs_contributor_share_rate_check")
}
