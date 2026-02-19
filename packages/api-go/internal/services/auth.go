package services

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/saas-boilerplate/api-go/internal/config"
	"github.com/saas-boilerplate/api-go/internal/models"
	"github.com/saas-boilerplate/api-go/internal/repository"
	"github.com/saas-boilerplate/api-go/internal/utils"
)

type AuthService struct {
	userRepo   *repository.UserRepository
	sessionRepo *repository.SessionRepository
	jwt        *utils.JWTUtils
}

func NewAuthService(
	userRepo *repository.UserRepository,
	sessionRepo *repository.SessionRepository,
	cfg *config.Config,
) *AuthService {
	return &AuthService{
		userRepo:   userRepo,
		sessionRepo: sessionRepo,
		jwt:        utils.NewJWTUtils(cfg),
	}
}

func (s *AuthService) Register(email, password, name string) (*models.AuthResponse, error) {
	// Check if user exists
	existing, _ := s.userRepo.FindByEmail(email)
	if existing != nil {
		return nil, errors.New("user with this email already exists")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	// Create user
	user, err := s.userRepo.Create(email, hashedPassword, name)
	if err != nil {
		return nil, err
	}

	// Generate tokens
	tokens, err := s.jwt.GenerateTokenPair(user.ID, user.Email)
	if err != nil {
		return nil, err
	}

	return &models.AuthResponse{
		User:   *user,
		Tokens: tokens,
	}, nil
}

func (s *AuthService) Login(email, password string) (*models.AuthResponse, error) {
	// Find user
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("invalid credentials")
	}

	// Verify password
	valid, err := utils.VerifyPassword(password, user.PasswordHash)
	if err != nil {
		return nil, err
	}
	if !valid {
		return nil, errors.New("invalid credentials")
	}

	// Generate tokens
	tokens, err := s.jwt.GenerateTokenPair(user.ID, user.Email)
	if err != nil {
		return nil, err
	}

	// Clear password from response
	user.PasswordHash = ""

	return &models.AuthResponse{
		User:   *user,
		Tokens: tokens,
	}, nil
}

func (s *AuthService) Refresh(refreshToken string) (*models.Tokens, error) {
	claims, err := s.jwt.VerifyToken(refreshToken)
	if err != nil {
		return nil, err
	}
	if !claims.IsRefresh {
		return nil, errors.New("invalid refresh token")
	}

	// Generate new token pair
	tokens, err := s.jwt.GenerateTokenPair(claims.UserID, claims.Email)
	if err != nil {
		return nil, err
	}

	return &tokens, nil
}

func (s *AuthService) Verify(userId string) (*models.User, error) {
	user, err := s.userRepo.FindByID(userId)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	user.PasswordHash = ""
	return user, nil
}
