package response_dto

type MyIdProfile struct {
	CommonData map[string]interface{} `json:"common_data"`
	DocData    map[string]interface{} `json:"doc_data"`
	Address    map[string]interface{} `json:"address"`
	Contacts   map[string]interface{} `json:"contacts"`
}

type ProcessedResponse struct {
	ResponseID      string      `json:"response_id"`
	ComparisonValue float64     `json:"comparison_value"`
	ResultNote      string      `json:"result_note"`
	ResultCode      int         `json:"result_code"`
	Profile         MyIdProfile `json:"profile"`
}
