package db

import (
	"database/sql"
	"fmt"
	"time"

	"task-service/internal/config"
	"task-service/internal/observability"

	_ "github.com/go-sql-driver/mysql"
	"go.uber.org/zap"
)

func NewMySQL(cfg config.DBConfig) (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Name,
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	connMaxLifetime, _ := time.ParseDuration(cfg.ConnMaxLifetime)
	if connMaxLifetime <= 0 {
		connMaxLifetime = 5 * time.Minute
	}
	db.SetConnMaxLifetime(connMaxLifetime)
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)

	maxWait, _ := time.ParseDuration(cfg.PingTimeout)
	if maxWait <= 0 {
		maxWait = 60 * time.Second
	}
	deadline := time.Now().Add(maxWait)
	var lastErr error

	for {
		if err := db.Ping(); err == nil {
			return db, nil
		}
		lastErr = err
		observability.Logger.Warn("waiting for mysql", zap.Error(err))

		if time.Now().After(deadline) {
			break
		}
		time.Sleep(2 * time.Second)
	}

	return nil, fmt.Errorf("mysql ping timeout %s: %w", maxWait, lastErr)
}
