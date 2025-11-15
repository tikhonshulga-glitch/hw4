package db

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	"github.com/jackc/pgx/v5"
)

type Storage struct {
	userStorage
	taskStorage
}

func NewStorage(connStr string) (*Storage, error) {
	db, err := pgx.Connect(context.Background(), connStr)
	if err != nil {
		return nil, err
	}

	return &Storage{
		taskStorage: taskStorage{db: db},
		userStorage: userStorage{db: db},
	}, nil
}

func Migrations(dsn string, migratePath string) error {
	mPath := fmt.Sprintf("file://%s", migratePath)

	m, err := migrate.New(mPath, dsn)
	if err != nil {
		return err
	}

	if err := m.Up(); err != nil {
		if !errors.Is(err, migrate.ErrNoChange) {
			return err
		}
		log.Println("Database already update")
	}

	log.Println("Migration comleted")
	return nil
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
