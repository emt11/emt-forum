package db

import (
	"context"
	"embed"
	"github.com/pressly/goose/v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"io/fs"
	"time"
)

//go:embed migrations/*.sql
var migrations embed.FS

func Open(ctx context.Context, dsn string, migrate bool) (*gorm.DB, error) {
	db, e := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent), TranslateError: true})
	if e != nil {
		return nil, e
	}
	pool, e := db.DB()
	if e != nil {
		return nil, e
	}
	pool.SetMaxIdleConns(6)
	pool.SetMaxOpenConns(24)
	pool.SetConnMaxIdleTime(5 * time.Minute)
	if migrate {
		src, e := fs.Sub(migrations, "migrations")
		if e != nil {
			return nil, e
		}
		provider, e := goose.NewProvider(goose.DialectPostgres, pool, src)
		if e != nil {
			return nil, e
		}
		if _, e = provider.Up(ctx); e != nil {
			return nil, e
		}
	}
	return db, nil
}
