package database

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"alerts/app/alerts"
	"alerts/app/daily"
	"alerts/app/market"
	"alerts/app/rules"
	"alerts/app/stream"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Open(path string) (*gorm.DB, error) {
	if directoryError := os.MkdirAll(filepath.Dir(path), 0700); directoryError != nil {
		return nil, fmt.Errorf("prepare data directory: %w", directoryError)
	}

	settings := &gorm.Config{
		Logger:          logger.Default.LogMode(logger.Silent),
		CreateBatchSize: 250,
	}

	store, openError := gorm.Open(sqlite.Open(path), settings)
	if openError != nil {
		return nil, fmt.Errorf("open state database: %w", openError)
	}

	handle, poolError := store.DB()
	if poolError != nil {
		return nil, fmt.Errorf("open connection pool: %w", poolError)
	}

	handle.SetMaxOpenConns(1)

	if setupError := initialize(store); setupError != nil {
		return nil, errors.Join(setupError, handle.Close())
	}

	return store, nil
}

func initialize(store *gorm.DB) error {
	for _, statement := range startupPragmas {
		if settingError := store.Exec(statement).Error; settingError != nil {
			return fmt.Errorf("apply %s: %w", statement, settingError)
		}
	}

	migrationError := store.AutoMigrate(
		&rules.Rule{},
		&market.Response{},
		&market.Budget{},
		&alerts.Alert{},
		&daily.Progress{},
		&stream.State{},
		&stream.Series{},
	)
	if migrationError != nil {
		return fmt.Errorf("migrate persistent state: %w", migrationError)
	}

	return nil
}
