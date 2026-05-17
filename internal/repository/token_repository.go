package repository

import (
	"context"
	"time"

	"github.com/fendrick-bot/go-auth-service/internal/models"
	"github.com/redis/go-redis/v9"
)

type TokenRepository struct {
	rds *redis.Client
}

func NewTokenRepository(redisClient *redis.Client) *TokenRepository {
	return &TokenRepository{rds: redisClient}
}
func (r *TokenRepository) Create(ctx context.Context, token *models.Token) error {
	// _, err := r.db.NewInsert().Model(token).Exec(ctx)
	key := token.Type + ":" + token.Token
	err := r.rds.Set(ctx, key, token.UserEmail, 24*time.Hour).Err()
	return err
}

func (r *TokenRepository) GetByToken(ctx context.Context, token_str string, token_type string) (*models.Token, error) {
	token := new(models.Token)
	key := token_type + ":" + token_str
	tokenEmail, err := r.rds.Get(ctx, key).Result()
	if err != nil {
		return token, err
	}
	token.UserEmail = tokenEmail
	// r.db.NewSelect().Model(token).Where("token = ? AND type = ?", token_str, token_type).Limit(1).Scan(ctx)
	return token, err
}

func (r *TokenRepository) Delete(ctx context.Context, token string, token_type string) error {
	// tokenModel := &models.Token{Token: token}
	// _, err := redis.Nil
	key := token_type + ":" + token
	r.rds.Del(ctx, key)
	// r.db.NewDelete().Model(tokenModel).Where("token = ?", token).Exec(ctx)
	return nil
}
