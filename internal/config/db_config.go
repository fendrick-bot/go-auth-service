package config

import (
	"database/sql"
	"log"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

var DB *bun.DB

func ConnectDB() *bun.DB {
	dsn := getEnv("DATABASE_URL", "")
	sqlDB := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(dsn)))

	DB = bun.NewDB(sqlDB, pgdialect.New())

	if err := DB.Ping(); err != nil {
		log.Fatal(err)
		return nil
	}
	log.Println("✅ Connected to PostgreSQL")
	return DB
}
