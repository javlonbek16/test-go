package model

import (
	"time"
)

type User struct {
	ID                     int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	FullName               string     `gorm:"type:varchar(255);not null" json:"fullname"`
	Username               string     `gorm:"type:varchar(255);not null" json:"username"`
	Password               string     `gorm:"type:varchar(255);not null" json:"-"` // hidden in JSON
	Phone                  *string    `gorm:"type:varchar(255)" json:"phone,omitempty"`
	OrganizationID         *int64     `gorm:"column:organization_id" json:"organization_id,omitempty"`
	PositionID             *int64     `gorm:"column:position_id" json:"position_id,omitempty"`
	LastLogin              *time.Time `gorm:"column:last_login" json:"last_login,omitempty"`
	Active                 bool       `gorm:"default:true" json:"active"`
	RememberToken          *string    `gorm:"type:varchar(100)" json:"remember_token,omitempty"`
	CreatedAt              *time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at,omitempty"`
	UpdatedAt              *time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at,omitempty"`
	PositionType           *string    `gorm:"type:varchar(255)" json:"position_type,omitempty"`
	TerritoryID            *int64     `gorm:"column:territory_id" json:"territory_id,omitempty"`
	LastUpdatePasswordDate time.Time  `gorm:"column:last_update_password_date;default:CURRENT_DATE" json:"-"` // hidden in JSON
	SessionToken           *string    `gorm:"type:varchar(255)" json:"session_token,omitempty"`
	StaffID                *int64     `gorm:"column:staff_id" json:"staff_id,omitempty"`
	Collaboration          bool       `gorm:"default:false" json:"collaboration"`
}
