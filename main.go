package main

import (
	"log"
	"os"

	"final-project-tdp/pkg/db"
	"final-project-tdp/pkg/server"

	"github.com/joho/godotenv"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Println("не удалось загрузить .env файл, будут применены настройки по-умолчанию")
	}

	// База данных
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}
	err = db.Init(dbFile)
	if err != nil {
		log.Fatalf("Fatal Error: %v", err)
	}
	defer db.DB.Close()

	// Сервер
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}
	err = server.Init(port)
	if err != nil {
		log.Fatalf("Fatal Error: %v", err)
	}
}
