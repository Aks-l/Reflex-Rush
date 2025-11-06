package handlers

import (
	"context"
	"database/sql"
)

// MockDB implements the DBExecutor interface for testing purposes.
// Implements the DBExecutor, TxExecutor, RowScanner, and RowsScanner interfaces,
// defined in db_interface.go
//
// Usage:
// In tests, first create instances of MockDB, MockTx, MockRow, and MockRows
// then set the function fields to define custom behavior for each method.
type MockDB struct {
	BeginTxFunc         func(ctx context.Context, opts *sql.TxOptions) (TxExecutor, error)
	QueryRowContextFunc func(ctx context.Context, query string, args ...interface{}) RowScanner
	QueryContextFunc    func(ctx context.Context, query string, args ...interface{}) (RowsScanner, error)
	ExecContextFunc     func(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
}

func (m *MockDB) BeginTx(ctx context.Context, opts *sql.TxOptions) (TxExecutor, error) {
	if m.BeginTxFunc != nil {
		return m.BeginTxFunc(ctx, opts)
	}
	return &MockTx{}, nil
}

func (m *MockDB) QueryRowContext(ctx context.Context, query string, args ...interface{}) RowScanner {
	if m.QueryRowContextFunc != nil {
		return m.QueryRowContextFunc(ctx, query, args...)
	}
	return &MockRow{}
}

func (m *MockDB) QueryContext(ctx context.Context, query string, args ...interface{}) (RowsScanner, error) {
	if m.QueryContextFunc != nil {
		return m.QueryContextFunc(ctx, query, args...)
	}
	return &MockRows{}, nil
}

func (m *MockDB) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	if m.ExecContextFunc != nil {
		return m.ExecContextFunc(ctx, query, args...)
	}
	return &MockResult{}, nil
}

type MockTx struct {
	QueryRowContextFunc func(ctx context.Context, query string, args ...interface{}) RowScanner
	ExecContextFunc     func(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
	CommitFunc          func() error
	RollbackFunc        func() error
}

func (m *MockTx) QueryRowContext(ctx context.Context, query string, args ...interface{}) RowScanner {
	if m.QueryRowContextFunc != nil {
		return m.QueryRowContextFunc(ctx, query, args...)
	}
	return &MockRow{}
}

func (m *MockTx) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	if m.ExecContextFunc != nil {
		return m.ExecContextFunc(ctx, query, args...)
	}
	return &MockResult{}, nil
}

func (m *MockTx) Commit() error {
	if m.CommitFunc != nil {
		return m.CommitFunc()
	}
	return nil
}

func (m *MockTx) Rollback() error {
	if m.RollbackFunc != nil {
		return m.RollbackFunc()
	}
	return nil
}

type MockRow struct {
	ScanFunc func(dest ...interface{}) error
}

func (m *MockRow) Scan(dest ...interface{}) error {
	if m.ScanFunc != nil {
		return m.ScanFunc(dest...)
	}
	return nil
}

type MockRows struct {
	NextFunc  func() bool
	ScanFunc  func(dest ...interface{}) error
	CloseFunc func() error
	ErrFunc   func() error
}

func (m *MockRows) Next() bool {
	if m.NextFunc != nil {
		return m.NextFunc()
	}
	return false
}

func (m *MockRows) Scan(dest ...interface{}) error {
	if m.ScanFunc != nil {
		return m.ScanFunc(dest...)
	}
	return nil
}

func (m *MockRows) Close() error {
	if m.CloseFunc != nil {
		return m.CloseFunc()
	}
	return nil
}

func (m *MockRows) Err() error {
	if m.ErrFunc != nil {
		return m.ErrFunc()
	}
	return nil
}

type MockResult struct{}

func (m *MockResult) LastInsertId() (int64, error) {
	return 0, nil
}

func (m *MockResult) RowsAffected() (int64, error) {
	return 1, nil
}
