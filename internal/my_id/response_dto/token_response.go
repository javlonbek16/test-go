package response_dto

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpireTime  string `json:"expire_time"`
}
