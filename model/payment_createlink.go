package model

type PaymentLinkRequest struct {
	Name        string `json:"name"`
	Amount      int    `json:"amount"`
	Currency    string `json:"currency"`
	Logo        string `json:"logo"`
	Description string `json:"description"`
}

type PaymentLinkResponse struct {
	Url string `json:"url"`
}

type ProductResponse struct {
	Id string `json:"id"`
}

type PriceResponse struct {
	Id string `json:"id"`
}
