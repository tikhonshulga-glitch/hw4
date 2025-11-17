package main

import (
	"fmt"
	"hwproject/internal"
	"hwproject/internal/repository/db"
	"hwproject/internal/repository/inmemory"
	"hwproject/internal/server"
	"log"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	fmt.Println("Server starting...")
	cfg := internal.ReadConfig()

	var storage server.StorageInterface
	var storageType string

	// Всегда создаем in-memory хранилище с JSON
	memStorage := inmemory.NewInmemoryStorage("storage.json") // ← ПЕРЕДАЕМ ПУТЬ

	// Пытаемся подключиться к PostgreSQL
	fmt.Println("Connecting to PostgreSQL...")
	database, err := db.NewStorage(cfg.DSN)
	if err != nil {
		log.Printf("Failed to connect to PostgreSQL: %v", err)
		log.Println("Using in-memory storage with JSON persistence...")
		storage = memStorage
		storageType = "inmemory"
	} else {
		log.Println("Successfully connected to PostgreSQL!")

		// ⭐⭐⭐ СИНХРОНИЗИРУЕМ ДАННЫЕ ИЗ JSON В БД ⭐⭐⭐
		if err := memStorage.SyncToDatabase(database); err != nil {
			log.Printf("Failed to sync data to database: %v", err)
		} else {
			log.Println("Data successfully synced from JSON to database!")
		}

		storage = database
		storageType = "database"

		// Миграции
		if err := db.Migrations(cfg.DSN, cfg.MigratePath); err != nil {
			log.Printf("Migrations failed: %v", err)
		}
	}

	log.Printf("Using %s storage", storageType)
	srv := server.NewServer(cfg, storage)
	log.Println("Server is running...")

	if err := srv.Run(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
