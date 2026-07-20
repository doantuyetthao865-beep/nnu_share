package repository

import (
	"context"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestUpdateContributorGroupReviewStatusCastsStatusParameter(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectExec(regexp.QuoteMeta(`
		UPDATE contributor_groups
		SET review_status = $1::text, rejection_reason = CASE WHEN $1::text = 'pending' THEN '' ELSE rejection_reason END, updated_at = NOW()
		WHERE id = $2
	`)).
		WithArgs("pending", int64(7)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta(`
		UPDATE groups g SET status = CASE WHEN $1::text = 'approved' THEN 'active' ELSE 'inactive' END, updated_at = NOW()
		FROM contributor_groups cg WHERE cg.id = $2 AND g.id = cg.group_id
	`)).
		WithArgs("pending", int64(7)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	repo := &contributorGroupRepository{db: db}
	require.NoError(t, repo.UpdateGroupReviewStatus(context.Background(), 7, "pending"))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateContributorGroupReviewCastsStatusParameter(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	adminID := int64(1)
	mock.ExpectExec(regexp.QuoteMeta(`
		UPDATE contributor_groups
		SET review_status = $1::text, review_mode = $2, approved_by = $3,
		    approved_at = CASE WHEN $1::text = 'approved' THEN NOW() ELSE approved_at END,
		    rejection_reason = $4, updated_at = NOW()
		WHERE id = $5
	`)).
		WithArgs("approved", "trusted_after_approval", &adminID, "", int64(7)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta(`
		UPDATE groups g SET status = CASE WHEN $1::text = 'approved' THEN 'active' ELSE 'inactive' END,
		    rate_multiplier = CASE WHEN $1::text = 'approved' THEN cg.approved_rate_multiplier ELSE g.rate_multiplier END,
		    updated_at = NOW()
		FROM contributor_groups cg WHERE cg.id = $2 AND g.id = cg.group_id
	`)).
		WithArgs("approved", int64(7)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	repo := &contributorGroupRepository{db: db}
	require.NoError(t, repo.UpdateGroupReview(context.Background(), 7, "approved", "trusted_after_approval", &adminID, ""))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestSetContributorMemberStatusCastsStatusParameter(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectExec(regexp.QuoteMeta(`
		UPDATE contributor_group_members
		SET status = $1::text, joined_at = CASE WHEN $1::text = 'active' THEN NOW() ELSE joined_at END,
		    removed_at = CASE WHEN $1::text = 'removed' THEN NOW() ELSE NULL END, updated_at = NOW()
		WHERE group_id = $2 AND user_id = $3
	`)).
		WithArgs("active", int64(70), int64(11)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	repo := &contributorGroupRepository{db: db}
	require.NoError(t, repo.SetMemberStatus(context.Background(), 70, 11, "active"))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestListContributorGroupsCastsStatusFilter(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, group_id, creator_user_id, review_mode, review_status,
		       proposed_rate_multiplier, approved_rate_multiplier, rebate_rate_percent,
		       approved_at, approved_by, rejection_reason, created_at, updated_at
		FROM contributor_groups
		WHERE ($1::text = '' OR review_status = $1::text)
		ORDER BY created_at DESC, id DESC
	`)).
		WithArgs("pending").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "group_id", "creator_user_id", "review_mode", "review_status",
			"proposed_rate_multiplier", "approved_rate_multiplier", "rebate_rate_percent",
			"approved_at", "approved_by", "rejection_reason", "created_at", "updated_at",
		}))

	repo := &contributorGroupRepository{db: db}
	items, err := repo.ListGroups(context.Background(), "pending")
	require.NoError(t, err)
	require.Empty(t, items)
	require.NoError(t, mock.ExpectationsWereMet())
}
