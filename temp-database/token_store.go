package tempdatabase

import (
	"errors"

	"github.com/fendrick-bot/go-auth-service/internal/models"
)

var tokenStorage = make(map[string]models.Token)

func SetToken(token models.Token) error {
	tokenStorage[token.Token] = token
	return nil
}

func GetToken(token string) (models.Token, error) {
	if refreshToken, exists := tokenStorage[token]; exists {
		return refreshToken, nil
	}
	return models.Token{}, errors.New("⚠️ Token not found")
}
func DeleteToken(token string) error {
	if _, exists := tokenStorage[token]; !exists {
		return errors.New("⚠️ Token not found")
	}
	delete(tokenStorage, token)
	return nil
}
