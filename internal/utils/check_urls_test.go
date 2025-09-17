package utils

import (
	"myid-go-backend/internal/config"
	"testing"
)

func TestCheckMyIDURLs(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *config.Config
		wantErr string
	}{
		{
			name: "Valid Config - All fields present",
			cfg: &config.Config{
				ClientID:             "client_id_123",
				ClientUsername:       "test_user",
				ClientPassword:       "test_pass",
				AccessTokenURL:       "https://api.myid.com/token",
				JobURL:               "https://api.myid.com/job",
				RefreshTokenURL:      "https://api.myid.com/refresh",
				ProcessingResponseURL: "https://api.myid.com/processing",
			},
			wantErr: "", // Xato bo'lmasligi kerak
		},
		{
			name: "Missing ClientID and Username",
			cfg: &config.Config{
				ClientID:             "",
				ClientUsername:       "",
				ClientPassword:       "test_pass",
				AccessTokenURL:       "https://api.myid.com/token",
				JobURL:               "https://api.myid.com/job",
				RefreshTokenURL:      "https://api.myid.com/refresh",
				ProcessingResponseURL: "https://api.myid.com/processing",
			},
			wantErr: "MyIDga mos URLlar sozlanmagan: [MyID_CLIENT_ID, MyID_USERNAME] etishmayapti",
		},
		{
			name: "Missing AccessTokenURL",
			cfg: &config.Config{
				ClientID:             "client_id_123",
				ClientUsername:       "test_user",
				ClientPassword:       "test_pass",
				AccessTokenURL:       "",
				JobURL:               "https://api.myid.com/job",
				RefreshTokenURL:      "https://api.myid.com/refresh",
				ProcessingResponseURL: "https://api.myid.com/processing",
			},
			wantErr: "MyIDga mos URLlar sozlanmagan: [MyID_ACCESS_TOKEN_URL] etishmayapti",
		},
		{
			name: "Missing All Fields",
			cfg:  &config.Config{},
			wantErr: "MyIDga mos URLlar sozlanmagan: [MyID_CLIENT_ID, MyID_USERNAME, MyID_PASSWORD, MyID_ACCESS_TOKEN_URL, MyID_JOB_ID_URL, MyID_REFRESH_TOKEN_URL, MyID_PROCESSING_RESPONSE] etishmayapti",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckMyIDURLs(tt.cfg)
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("CheckMyIDURLs() error = %v, wantErr nil", err)
				}
			} else {
				if err == nil {
					t.Errorf("CheckMyIDURLs() error = nil, wantErr %v", tt.wantErr)
				} else if err.Error() != tt.wantErr {
					t.Errorf("CheckMyIDURLs() error = %v, wantErr %v", err.Error(), tt.wantErr)
				}
			}
		})
	}
}