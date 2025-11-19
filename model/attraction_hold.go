package model

type AttractionHoldRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	PayLater bool `json:"payLater"`

	BookingRequest *AttractionBookingRequest `json:"bookingRequest"`
}
