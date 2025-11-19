package model

type StripePaymentRequest struct {
	Amount        float32 `json:"amount"`
	Currency      string  `json:"currency"`
	PaymentMethod string  `json:"paymentMethod"`
	CcId          int     `json:"ccId"`
	UserId        int     `json:"userId"`
	AgencyId      int     `json:"agencyId"`
	ItineraryId   int     `json:"itineraryId"`
	FirstName     string  `json:"firstName"`
	LastName      string  `json:"lastName"`
}

type StripePaymentRequestPublic struct {
	Amount        float32 `json:"amount"`
	Currency      string  `json:"currency"`
	PaymentMethod string  `json:"paymentMethod"`
	Uuid          string  `json:"uuid"`
}

type StripeCheckoutData struct {
	ClientSecret string      `json:"clientSecret"`
	Status       string      `json:"status"`
	NextAction   interface{} `json:"nextAction"`
}
