package utils

import (
	"fmt"
	"myid-go-backend/internal/config"
)

// CheckMyIDURLs MyID uchun zarur URLlar va credentiallar mavjudligini tekshiradi.
// Agar biror muhim o'zgaruvchi yo'q bo'lsa, qaysi o'zgaruvchi etishmayotgani haqida aniq xato xabarini qaytaradi.
func CheckMyIDURLs(cfg *config.Config) error {
	var missingFields []string

	if cfg.ClientID == "" {
		missingFields = append(missingFields, "MyID_CLIENT_ID")
	}
	if cfg.ClientUsername == "" {
		missingFields = append(missingFields, "MyID_USERNAME")
	}
	if cfg.ClientPassword == "" {
		missingFields = append(missingFields, "MyID_PASSWORD")
	}
	if cfg.AccessTokenURL == "" {
		missingFields = append(missingFields, "MyID_ACCESS_TOKEN_URL")
	}
	if cfg.JobURL == "" {
		missingFields = append(missingFields, "MyID_JOB_ID_URL")
	}
	if cfg.RefreshTokenURL == "" {
		missingFields = append(missingFields, "MyID_REFRESH_TOKEN_URL")
	}
	if cfg.ProcessingResponseURL == "" {
		missingFields = append(missingFields, "MyID_PROCESSING_RESPONSE")
	}

	if len(missingFields) > 0 {
		return fmt.Errorf("MyIDga mos URLlar sozlanmagan: %v etishmayapti", missingFields)
	}

	return nil
}

// CheckMyIDIRURLs MyID IR uchun zarur credentiallar mavjudligini tekshiradi.
// Agar biror muhim o'zgaruvchi yo'q bo'lsa, qaysi o'zgaruvchi etishmayotgani haqida aniq xato xabarini qaytaradi.
func CheckMyIDIRURLs(cfg *config.Config) error {
	var missingFields []string

	if cfg.ClientIDIR == "" {
		missingFields = append(missingFields, "MyID_CLIENT_ID_IR")
	}
	if cfg.ClientUsernameIR == "" {
		missingFields = append(missingFields, "MyID_USERNAME_IR")
	}
	if cfg.ClientPasswordIR == "" {
		missingFields = append(missingFields, "MyID_PASSWORD_IR")
	}

	if len(missingFields) > 0 {
		return fmt.Errorf("MyID IR uchun credentiallar sozlanmagan: %v etishmayapti", missingFields)
	}

	return nil
}