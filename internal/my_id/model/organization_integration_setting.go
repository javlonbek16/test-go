package model

type OrganizationIntegrationSetting struct {
	ID                   uint `json:"id" gorm:"primary_key"`
	OrganizationID       uint `json:"organization_id"`
	IntegrationSettingID uint `json:"integration_setting_id"`
	Active               bool `json:"active"`
}
