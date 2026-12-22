/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaSql

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

// sqlExecResult holds the outcome of executing one SQL statement.
type sqlExecResult struct {
	isResultSet  bool
	columns      []string
	rows         [][]any
	updateCount  int64
	lastInsertID int64
}

// sqlTxContext wraps a *sql.DB and optional active *sql.Tx for a Connection.
type sqlTxContext struct {
	mu         sync.Mutex
	db         *sql.DB
	tx         *sql.Tx
	autoCommit bool
	readOnly   bool
	closed     bool
}

// parseJDBCURLToDSN parses a JDBC URL into a Go database/sql driver name and DSN.
func parseJDBCURLToDSN(rawURL string) (string, string, error) {
	u := strings.TrimSpace(rawURL)
	if u == "" || !strings.HasPrefix(strings.ToLower(u), "jdbc:") {
		return "", "", fmt.Errorf("No suitable driver found for %s", rawURL)
	}
	rest := u[5:]
	colonIdx := strings.IndexByte(rest, ':')
	if colonIdx <= 0 {
		return "", "", fmt.Errorf("Invalid JDBC URL: %s", rawURL)
	}
	subprotocol := strings.ToLower(rest[:colonIdx])
	subname := strings.TrimSpace(rest[colonIdx+1:])

	switch subprotocol {
	case "sqlite":
		if subname == "" || subname == ":memory:" || strings.EqualFold(subname, "file::memory:") {
			return "sqlite", ":memory:", nil
		}
		return "sqlite", subname, nil

	case "memory", "mem":
		if subname == "" || subname == ":memory:" {
			return "sqlite", ":memory:", nil
		}
		return "sqlite", fmt.Sprintf("file:%s?mode=memory&cache=shared", subname), nil

	case "h2":
		if strings.HasPrefix(strings.ToLower(subname), "mem:") {
			name := subname[4:]
			if name == "" {
				return "sqlite", ":memory:", nil
			}
			return "sqlite", fmt.Sprintf("file:h2_%s?mode=memory&cache=shared", name), nil
		}
		if strings.HasPrefix(strings.ToLower(subname), "file:") {
			return "sqlite", subname[5:], nil
		}
		return "sqlite", fmt.Sprintf("file:h2_%s?mode=memory&cache=shared", subname), nil

	case "derby":
		if strings.HasPrefix(strings.ToLower(subname), "memory:") {
			name := subname[7:]
			if name == "" {
				return "sqlite", ":memory:", nil
			}
			return "sqlite", fmt.Sprintf("file:derby_%s?mode=memory&cache=shared", name), nil
		}
		return "sqlite", fmt.Sprintf("file:derby_%s?mode=memory&cache=shared", subname), nil

	default:
		if subname == "" || subname == ":memory:" {
			return "sqlite", ":memory:", nil
		}
		return "sqlite", fmt.Sprintf("file:%s_%s?mode=memory&cache=shared", subprotocol, subname), nil
	}
}

func openSQLTxContext(rawURL string) (*sqlTxContext, error) {
	driverName, dsn, err := parseJDBCURLToDSN(rawURL)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, err
	}
	// SQLite works best with a single connection per JDBC Connection object
	// (and :memory: databases require a single connection to retain state).
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &sqlTxContext{
		db:         db,
		autoCommit: true,
		readOnly:   false,
	}, nil
}

func (tx *sqlTxContext) close() {
	tx.mu.Lock()
	defer tx.mu.Unlock()
	if tx.closed {
		return
	}
	if tx.tx != nil {
		_ = tx.tx.Rollback()
		tx.tx = nil
	}
	if tx.db != nil {
		_ = tx.db.Close()
		tx.db = nil
	}
	tx.closed = true
}

func (tx *sqlTxContext) setAutoCommit(newAuto bool) error {
	tx.mu.Lock()
	defer tx.mu.Unlock()
	if tx.autoCommit == newAuto {
		return nil
	}
	if newAuto && tx.tx != nil {
		err := tx.tx.Commit()
		tx.tx = nil
		if err != nil {
			return err
		}
	}
	tx.autoCommit = newAuto
	return nil
}

func (tx *sqlTxContext) commit() error {
	tx.mu.Lock()
	defer tx.mu.Unlock()
	if tx.tx != nil {
		err := tx.tx.Commit()
		tx.tx = nil
		return err
	}
	return nil
}

func (tx *sqlTxContext) rollback() error {
	tx.mu.Lock()
	defer tx.mu.Unlock()
	if tx.tx != nil {
		err := tx.tx.Rollback()
		tx.tx = nil
		return err
	}
	return nil
}

func (tx *sqlTxContext) ensureTxLocked() error {
	if !tx.autoCommit && tx.tx == nil {
		t, err := tx.db.Begin()
		if err != nil {
			return err
		}
		tx.tx = t
	}
	return nil
}

