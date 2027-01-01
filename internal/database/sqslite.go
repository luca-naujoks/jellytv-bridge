package database

import (
	"database/sql"
	"fmt"
	"io/fs"
	"jellytv-bridge/internal/types"
	"os"
	"path/filepath"

	_ "github.com/ncruces/go-sqlite3/driver"
)

type Store struct {
	db     *sql.DB
	Events []types.LeagueEvent
}

func NewSqliteStore(dsn string, migrations fs.FS) (*Store, error) {
	dir := filepath.Dir(dsn)
	err := os.MkdirAll(dir, 0755)
	if err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	absPath, err := filepath.Abs(dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path: %w", err)
	}

	database, err := sql.Open("sqlite3", absPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	err = database.Ping()
	if err != nil {
		return nil, err
	}

	migrationManager, err := NewMigrationManager(database, migrations)
	if err != nil {
		return nil, err
	}

	err = migrationManager.applyOpenMigrations()
	if err != nil {
		return nil, err
	}

	return &Store{db: database}, nil
}
