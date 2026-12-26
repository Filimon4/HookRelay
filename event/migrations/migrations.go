package migrations

import (
	"database/sql"
	"embed"
	"fmt"
)

//go:embed *.sql
var files embed.FS

// Apply runs idempotent SQL files in filename order on every startup.
func Apply(db *sql.DB) error {
	entries, err := files.ReadDir(".")
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, entry := range entries {
		script, err := files.ReadFile(entry.Name())
		if err != nil {
			return err
		}
		if _, err := tx.Exec(string(script)); err != nil {
			return fmt.Errorf("%s: %w", entry.Name(), err)
		}
	}
	return tx.Commit()
}
