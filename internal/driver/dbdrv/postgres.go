package dbdrv

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

type PostgresDriver struct{}

func NewPostgresDriver() *PostgresDriver {
	return &PostgresDriver{}
}

func (p *PostgresDriver) Name() Engine {
	return EnginePostgreSQL
}

func validateDBPassword(pass string) error {
	if len(pass) < 8 || len(pass) > 128 {
		return errors.New("database password must be 8-128 characters")
	}
	if strings.ContainsAny(pass, "\r\n\x00'\"\\;") {
		return errors.New("invalid characters in database password")
	}
	return nil
}

func (p *PostgresDriver) runPSQL(sqlStmt string) error {
	cmd := exec.Command("runuser", "-u", "postgres", "--", "psql", "-v", "ON_ERROR_STOP=1", "-f", "-")
	cmd.Stdin = strings.NewReader(sqlStmt)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("postgres exec: %s: %w", string(out), err)
	}
	return nil
}

func (p *PostgresDriver) Create(spec DBSpec) error {
	if err := ValidateIdentifier(spec.DBName); err != nil {
		return err
	}
	if err := ValidateIdentifier(spec.DBUser); err != nil {
		return err
	}
	if err := validateDBPassword(spec.DBPass); err != nil {
		return err
	}

	createRole := fmt.Sprintf(
		"DO $$ BEGIN IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = '%s') THEN CREATE ROLE %s WITH LOGIN PASSWORD '%s'; END IF; END $$;\n",
		spec.DBUser, spec.DBUser, spec.DBPass,
	)
	if err := p.runPSQL(createRole); err != nil {
		return err
	}

	createDB := fmt.Sprintf("CREATE DATABASE %s OWNER %s;\n", spec.DBName, spec.DBUser)
	if err := p.runPSQL(createDB); err != nil {
		if !strings.Contains(err.Error(), "already exists") {
			return err
		}
	}
	return nil
}

func (p *PostgresDriver) Drop(spec DBSpec) error {
	if err := ValidateIdentifier(spec.DBName); err != nil {
		return err
	}
	return p.runPSQL(fmt.Sprintf("DROP DATABASE IF EXISTS %s;\n", spec.DBName))
}
