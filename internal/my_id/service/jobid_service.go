package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"os"
	"myid-go-backend/internal/my_id/requests_dto"
	"myid-go-backend/internal/utils"
	"github.com/google/uuid"
)

type JobIDService interface {
	GetJobID(ctx context.Context, req requests_dto.MyIdRequest) (*JobResponse, error)
}

type jobIDService struct {
	config     JobIDConfig
	httpClient *http.Client
	tokenFunc  func() (string, error)
}

type JobIDConfig struct {
	JobURL       string
	ClientID     string
	ClientIDIR   string
	Bearer       string
	HeaderFormat string
}

// JobResponse represents the response from the MyID service.
type JobResponse struct {
	JobID string `json:"job_id"`
}

// JobRequestBody represents the JSON body sent to the MyID service.
type JobRequestBody struct {
	PassData       string            `json:"pass_data"`
	BirthDate      string            `json:"birth_date"`
	PhotoFromCamera map[string]string `json:"photo_from_camera"`
	AgreedOnTerms   bool              `json:"agreed_on_terms"`
	ClientID        string            `json:"client_id"`
	Device          string            `json:"device"`
	Threshold       float64           `json:"threshold"`
	ExternalID      string            `json:"external_id"`
}

var defaultConfig = JobIDConfig{
		ClientID:         os.Getenv("MyID_CLIENT_ID"),
		JobURL:           os.Getenv("MyID_JOB_ID_URL"),
		ClientIDIR:       os.Getenv("MyID_IR_CLIENT_ID"),
		Bearer:           "Bearer ",
		HeaderFormat: "application/json",
	}

func NewJobIDService(httpClient *http.Client, tokenFunc func() (string, error)) (JobIDService, error) {
	config := defaultConfig
	if config.JobURL == "" || config.ClientID == "" || config.ClientIDIR == "" || config.HeaderFormat == "" {
		return nil, fmt.Errorf("noto‘g‘ri konfiguratsiya: kerakli maydonlar bo‘sh")
	}
	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: 30 * time.Second,
		}
	}
	if tokenFunc == nil {
		return nil, fmt.Errorf("tokenFunc bo‘sh bo‘lishi mumkin emas")
	}
	return &jobIDService{
		config:     config,
		httpClient: httpClient,
		tokenFunc:  tokenFunc,
	}, nil
}

// GetJobID sends a request to the MyID service to retrieve a job ID.
func (s *jobIDService) GetJobID(ctx context.Context, req requests_dto.MyIdRequest) (*JobResponse, error) {
	externalID, err := uuid.NewRandom()
	if err != nil {
		return nil, fmt.Errorf("UUID generatsiyasida xato: %w", err)
	}

	irStatus := utils.DetermineRequestIR(&req)

	body := JobRequestBody{
		PassData:  req.PassData,
		BirthDate: req.BirthDate.Format("2006-01-02"),
		PhotoFromCamera: map[string]string{
			"front": ptrToString(req.Front),
			"focus": ptrToString(req.Focus),
		},
		AgreedOnTerms: true,
		ClientID:      s.config.ClientID,
		Device:        "web",
		Threshold:     0.5,
		ExternalID:    externalID.String(),
	}

	if irStatus {
		body.ClientID = s.config.ClientIDIR
	}

	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("so‘rov tanasini JSON ga aylantirishda xato: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, s.config.JobURL, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("HTTP so‘rovini yaratishda xato: %w", err)
	}

	token, err := s.tokenFunc()
	if err != nil {
		return nil, fmt.Errorf("token olishda xato: %w", err)
	}

	httpReq.Header.Set("Authorization", s.config.Bearer+token)
	httpReq.Header.Set("Content-Type", s.config.HeaderFormat)

	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("HTTP so‘rovida xato: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("kutilmagan status kodi: %d", resp.StatusCode)
	}

	var jobResp JobResponse
	if err := json.NewDecoder(resp.Body).Decode(&jobResp); err != nil {
		return nil, fmt.Errorf("javobni dekod qilishda xato: %w", err)
	}

	return &jobResp, nil
}


func ptrToString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}