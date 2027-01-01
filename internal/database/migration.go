package database

import (
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"time"
)

type MigrationManager struct {
	DB         *sql.DB
	Migrations fs.FS
}

func NewMigrationManager(db *sql.DB, migrations fs.FS) (*MigrationManager, error) {
	_, err := db.Exec("CREATE TABLE IF NOT EXISTS schema_migrations (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL ,executed_at DateTime)")
	if err != nil {
		return nil, err
	}

	return &MigrationManager{DB: db, Migrations: migrations}, nil
}

type migrationEntry struct {
	Id         int       `json:"id"`
	Name       string    `json:"name"`
	ExecutedAt time.Time `json:"executed_at"`
}

func (m MigrationManager) applyOpenMigrations() error {
	var openMigrations []os.DirEntry

	fmt.Println("Running Migration Check")

	migrations, err := fs.ReadDir(m.Migrations, ".")
	if err != nil {
		return err
	}

	for _, migration := range migrations {
		if migration.IsDir() {
			continue
		}

		if !strings.HasSuffix(migration.Name(), ".sql") {
			continue
		}

		status, err := m.isMigrationNeeded(migration.Name())
		if err != nil {
			return err
		}

		// Skip the current Migration if it is not needed
		if !status {
			continue
		}

		openMigrations = append(openMigrations, migration)
	}

	fmt.Printf("Found %v open Migrations to apply\n", len(openMigrations))

	for _, entry := range openMigrations {
		err = m.executeMigration(entry.Name())
		if err != nil {
			return err
		}
	}

	return nil
}

func (m MigrationManager) isMigrationNeeded(migrationName string) (bool, error) {
	var migration migrationEntry

	sqlQuery := "SELECT id, name, executed_at FROM schema_migrations WHERE name = ?"

	row := m.DB.QueryRow(sqlQuery, migrationName)
	err := row.Scan(&migration.Id, &migration.Name, &migration.ExecutedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}

	if err != nil {
		return false, err
	}

	return false, nil
}

func (m MigrationManager) executeMigration(migrationPath string) error {
	fmt.Printf("Executing Migration: %s\n", migrationPath)

	tx, err := m.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	content, err := fs.ReadFile(m.Migrations, migrationPath)
	if err != nil {
		return err
	}

	sqlStatement := string(content)

	_, err = tx.Exec(sqlStatement)
	if err != nil {
		return err
	}

	_, err = tx.Exec(
		"INSERT INTO schema_migrations (name, executed_at) VALUES (?, ?)",
		migrationPath,
		time.Now().UTC().Format(time.RFC3339),
	)

	if err != nil {
		return err
	}

	return tx.Commit()
}
