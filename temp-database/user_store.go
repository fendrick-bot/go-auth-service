package tempdatabase

import (
	"errors"
	"fmt"

	"github.com/fendrick-bot/go-auth-service/internal/models"
)

var userDB = make(map[string]models.User)

func CreateUser(user *models.User) error {
	if _, exists := userDB[user.Email]; exists {
		return errors.New("⚠️ user already exists")
	}
	userDB[user.Email] = *user
	fmt.Println(userDB)
	return nil
}
func GetUser(email string) (*models.User, error) {
	user, exists := userDB[email]
	if !exists {
		return &models.User{}, errors.New("⚠️ user not found")
	}
	return &user, nil
}

func UpdateUser(updatedUser *models.User) {
	userDB[updatedUser.Email] = *updatedUser
}
