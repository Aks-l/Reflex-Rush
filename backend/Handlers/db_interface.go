package handlers

import (
	"context"
	"database/sql"
)

// DBExecutor defines the interface for database operations needed by handlers.
// This abstraction allows handlers to be tested with mock implementations
// while still working with real *sql.DB in production.
//
// The interface includes methods for starting transactions, querying single rows,
// querying multiple rows, and executing statements that modify data.
//
// Usage in production:
//
//	db := sql.Open(...)
//	handler := ScoreHandler(db)
//
// Usage in tests:
//
//	mock := &MockDB{...}
//	handler := ScoreHandler(mock)
type DBExecutor interface {
	// BeginTx starts a new database transaction with the given context and options
	BeginTx(ctx context.Context, opts *sql.TxOptions) (TxExecutor, error)

	// QueryRowContext executes a query that returns at most one row.
	// Used for single-record queries.
	QueryRowContext(ctx context.Context, query string, args ...interface{}) RowScanner

	// QueryContext executes a query that returns multiple rows.
	// Used for fetching lists of records.
	QueryContext(ctx context.Context, query string, args ...interface{}) (RowsScanner, error)

	// ExecContext executes a query that doesnt return rows.
	// Used for modifying data.
	ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
}

// TxExecutor defines the interface for database transaction operations.
// Used to abstract *sql.Tx for transaction management in handlers.
type TxExecutor interface {
	// QueryRowContext executes a query within a transaction that returns at most one row
	QueryRowContext(ctx context.Context, query string, args ...interface{}) RowScanner

	// ExecContext executes a query within a transaction that doesn't return rows
	ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)

	// Commit commits the transaction, making all changes permanent
	Commit() error

	// Rollback rolls back the transaction, discarding all changes
	Rollback() error
}

// RowScanner defines the interface for scanning a single database row.
// Used to abstract *sql.Row for single-row queries in handlers.
type RowScanner interface {
	// Scan copies the columns from the matched row into the values pointed at by dest
	Scan(dest ...interface{}) error
}

// RowsScanner defines the interface for scanning multiple database rows.
// This abstraction allows us to mock *sql.Rows behavior in tests.
type RowsScanner interface {
	// Next prepares the next result row for reading with Scan
	Next() bool

	// Scan copies the columns from the current row into the values pointed at by dest
	Scan(dest ...interface{}) error

	// Close closes the rows, preventing further enumeration
	Close() error

	// Err returns the error, if any, that was encountered during iteration
	Err() error
}

// SQLDBAdapter wraps *sql.DB to implement the DBExecutor interface.
// Used for database operations.
type SQLDBAdapter struct {
	DB *sql.DB
}

func (s *SQLDBAdapter) BeginTx(ctx context.Context, opts *sql.TxOptions) (TxExecutor, error) {
	tx, err := s.DB.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &SQLTxAdapter{Tx: tx}, nil
}

func (s *SQLDBAdapter) QueryRowContext(ctx context.Context, query string, args ...interface{}) RowScanner {
	return &SQLRowAdapter{Row: s.DB.QueryRowContext(ctx, query, args...)}
}

func (s *SQLDBAdapter) QueryContext(ctx context.Context, query string, args ...interface{}) (RowsScanner, error) {
	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return &SQLRowsAdapter{Rows: rows}, nil
}

func (s *SQLDBAdapter) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	return s.DB.ExecContext(ctx, query, args...)
}

// SQLTxAdapter wraps *sql.Tx to implement the TxExecutor interface.
// Used for transaction management.
type SQLTxAdapter struct {
	Tx *sql.Tx
}

func (s *SQLTxAdapter) QueryRowContext(ctx context.Context, query string, args ...interface{}) RowScanner {
	return &SQLRowAdapter{Row: s.Tx.QueryRowContext(ctx, query, args...)}
}

func (s *SQLTxAdapter) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	return s.Tx.ExecContext(ctx, query, args...)
}

func (s *SQLTxAdapter) Commit() error {
	return s.Tx.Commit()
}

func (s *SQLTxAdapter) Rollback() error {
	return s.Tx.Rollback()
}

// SQLRowAdapter wraps *sql.Row to implement the RowScanner interface.
// Used for single-row scanning.
type SQLRowAdapter struct {
	Row *sql.Row
}

func (s *SQLRowAdapter) Scan(dest ...interface{}) error {
	return s.Row.Scan(dest...)
}

// SQLRowsAdapter wraps *sql.Rows to implement the RowsScanner interface.
// Used for multi-row scanning.
type SQLRowsAdapter struct {
	Rows *sql.Rows
}

func (s *SQLRowsAdapter) Next() bool {
	return s.Rows.Next()
}

func (s *SQLRowsAdapter) Scan(dest ...interface{}) error {
	return s.Rows.Scan(dest...)
}

func (s *SQLRowsAdapter) Close() error {
	return s.Rows.Close()
}

func (s *SQLRowsAdapter) Err() error {
	return s.Rows.Err()
}
