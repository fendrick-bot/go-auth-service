package services

import (
	"context"
	"fmt"
	"time"

	"github.com/fendrick-bot/go-auth-service/internal/models"
	"github.com/fendrick-bot/go-auth-service/internal/repository"
	"github.com/fendrick-bot/go-auth-service/internal/utils"
	emailqueue "github.com/fendrick-bot/go-auth-service/pkg/email_queue"
	"github.com/google/uuid"
)

type EmailVerificationService struct {
	tokenRepo  *repository.TokenRepository
	token_type string
}

func NewEmailVerificationService(tokenRepo *repository.TokenRepository) *EmailVerificationService {
	return &EmailVerificationService{tokenRepo: tokenRepo, token_type: "email_verification"}
}

func (s *EmailVerificationService) SendVerificationEmail(ctx context.Context, user *models.User) error {
	token, err := utils.GenerateToken()
	s.StoreVerificationToken(ctx, user.Email, token)

	if err != nil {
		return err
	}

	verify_link := fmt.Sprintf("https://goauthservice.com/verify-email?token=%s", token)

	emailqueue.EnqueueEmail(emailqueue.EmailJob{
		To:           user.Email,
		RecieverName: user.Username,
		Token:        verify_link,
		Type:         "verify",
	})

	return nil
}

func (s *EmailVerificationService) StoreVerificationToken(ctx context.Context, userEmail, token string) error {
	verificationToken := models.Token{
		ID:        uuid.NewString(),
		Token:     token,
		Type:      "email_verification",
		UserEmail: userEmail,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}
	// err := tempdatabase.SetVerificationToken(verificationToken)
	err := s.tokenRepo.Create(ctx, &verificationToken)
	if err != nil {
		return err
	}
	return nil
}

func (s *EmailVerificationService) GetVerificationToken(ctx context.Context, token string) (*models.Token, error) {
	// verificationToken, err := tempdatabase.GetVerificationToken(token)
	verificationToken, err := s.tokenRepo.GetByToken(ctx, token, s.token_type)
	if err != nil {
		return nil, err
	}
	return verificationToken, nil
}

func (s *EmailVerificationService) DeleteVerificationToken(ctx context.Context, token string) error {
	// err := tempdatabase.DeleteVerificationToken(token)
	err := s.tokenRepo.Delete(ctx, token, s.token_type)
	if err != nil {
		return err
	}
	return nil
}
func (s *EmailVerificationService) ValidateEmailToken(ctx context.Context, token string) (string, error) {
	verificationToken, err := s.GetVerificationToken(ctx, token)
	if err != nil {
		return "", err
	}
	// if time.Now().After(verificationToken.ExpiresAt) {
	// 	return "", errors.New("⚠️ Token Expired")
	// }
	return verificationToken.UserEmail, nil
}
