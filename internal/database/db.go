package database

import (
	"database/sql"
	"log"
	"sync"
)

var (
	db   *sql.DB
	once sync.Once
)

// Singleton паттерн для обеспечения единственного экземпляра подключения к базе данных
func GetDB() *sql.DB {
	once.Do(func() {
		dns := "host=localhost port=5432 user=postgres password=12345 dbname=event_registration sslmode=disable"

		database, err := sql.Open("postgres", dns)
		if err != nil {
			log.Fatal(err)
		}
		if err := database.Ping(); err != nil {
			log.Fatal(err)
		}
		db = database
	})
	return db
}
