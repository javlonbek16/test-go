package service

import (
	"myid-go-backend/internal/auth/model"
	"myid-go-backend/internal/auth/repo"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo *repo.AuthRepo
}

func NewAuthService(r *repo.AuthRepo) *AuthService {
	return &AuthService{repo: r}
}

// ValidateUser checks username + password against DB
func (s *AuthService) ValidateUser(username, password string) (*model.User, bool) {
	user, err := s.repo.FindByUsername(username)
	if err != nil || user == nil {
		return nil, false
	}

	// Compare password hash
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, false
	}

	return user, true
}
