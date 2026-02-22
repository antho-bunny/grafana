package migrator

import (
	"fmt"
	"strings"

	"github.com/grafana/grafana/pkg/util/xorm"
)

// LibSQLDialect is a migrator dialect for libsql (Turso).
// It embeds the SQLite3 dialect and overrides only the driver name and
// TruncateDBTables (no local busy/locked retry needed for remote connections).
type LibSQLDialect struct {
	SQLite3
}

func NewLibSQLDialect() Dialect {
	d := LibSQLDialect{}
	d.dialect = &d
	// Use SQLite as the driver name so that all existing dialect checks
	// (switch/if on DriverName()) treat libsql as SQLite, since it's
	// fully SQL-compatible. The actual "libsql" driver name is only
	// needed when opening the database/sql connection.
	d.driverName = SQLite
	return &d
}

// TruncateDBTables deletes all data from all the tables and resets the sequences.
// Unlike the SQLite3 version, this does not retry on busy/locked errors since
// libsql connections are remote and don't suffer from local file locking.
func (db *LibSQLDialect) TruncateDBTables(engine *xorm.Engine) error {
	tables, err := engine.Dialect().GetTables()
	if err != nil {
		return err
	}

	sess := engine.NewSession()
	defer sess.Close()

	for _, table := range tables {
		switch table.Name {
		case "migration_log":
			continue
		case "dashboard_acl":
			if _, err := sess.Exec(fmt.Sprintf("DELETE FROM %q WHERE dashboard_id != -1 AND org_id != -1;", table.Name)); err != nil {
				return fmt.Errorf("failed to truncate table %q: %w", table.Name, err)
			}
			if _, err := sess.Exec(fmt.Sprintf("UPDATE sqlite_sequence SET seq = 2 WHERE name = '%s';", table.Name)); err != nil {
				return fmt.Errorf("failed to cleanup sqlite_sequence: %w", err)
			}
		default:
			if _, err := sess.Exec(fmt.Sprintf("DELETE FROM %s;", table.Name)); err != nil {
				return fmt.Errorf("failed to truncate table %q: %w", table.Name, err)
			}
		}
	}
	if _, err := sess.Exec("UPDATE sqlite_sequence SET seq = 0 WHERE name != 'dashboard_acl';"); err != nil {
		if err.Error() != "no such table: sqlite_sequence" {
			return fmt.Errorf("failed to cleanup sqlite_sequence: %w", err)
		}
	}
	return nil
}

// UpdateTableSQL returns empty string for libsql.
// The base dialect returns "-- NOT REQUIRED" (a SQL comment) which SQLite
// handles fine locally, but the Turso HTTP API rejects comment-only statements.
// Returning empty string lets the migrator skip execution entirely.
func (db *LibSQLDialect) UpdateTableSQL(tableName string, columns []*Column) string {
	return ""
}

// IsUniqueConstraintViolation checks for unique constraint violations.
// LibSQL returns standard error strings; we check the error message directly.
func (db *LibSQLDialect) IsUniqueConstraintViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint") || strings.Contains(msg, "unique failed") || strings.Contains(msg, "constraint_unique")
}

// ErrorMessage returns the error message string.
func (db *LibSQLDialect) ErrorMessage(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// IsDeadlock returns false; libsql does not have deadlocks.
func (db *LibSQLDialect) IsDeadlock(err error) bool {
	return false
}
