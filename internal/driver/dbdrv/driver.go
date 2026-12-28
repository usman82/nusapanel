package dbdrv

type Engine string

const (
	EngineMariaDB    Engine = "mariadb"
	EnginePostgreSQL Engine = "postgresql"
	EngineSQLite     Engine = "sqlite"
)

type DBSpec struct {
	Engine  Engine
	DBName  string
	DBUser  string
	DBPass  string
	SysUser string // used for SQLite file scoping under /home/<sysUser>/web
}

// DatabaseDriver abstracts database provisioning across MariaDB, PostgreSQL, and SQLite.
type DatabaseDriver interface {
	Name() Engine
	Create(spec DBSpec) error
	Drop(spec DBSpec) error
}
