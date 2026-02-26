// Package database provides database adapter implementations for D3-Mail
package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type Database interface {
	Query(ctx context.Context, query string, args ...interface{}) (Rows, error)
	QueryRow(ctx context.Context, query string, args ...interface{}) Row
	Exec(ctx context.Context, query string, args ...interface{}) (Result, error)
	ExecContext(ctx context.Context, query string, args ...interface{}) (Result, error)
	Prepare(ctx context.Context, query string) (Stmt, error)
	Begin(ctx context.Context) (Tx, error)
	Close() error
	Ping(ctx context.Context) error
}

type Rows interface {
	Close() error
	Next() bool
	Scan(dest ...interface{}) error
	Columns() ([]string, error)
	Err() error
}

type Row interface {
	Scan(dest ...interface{}) error
}

type Result interface {
	LastInsertId() (int64, error)
	RowsAffected() (int64, error)
}

type Stmt interface {
	Close() error
	Exec(ctx context.Context, args ...interface{}) (Result, error)
	Query(ctx context.Context, args ...interface{}) (Rows, error)
	QueryRow(ctx context.Context, args ...interface{}) Row
}

type Tx interface {
	Commit() error
	Rollback() error
	Exec(ctx context.Context, query string, args ...interface{}) (Result, error)
	Query(ctx context.Context, query string, args ...interface{}) (Rows, error)
	QueryRow(ctx context.Context, query string, args ...interface{}) Row
	Prepare(ctx context.Context, query string) (Stmt, error)
}

type Config struct {
	URL         string
	MaxConns    int
	MinConns    int
	IdleTimeout time.Duration
}

func New(cfg Config) (Database, error) {
	db, err := sql.Open("sqlite", cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db.SetMaxOpenConns(cfg.MaxConns)
	db.SetMaxIdleConns(cfg.MinConns)
	db.SetConnMaxIdleTime(cfg.IdleTimeout)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &dbAdapter{db: db}, nil
}

func NewInMemory() (Database, error) {
	return New(Config{
		URL:         "file::memory:?cache=shared",
		MaxConns:    10,
		MinConns:    2,
		IdleTimeout: 300 * time.Second,
	})
}

func NewFile(path string) (Database, error) {
	return New(Config{
		URL:         fmt.Sprintf("file:%s", path),
		MaxConns:    10,
		MinConns:    2,
		IdleTimeout: 300 * time.Second,
	})
}

type dbAdapter struct {
	db *sql.DB
}

func (d *dbAdapter) Query(ctx context.Context, query string, args ...interface{}) (Rows, error) {
	rows, err := d.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return &rowsAdapter{rows: rows}, nil
}

func (d *dbAdapter) QueryRow(ctx context.Context, query string, args ...interface{}) Row {
	return d.db.QueryRowContext(ctx, query, args...)
}

func (d *dbAdapter) Exec(ctx context.Context, query string, args ...interface{}) (Result, error) {
	res, err := d.db.ExecContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return &resultAdapter{res: res}, nil
}

func (d *dbAdapter) ExecContext(ctx context.Context, query string, args ...interface{}) (Result, error) {
	return d.Exec(ctx, query, args...)
}

func (d *dbAdapter) Prepare(ctx context.Context, query string) (Stmt, error) {
	stmt, err := d.db.PrepareContext(ctx, query)
	if err != nil {
		return nil, err
	}
	return &stmtAdapter{stmt: stmt}, nil
}

func (d *dbAdapter) Begin(ctx context.Context) (Tx, error) {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	return &txAdapter{tx: tx}, nil
}

func (d *dbAdapter) Close() error {
	return d.db.Close()
}

func (d *dbAdapter) Ping(ctx context.Context) error {
	return d.db.PingContext(ctx)
}

type rowsAdapter struct {
	rows *sql.Rows
}

func (r *rowsAdapter) Close() error {
	return r.rows.Close()
}

func (r *rowsAdapter) Next() bool {
	return r.rows.Next()
}

func (r *rowsAdapter) Scan(dest ...interface{}) error {
	return r.rows.Scan(dest...)
}

func (r *rowsAdapter) Columns() ([]string, error) {
	return r.rows.Columns()
}

func (r *rowsAdapter) Err() error {
	return r.rows.Err()
}

type resultAdapter struct {
	res sql.Result
}

func (r *resultAdapter) LastInsertId() (int64, error) {
	return r.res.LastInsertId()
}

func (r *resultAdapter) RowsAffected() (int64, error) {
	return r.res.RowsAffected()
}

type stmtAdapter struct {
	stmt *sql.Stmt
}

func (s *stmtAdapter) Close() error {
	return s.stmt.Close()
}

func (s *stmtAdapter) Exec(ctx context.Context, args ...interface{}) (Result, error) {
	res, err := s.stmt.ExecContext(ctx, args...)
	if err != nil {
		return nil, err
	}
	return &resultAdapter{res: res}, nil
}

func (s *stmtAdapter) Query(ctx context.Context, args ...interface{}) (Rows, error) {
	rows, err := s.stmt.QueryContext(ctx, args...)
	if err != nil {
		return nil, err
	}
	return &rowsAdapter{rows: rows}, nil
}

func (s *stmtAdapter) QueryRow(ctx context.Context, args ...interface{}) Row {
	return s.stmt.QueryRowContext(ctx, args...)
}

type txAdapter struct {
	tx *sql.Tx
}

func (t *txAdapter) Commit() error {
	return t.tx.Commit()
}

func (t *txAdapter) Rollback() error {
	return t.tx.Rollback()
}

func (t *txAdapter) Exec(ctx context.Context, query string, args ...interface{}) (Result, error) {
	res, err := t.tx.ExecContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return &resultAdapter{res: res}, nil
}

func (t *txAdapter) Query(ctx context.Context, query string, args ...interface{}) (Rows, error) {
	rows, err := t.tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return &rowsAdapter{rows: rows}, nil
}

func (t *txAdapter) QueryRow(ctx context.Context, query string, args ...interface{}) Row {
	return t.tx.QueryRowContext(ctx, query, args...)
}

func (t *txAdapter) Prepare(ctx context.Context, query string) (Stmt, error) {
	stmt, err := t.tx.PrepareContext(ctx, query)
	if err != nil {
		return nil, err
	}
	return &stmtAdapter{stmt: stmt}, nil
}
