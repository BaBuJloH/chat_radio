package database

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func DBConnect() {
	pool, err := pgxpool.New(context.Background(), "postgres://postgres:1234@localhost:5432/chat")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Database connected successfuly!")
	defer pool.Close()

	row := pool.QueryRow(context.Background(), "SELECT COUNT(*) FROM users")
	var count int
	if err := row.Scan(&count); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Пользвателей в системе: ", count)
}
