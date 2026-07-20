package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

type contributorGroupRepository struct {
	db *sql.DB
}

func NewContributorGroupRepository(db *sql.DB) service.ContributorGroupRepository {
	return &contributorGroupRepository{db: db}
}

func (r *contributorGroupRepository) CreateGroup(ctx context.Context, group *service.ContributorGroup, name, description, platform string) error {
	if r == nil || r.db == nil || group == nil {
		return errors.New("contributor group repository is unavailable")
	}
	if platform == "" {
		platform = service.PlatformAnthropic
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO groups (name, description, rate_multiplier, is_exclusive, status, platform, subscription_type)
		VALUES ($1, $2, $3, FALSE, 'inactive', $4, 'standard')
		RETURNING id
	`, name, description, group.ProposedRateMultiplier, platform).Scan(&group.GroupID); err != nil {
		return err
	}
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO contributor_groups
			(group_id, creator_user_id, review_mode, review_status, proposed_rate_multiplier,
			 approved_rate_multiplier, rebate_rate_percent)
		VALUES ($1, $2, $3, 'draft', $4, $4, $5)
		RETURNING id, created_at, updated_at
	`, group.GroupID, group.CreatorUserID, group.ReviewMode, group.ProposedRateMultiplier, group.RebateRatePercent).
		Scan(&group.ID, &group.CreatedAt, &group.UpdatedAt); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO contributor_group_members (group_id, user_id, role, status, joined_at)
		VALUES ($1, $2, 'owner', 'active', NOW())
	`, group.GroupID, group.CreatorUserID); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *contributorGroupRepository) GetGroup(ctx context.Context, id int64) (*service.ContributorGroup, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("contributor group repository is unavailable")
	}
	row := r.db.QueryRowContext(ctx, `
		SELECT id, group_id, creator_user_id, review_mode, review_status,
		       proposed_rate_multiplier, approved_rate_multiplier, rebate_rate_percent,
		       approved_at, approved_by, rejection_reason, created_at, updated_at
		FROM contributor_groups WHERE id = $1
	`, id)
	return scanContributorGroup(row)
}

func (r *contributorGroupRepository) GetGroupByStorageID(ctx context.Context, groupID int64) (*service.ContributorGroup, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("contributor group repository is unavailable")
	}
	row := r.db.QueryRowContext(ctx, `
		SELECT id, group_id, creator_user_id, review_mode, review_status,
		       proposed_rate_multiplier, approved_rate_multiplier, rebate_rate_percent,
		       approved_at, approved_by, rejection_reason, created_at, updated_at
		FROM contributor_groups WHERE group_id = $1
	`, groupID)
	return scanContributorGroup(row)
}

func (r *contributorGroupRepository) ListGroups(ctx context.Context, status string) ([]service.ContributorGroup, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("contributor group repository is unavailable")
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, group_id, creator_user_id, review_mode, review_status,
		       proposed_rate_multiplier, approved_rate_multiplier, rebate_rate_percent,
		       approved_at, approved_by, rejection_reason, created_at, updated_at
		FROM contributor_groups
		WHERE ($1::text = '' OR review_status = $1::text)
		ORDER BY created_at DESC, id DESC
	`, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]service.ContributorGroup, 0)
	for rows.Next() {
		item, err := scanContributorGroup(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *contributorGroupRepository) ListGroupsForUser(ctx context.Context, userID int64) ([]service.ContributorGroup, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT cg.id, cg.group_id, cg.creator_user_id, cg.review_mode, cg.review_status,
		       cg.proposed_rate_multiplier, cg.approved_rate_multiplier, cg.rebate_rate_percent,
		       cg.approved_at, cg.approved_by, cg.rejection_reason, cg.created_at, cg.updated_at
		FROM contributor_groups cg
		JOIN contributor_group_members cgm ON cgm.group_id = cg.group_id
		WHERE cgm.user_id = $1 AND cgm.status IN ('invited', 'active')
		ORDER BY cg.created_at DESC, cg.id DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]service.ContributorGroup, 0)
	for rows.Next() {
		item, err := scanContributorGroup(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *contributorGroupRepository) UpdateGroupReview(ctx context.Context, id int64, status, mode string, approvedBy *int64, reason string) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE contributor_groups
		SET review_status = $1::text, review_mode = $2, approved_by = $3,
		    approved_at = CASE WHEN $1::text = 'approved' THEN NOW() ELSE approved_at END,
		    rejection_reason = $4, updated_at = NOW()
		WHERE id = $5
	`, status, mode, approvedBy, reason, id)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return service.ErrContributorGroupNotFound
	}
	_, err = r.db.ExecContext(ctx, `
		UPDATE groups g SET status = CASE WHEN $1::text = 'approved' THEN 'active' ELSE 'inactive' END,
		    rate_multiplier = CASE WHEN $1::text = 'approved' THEN cg.approved_rate_multiplier ELSE g.rate_multiplier END,
		    updated_at = NOW()
		FROM contributor_groups cg WHERE cg.id = $2 AND g.id = cg.group_id
	`, status, id)
	return err
}

func (r *contributorGroupRepository) UpdateGroupReviewStatus(ctx context.Context, id int64, status string) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE contributor_groups
		SET review_status = $1::text, rejection_reason = CASE WHEN $1::text = 'pending' THEN '' ELSE rejection_reason END, updated_at = NOW()
		WHERE id = $2
	`, status, id)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return service.ErrContributorGroupNotFound
	}
	_, err = r.db.ExecContext(ctx, `
		UPDATE groups g SET status = CASE WHEN $1::text = 'approved' THEN 'active' ELSE 'inactive' END, updated_at = NOW()
		FROM contributor_groups cg WHERE cg.id = $2 AND g.id = cg.group_id
	`, status, id)
	if err != nil {
		return err
	}
	return nil
}

