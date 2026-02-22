package main

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func Connection() {
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, "postgres://postgres:12345@localhost:5432/postgres")
	if err != nil {

		fmt.Println("err")
		return
	}
	if err := conn.Ping(ctx); err != nil {

		fmt.Println("err")
		return
	}

	fmt.Println("Succes")
}
