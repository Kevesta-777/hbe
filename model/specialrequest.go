package model

type SaveSpecialRequest struct {
	BookingId int `json:"bookingId"`
	AgencyId  int `json:"agencyId"`

	SpecialRequest string `json:"specialRequest"`
}

type SaveSpecialRequestWithOption struct {
	BookingId      int    `json:"bookingId"`
	AgencyId       int    `json:"agencyId"`
	Type           int    `json:"type"`
	SpecialRequest string `json:"specialRequest"`
}

type SpecialRequestResponse struct {
	Status       string `json:"Status"`
	ErrorMessage string `json:"ErrorMessage"`
}