// leadingSQLKeyword returns the first SQL keyword after skipping whitespace and comments.
func leadingSQLKeyword(sqlText string) string {
	s := sqlText
	for {
		s = strings.TrimSpace(s)
		if strings.HasPrefix(s, "--") {
			if idx := strings.IndexByte(s, '\n'); idx >= 0 {
				s = s[idx+1:]
				continue
			}
			return ""
		}
		if strings.HasPrefix(s, "/*") {
			if idx := strings.Index(s[2:], "*/"); idx >= 0 {
				s = s[idx+4:]
				continue
			}
			return ""
		}
		break
	}
	end := 0
	for end < len(s) {
		c := s[end]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_' {
			end++
		} else {
			break
		}
	}
	return strings.ToUpper(s[:end])
}

func isQuerySQL(sqlText string) bool {
	switch leadingSQLKeyword(sqlText) {
	case "SELECT", "WITH", "PRAGMA", "EXPLAIN", "VALUES":
		return true
	}
	return false
}

func (tx *sqlTxContext) executeSQL(sqlText string, maxRows int64) (*sqlExecResult, error) {
	tx.mu.Lock()
	defer tx.mu.Unlock()
	if tx.closed || tx.db == nil {
		return nil, fmt.Errorf("Connection is closed")
	}

	isQuery := isQuerySQL(sqlText)
	if !isQuery && tx.readOnly {
		return nil, fmt.Errorf("connection is read-only")
	}

	if err := tx.ensureTxLocked(); err != nil {
		return nil, err
	}

	if isQuery {
		var rows *sql.Rows
		var err error
		if tx.tx != nil {
			rows, err = tx.tx.Query(sqlText)
		} else {
			rows, err = tx.db.Query(sqlText)
		}
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		cols, err := rows.Columns()
		if err != nil {
			return nil, err
		}
		var outRows [][]any
		for rows.Next() {
			if maxRows > 0 && int64(len(outRows)) >= maxRows {
				break
			}
			raw := make([]any, len(cols))
			ptrs := make([]any, len(cols))
			for i := range raw {
				ptrs[i] = &raw[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				return nil, err
			}
			row := make([]any, len(cols))
			for i, v := range raw {
				row[i] = normalizeScannedValue(v)
			}
			outRows = append(outRows, row)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return &sqlExecResult{
			isResultSet: true,
			columns:     cols,
			rows:        outRows,
			updateCount: -1,
		}, nil
	}

	var res sql.Result
	var err error
	if tx.tx != nil {
		res, err = tx.tx.Exec(sqlText)
	} else {
		res, err = tx.db.Exec(sqlText)
	}
	if err != nil {
		return nil, err
	}
	affected, _ := res.RowsAffected()
	lastID, _ := res.LastInsertId()
	return &sqlExecResult{
		isResultSet:  false,
		updateCount:  affected,
		lastInsertID: lastID,
	}, nil
}

func normalizeScannedValue(v any) any {
	if v == nil {
		return nil
	}
	switch x := v.(type) {
	case []byte:
		cp := make([]byte, len(x))
		copy(cp, x)
		return cp
	case time.Time:
		return x.Format("2006-01-02 15:04:05")
	case int:
		return int64(x)
	case int32:
		return int64(x)
	case float32:
		return float64(x)
	default:
		return v
	}
}

// ---------------- Value Conversion Helpers ----------------

func isTruthy(v any) bool {
	if v == nil {
		return false
	}
	switch x := v.(type) {
	case bool:
		return x
	case int64:
		return x != 0
	case float64:
		return x != 0
	case string:
		low := strings.ToLower(strings.TrimSpace(x))
		return low == "true" || low == "1" || low == "yes" || low == "t"
	case []byte:
		low := strings.ToLower(strings.TrimSpace(string(x)))
		return low == "true" || low == "1" || low == "yes" || low == "t"
	}
	return false
}

func toInt64(v any) (int64, bool) {
	switch x := v.(type) {
	case int64:
		return x, true
	case int:
		return int64(x), true
	case float64:
		return int64(x), true
	case bool:
		if x {
			return 1, true
		}
		return 0, true
	case string:
		iv, err := strconv.ParseInt(strings.TrimSpace(x), 10, 64)
		if err == nil {
			return iv, true
		}
		fv, ferr := strconv.ParseFloat(strings.TrimSpace(x), 64)
		if ferr == nil {
			return int64(fv), true
		}
	case []byte:
		return toInt64(string(x))
	}
	return 0, false
}

func toFloat64(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int64:
		return float64(x), true
	case int:
		return float64(x), true
	case bool:
		if x {
			return 1, true
		}
		return 0, true
	case string:
		fv, err := strconv.ParseFloat(strings.TrimSpace(x), 64)
		if err == nil {
			return fv, true
		}
	case []byte:
		return toFloat64(string(x))
	}
	return 0, false
}

func valueToString(v any) string {
	if v == nil {
		return ""
	}
	switch x := v.(type) {
	case string:
		return x
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return strconv.FormatFloat(x, 'g', -1, 64)
	case bool:
		if x {
			return "true"
		}
		return "false"
	case []byte:
		return string(x)
	default:
		return fmt.Sprintf("%v", x)
	}
}
