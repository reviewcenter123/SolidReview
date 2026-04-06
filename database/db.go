package database

import (
	"database/sql"
	"log"
	"os"
	"strings"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect() {
	var err error

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:password@localhost:5432/solidreview?sslmode=disable"
	}

	DB, err = sql.Open("postgres", dsn)
	if err != nil {
		panic("SQL Open failed: " + err.Error())
	}

	err = DB.Ping()
	if err != nil {
		panic("Ping failed: " + err.Error())
	}

	runSchema()
}

func runSchema() {
	schemaBytes, err := os.ReadFile("database/schema.sql")
	if err != nil {
		log.Fatal("Error reading schema.sql: ", err)
	}

	schema := string(schemaBytes)
	statements := strings.Split(schema, ";")

	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}

		_, err := DB.Exec(stmt)
		if err != nil {
			log.Fatalf("Error executing statement:\n%s\nError: %s", stmt, err)
		}
	}
}
