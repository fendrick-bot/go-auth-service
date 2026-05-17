package services

import (
	"context"
	"time"

	"github.com/fendrick-bot/go-auth-service/internal/models"
	"github.com/fendrick-bot/go-auth-service/internal/repository"
	"github.com/google/uuid"
)

type RefreshTokenService struct {
	tokenRepo  *repository.TokenRepository
	token_type string
}

func NewRefreshTokenService(tokenRepo *repository.TokenRepository) *RefreshTokenService {
	return &RefreshTokenService{tokenRepo: tokenRepo, token_type: "refresh_jwt"}
}

func (s *RefreshTokenService) StoreToken(ctx context.Context, userEmail, token string) error {
	refreshToken := models.Token{
		ID:        uuid.NewString(),
		Token:     token,
		UserEmail: userEmail,
		Type:      "refresh_jwt",
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}
	// err := tempdatabase.SetToken(refreshToken)
	err := s.tokenRepo.Create(ctx, &refreshToken)
	if err != nil {
		return err
	}
	return nil
}

func (s *RefreshTokenService) GetToken(ctx context.Context, token string) (*models.Token, error) {
	// refreshToken, err := tempdatabase.GetToken(token)
	refreshToken, err := s.tokenRepo.GetByToken(ctx, token, s.token_type)
	if err != nil {
		return nil, err
	}
	return refreshToken, nil
}

func (s *RefreshTokenService) DeleteToken(ctx context.Context, token string) error {
	// err := tempdatabase.DeleteToken(token)
	err := s.tokenRepo.Delete(ctx, token, s.token_type)
	if err != nil {
		return err
	}
	return nil
}
func (s *RefreshTokenService) IsTokenValid(ctx context.Context, token string) (string, error) {
	refreshToken, err := s.GetToken(ctx, token)
	if err != nil {
		return "", err
	}

	// if time.Now().After(refreshToken.ExpiresAt) {
	// 	return "", errors.New("⚠️ Token Expired")
	// }
	return refreshToken.UserEmail, nil
}
