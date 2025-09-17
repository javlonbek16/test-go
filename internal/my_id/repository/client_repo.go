package repository

import (
	"myid-go-backend/internal/my_id/model"

	"gorm.io/gorm"
)

// ClientRepo provides DB access to clients
type ClientRepo struct {
	db *gorm.DB
}

func NewClientRepo(db *gorm.DB) *ClientRepo {
	return &ClientRepo{db: db}
}

// GetActiveClientByID returns active client by ID
func (r *ClientRepo) GetActiveClientByID(id int) (*model.Client, error) {
	var client model.Client
	if err := r.db.Where("id = ? AND active = ?", id, true).First(&client).Error; err != nil {
		return nil, err
	}
	return &client, nil
}

// GetClientImage returns first image of a client
func (r *ClientRepo) GetClientImage(clientID int) (*model.ClientImage, error) {
	var img model.ClientImage
	if err := r.db.Where("client_id = ?", clientID).First(&img).Error; err != nil {
		return nil, err
	}
	return &img, nil
}

// UpdateClientImageURL updates client's image url
func (r *ClientRepo) UpdateClientImageURL(clientID int, newFileName string) error {
	return r.db.Model(&model.ClientImage{}).
		Where("client_id = ?", clientID).
		Update("client_image_url", newFileName).Error
}