func (r *contributorGroupRepository) UpdateGroupShare(ctx context.Context, id int64, multiplier, rebateRate float64) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE contributor_groups
		SET approved_rate_multiplier = $1, rebate_rate_percent = $2, updated_at = NOW()
		WHERE id = $3
	`, multiplier, rebateRate, id)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return service.ErrContributorGroupNotFound
	}
	return nil
}

func (r *contributorGroupRepository) GetMember(ctx context.Context, groupID, userID int64) (*service.ContributorGroupMember, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, group_id, user_id, role, status, invited_by, joined_at, removed_at
		FROM contributor_group_members WHERE group_id = $1 AND user_id = $2
	`, groupID, userID)
	return scanContributorMember(row)
}

func (r *contributorGroupRepository) UpsertMemberInvite(ctx context.Context, member *service.ContributorGroupMember) error {
	if member == nil {
		return errors.New("member is nil")
	}
	var status string
	err := r.db.QueryRowContext(ctx, `SELECT status FROM contributor_group_members WHERE group_id = $1 AND user_id = $2`, member.GroupID, member.UserID).Scan(&status)
	if err == nil && status != service.ContributorMemberStatusRemoved {
		return service.ErrContributorMemberExists
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO contributor_group_members (group_id, user_id, role, status, invited_by)
		VALUES ($1, $2, $3, 'invited', $4)
		ON CONFLICT (group_id, user_id) DO UPDATE SET role = EXCLUDED.role, status = 'invited', invited_by = EXCLUDED.invited_by,
			joined_at = NULL, removed_at = NULL, updated_at = NOW()
	`, member.GroupID, member.UserID, member.Role, member.InvitedBy)
	return err
}

func (r *contributorGroupRepository) SetMemberStatus(ctx context.Context, groupID, userID int64, status string) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE contributor_group_members
		SET status = $1::text, joined_at = CASE WHEN $1::text = 'active' THEN NOW() ELSE joined_at END,
		    removed_at = CASE WHEN $1::text = 'removed' THEN NOW() ELSE NULL END, updated_at = NOW()
		WHERE group_id = $2 AND user_id = $3
	`, status, groupID, userID)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return service.ErrContributorGroupNotFound
	}
	return nil
}

