package service

import (
	"context"
	"encoding/json"
	"fmt"

	"gorm.io/gorm"
)

type IntegrationService struct {
	DB *gorm.DB
}

const MyIDKey = "MyID"

// CheckOrganizationMyID checks if MyID integration is enabled for organization.
// Returns true if enabled, false if not, and error if DB/cache fails.
func (s *IntegrationService) CheckOrganizationMyID(ctx context.Context, organizationId uint32) (bool, error) {
	fmt.Sprintf("checkOrganizationMyID:%d", organizationId)

	// 1. Query DB
	var count int64
	err := s.DB.Table("integration_settings").
		Joins("join organization_integration_settings as ois on integration_settings.id = ois.integration_setting_id").
		Where("integration_settings.key = ?", MyIDKey).
		Where("ois.organization_id = ?", organizationId).
		Where("ois.active = ?", true).
		Where("integration_settings.active = ?", true).
		Count(&count).Error

	if err != nil {
		return false, err // real DB error
	}

	enabled := count > 0

	// 3. Save result in cache
	if jsonVal, _ := json.Marshal(enabled); jsonVal != nil {
		//_ = s.Cache.Set(ctx, cacheKey, jsonVal, 5*time.Minute).Err()
	}

	return enabled, nil
}
