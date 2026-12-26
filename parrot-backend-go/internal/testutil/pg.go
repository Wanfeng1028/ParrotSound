package testutil

import "gorm.io/driver/postgres"
import "gorm.io/gorm"

func postgresDialector(dsn string) gorm.Dialector {
	return postgres.Open(dsn)
}