func (r *contributorGroupRepository) ListMembers(ctx context.Context, groupID int64) ([]service.ContributorGroupMember, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, group_id, user_id, role, status, invited_by, joined_at, removed_at
		FROM contributor_group_members WHERE group_id = $1 ORDER BY created_at, id
	`, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]service.ContributorGroupMember, 0)
	for rows.Next() {
		item, err := scanContributorMember(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *contributorGroupRepository) CreateResource(ctx context.Context, groupID, ownerUserID int64, req service.SubmitContributorResourceRequest, status string) (*service.ContributorResource, error) {
	credentials, err := json.Marshal(req.Credentials)
	if err != nil {
		return nil, err
	}
	extra, err := json.Marshal(req.Extra)
	if err != nil {
		return nil, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var accountID int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO accounts (name, platform, type, credentials, extra, status, schedulable, concurrency, priority, rate_multiplier, auto_pause_on_expired)
		VALUES ($1, $2, $3, $4::jsonb, $5::jsonb, 'active', TRUE, 3, 50, 1, TRUE)
		RETURNING id
	`, req.Name, req.Platform, req.Type, string(credentials), string(extra)).Scan(&accountID)
	if err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO account_groups (account_id, group_id, priority) VALUES ($1, $2, 50)`, accountID, groupID); err != nil {
		return nil, err
	}
	var resource service.ContributorResource
	err = tx.QueryRowContext(ctx, `
		INSERT INTO contributor_resources (group_id, account_id, owner_user_id, review_status)
		VALUES ($1, $2, $3, $4)
		RETURNING id, group_id, account_id, owner_user_id, review_status, resource_version, submitted_at, reviewed_at, reviewed_by, disabled_reason
	`, groupID, accountID, ownerUserID, status).Scan(
		&resource.ID, &resource.GroupID, &resource.AccountID, &resource.OwnerUserID, &resource.ReviewStatus,
		&resource.ResourceVersion, &resource.SubmittedAt, &resource.ReviewedAt, &resource.ReviewedBy, &resource.DisabledReason,
	)
	if err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO scheduler_outbox (event_type, account_id, group_id, payload)
		VALUES ($1, $2, $3, $4::jsonb)
	`, service.SchedulerOutboxEventAccountChanged, accountID, groupID, fmt.Sprintf(`{"group_ids":[%d]}`, groupID)); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &resource, nil
}

func (r *contributorGroupRepository) GetResource(ctx context.Context, resourceID int64) (*service.ContributorResource, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT cr.id, cr.group_id, cr.account_id, cr.owner_user_id, cr.review_status, cr.resource_version,
		       cr.submitted_at, cr.reviewed_at, cr.reviewed_by, cr.disabled_reason,
		       a.name, a.notes, a.platform, a.type, a.credentials, a.extra, a.status, a.concurrency, a.priority, a.rate_multiplier, a.schedulable
		FROM contributor_resources cr JOIN accounts a ON a.id = cr.account_id
		WHERE cr.id = $1
	`, resourceID)
	return scanContributorResource(row)
}

func (r *contributorGroupRepository) UpdateResource(ctx context.Context, resourceID, ownerUserID int64, req service.SubmitContributorResourceRequest, status string) (*service.ContributorResource, error) {
	credentials, err := json.Marshal(req.Credentials)
	if err != nil {
		return nil, err
	}
	extra, err := json.Marshal(req.Extra)
	if err != nil {
		return nil, err
	}
	result, err := r.db.ExecContext(ctx, `
		UPDATE accounts a SET name = $1, platform = $2, type = $3, credentials = $4::jsonb, extra = $5::jsonb, updated_at = NOW()
		FROM contributor_resources cr
		WHERE cr.id = $6 AND cr.account_id = a.id AND cr.owner_user_id = $7
	`, req.Name, req.Platform, req.Type, string(credentials), string(extra), resourceID, ownerUserID)
	if err != nil {
		return nil, err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return nil, service.ErrContributorNotAuthorized
	}
	if _, err := r.db.ExecContext(ctx, `
		UPDATE contributor_resources SET review_status = $1, resource_version = resource_version + 1, updated_at = NOW()
		WHERE id = $2 AND owner_user_id = $3
	`, status, resourceID, ownerUserID); err != nil {
		return nil, err
	}
	_, _ = r.db.ExecContext(ctx, `
		INSERT INTO scheduler_outbox (event_type, account_id, group_id, payload)
		SELECT $1, cr.account_id, cr.group_id, jsonb_build_object('group_ids', jsonb_build_array(cr.group_id))
		FROM contributor_resources cr WHERE cr.id = $2
	`, service.SchedulerOutboxEventAccountChanged, resourceID)
	return r.GetResource(ctx, resourceID)
}

func (r *contributorGroupRepository) SetResourceReview(ctx context.Context, resourceID int64, status, reason string, reviewedBy int64) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE contributor_resources
		SET review_status = $1, disabled_reason = $2, reviewed_by = $3, reviewed_at = NOW(), updated_at = NOW()
		WHERE id = $4
	`, status, reason, reviewedBy, resourceID)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return service.ErrContributorResourceNotFound
	}
	return nil
}

