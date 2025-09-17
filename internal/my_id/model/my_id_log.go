package model

import "time"

type MyIdLog struct {
	ID         uint      `json:"id" gorm:"primary_key"`
	UUID       string    `json:"uuid"`
	ClientID   *uint     `json:"client_id"`
	JobID      string    `json:"job_id"`
	UserID     uint      `json:"user_id"`
	ResultCode int       `json:"result_code"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
