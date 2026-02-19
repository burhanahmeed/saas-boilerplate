package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/saas-boilerplate/api-go/internal/config"
	"github.com/saas-boilerplate/api-go/internal/models"
)

type JWTUtils struct {
	secret []byte
}

func NewJWTUtils(cfg *config.Config) *JWTUtils {
	return &JWTUtils{
		secret: []byte(cfg.JWTSecret),
	}
}

type Claims struct {
	UserID    string `json:"userId"`
	Email     string `json:"email"`
	TeamID    string `json:"teamId,omitempty"`
	IsRefresh bool   `json:"isRefresh,omitempty"`
	jwt.RegisteredClaims
}

func (j *JWTUtils) GenerateAccessToken(userID, email, teamID string) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID: userID,
		Email:  email,
		TeamID: teamID,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(15 * time.Minute)),
			ID:        uuid.New().String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.secret)
}

func (j *JWTUtils) GenerateRefreshToken(userID, email string) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID:    userID,
		Email:     email,
		IsRefresh: true,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour)),
			ID:        uuid.New().String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.secret)
}

func (j *JWTUtils) GenerateTokenPair(userID, email string) (models.Tokens, error) {
	accessToken, err := j.GenerateAccessToken(userID, email, "")
	if err != nil {
		return models.Tokens{}, err
	}

	refreshToken, err := j.GenerateRefreshToken(userID, email)
	if err != nil {
		return models.Tokens{}, err
	}

	return models.Tokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (j *JWTUtils) VerifyToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return j.secret, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}