func (r *contributorGroupRepository) DisableResource(ctx context.Context, resourceID int64, reason string) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE contributor_resources
		SET review_status = $1, disabled_reason = $2, reviewed_by = NULL, reviewed_at = NOW(), updated_at = NOW()
		WHERE id = $3
	`, service.ContributorResourceStatusDisabled, reason, resourceID)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return service.ErrContributorResourceNotFound
	}
	_, _ = r.db.ExecContext(ctx, `
		INSERT INTO scheduler_outbox (event_type, account_id, group_id, payload)
		SELECT $1, cr.account_id, cr.group_id, jsonb_build_object('group_ids', jsonb_build_array(cr.group_id))
		FROM contributor_resources cr WHERE cr.id = $2
	`, service.SchedulerOutboxEventAccountChanged, resourceID)
	return nil
}

func (r *contributorGroupRepository) TransferResource(ctx context.Context, resourceID, newOwnerUserID int64) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE contributor_resources cr
		SET owner_user_id = $1, updated_at = NOW()
		WHERE cr.id = $2
		  AND EXISTS (SELECT 1 FROM contributor_group_members m WHERE m.group_id = cr.group_id AND m.user_id = $1 AND m.status = 'active')
	`, newOwnerUserID, resourceID)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return service.ErrContributorNotAuthorized
	}
	return nil
}

