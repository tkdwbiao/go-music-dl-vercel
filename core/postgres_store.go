package core

import (
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var postgresStore *gorm.DB
var postgresCookieKey string

// OpenPostgresStore is called once by the hosted entry point, before serving.
func OpenPostgresStore(dsn, cookieKey string) error {
	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN:                  dsn,
		PreferSimpleProtocol: true,
	}), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		return fmt.Errorf("connect to application PostgreSQL: %w", err)
	}
	pool, err := db.DB()
	if err != nil {
		return err
	}
	pool.SetMaxOpenConns(4)
	pool.SetMaxIdleConns(2)
	pool.SetConnMaxIdleTime(2 * time.Minute)
	postgresStore = db
	postgresCookieKey = cookieKey
	if err := MigratePostgresStore(&configKV{}, &cookieEntry{}); err != nil {
		_ = pool.Close()
		postgresStore = nil
		postgresCookieKey = ""
		return fmt.Errorf("initialize application PostgreSQL: %w", err)
	}
	return nil
}

func PostgresStore() *gorm.DB {
	return postgresStore
}

func MigratePostgresStore(models ...any) error {
	return postgresStore.Transaction(func(tx *gorm.DB) error {
		// Serialize DDL when several fresh function instances start together.
		if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", int64(519042602)).Error; err != nil {
			return err
		}
		return tx.AutoMigrate(models...)
	})
}

func userStore() (*gorm.DB, error) {
	if postgresStore != nil {
		return postgresStore, nil
	}
	if err := ensureConfigDB(); err != nil {
		return nil, err
	}
	return configDB, nil
}
