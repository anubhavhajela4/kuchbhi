package main

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
)

func main() {
	dbURL := "postgres://cpjourney:cpjourney@localhost:5432/cpjourney?sslmode=disable"
	ctx := context.Background()

	conn, err := pgx.Connect(ctx, dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer conn.Close(ctx)

	// Check if username column exists
	var exists bool
	err = conn.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 
			FROM information_schema.columns 
			WHERE table_name='users' AND column_name='username'
		);
	`).Scan(&exists)

	if err != nil {
		log.Fatalf("Query failed: %v", err)
	}

	if exists {
		fmt.Println("SUCCESS: 'username' column exists.")
	} else {
		fmt.Println("MISSING: 'username' column does not exist. Adding it now...")
		_, err = conn.Exec(ctx, "ALTER TABLE users ADD COLUMN username TEXT NOT NULL DEFAULT '';")
		if err != nil {
			log.Fatalf("Failed to add column: %v", err)
		}
		fmt.Println("SUCCESS: 'username' column added.")
	}
}
