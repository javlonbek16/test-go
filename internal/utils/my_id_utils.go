package utils

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"myid-go-backend/internal/auth/model"
	"myid-go-backend/internal/my_id/requests_dto"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// DetermineRequestIR MyID request'da 'focus' va 'front' field'lari mavjudligini tekshiradi.
// Agar ikkalasi ham mavjud bo'lsa true, aks holda false qaytaradi.
func DetermineRequestIR(req *requests_dto.MyIdRequest) bool {
	return req.Focus != nil && *req.Focus != "" &&
		req.Front != nil && *req.Front != ""
}

// ImageExists URL bo'yicha rasm mavjudligini tekshiradi.
// Agar HTTP status kodi 200 bo'lsa, true qaytaradi, aks holda false.
func ImageExists(url string) bool {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Head(url)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}

var oneOfMessage = "So‘rov bajara olinmadi. Keyinroq qayta urining" // Equivalent of self::$oneOfMessage
var myIdMessage = "MyIDga mos URLlar sozlanmagan"
var AccessToken string
var AccessTokenIR string
var ComparePhotoURL = os.Getenv("COMPARE_PHOTO_URL")

// GetMessages returns a map of result codes to their messages.
func GetMessages() map[int]string {
	return map[int]string{
		1:  "Barcha tekshiruvlar muvaffaqiyatli o'tdi",
		2:  "Passport ma'lumotlari noto'g'ri kiritilgan",
		3:  "Hayotiylikni tasdiqlab bo‘lmadi",
		4:  "Tanib bo‘lmadi",
		5:  "SPC service ishlamayapti yoki noto'g'ri ishlayapti",
		6:  "Mijoz tirik emas",
		7:  "SPC rasm qabul qilinmaydi",
		9:  oneOfMessage,
		10: oneOfMessage,
		11: oneOfMessage,
		14: "Yuzni aniqlab bo‘lmadi",
		17: "Yuzni aniqlab bo‘lmadi",
		18: "So‘rov bajarilmadi",
		19: "So‘rov bajarilmadi",
		20: "Xira rasm",
		21: "Yuz to‘liq ko‘rsatilmagan",
		22: "Rasmda bir nechta yuzlar aniqlandi",
		23: "Rangli tasvir bo‘lishi kerak",
		24: "Ko‘zoynaksiz rasmga tushing",
		25: "Rasm turi qo‘llab-quvvatlanmaydi",
		26: "Ko‘zlarni aniqlab bolmadi",
		27: "Bosh burilgan",
		28: "Barcha yuzdagi nuqtalar aniqlanmadi",
		29: "Detected light artifact, finger, device, or reflection",
		30: "Occlusion detected",
		31: "Central face is not biggest face",
		32: "Nose/mouth not detected",
		33: "Infrared image is not sent",
		34: "Expired passport data",
	}
}

// GetMessage returns a message for a given result code.
func GetMessage(resultCode int) string {
	messages := GetMessages()
	if msg, ok := messages[resultCode]; ok {
		return msg
	}
	return oneOfMessage
}
func GetMyIdMessage() string {
	return myIdMessage
}

// LoadAccessToken reads a JSON file and returns the token and error
func LoadAccessToken(filePath string) (string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to read %s: %w", filePath, err)
	}

	var result map[string]string
	if err := json.Unmarshal(data, &result); err != nil {
		return "", fmt.Errorf("failed to parse JSON: %w", err)
	}

	token, ok := result["access_token"]
	if !ok {
		return "", fmt.Errorf("access_token not found in %s", filePath)
	}

	// Save to global as well (optional)
	AccessToken = token
	return token, nil
}

func LoadAccessTokenIR(filePath string) (string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to read %s: %w", filePath, err)
	}

	var result map[string]string
	if err := json.Unmarshal(data, &result); err != nil {
		return "", fmt.Errorf("failed to parse JSON: %w", err)
	}

	token, ok := result["access_token"]
	if !ok {
		return "", fmt.Errorf("access_token not found in %s", filePath)
	}

	AccessTokenIR = token
	return token, nil
}

// Helper: get env with default
func GetEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

