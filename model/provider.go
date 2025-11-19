package model

type UpdateProviderStatusRequest struct {
	ProviderId   int    `json:"provider_id"`
	CountryCode  string `json:"country_code"`
	EnableStatus int    `json:"enable_status"`
}
