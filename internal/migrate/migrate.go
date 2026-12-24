package migrate

import (
	"context"
	"log"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

func EnsureSchema(ctx context.Context, pool *pgxpool.Pool) {
	var exists bool
	err := pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM information_schema.tables
			WHERE table_schema = 'public' AND table_name = 'parts'
		)`).Scan(&exists)
	if err != nil {
		log.Println("migrate check:", err)
		return
	}
	if exists {
		log.Println("DB schema already present, skip migrate")
		return
	}

	var sqlBytes []byte
	for _, p := range []string{"migrations/000001_init.up.sql", "./migrations/000001_init.up.sql"} {
		if b, err := os.ReadFile(p); err == nil {
			sqlBytes = b
			break
		}
	}
	if sqlBytes == nil {
		log.Println("migrate: SQL file not found, skip")
		return
	}

	sql := string(sqlBytes)
	sql = strings.ReplaceAll(sql, "-- +goose Up", "")
	sql = strings.ReplaceAll(sql, "-- +goose Down", "")

	if _, err := pool.Exec(ctx, sql); err != nil {
		log.Println("migrate apply error:", err)
		return
	}
	log.Println("DB schema + seed applied successfully")
}
