package main

import (
	"fmt"
	"hwproject/internal"
	"hwproject/internal/repository/db"
	_ "hwproject/internal/repository/inmemory"
	"hwproject/internal/server"
	"log"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	fmt.Println("Server started ...")

	// Чтение конфигурации
	cfg := internal.ReadConfig()

	// Создание хранилища
	// db := inmemory.NewInmemoryStorage()

	database, err := db.NewStorage(cfg.DSN)

	if err != nil {
		log.Fatal(err)
	}

	if err := db.Migrations(cfg.DSN, cfg.MigratePath); err != nil {
		log.Fatal(err)
	}

	// Создание сервера с конфигом и хранилищем
	srv := server.NewServer(cfg, database)

	// Запуск сервера
	if err := srv.Run(); err != nil {
		panic(err)
	}
}
