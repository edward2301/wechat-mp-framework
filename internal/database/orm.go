// Package database 提供数据库服务
package database

import (
	"errors"
	"sync"
)

var (
	defaultDB *DB
	dbOnce    sync.Once
)

type DB struct {
	enabled bool
}

type DBConfig struct {
	Driver   string
	Host     string
	Port     int
	User     string
	Password string
	Database string
}

func GetDB() *DB {
	dbOnce.Do(func() {
		defaultDB = &DB{enabled: false}
	})
	return defaultDB
}

func (db *DB) IsEnabled() bool {
	return db.enabled
}

func Init(cfg DBConfig) error {
	if cfg.Driver == "" {
		return errors.New("database driver is required")
	}

	dbOnce.Do(func() {
		defaultDB = &DB{enabled: true}
	})
	return nil
}

func Close() error {
	return nil
}
