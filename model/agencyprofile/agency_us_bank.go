package agencyprofile

import "roomres/repository"

/*
type AgencyBank struct {
	PaymentMethod string `json:"payment_method,omitempty"`
	Country       string `json:"country,omitempty"`
	Name          string `json:"name,omitempty"`
	Swift         string `json:"swift,omitempty"`
	AccountNo     string `json:"account_no,omitempty"`
	Address       string `json:"address,omitempty"`
	Suburb        string `json:"suburb,omitempty"`
	State         string `json:"state,omitempty"`
	Postcode      string `json:"postcode,omitempty"`
}
*/

type AgencyBankGetRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`
}

type AgencyBankGetResponse struct {
	repository.Bank
}

type AgencyBankUpdateRequest struct {
	repository.Bank

	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`
}

type AgencyBankUpdateResponse struct {
}
