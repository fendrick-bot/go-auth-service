package tempdatabase

import (
	"errors"

	"github.com/fendrick-bot/go-auth-service/internal/models"
)

var resetTokenStorage = make(map[string]models.Token)

func SetResetToken(token models.Token) error {
	resetTokenStorage[token.Token] = token
	return nil
}

func GetResetToken(token string) (models.Token, error) {
	if resetToken, exists := resetTokenStorage[token]; exists {
		return resetToken, nil
	}
	return models.Token{}, errors.New("⚠️ Token not found")
}
func DeleteResetToken(token string) error {
	if _, exists := resetTokenStorage[token]; !exists {
		return errors.New("⚠️ Token not found")
	}
	delete(resetTokenStorage, token)
	return nil
}
