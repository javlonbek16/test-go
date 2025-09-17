package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"myid-go-backend/internal/my_id/repository"
	"myid-go-backend/internal/my_id/requests_dto"
	"myid-go-backend/internal/my_id/response_dto"
	"myid-go-backend/internal/utils"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type MyIDService struct {
	ClientID             string
	ClientUsername       string
	ClientPassword       string
	JobURL               string
	AccessTokenURL       string
	RefreshTokenURL      string
	ProcessingURL        string
	FileStorage          string
	ClientIDIR           string
	ClientUsernameIR     string
	ClientPasswordIR     string
	ComparePhotoURL      string
	Bearer               string
	Messages             map[int]string
	accessToken          string
	accessTokenIR        string
	db                   *gorm.DB
	clientRepo           *repository.ClientRepo
	contractService      *MyIDContractService
	documentService      *DocumentService
	myIdLogRepo          *repository.MyIDLogRepo
	httpClient           *http.Client
	processedRespService utils.ProcessedResponseService
	integrationService   *IntegrationService
}

// NewMyIDService initializes the service and loads env vars
func NewMyIDService(db *gorm.DB) *MyIDService {
	// Load tokens from file using utils
	utils.LoadAccessToken("public/file.json")
	utils.LoadAccessTokenIR("public/file_ir.json")

	service := &MyIDService{
		ClientID:         os.Getenv("MyID_CLIENT_ID"),
		ClientUsername:   os.Getenv("MyID_USERNAME"),
		ClientPassword:   os.Getenv("MyID_PASSWORD"),
		AccessTokenURL:   os.Getenv("MyID_ACCESS_TOKEN_URL"),
		JobURL:           os.Getenv("MyID_JOB_ID_URL"),
		RefreshTokenURL:  os.Getenv("MyID_REFRESH_TOKEN_URL"),
		ProcessingURL:    os.Getenv("MyID_PROCESSING_RESPONSE"),
		FileStorage:      utils.GetEnv("FILESYSTEM_DISK", "public"),
		ClientIDIR:       os.Getenv("MyID_IR_CLIENT_ID"),
		ClientUsernameIR: os.Getenv("MyID_IR_USERNAME"),
		ClientPasswordIR: os.Getenv("MyID_IR_PASSWORD"),
		ComparePhotoURL:  os.Getenv("COMPARE_PHOTO_URL"),
		Bearer:           "Bearer ",
		accessToken:      utils.AccessToken,
		accessTokenIR:    utils.AccessTokenIR,
		db:               db,
		clientRepo:       repository.NewClientRepo(db),
		documentService:  NewDocumentService(db),     // ✅ shu yerda yaratamiz
		contractService:  NewMyIDContractService(db), // ✅ shu yerda yaratamiz
		myIdLogRepo:      repository.NewMyIDLogRepo(db),
		httpClient:       &http.Client{Timeout: 15 * time.Second},
		processedRespService: *utils.NewProcessedResponseService(
			os.Getenv("MYID_PROCESSING_URL"),
			"Bearer ",
			os.Getenv("MYID_ACCESS_TOKEN"),
			os.Getenv("MYID_ACCESS_TOKEN_IR"),
		),
		integrationService: &IntegrationService{DB: db},
	}
	log.Println("MyIDService initialized: access tokens loaded")
	// Initialize messages map
	service.Messages = utils.GetMessages()
	log.Println("MyIDService: Messages map initialized")
	return service
}

// GetMessage returns a MyID message for a result code
// call this function example utils.GetMessage(code)

// GetMyIDMessage returns default MyID message
//call this function  utils.GetMyIdMessage()
// Example: Get AccessTokenIR from utils

func (s *MyIDService) GetAccessToken() (string, error) {
	token, err := utils.LoadAccessToken("public/file.json")
	if err != nil {
		return "", err
	}
	return token, nil
}

