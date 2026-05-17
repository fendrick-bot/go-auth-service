package services

import (
	"context"
	"errors"
	"time"

	"github.com/fendrick-bot/go-auth-service/internal/models"
	"github.com/fendrick-bot/go-auth-service/internal/repository"
	"github.com/fendrick-bot/go-auth-service/internal/utils"
	"github.com/google/uuid"
)

type UserService struct {
	userRepo *repository.UserRepository
}

func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

func (s *UserService) RegisterUser(ctx context.Context, req models.SignupRequest) (*models.User, error) {

	// _, err := tempdatabase.GetUser(req.Email)
	_, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err == nil {
		return nil, errors.New("⚠️ Email already in use")
	}

	hashedPassword, err := utils.HashPassword((req.Password))
	if err != nil {
		return nil, err
	}

	user := &models.User{
		ID:        uuid.NewString(),
		Email:     req.Email,
		Password:  hashedPassword,
		Username:  req.UserName,
		Verified:  false,
		Role:      models.UserRole,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	//TODO: save to db
	// err = tempdatabase.CreateUser(user)
	err = s.userRepo.Create(ctx, user)
	if err != nil {
		return nil, errors.New("⚠️ unable to add user to database")
	}

	return user, nil
}

func (s *UserService) LoginUser(ctx context.Context, req models.LoginRequest) (*models.User, error) {
	// TODO : check for db
	// user := &models.User{
	// 	Email:    "test@example.com",
	// 	Password: "$2a$12$V5jkT7N78X9O9dNV4QHxjOZYB4IhxTSUqC2Wyl8ufnWTz8ZlImrje", // hash of "password123"
	// 	Role:     "user",
	// }
	// user, err := tempdatabase.GetUser(req.Email)
	user, err := s.userRepo.GetByEmail(ctx, req.Email)

	if err != nil {
		return nil, errors.New(("⚠️ No user found"))
	}

	if !utils.CheckPassword(req.Password, user.Password) {
		return nil, errors.New(("⚠️ Invalid Email or Password"))
	}
	return user, nil
}

func (s *UserService) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	// user, err := tempdatabase.GetUser(email)
	user, err := s.userRepo.GetByEmail(ctx, email)

	if err != nil {
		return nil, errors.New(("⚠️ No user found"))
	}
	return user, nil
}

func (s *UserService) UpdateUserPassword(ctx context.Context, email, hashed string) error {
	// user, err := tempdatabase.GetUser(email)
	user, err := s.userRepo.GetByEmail(ctx, email)

	if err != nil {
		return errors.New(("⚠️ No user found"))
	}
	user.Password = hashed

	// tempdatabase.UpdateUser(user)
	err = s.userRepo.Update(ctx, user)
	return err
}

func (s *UserService) MarkUserVerified(ctx context.Context, email string) error {
	// user, err := tempdatabase.GetUser(email)
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return errors.New(("⚠️ No user found"))
	}
	user.Verified = true

	// tempdatabase.UpdateUser(user)
	s.userRepo.Update(ctx, user)
	return nil
}

func (s *UserService) FindOrCreateUserByEmail(ctx context.Context, email, username string) *models.User {
	user, userExist := s.GetUserByEmail(ctx, email)
	if userExist == nil {
		return user
	}
	req := models.SignupRequest{
		Email:    email,
		Password: "NewGoogleSecurePassword",
		UserName: username,
	}
	user, err := s.RegisterUser(ctx, req)
	if err != nil {
		return &models.User{}
	}
	return user
}
