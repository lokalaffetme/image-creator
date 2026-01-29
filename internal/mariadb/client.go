package mariadb

import (
	"database/sql"
	"internal-image-generator/internal/config"
	"time"
)

func GetConnection(DSN string, ConnMaxLifetime time.Duration, MaxOpenConns int, MaxIdleConns int) (*sql.DB, error) {
	db, err := sql.Open(config.GetDB().Driver, DSN)
	if err != nil {
		return nil, err
	}

	db.SetConnMaxLifetime(ConnMaxLifetime)
	db.SetMaxOpenConns(MaxOpenConns)
	db.SetMaxIdleConns(MaxIdleConns)

	return db, nil
}
