package internal

import "flag"

// 1 Создание структуры конфиг для хранения инфы для запуска
type Config struct {
	Host        string
	Port        int
	DSN         string
	MigratePath string
}

func ReadConfig() Config {

	var cfg Config

	// упаковал данные о хосте в переменную дата, результат запишется в переменную cfg
	flag.StringVar(&cfg.Host, "host", "localhost", "указание адреса для запуска сервера")
	flag.IntVar(&cfg.Port, "port", 8080, "указание порта для запуска сервера")
	flag.StringVar(&cfg.DSN, "dsn", "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable", "Указание строки подключения к БД")
	flag.StringVar(&cfg.MigratePath, "migrate-path", "migrations", "указание пути к миграциям")
	flag.Parse()
	return cfg
}