// Example: Get AccessToken from utils
func (s *MyIDService) GetAccessTokenIR() (string, error) {
	token, err := utils.LoadAccessTokenIR("public/file_ir.json")
	if err != nil {
		return "", err
	}
	return token, nil
}
func (s *MyIDService) AccessToken() (*response_dto.AccessTokenResponse, error) {
	data := map[string]string{
		"grant_type": "password",
		"username":   s.ClientUsername,
		"password":   s.ClientPassword,
		"client_id":  s.ClientID,
	}

	// Encode request body
	buf := new(bytes.Buffer)
	if err := json.NewEncoder(buf).Encode(data); err != nil {
		return nil, fmt.Errorf("failed to encode request body: %w", err)
	}

	if s.AccessTokenURL == "" {
		return nil, fmt.Errorf("AccessTokenURL is empty")
	}

	// POST so‘rov
	resp, err := http.Post(s.AccessTokenURL, "application/json", buf)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Parse JSON
	var tokenResp response_dto.AccessTokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	// Set expire time +1 hour
	tokenResp.ExpireTime = time.Now().Add(time.Hour).Format("2006-01-02 15:04:05")

	// Papka mavjudligini tekshirish va yaratish
	fileDir := "public"
	if _, err := os.Stat(fileDir); os.IsNotExist(err) {
		if err := os.MkdirAll(fileDir, os.ModePerm); err != nil {
			return nil, fmt.Errorf("failed to create directory %s: %w", fileDir, err)
		}
	}

	// Faylga yozish
	filePath := fileDir + "/file.json"
	file, err := os.Create(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(tokenResp); err != nil {
		return nil, fmt.Errorf("failed to write JSON to file: %w", err)
	}

	log.Println("Access token yaratildi va file.json ga saqlandi")
	return &tokenResp, nil
}

// GetClientTrueData fetches and validates client data from MyID
func (s *MyIDService) GetClientTrueData(c *gin.Context, req *requests_dto.MyIdRequest) (map[string]interface{}, error) {
	// ✅ 1. Get authenticated user (you can wrap in utils)
	user, err := utils.GetAuthUser(c)
	if err != nil {
		return nil, err
	}

	enabled, err := s.integrationService.CheckOrganizationMyID(
		c.Request.Context(),
		uint32(*user.OrganizationID),
	)
	if err != nil {
		return nil, err
	}
	if !enabled {
		return nil, fmt.Errorf("MyID integration disabled for this organization")
	}

	// ✅ 2. Fetch main client
	mainClient, err := s.clientRepo.GetActiveClientByID(int(*req.ClientID))
	if err != nil {
		return nil, fmt.Errorf("client not found: %w", err)
	}

	// ✅ 3. Handle client image
	clientImage, _ := s.clientRepo.GetClientImage(int(mainClient.ID))
	if clientImage != nil {
		fileUrl := utils.BuildFileURL(clientImage.ClientImageURL)
		if utils.ImageExists(fileUrl) {
			result, err := utils.CompareFrontPhoto(fileUrl, *req.Front)
			if err != nil {
				return nil, fmt.Errorf("compare photo failed: %w", err)
			}
			if result.Recognition && result.Liveness {
				// ✅ Verified - proceed with storing contract, uploading new image, etc.
				// Delete old image
				utils.DeleteClientOldImage(fileUrl)
				// Upload new image
				filename, err := utils.UploadFile(*req.Front, int(mainClient.ID), utils.StorageDir(), utils.ClientImagesFolder())
				if err != nil {
					return nil, err
				}
				// Update DB
				if err := s.clientRepo.UpdateClientImageURL(int(mainClient.ID), filename); err != nil {
					return nil, err
				}
			} else {
				return nil, fmt.Errorf("face recognition or liveness failed")

			}
		}

		// ✅ 4. Prepare MyID job request
		birthDate := req.BirthDate
		threshold := utils.CheckThresholdResult(birthDate)
		statusIR := utils.DetermineRequestIR(req)
		token := s.accessToken
		clientID := s.ClientID
		if statusIR {
			token = s.accessTokenIR
			clientID = s.ClientIDIR
		}

		jobPayload := map[string]interface{}{
			"pass_data":         req.PassData,
			"birth_date":        birthDate,
			"photo_from_camera": map[string]string{"front": *req.Front, "focus": *req.Focus},
			"agreed_on_terms":   true,
			"client_id":         clientID,
			"device":            "string",
			"threshold":         threshold,
			"external_id":       utils.GenerateUUID(),
		}

		respBody, err := utils.PostJSON(s.httpClient, s.JobURL, token, jobPayload)
		if err != nil {
			return nil, err
		}

		jobID := respBody["job_id"].(string)

		// ✅ 5. Process MyID response (transaction)
		var processedResp map[string]interface{}

		err = s.db.Transaction(func(tx *gorm.DB) error {
			var err error
			var clientIDStr string
			if req.ClientID != nil {
				clientIDStr = strconv.FormatUint(uint64(*req.ClientID), 10)
			} else {
				clientIDStr = "" // yoki error qaytarishingiz mumkin
			}
			processedResp, err = s.processedRespService.GetProcessedResponse(
				jobID,
				statusIR,
				clientIDStr,
				req.PassData,
				strconv.FormatUint(uint64(user.ID), 10),
			)
			if err != nil {
				return err
			}

			profile := processedResp["profile"].(map[string]interface{})
			docData := profile["doc_data"].(map[string]interface{})

			if err := s.documentService.UpdateOrCreateMainClientDocs(int(*req.ClientID), docData); err != nil {
				return err
			}

			if err := s.contractService.StoreMyIDContract(
				int(req.ContractID), // int
				req.ClientID,        // *uint
				int(user.ID),        // int (foydalanuvchi ID)
				req.Client,          // bool (client yoki guarantor ekanini aniqlash)
			); err != nil {
				return err
			}

			return nil
		})

		if err != nil {
			return nil, err
		}

		return map[string]interface{}{
			"message": "Mijoz tasdiqlandi",
			"data":    processedResp,
		}, nil
	}
	return nil, fmt.Errorf("client image not found or invalid")
}
