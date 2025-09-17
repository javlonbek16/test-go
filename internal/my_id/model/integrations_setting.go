package model

type IntegrationSetting struct {
	ID     uint   `json:"id" gorm:"primary_key"`
	Name   string `json:"name"`
	Key    string `json:"key"`
	Active bool   `json:"active"`
}
