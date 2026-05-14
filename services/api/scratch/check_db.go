package main

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
)

func main() {
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, "postgres://cpjourney:cpjourney@localhost:5432/cpjourney?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close(ctx)

	rows, err := conn.Query(ctx, `SELECT id, email, username, is_verified, otp_code, github_id, google_id FROM users LIMIT 10`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	fmt.Println("=== USERS TABLE ===")
	for rows.Next() {
		var id, email string
		var username *string
		var isVerified bool
		var otpCode, githubID, googleID *string
		if err := rows.Scan(&id, &email, &username, &isVerified, &otpCode, &githubID, &googleID); err != nil {
			log.Fatal(err)
		}
		uname := "<nil>"
		if username != nil {
			uname = *username
		}
		otp := "<nil>"
		if otpCode != nil {
			otp = *otpCode
		}
		ghID := "<nil>"
		if githubID != nil {
			ghID = *githubID
		}
		goID := "<nil>"
		if googleID != nil {
			goID = *googleID
		}
		fmt.Printf("ID: %s\n  Email: %s\n  Username: %s\n  Verified: %v\n  OTP: %s\n  GitHub: %s\n  Google: %s\n\n", id[:8]+"...", email, uname, isVerified, otp, ghID, goID)
	}

	// Check tables
	tableRows, err := conn.Query(ctx, `SELECT tablename FROM pg_tables WHERE schemaname='public' ORDER BY tablename`)
	if err != nil {
		log.Fatal(err)
	}
	defer tableRows.Close()
	fmt.Println("=== TABLES ===")
	for tableRows.Next() {
		var name string
		tableRows.Scan(&name)
		fmt.Println(" -", name)
	}
}
