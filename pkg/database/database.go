package database

import (
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"log"
)

func Connection() *sql.DB {
	db, err := sql.Open("postgres", "host=localhost port=5432 user=postgres password=Afgan070708 dbname=gin_playground sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Successfully connected!")
	return db
}