// CheckThresholdResult calculates a threshold result based on birth date.
// Returns 1 by default, 0.5 if age is between 18-50 or above 50.
func CheckThresholdResult(birthDate time.Time) float64 {
	now := time.Now()
	age := now.Year() - birthDate.Year()

	// Adjust if birthday hasn't occurred yet this year
	if now.YearDay() < birthDate.YearDay() {
		age--
	}

	result := 1.0
	if age >= 18 && age <= 50 {
		result = 0.5
	} else if age > 50 {
		result = 0.5
	}

	return result
}

// DeleteClientOldImage deletes a file at the given path if it exists
// and waits for 2 seconds after deletion (similar to sleep in PHP)
func DeleteClientOldImage(filePath string) error {
	// Check if file exists
	if _, err := os.Stat(filePath); err == nil {
		// File exists, delete it
		if err := os.Remove(filePath); err != nil {
			return err
		}

	}

	return nil
}
func StorageDir() string {
	return os.Getenv("DO_SPACES_FOLDER")
}

// ClientImagesFolder returns the CLIENT_IMAGES folder name from env
func ClientImagesFolder() string {
	return os.Getenv("CLIENT_IMAGES")
}

// UploadFile decodes a base64 image and saves it to disk
// Returns the generated filename or an error
func UploadFile(base64Image string, clientID int, storageDir string, folder string) (string, error) {
	// Remove base64 prefix if exists
	re := regexp.MustCompile(`^data:image/\w+;base64,`)
	cleaned := re.ReplaceAllString(base64Image, "")

	// Decode base64 string
	imageData, err := base64.StdEncoding.DecodeString(cleaned)
	if err != nil {
		return "", fmt.Errorf("failed to decode base64: %w", err)
	}

	// Get extension from original string
	parts := strings.Split(base64Image, ";")
	if len(parts) == 0 {
		return "", fmt.Errorf("invalid base64 image format")
	}
	mimeParts := strings.Split(parts[0], "/")
	if len(mimeParts) != 2 {
		return "", fmt.Errorf("invalid MIME type in base64 string")
	}
	extension := mimeParts[1]

	// Generate unique filename
	fileName := fmt.Sprintf("%d.%s", clientID, extension)

	// Build full path
	fullPath := filepath.Join(storageDir, folder, fileName)

	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(fullPath), os.ModePerm); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	// Write file to disk
	if err := os.WriteFile(fullPath, imageData, 0644); err != nil {
		return "", fmt.Errorf("failed to write file: %w", err)
	}

	return fileName, nil
}
func BuildFileURL(clientImageURL string) string {
	doSpacesFolder := os.Getenv("DO_SPACES_FOLDER")
	clientImages := os.Getenv("CLIENT_IMAGES")
	doSpacesURL := os.Getenv("DO_SPACES_URL")

	return fmt.Sprintf("%s/%s/%s/%s", doSpacesURL, doSpacesFolder, clientImages, clientImageURL)
}

type ComparePhotoResponse struct {
	Recognition bool `json:"recognition"`
	Liveness    bool `json:"liveness"`
}

// CompareFrontPhoto sends `fileUrl` (source) and `front` (target) to compare API
func CompareFrontPhoto(fileURL, front string) (*ComparePhotoResponse, error) {
	// Trim "data:image/png;base64," prefix from front string if exists
	if idx := strings.Index(front, ","); idx != -1 {
		front = strings.TrimSpace(front[idx+1:])
	}

	body := map[string]interface{}{
		"source": fileURL,
		"target": front,
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal compare request body: %w", err)
	}

	req, err := http.NewRequest("POST", ComparePhotoURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("compare photo request failed: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read compare photo response: %w", err)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("compare photo API returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var result ComparePhotoResponse
	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal compare photo response: %w", err)
	}

	return &result, nil
}
func GenerateUUID() string {
	return uuid.New().String()
}

func PostJSON(client *http.Client, url string, token string, payload interface{}) (map[string]interface{}, error) {
	// Encode payload to JSON
	jsonBody, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to encode payload to JSON: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Add headers
	req.Header.Set("Authorization", token) // token should already include "Bearer " prefix
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	// Send request
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send HTTP request: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	// Parse JSON response
	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode JSON response: %w", err)
	}

	return result, nil
}

func GetAuthUser(c *gin.Context) (*model.User, error) {
	u, exists := c.Get("user")
	if !exists {
		return nil, errors.New("user not found in context")
	}

	user, ok := u.(*model.User)
	if !ok {
		return nil, errors.New("invalid user type")
	}

	return user, nil
}
