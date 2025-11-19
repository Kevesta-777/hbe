package model

import (
	"roomres/hbemodels/models"
)

type HotelPayBookingRequest struct {
	AgencyId   int `json:"agencyId"`
	UserId     int `json:"userId"`
	ProviderId int `json:"providerId"`

	HotelId int `json:"hotelId"`

	CheckIn string `json:"checkIn"`

	CheckOut string `json:"checkOut"`

	RequestedRooms []*models.RoomRequest `json:"rooms"`

	RoomId       string `json:"roomId"`
	RoomRateCode string `json:"roomRateCode"`
}

type HotelPayBookingResponse struct {
	BookingId int `json:"id"`
}
