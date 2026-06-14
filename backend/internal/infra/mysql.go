package infra

import (
	"fmt"
	"strings"
	"time"

	"papers-agent/backend/internal/config"
	"papers-agent/backend/internal/model"

	"github.com/rs/zerolog"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// gormWriter adapts zerolog to gorm's logger.Writer interface.
type gormWriter struct {
	log zerolog.Logger
}

func (w gormWriter) Printf(format string, args ...interface{}) {
	w.log.Info().Msgf(format, args...)
}

func InitMySQL(cfg config.DatabaseConfig, log zerolog.Logger) (*gorm.DB, error) {
	logLevel := gormlogger.Info
	switch strings.ToLower(cfg.LogLevel) {
	case "silent":
		logLevel = gormlogger.Silent
	case "error":
		logLevel = gormlogger.Error
	case "warn":
		logLevel = gormlogger.Warn
	case "info":
		logLevel = gormlogger.Info
	}

	gormLog := log.With().Str("component", "gorm").Logger()
	db, err := gorm.Open(mysql.Open(cfg.DSN()), &gorm.Config{
		Logger: gormlogger.New(
			gormWriter{log: gormLog},
			gormlogger.Config{
				SlowThreshold:             200 * time.Millisecond,
				LogLevel:                  logLevel,
				IgnoreRecordNotFoundError: true,
				Colorful:                  false,
			},
		),
	})
	if err != nil {
		return nil, fmt.Errorf("connect mysql: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql.DB: %w", err)
	}

	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Hour)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("ping mysql: %w", err)
	}

	if err := db.AutoMigrate(&model.User{}, &model.Paper{}); err != nil {
		return nil, fmt.Errorf("auto migrate: %w", err)
	}

	log.Info().Msg("MySQL connected and migrated")
	return db, nil
}
