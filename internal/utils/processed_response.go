package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type ProcessedResponseService struct {
	ProcessingURL string
	Bearer        string
	AccessToken   string
	AccessTokenIR string
	HTTPClient    *http.Client
}

// NewProcessedResponseService constructor
func NewProcessedResponseService(processingURL, bearer, accessToken, accessTokenIR string) *ProcessedResponseService {
	return &ProcessedResponseService{
		ProcessingURL: processingURL,
		Bearer:        bearer,
		AccessToken:   accessToken,
		AccessTokenIR: accessTokenIR,
		HTTPClient:    &http.Client{Timeout: 15 * time.Second},
	}
}

// GetProcessedResponse fetches processing response from MyID
func (s *ProcessedResponseService) GetProcessedResponse(
	jobID string,
	irStatus bool,
	clientID string,
	passData interface{},
	userID string,
) (map[string]interface{}, error) {

	token := s.AccessToken
	if irStatus {
		token = s.AccessTokenIR
	}

	url := fmt.Sprintf("%s%s", s.ProcessingURL, jobID)
	req, err := http.NewRequest("POST", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	req.Header.Set("Authorization", s.Bearer+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var decoded map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &decoded); err != nil {
		return nil, fmt.Errorf("failed to decode JSON: %w", err)
	}

	// Alert if bad response
	if resp.StatusCode >= 400 || decoded["result_code"] != float64(1) {
		alertPayload := map[string]interface{}{
			"response_status":  resp.StatusCode,
			"response_content": decoded,
			"useful_data": map[string]interface{}{
				"client_id": clientID,
				"pass_data": passData,
				"user_id":   userID,
			},
		}
		SendJsonFileToTelegram(alertPayload, jobID, "myid-processing-check-exception")
	}

	return decoded, nil
}

func SendJsonFileToTelegram(data interface{}, referenceID, action string) error {
	botToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	chatID := os.Getenv("TELEGRAM_CHAT_ID")

	if botToken == "" || chatID == "" {
		// Skip if Telegram is not configured
		return nil
	}

	appEnv := os.Getenv("APP_ENV")
	source := fmt.Sprintf("%s-myid-backend", appEnv)
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	fileName := fmt.Sprintf("%s_%s_%s.log", referenceID, source, action, timestamp)

	// Create logs folder if not exists
	logsDir := "logs"
	if _, err := os.Stat(logsDir); os.IsNotExist(err) {
		if err := os.MkdirAll(logsDir, os.ModePerm); err != nil {
			return fmt.Errorf("failed to create logs directory: %w", err)
		}
	}

	filePath := filepath.Join(logsDir, fileName)

	// Write JSON data to file
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(data); err != nil {
		return fmt.Errorf("failed to encode JSON to file: %w", err)
	}

	// Prepare multipart form
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	if err := writer.WriteField("chat_id", chatID); err != nil {
		return fmt.Errorf("failed to write chat_id field: %w", err)
	}

	fileWriter, err := writer.CreateFormFile("document", fileName)
	if err != nil {
		return fmt.Errorf("failed to create form file: %w", err)
	}

	fileContent, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer fileContent.Close()

	if _, err := io.Copy(fileWriter, fileContent); err != nil {
		return fmt.Errorf("failed to copy file content: %w", err)
	}

	writer.Close()

	// Send HTTP request
	req, err := http.NewRequest("POST", fmt.Sprintf("https://api.telegram.org/bot%s/sendDocument", botToken), &body)
	if err != nil {
		return fmt.Errorf("failed to create HTTP request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send HTTP request: %w", err)
	}
	defer resp.Body.Close()

	// Delete file after sending
	if err := os.Remove(filePath); err != nil {
		log.Printf("Warning: failed to remove log file %s: %v", filePath, err)
	}

	return nil
}
