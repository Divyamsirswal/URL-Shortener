package database

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect(conn string) *pgxpool.Pool {
	pool, err := pgxpool.New(context.Background(), conn)
	if err != nil {
		log.Fatalf("Unable to connect to database : %v\n", err)
	}

	err = pool.Ping(context.Background())
	if err != nil {
		log.Fatalf("Database didn't respond: %v\n", err)
	}
	fmt.Println("Successfully connected to PostgreSQL via pgxpool!")
	return pool
}
