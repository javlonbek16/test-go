package repo

import (
	"errors"
	"myid-go-backend/internal/auth/model"

	"gorm.io/gorm"
)

type AuthRepo struct {
	DB *gorm.DB
}

func NewAuthRepo(db *gorm.DB) *AuthRepo {
	return &AuthRepo{DB: db}
}

// FindByUsername fetches a user by username from the users table using GORM
func (r *AuthRepo) FindByUsername(username string) (*model.User, error) {
	user := &model.User{}

	// Raw query example (similar to your SQL)
	err := r.DB.Raw(
		`SELECT id, username, password, organization_id, active, collaboration, fullname 
         FROM users
         WHERE username = ? 
         LIMIT 1`, username,
	).Scan(user).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // user not found
		}
		return nil, err
	}

	return user, nil
}
