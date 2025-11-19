package model

type PaymentMethodRequest struct {

	AgencyId int `json:"agencyId"`
	UserId int `json:"userId"`
}


type PaymentMethodResponse struct {

	PaymentOptions []string `json:"paymentOptions"`
}
