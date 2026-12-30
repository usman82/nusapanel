package dbdrv

import (
	"errors"
	"fmt"
	"net"
	"os/exec"
	"regexp"
	"strings"
)

var identRegex = regexp.MustCompile(`^[a-zA-Z0-9_]{2,32}$`)

func ValidateAllowedHost(host string) error {
	if host == "%" || host == "localhost" {
		return nil
	}
	if net.ParseIP(host) == nil {
		return errors.New("allowed_host must be '%', 'localhost', or a valid IP address")
	}
	return nil
}

// SetRemoteAccess enables or disables remote MariaDB access for a user/db.
func (m *MariaDBDriver) SetRemoteAccess(dbName, dbUser, dbPass, allowedHost string, enable bool) error {
	if err := ValidateIdentifier(dbName); err != nil {
		return err
	}
	if err := ValidateIdentifier(dbUser); err != nil {
		return err
	}
	if err := ValidateAllowedHost(allowedHost); err != nil {
		return err
	}
	if allowedHost == "" || allowedHost == "localhost" {
		allowedHost = "%"
	}

	var sqlStmt string
	if enable {
		if err := validateDBPassword(dbPass); err != nil {
			return err
		}
		sqlStmt = fmt.Sprintf(
			"CREATE USER IF NOT EXISTS '%s'@'%s' IDENTIFIED BY '%s';\n"+
				"GRANT ALL PRIVILEGES ON `%s`.* TO '%s'@'%s';\nFLUSH PRIVILEGES;\n",
			dbUser, allowedHost, dbPass, dbName, dbUser, allowedHost,
		)
	} else {
		sqlStmt = fmt.Sprintf(
			"DROP USER IF EXISTS '%s'@'%s';\nFLUSH PRIVILEGES;\n",
			dbUser, allowedHost,
		)
	}

	cmd := exec.Command(findClient())
	cmd.Stdin = strings.NewReader(sqlStmt)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("mariadb remote access: %s: %w", string(out), err)
	}
	return nil
}

func ValidateIdentifier(s string) error {
	if !identRegex.MatchString(s) {
		return errors.New("invalid database identifier (alphanumeric and _ only, 2-32 chars)")
	}
	return nil
}

func findClient() string {
	if _, err := exec.LookPath("mariadb"); err == nil {
		return "mariadb"
	}
	return "mysql"
}

type MariaDBDriver struct{}

func NewMariaDBDriver() *MariaDBDriver {
	return &MariaDBDriver{}
}

func (m *MariaDBDriver) Name() Engine {
	return EngineMariaDB
}

func (m *MariaDBDriver) Create(spec DBSpec) error {
	return CreateDatabaseAndUser(spec.DBName, spec.DBUser, spec.DBPass)
}

func (m *MariaDBDriver) Drop(spec DBSpec) error {
	return DropDatabase(spec.DBName)
}

// CreateDatabaseAndUser creates a MariaDB database and grants privileges to a dedicated user.
func CreateDatabaseAndUser(dbName, dbUser, dbPass string) error {
	if err := ValidateIdentifier(dbName); err != nil {
		return err
	}
	if err := ValidateIdentifier(dbUser); err != nil {
		return err
	}
	if err := validateDBPassword(dbPass); err != nil {
		return err
	}

	sqlStmt := fmt.Sprintf(
		"CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;\n"+
			"CREATE USER IF NOT EXISTS '%s'@'localhost' IDENTIFIED BY '%s';\n"+
			"GRANT ALL PRIVILEGES ON `%s`.* TO '%s'@'localhost';\nFLUSH PRIVILEGES;\n",
		dbName, dbUser, dbPass, dbName, dbUser,
	)

	cmd := exec.Command(findClient())
	cmd.Stdin = strings.NewReader(sqlStmt)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("mariadb create: %s: %w", string(out), err)
	}
	return nil
}

func DropDatabase(dbName string) error {
	if err := ValidateIdentifier(dbName); err != nil {
		return err
	}
	sqlStmt := fmt.Sprintf("DROP DATABASE IF EXISTS `%s`;", dbName)
	out, err := exec.Command(findClient(), "-e", sqlStmt).CombinedOutput()
	if err != nil {
		return fmt.Errorf("mariadb drop: %s: %w", string(out), err)
	}
	return nil
}

// ResetPasswordMariaDB sets or resets a MariaDB user password and ensures privileges on dbName.
func ResetPasswordMariaDB(dbName, dbUser, newPass string) error {
	if err := ValidateIdentifier(dbName); err != nil {
		return err
	}
	if err := ValidateIdentifier(dbUser); err != nil {
		return err
	}
	if err := validateDBPassword(newPass); err != nil {
		return err
	}
	sqlStmt := fmt.Sprintf(
		"CREATE USER IF NOT EXISTS '%s'@'localhost' IDENTIFIED BY '%s';\n"+
			"ALTER USER '%s'@'localhost' IDENTIFIED BY '%s';\n"+
			"GRANT ALL PRIVILEGES ON `%s`.* TO '%s'@'localhost';\n"+
			"FLUSH PRIVILEGES;\n",
		dbUser, newPass, dbUser, newPass, dbName, dbUser,
	)
	cmd := exec.Command(findClient())
	cmd.Stdin = strings.NewReader(sqlStmt)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("mariadb reset password: %s: %w", string(out), err)
	}
	return nil
}
