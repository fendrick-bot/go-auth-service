package tempdatabase

import (
	"errors"

	"github.com/fendrick-bot/go-auth-service/internal/models"
)

var verificationTokenStorage = make(map[string]models.Token)

func SetVerificationToken(token models.Token) error {
	verificationTokenStorage[token.Token] = token
	return nil
}

func GetVerificationToken(token string) (models.Token, error) {
	if verificationToken, exists := verificationTokenStorage[token]; exists {
		return verificationToken, nil
	}
	return models.Token{}, errors.New("⚠️ Token not found")
}

func DeleteVerificationToken(token string) error {
	if _, exists := verificationTokenStorage[token]; !exists {
		return errors.New("⚠️ Token not found")
	}
	delete(verificationTokenStorage, token)
	return nil
}
