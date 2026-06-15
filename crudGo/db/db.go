package db

import (
	"database/sql"
	_ "github.com/lib/pq"
)

func Connect() *sql.DB {

	conn, err := sql.Open(
		"postgres",
		"postgres://postgres:password@postgres:5432/crud?sslmode=disable",
	)
	if err != nil {
		panic(err)
	}
	return conn
}
