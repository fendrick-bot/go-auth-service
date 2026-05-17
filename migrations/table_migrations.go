package migrations

import (
	"context"
	"log"

	"github.com/fendrick-bot/go-auth-service/internal/models"
	"github.com/uptrace/bun"
)

func Init(db *bun.DB) error {
	ctx := context.Background()
	err := userMigrations(db, ctx)
	if err != nil {
		log.Fatal("⚠️ User table migrations failed")
		return err
	}
	err = tokenMigrations(db, ctx)
	if err != nil {
		log.Fatal("⚠️ token table migrations failed")
		return err
	}
	return nil
}
func userMigrations(db *bun.DB, ctx context.Context) error {
	_, err := db.NewCreateTable().Model((*models.User)(nil)).IfNotExists().Exec(ctx)
	return err
}
func tokenMigrations(db *bun.DB, ctx context.Context) error {
	_, err := db.NewCreateTable().Model((*models.Token)(nil)).IfNotExists().Exec(ctx)
	return err
}
