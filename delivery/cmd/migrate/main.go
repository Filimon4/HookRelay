package main

import (
	"database/sql"
	"delivery/migrations"
	"log"
	"os"

	_ "github.com/lib/pq"
)

func main() {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	if err := migrations.Apply(db); err != nil {
		log.Fatal("delivery migrations: ", err)
	}
}
