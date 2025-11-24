package internal

import (
	"cmp"
	"flag"
	"os"
)

const (
	defDNS         = "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable"
	defHost        = "0.0.0.0"
	defPort        = 8080
	defMigratePath = "migrations"
)

// 1 Создание структуры конфиг для хранения инфы для запуска
type Config struct {
	Host        string
	Port        int
	DNS         string
	MigratePath string
}

func ReadConfig() Config {

	var cfg Config

	// упаковал данные о хосте в переменную дата, результат запишется в переменную cfg
	flag.StringVar(&cfg.Host, "host", defHost, "указание адреса для запуска сервера")
	flag.IntVar(&cfg.Port, "port", defPort, "указание порта для запуска сервера")
	flag.StringVar(&cfg.DNS, "dns", defDNS, "Указание строки подключения к БД")
	flag.StringVar(&cfg.MigratePath, "migrate-path", defMigratePath, "указание пути к миграциям")
	flag.Parse()

	cfg.DNS = cmp.Or(os.Getenv("DB_DNS"), defDNS)
	cfg.MigratePath = cmp.Or(os.Getenv("MIGRATE_PATH"), defMigratePath)

	return cfg
}
