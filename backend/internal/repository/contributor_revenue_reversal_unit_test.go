//go:build unit

package repository

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func TestReverseContributorRevenueDebitsAvailableBalance(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(`(?s)SELECT request_id, api_key_id, group_id, account_id, owner_user_id, rebate_amount`).
		WithArgs(int64(41)).
		WillReturnRows(sqlmock.NewRows([]string{"request_id", "api_key_id", "group_id", "account_id", "owner_user_id", "rebate_amount"}).
			AddRow("request-1", int64(10), int64(7), int64(8), int64(9), 9.0))
	mock.ExpectQuery(`SELECT 1 FROM contributor_revenue_ledger`).WithArgs(int64(41)).WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(`SELECT balance FROM users`).WithArgs(int64(9)).
		WillReturnRows(sqlmock.NewRows([]string{"balance"}).AddRow(12.0))
	mock.ExpectExec(`UPDATE users SET balance`).WithArgs(3.0, int64(9)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`(?s)INSERT INTO contributor_revenue_ledger`).
		WithArgs("reversal:41:request-1", int64(10), int64(7), int64(8), int64(9), 9.0, -9.0, 12.0, 3.0, int64(41)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(42)))
	mock.ExpectCommit()

	err = (&contributorGroupRepository{db: db}).ReverseRevenue(context.Background(), 41)
	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestReverseContributorRevenueCreatesDebtForShortfall(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(`(?s)SELECT request_id, api_key_id, group_id, account_id, owner_user_id, rebate_amount`).
		WithArgs(int64(41)).
		WillReturnRows(sqlmock.NewRows([]string{"request_id", "api_key_id", "group_id", "account_id", "owner_user_id", "rebate_amount"}).
			AddRow("request-1", int64(10), int64(7), int64(8), int64(9), 9.0))
	mock.ExpectQuery(`SELECT 1 FROM contributor_revenue_ledger`).WithArgs(int64(41)).WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(`SELECT balance FROM users`).WithArgs(int64(9)).
		WillReturnRows(sqlmock.NewRows([]string{"balance"}).AddRow(2.0))
	mock.ExpectExec(`UPDATE users SET balance`).WithArgs(0.0, int64(9)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`(?s)INSERT INTO contributor_revenue_ledger`).
		WithArgs("reversal:41:request-1", int64(10), int64(7), int64(8), int64(9), 9.0, -9.0, 2.0, 0.0, int64(41)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(42)))
	mock.ExpectExec(`(?s)INSERT INTO contributor_revenue_debts`).
		WithArgs(int64(9), int64(42), 7.0).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err = (&contributorGroupRepository{db: db}).ReverseRevenue(context.Background(), 41)
	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestReverseContributorRevenueRejectsDuplicateReversal(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(`(?s)SELECT request_id, api_key_id, group_id, account_id, owner_user_id, rebate_amount`).
		WithArgs(int64(41)).
		WillReturnRows(sqlmock.NewRows([]string{"request_id", "api_key_id", "group_id", "account_id", "owner_user_id", "rebate_amount"}).
			AddRow("request-1", int64(10), int64(7), int64(8), int64(9), 9.0))
	mock.ExpectQuery(`SELECT 1 FROM contributor_revenue_ledger`).WithArgs(int64(41)).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(1))
	mock.ExpectRollback()

	err = (&contributorGroupRepository{db: db}).ReverseRevenue(context.Background(), 41)
	require.ErrorIs(t, err, service.ErrContributorRevenueAlreadyReversed)
	require.NoError(t, mock.ExpectationsWereMet())
}
