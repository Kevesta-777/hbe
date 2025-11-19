package model

type AttractionCustomerInfoUpdateResponse struct {
	ReturnCode int `json:"returnCode"` // 1 - success
}

type AttractionCustomerInfoUpdateRequest struct {
	BookingId int           `json:"bookingId"`
	Email     string        `json:"email"`
	Phone     string        `json:"phone"`
	Paxes     []*PaxRequest `json:"paxes"`
	Answers   []*Answer     `json:"answers"`
}

type Answer struct {
	Answer   string `json:"answer"`
	Question string `json:"question"`
	Code     string `json:"code"`
}
