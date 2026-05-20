package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"kuske/internal/domain"
	"kuske/internal/port"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo port.UserRepository
}

func NewUserService(repo port.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) Register(ctx context.Context, username, email, phone, password string) (*domain.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return nil, fmt.Errorf("UserService.Register hash: %w", err)
	}

	user := &domain.User{
		Username: username,
		Email:    email,
		Phone:    phone,
		Password: string(hash),
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("UserService.Register: %w", err)
	}
	return user, nil
}

func (s *UserService) Login(ctx context.Context, username, password string) (*domain.User, error) {
	user, err := s.repo.GetByUsername(ctx, username)
	if err != nil {
		fmt.Printf("GetByUsername failed: %v\n", err)
		return nil, fmt.Errorf("invalid credentials")
	}
	fmt.Printf("Found user: %s, hash: %s\n", user.Username, user.Password)

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		fmt.Printf("Password mismatch: %v\n", err)
		return nil, fmt.Errorf("invalid credentials")
	}
	return user, nil
}

func (s *UserService) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *UserService) GenerateTelegramLink(ctx context.Context, userID int64, botUsername string) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("UserService.GenerateTelegramLink: %w", err)
	}
	token := hex.EncodeToString(b)
	exp := time.Now().Add(10 * time.Minute)

	if err := s.repo.SaveTelegramToken(ctx, userID, token, exp); err != nil {
		return "", fmt.Errorf("UserService.GenerateTelegramLink: %w", err)
	}

	return fmt.Sprintf("https://t.me/%s?start=%s", botUsername, token), nil
}

func (s *UserService) ClearTelegramChatID(ctx context.Context, userID int64) error {
	if err := s.repo.ClearTelegramChatID(ctx, userID); err != nil {
		return fmt.Errorf("UserService.ClearTelegramChatID: %w", err)
	}
	return nil
}
