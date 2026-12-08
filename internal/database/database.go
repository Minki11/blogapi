package database

import (
	"database/sql"
	"time"

	_ "github.com/lib/pq" // Драйвер подключается через пустой импорт
)

func Connect() (*sql.DB, error) {
	// Формат: host=... port=... user=... password=... dbname=... sslmode=disable
	connStr := "host=localhost port=5432 user=admin password=secret dbname=blogdb sslmode=disable"

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	// Проверяем соединение
	if err := db.Ping(); err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	return db, nil
}
