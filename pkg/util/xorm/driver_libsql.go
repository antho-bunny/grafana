package xorm

import "github.com/grafana/grafana/pkg/util/xorm/core"

// libsqlDriver maps libsql connections to the sqlite3 xorm dialect,
// since libsql is fully SQL-compatible with SQLite.
type libsqlDriver struct{}

func (p *libsqlDriver) Parse(driverName, dataSourceName string) (*core.Uri, error) {
	return &core.Uri{DbType: core.SQLITE, DbName: dataSourceName}, nil
}
