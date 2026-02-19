package services

import (
	"github.com/saas-boilerplate/api-go/internal/models"
	"github.com/saas-boilerplate/api-go/internal/repository"
)

type UserService struct {
	userRepo *repository.UserRepository
}

func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

func (s *UserService) GetMe(userId string) (*models.User, error) {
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

func (s *UserService) UpdateMe(userId, name string) (*models.User, error) {
	user, err := s.userRepo.Update(userId, name)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	return user, nil
}

func (s *UserService) GetUserById(userId, requesterId string) (*models.User, error) {
	user, err := s.userRepo.FindByID(userId)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	// Don't return email unless it's the same user
	if userId != requesterId {
		user.Email = ""
	}

	return user, nil
}
