package db

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect() {
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		host := getEnv("DB_HOST", "dpg-d7td83f7f7vs739rbbrg-a.singapore-postgres.render.com")
		port := getEnv("DB_PORT", "5432")
		user := getEnv("DB_USER", "my_db_nc6r_user")
		password := getEnv("DB_PASSWORD", "kJrxP1UzqeXLAl9AQ1LcnuuAlV0Dm7M2")
		dbname := getEnv("DB_NAME", "my_db_nc6r")
		connStr = "host=" + host + " port=" + port +
			" user=" + user + " password=" + password +
			" dbname=" + dbname + " sslmode=require"
	}

	var err error
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Failed to open DB connection:", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal("Failed to reach database:", err)
	}

	log.Println("✓ Connected to database successfully!")
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
