package repository

import (
	"context"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestLoadContributorResourceMetadataBlocksPendingAndCapturesApprovedOwner(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(regexp.QuoteMeta("SELECT cr.account_id, cr.owner_user_id, cr.group_id, cr.review_status, cg.review_status, cg.rebate_rate_percent\n\t\tFROM contributor_resources cr\n\t\tJOIN contributor_groups cg ON cg.group_id = cr.group_id\n\t\tWHERE cr.account_id IN (SELECT account_id FROM account_groups WHERE group_id = $1)")).
		WithArgs(int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{"account_id", "owner_user_id", "resource_group_id", "review_status", "group_status", "rebate_rate_percent"}).
			AddRow(int64(10), int64(21), int64(7), "approved", "approved", 90.0).
			AddRow(int64(11), int64(22), int64(7), "pending", "approved", 90.0).
			AddRow(int64(12), int64(23), int64(99), "approved", "approved", 90.0))

	r := &accountRepository{sql: db}
	owners, rates, blocked, err := r.loadContributorResourceMetadata(context.Background(), 7)
	require.NoError(t, err)
	require.Equal(t, map[int64]int64{10: 21}, owners)
	require.Equal(t, map[int64]float64{10: 90}, rates)
	require.Equal(t, map[int64]struct{}{11: {}, 12: {}}, blocked)
	require.NoError(t, mock.ExpectationsWereMet())
}
