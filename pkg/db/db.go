package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

const schema = `CREATE TABLE scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT "19700101",
    comment TEXT DEFAULT "",
	title VARCHAR(64) NOT NULL DEFAULT "New",
	repeat VARCHAR(128) DEFAULT ""
	);
	
	CREATE INDEX IF NOT EXISTS idx_date ON scheduler(date);
	`

var DB *sql.DB

func Init(dbFile string) error {

	dir := filepath.Dir(dbFile)
	if dir != "." && dir != "" {
		err := os.MkdirAll(dir, 0755)
		if err != nil {
			dbFile = "scheduler.db"
			log.Print("не удается создать директорию, используется путь по-умолчанию")
		}
	}

	var install bool
	_, err := os.Stat(dbFile)
	if err != nil {
		install = true
	}

	DB, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return fmt.Errorf("failed to init SQLite: %w", err)
	}

	err = DB.Ping()
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	if install {
		_, err := DB.Exec(schema)
		if err != nil {
			return fmt.Errorf("failed to create the database: %w", err)
		}
	}

	return nil
}
