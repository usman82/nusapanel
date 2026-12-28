package dbdrv

import (
	"os"
	"path/filepath"

	"webpanel/internal/driver/filedrv"
)

type SQLiteUserDriver struct{}

func NewSQLiteUserDriver() *SQLiteUserDriver {
	return &SQLiteUserDriver{}
}

func (s *SQLiteUserDriver) Name() Engine {
	return EngineSQLite
}

func (s *SQLiteUserDriver) dbFilePath(spec DBSpec) (string, error) {
	if err := ValidateIdentifier(spec.DBName); err != nil {
		return "", err
	}
	baseDir := filepath.Join("/home", spec.SysUser, "databases")
	return filedrv.SafeJoin(baseDir, spec.DBName+".db")
}

func (s *SQLiteUserDriver) Create(spec DBSpec) error {
	p, err := s.dbFilePath(spec)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		return err
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_RDWR, 0o640)
	if err != nil {
		return err
	}
	return f.Close()
}

func (s *SQLiteUserDriver) Drop(spec DBSpec) error {
	p, err := s.dbFilePath(spec)
	if err != nil {
		return err
	}
	err = os.Remove(p)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
