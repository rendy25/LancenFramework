// Package query centralizes SQL and uses standard database/sql drivers.
package query

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
)

type Registry struct{ statements map[string]string }

func Load(fsys fs.FS, root string) (*Registry, error) {
	r := &Registry{map[string]string{}}
	e := fs.WalkDir(fsys, root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() || path.Ext(p) != ".sql" {
			return nil
		}
		name := strings.TrimPrefix(p, root+"/")
		if root == "." {
			name = p
		}
		key := strings.ReplaceAll(strings.TrimSuffix(name, ".sql"), "/", ".")
		b, e := fs.ReadFile(fsys, p)
		if e != nil {
			return e
		}
		if _, ok := r.statements[key]; ok {
			return fmt.Errorf("duplicate query %s", key)
		}
		if strings.TrimSpace(string(b)) == "" {
			return fmt.Errorf("empty query %s", key)
		}
		r.statements[key] = string(b)
		return nil
	})
	if e != nil {
		return nil, e
	}
	return r, nil
}
func (r *Registry) SQL(name string) (string, error) {
	s, ok := r.statements[name]
	if !ok {
		return "", fmt.Errorf("unknown SQL: %s", name)
	}
	return s, nil
}
func (r *Registry) Names() []string {
	a := make([]string, 0, len(r.statements))
	for k := range r.statements {
		a = append(a, k)
	}
	sort.Strings(a)
	return a
}

type Executor interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}
type DB struct {
	Pool     *sql.DB
	Registry *Registry
}

func (d DB) Exec(ctx context.Context, name string, args ...any) (sql.Result, error) {
	return Exec(ctx, d.Pool, d.Registry, name, args...)
}
func Exec(ctx context.Context, e Executor, r *Registry, name string, args ...any) (sql.Result, error) {
	s, err := r.SQL(name)
	if err != nil {
		return nil, err
	}
	return e.ExecContext(ctx, s, args...)
}
func Query[T any](ctx context.Context, e Executor, r *Registry, name string, scan func(*sql.Rows) (T, error), args ...any) ([]T, error) {
	s, err := r.SQL(name)
	if err != nil {
		return nil, err
	}
	rows, err := e.QueryContext(ctx, s, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []T{}
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (d DB) Transaction(ctx context.Context, f func(*sql.Tx) error) error {
	tx, e := d.Pool.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = f(tx); e != nil {
		return e
	}
	return tx.Commit()
}

// First reads at most one row and returns sql.ErrNoRows if absent.
func First[T any](ctx context.Context, e Executor, r *Registry, name string, scan func(*sql.Rows) (T, error), args ...any) (T, error) {
	var zero T
	s, err := r.SQL(name)
	if err != nil {
		return zero, err
	}
	rows, err := e.QueryContext(ctx, s, args...)
	if err != nil {
		return zero, err
	}
	defer rows.Close()
	if !rows.Next() {
		if err = rows.Err(); err != nil {
			return zero, err
		}
		return zero, sql.ErrNoRows
	}
	return scan(rows)
}
