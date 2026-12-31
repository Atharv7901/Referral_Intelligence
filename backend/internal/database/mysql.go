package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/Atharv7901/Referral_Intelligence/internal/config"
	mysqlDriver "github.com/go-sql-driver/mysql"
)

func Connect(cfg *config.Config) (*sql.DB, error) {
	mysqlConfig := mysqlDriver.NewConfig()

	mysqlConfig.User = cfg.DBUser
	mysqlConfig.Passwd = cfg.DBPassword
	mysqlConfig.Net = "tcp"
	mysqlConfig.Addr = fmt.Sprintf("%s:%s", cfg.DBHost, cfg.DBPort)
	mysqlConfig.DBName = cfg.DBName

	mysqlConfig.ParseTime = true
	mysqlConfig.Loc = time.Local

	mysqlConfig.Timeout = 5 * time.Second
	mysqlConfig.ReadTimeout = 5 * time.Second
	mysqlConfig.WriteTimeout = 5 * time.Second

	db, err := sql.Open("mysql", mysqlConfig.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("open mysql connection: %w", err)
	}

	db.SetMaxOpenConns(cfg.DBMaxOpenConnections)
	db.SetMaxIdleConns(cfg.DBMaxIdleConnections)
	db.SetConnMaxLifetime(time.Duration(cfg.DBConnectionMaxLifetimeMinutes) * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to mysql: %w", err)
	}

	return db, nil
}
