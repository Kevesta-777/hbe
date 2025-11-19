package model

type BookingCancelRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	BookingId   int `json:"bookingId"`
}

type BookingCancelResponse struct {

	Success int `json:"success"`
}

