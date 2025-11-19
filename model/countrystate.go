package model

type CountryState struct {
	Id          int    `json:"id,omitempty"`
	CountryCode string `json:"countryCode"`
	StateCode   string `json:"stateCode"`
	StateName   string `json:"stateName"`
}