func (r *contributorGroupRepository) ListResources(ctx context.Context, groupID int64, ownerUserID *int64) ([]service.ContributorResource, error) {
	query := `
		SELECT cr.id, cr.group_id, cr.account_id, cr.owner_user_id, cr.review_status, cr.resource_version,
		       cr.submitted_at, cr.reviewed_at, cr.reviewed_by, cr.disabled_reason,
		       a.name, a.notes, a.platform, a.type, a.credentials, a.extra, a.status, a.concurrency, a.priority, a.rate_multiplier, a.schedulable
		FROM contributor_resources cr JOIN accounts a ON a.id = cr.account_id WHERE cr.group_id = $1`
	args := []any{groupID}
	if ownerUserID != nil {
		query += " AND cr.owner_user_id = $2"
		args = append(args, *ownerUserID)
	}
	query += " ORDER BY cr.created_at DESC, cr.id DESC"
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]service.ContributorResource, 0)
	for rows.Next() {
		item, err := scanContributorResource(rows)
		if err != nil {
			return nil, err
		}
		item.Account = service.MaskContributorAccount(item.Account)
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *contributorGroupRepository) ListRevenue(ctx context.Context, userID int64, filter service.ContributorRevenueFilter) (service.ContributorRevenuePage, error) {
	query := `SELECT id, usage_log_id, request_id, api_key_id, group_id, account_id, owner_user_id, entry_type, gross_amount, rebate_rate_percent, rebate_amount, balance_before, balance_after, reversal_of, created_at FROM contributor_revenue_ledger WHERE owner_user_id = $1`
	args := []any{userID}
	arg := 2
	if filter.GroupID != nil {
		query += fmt.Sprintf(" AND group_id = $%d", arg)
		args = append(args, *filter.GroupID)
		arg++
	}
	if filter.EntryType != "" {
		query += fmt.Sprintf(" AND entry_type = $%d", arg)
		args = append(args, filter.EntryType)
		arg++
	}
	query += " ORDER BY created_at DESC, id DESC"
	if filter.PageSize > 0 {
		query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", arg, arg+1)
		args = append(args, filter.PageSize, max(0, (filter.Page-1)*filter.PageSize))
	}
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return service.ContributorRevenuePage{}, err
	}
	defer rows.Close()
	page := service.ContributorRevenuePage{Items: make([]service.ContributorRevenueLedgerEntry, 0)}
	for rows.Next() {
		var item service.ContributorRevenueLedgerEntry
		var usageLogID, groupID, accountID, reversalOf sql.NullInt64
		var before, after sql.NullFloat64
		if err := rows.Scan(&item.ID, &usageLogID, &item.RequestID, &item.APIKeyID, &groupID, &accountID, &item.OwnerUserID, &item.EntryType, &item.GrossAmount, &item.RebateRatePercent, &item.RebateAmount, &before, &after, &reversalOf, &item.CreatedAt); err != nil {
			return page, err
		}
		item.UsageLogID, item.GroupID, item.AccountID, item.ReversalOf = nullableInt64(usageLogID), nullableInt64(groupID), nullableInt64(accountID), nullableInt64(reversalOf)
		item.BalanceBefore, item.BalanceAfter = nullableFloat(before), nullableFloat(after)
		page.Items = append(page.Items, item)
		page.TotalGross += item.GrossAmount
		page.TotalRebate += item.RebateAmount
	}
	if err := rows.Err(); err != nil {
		return page, err
	}
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM contributor_revenue_ledger WHERE owner_user_id = $1`, userID).Scan(&page.Total); err != nil {
		return page, err
	}
	_ = r.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(remaining_amount), 0) FROM contributor_revenue_debts WHERE user_id = $1 AND status = 'open'`, userID).Scan(&page.OpenDebt)
	return page, nil
}

func (r *contributorGroupRepository) ListDebts(ctx context.Context, userID int64) ([]service.ContributorRevenueDebt, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, source_ledger_id, amount, remaining_amount, status, settled_at
		FROM contributor_revenue_debts WHERE user_id = $1 ORDER BY created_at DESC, id DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]service.ContributorRevenueDebt, 0)
	for rows.Next() {
		var item service.ContributorRevenueDebt
		if err := rows.Scan(&item.ID, &item.UserID, &item.SourceLedgerID, &item.Amount, &item.RemainingAmount, &item.Status, &item.SettledAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *contributorGroupRepository) ReverseRevenue(ctx context.Context, ledgerID int64) error {
	if r == nil || r.db == nil {
		return errors.New("contributor group repository is unavailable")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var requestID string
	var apiKeyID, ownerID int64
	var groupID, accountID sql.NullInt64
	var rebate float64
	if err := tx.QueryRowContext(ctx, `
		SELECT request_id, api_key_id, group_id, account_id, owner_user_id, rebate_amount
		FROM contributor_revenue_ledger
		WHERE id = $1 AND entry_type = 'rebate'
		FOR UPDATE
	`, ledgerID).Scan(&requestID, &apiKeyID, &groupID, &accountID, &ownerID, &rebate); err != nil {
		return err
	}
	var exists int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM contributor_revenue_ledger WHERE reversal_of = $1 AND entry_type = 'reversal'`, ledgerID).Scan(&exists)
	if err == nil {
		return service.ErrContributorRevenueAlreadyReversed
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	var before float64
	if err := tx.QueryRowContext(ctx, `SELECT balance FROM users WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, ownerID).Scan(&before); err != nil {
		return err
	}
	debit := rebate
	if debit > before {
		debit = before
	}
	if debit < 0 {
		debit = 0
	}
	after := before - debit
	if _, err := tx.ExecContext(ctx, `UPDATE users SET balance = $1, updated_at = NOW() WHERE id = $2`, after, ownerID); err != nil {
		return err
	}
	var reversalID int64
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO contributor_revenue_ledger
			(request_id, api_key_id, group_id, account_id, owner_user_id, entry_type,
			 gross_amount, rebate_rate_percent, rebate_amount, balance_before, balance_after, reversal_of)
		VALUES ($1, $2, $3, $4, $5, 'reversal', $6, 0, $7, $8, $9, $10)
		RETURNING id
	`, fmt.Sprintf("reversal:%d:%s", ledgerID, requestID), apiKeyID, nullableSQLInt64(groupID), nullableSQLInt64(accountID), ownerID,
		rebate, -rebate, before, after, ledgerID).Scan(&reversalID); err != nil {
		return err
	}
	shortfall := rebate - debit
	if shortfall > 0 {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO contributor_revenue_debts (user_id, source_ledger_id, amount, remaining_amount, status)
			VALUES ($1, $2, $3, $3, 'open')
			ON CONFLICT (source_ledger_id) DO NOTHING
		`, ownerID, reversalID, shortfall); err != nil {
			return err
		}
	}
	return tx.Commit()
}

