package migrations

import (
	"fmt"
	"io/ioutil"
	"log"
	"path/filepath"
	"sort"

	"gorm.io/gorm"
)

func RunMigrations(db *gorm.DB) error {
	log.Println("Running database migrations...")

	// Get the path to migrations directory
	migrationsPath := "config/migrations"

	// Read all SQL files
	files, err := ioutil.ReadDir(migrationsPath)
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %v", err)
	}

	// Filter and sort SQL files
	var sqlFiles []string
	for _, file := range files {
		if !file.IsDir() && filepath.Ext(file.Name()) == ".sql" {
			sqlFiles = append(sqlFiles, file.Name())
		}
	}
	sort.Strings(sqlFiles)

	// Execute each SQL file
	for _, file := range sqlFiles {
		log.Printf("Running migration: %s", file)

		sqlPath := filepath.Join(migrationsPath, file)
		sqlContent, err := ioutil.ReadFile(sqlPath)
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %v", file, err)
		}

		// Execute SQL
		if err := db.Exec(string(sqlContent)).Error; err != nil {
			return fmt.Errorf("failed to execute migration %s: %v", file, err)
		}

		log.Printf("✓ Migration %s completed", file)
	}

	log.Println("All migrations completed successfully!")
	return nil
}
