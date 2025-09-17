package repository

import (
	"gorm.io/gorm"
	"myid-go-backend/internal/my_id/model"
)

type MyIDLogRepo struct {
	db *gorm.DB
}

func NewMyIDLogRepo(db *gorm.DB) *MyIDLogRepo {
	return &MyIDLogRepo{db: db}
}

// Create inserts a new MyIdLog record
func (r *MyIDLogRepo) Create(log *model.MyIdLog) error {
	return r.db.Create(log).Error
}

// UpdateResultCode updates result_code for a given log record
func (r *MyIDLogRepo) UpdateResultCode(id int, resultCode int) error {
	return r.db.Model(&model.MyIdLog{}).
		Where("id = ?", id).
		Update("result_code", resultCode).Error
}
