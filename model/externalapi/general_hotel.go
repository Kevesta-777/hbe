package model

import (
	"roomres/hbemodels/models"
	"time"
)

type Token struct {
	HotelId          string    `json:"hotel,omitempty"`
	RoomId           string    `json:"roomId,omitempty"`
	RoomRateCode     string    `json:"roomRateCode,omitempty"`
	ExternalRef      string    `json:"externalRef,omitempty"`
	BookingId        string    `json:"bookingId,omitempty"`
	ProviderId       int       `json:"providerId,omitempty"`
	StrategyGroupId  int       `json:"strategyGroupId,omitempty"`
	StrategyGroupIds string    `json:"strategyGroupIds,omitempty"`
	CheckIn          string    `json:"checkIn,omitempty"`
	CheckOut         string    `json:"checkOut,omitempty"`
	CheckInTime      time.Time `json:"-"`

	CheckOutTime   time.Time             `json:"-"`
	RequestedRooms []*models.RoomRequest `json:"rooms,omitempty"`
	Prebook        bool                  `json:"prebook,omitempty"`
}
