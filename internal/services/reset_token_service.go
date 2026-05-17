package services

import (
	"context"
	"time"

	"github.com/fendrick-bot/go-auth-service/internal/models"
	"github.com/fendrick-bot/go-auth-service/internal/repository"
	"github.com/google/uuid"
)

type ResetTokenService struct {
	tokenRepo  *repository.TokenRepository
	token_type string
}

func NewResetTokenService(tokenRepo *repository.TokenRepository) *ResetTokenService {
	return &ResetTokenService{tokenRepo: tokenRepo, token_type: "reset_password"}
}

func (s *ResetTokenService) StoreResetToken(ctx context.Context, userEmail, token string) error {
	resetToken := &models.Token{
		ID:        uuid.NewString(),
		Token:     token,
		Type:      s.token_type,
		UserEmail: userEmail,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}
	// err := tempdatabase.SetResetToken(resetToken)
	err := s.tokenRepo.Create(ctx, resetToken)
	if err != nil {
		return err
	}
	return nil
}

func (s *ResetTokenService) GetResetToken(ctx context.Context, token string) (*models.Token, error) {
	// resetToken, err := tempdatabase.GetResetToken(token)
	resetToken, err := s.tokenRepo.GetByToken(ctx, token, s.token_type)
	if err != nil {
		return nil, err
	}
	return resetToken, nil
}

func (s *ResetTokenService) DeleteResetToken(ctx context.Context, token string) error {
	// err := tempdatabase.DeleteResetToken(token)
	err := s.tokenRepo.Delete(ctx, token, s.token_type)
	if err != nil {
		return err
	}
	return nil
}
func (s *ResetTokenService) IsResetTokenValid(ctx context.Context, token string) (string, error) {
	resetToken, err := s.GetResetToken(ctx, token)
	if err != nil {
		return "", err
	}
	return resetToken.UserEmail, nil
}
