package db

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/jackc/pgx/v5"
)

type Storage struct {
	userStorage
	taskStorage
}

// Добавлена логика с ожиданием когда сервис достучится до Postgres
func NewStorage(connStr string) (*Storage, error) {
	var db *pgx.Conn
	var err error

	// 10 попыток подключения с интервалом 2 сек
	for i := 1; i <= 10; i++ {
		db, err = pgx.Connect(context.Background(), connStr)
		if err == nil {
			fmt.Println("Connected to PostgreSQL!")
			break
		}

		log.Printf("Postgres not ready (attempt %d/10): %v", i, err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to postgres: %w", err)
	}

	return &Storage{
		taskStorage: taskStorage{db: db},
		userStorage: userStorage{db: db},
	}, nil
}

func Migrations(dsn string, migratePath string) error {
	mPath := fmt.Sprintf("file://%s", migratePath)

	var m *migrate.Migrate
	var err error

	// Пробуем создать мигратор (часто падает, если БД не готова)
	for i := 1; i <= 10; i++ {
		m, err = migrate.New(mPath, dsn)
		if err == nil {
			break
		}

		log.Printf("Migrate not ready (attempt %d/10): %v", i, err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		return fmt.Errorf("failed to init migrate: %w", err)
	}

	// Пробуем применить миграции
	for i := 1; i <= 10; i++ {
		err = m.Up()
		if err == nil || errors.Is(err, migrate.ErrNoChange) {
			log.Println("Migrations applied")
			return nil
		}

		log.Printf("Migration fail (attempt %d/10): %v", i, err)
		time.Sleep(2 * time.Second)
	}

	return fmt.Errorf("failed to apply migrations: %w", err)
}

// import (
// 	"database/sql"

// 	_ "github.com/jackc/pgx/v5/stdlib"
// )

// type Storage struct {
// 	db *sql.DB
// }

// func NewStorage(connString string) (*Storage, error) {
// 	db, err := sql.Open("pgx", connStr)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return &Storage{
// 		db: db,
// 	}, nil
// }
