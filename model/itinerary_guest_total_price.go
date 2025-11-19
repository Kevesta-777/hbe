package model

type RequestItineraryUpdateGuestTotalPrice struct {
	AgencyId        int     `json:"agencyId"`
	UserId          int     `json:"userId"`
	ItineraryId     int     `json:"itineraryId"`
	BookingId       int     `json:"bookingId"`
	GuestTotalPrice float32 `json:"guestTotalPrice"`
}

type ResponseItineraryUpdateGuestTotalPrice struct {
	Updated         bool    `json:"updated"`
	GuestTotalPrice float32 `json:"guestTotalPrice"`
}
