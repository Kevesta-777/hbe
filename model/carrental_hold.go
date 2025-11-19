package model

type CarRentalHoldRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	PayLater bool `json:"payLater"`

	BookingRequest *CarRentalBookingRequest `json:"bookingRequest"`
}
