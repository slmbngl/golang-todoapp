package db

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

var Pool *pgxpool.Pool

func Connect() {

	errr := godotenv.Load()
	if errr != nil {
		log.Fatal("HATA: .env dosyası yüklenemedi")
	}

	url := os.Getenv("DATABASE_URL")

	if url == "" {
		url = "postgres://postgres:12345@localhost:5432/todoapp"
	}

	var err error
	Pool, err = pgxpool.New(context.Background(), url)
	if err != nil {
		log.Fatal("Bağlantı kurulamadı", err)
	}

	fmt.Println("Veritabanı bağlantısı kuruldu.")
}
