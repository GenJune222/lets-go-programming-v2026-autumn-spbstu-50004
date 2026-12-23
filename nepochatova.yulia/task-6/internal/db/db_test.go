package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/GenJune222/task-6/internal/db"
)

const (
	queryGetNames       = "SELECT name FROM users"
	queryGetUniqueNames = "SELECT DISTINCT name FROM users"
	columnName          = "name"
)

var (
	errQueryFailed = errors.New("query failed")
	errCursor      = errors.New("cursor reading error")
)

type dbTestCase struct {
	name        string
	setup       func(mock sqlmock.Sqlmock)
	want        []string
	wantErr     error
	wantErrPart string
}

func buildDBCases(query string) []dbTestCase {
	return []dbTestCase{
		{
			name: "success",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnRows(
					sqlmock.NewRows([]string{columnName}).
						AddRow("Ivan").
						AddRow("Gena"),
				)
			},
			want: []string{"Ivan", "Gena"},
		},
		{
			name: "empty result",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnRows(
					sqlmock.NewRows([]string{columnName}),
				)
			},
			want: nil,
		},
		{
			name: "query error",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnError(errQueryFailed)
			},
			wantErr:     errQueryFailed,
			wantErrPart: "db query",
		},
		{
			name: "scan error on NULL",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnRows(
					sqlmock.NewRows([]string{columnName}).AddRow(nil),
				)
			},
			wantErrPart: "rows scanning",
		},
		{
			name: "rows error on second row",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnRows(
					sqlmock.NewRows([]string{columnName}).
						AddRow("Ivan").
						AddRow("Gena").
						RowError(1, errCursor),
				)
			},
			wantErr:     errCursor,
			wantErrPart: "rows error",
		},
	}
}

func executeDBCase(t *testing.T, tc dbTestCase, call func(db.DBService) ([]string, error)) {
	t.Helper()

	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	defer func() { _ = mockDB.Close() }()

	tc.setup(mock)

	got, err := call(db.New(mockDB))

	if tc.wantErr != nil {
		require.ErrorIs(t, err, tc.wantErr)
	}

	if tc.wantErrPart != "" {
		require.ErrorContains(t, err, tc.wantErrPart)
	}

	if tc.wantErr != nil || tc.wantErrPart != "" {
		require.Nil(t, got)
	} else {
		require.NoError(t, err)
		require.Equal(t, tc.want, got)
	}

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, tc := range buildDBCases(queryGetNames) {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			executeDBCase(t, tc, func(srv db.DBService) ([]string, error) {
				return srv.GetNames()
			})
		})
	}
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	for _, tc := range buildDBCases(queryGetUniqueNames) {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			executeDBCase(t, tc, func(srv db.DBService) ([]string, error) {
				return srv.GetUniqueNames()
			})
		})
	}
}