type contributorRowScanner interface{ Scan(dest ...any) error }

func scanContributorGroup(row contributorRowScanner) (*service.ContributorGroup, error) {
	var item service.ContributorGroup
	var approvedAt sql.NullTime
	var approvedBy sql.NullInt64
	if err := row.Scan(&item.ID, &item.GroupID, &item.CreatorUserID, &item.ReviewMode, &item.ReviewStatus,
		&item.ProposedRateMultiplier, &item.ApprovedRateMultiplier, &item.RebateRatePercent,
		&approvedAt, &approvedBy, &item.RejectionReason, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrContributorGroupNotFound
		}
		return nil, err
	}
	item.ApprovedAt, item.ApprovedBy = nullableTime(approvedAt), nullableInt64(approvedBy)
	return &item, nil
}

func scanContributorMember(row contributorRowScanner) (*service.ContributorGroupMember, error) {
	var item service.ContributorGroupMember
	var invitedBy sql.NullInt64
	var joinedAt, removedAt sql.NullTime
	if err := row.Scan(&item.ID, &item.GroupID, &item.UserID, &item.Role, &item.Status, &invitedBy, &joinedAt, &removedAt); err != nil {
		return nil, err
	}
	item.InvitedBy, item.JoinedAt, item.RemovedAt = nullableInt64(invitedBy), nullableTime(joinedAt), nullableTime(removedAt)
	return &item, nil
}

func scanContributorResource(row contributorRowScanner) (*service.ContributorResource, error) {
	var item service.ContributorResource
	var reviewedAt sql.NullTime
	var reviewedBy sql.NullInt64
	var account service.Account
	var credentials, extra []byte
	var rateMultiplier float64
	if err := row.Scan(&item.ID, &item.GroupID, &item.AccountID, &item.OwnerUserID, &item.ReviewStatus, &item.ResourceVersion,
		&item.SubmittedAt, &reviewedAt, &reviewedBy, &item.DisabledReason,
		&account.Name, &account.Notes, &account.Platform, &account.Type, &credentials, &extra, &account.Status,
		&account.Concurrency, &account.Priority, &rateMultiplier, &account.Schedulable); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrContributorResourceNotFound
		}
		return nil, err
	}
	if err := json.Unmarshal(credentials, &account.Credentials); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(extra, &account.Extra); err != nil {
		return nil, err
	}
	account.ID = item.AccountID
	account.RateMultiplier = &rateMultiplier
	item.ReviewedAt, item.ReviewedBy, account.CreatedAt, account.UpdatedAt = nullableTime(reviewedAt), nullableInt64(reviewedBy), item.SubmittedAt, item.SubmittedAt
	item.Account = &account
	return &item, nil
}

func nullableInt64(v sql.NullInt64) *int64 {
	if !v.Valid {
		return nil
	}
	return &v.Int64
}
func nullableFloat(v sql.NullFloat64) *float64 {
	if !v.Valid {
		return nil
	}
	return &v.Float64
}
func nullableTime(v sql.NullTime) *time.Time {
	if !v.Valid {
		return nil
	}
	return &v.Time
}
func nullableSQLInt64(v sql.NullInt64) any {
	if !v.Valid {
		return nil
	}
	return v.Int64
}
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
