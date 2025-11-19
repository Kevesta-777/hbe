package model

import (
	"roomres/hbemodels/models"
)

type ProviderHotelDetails struct {

	Hotel *models.Hotel
	Rooms []*HotelRoom
	HbeRoomTypes []*models.RoomType
}
