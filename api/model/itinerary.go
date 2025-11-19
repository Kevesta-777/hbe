package model

import "time"

type Itinerary struct {
	Id     int       `json:"id"`
	Code   string    `json:"code" gorm:"column:code"`
	HoldAt time.Time `json:"holdAt" gorm:"column:hold_at"`
}

type HoldDateInfo struct {
	AgencyID    int    `json:"agencyId"`
	ItineraryID int    `json:"itineraryId"`
	HoldDate    string `json:"holdDate"`
}

func (Itinerary) TableName() string {
	return "itinerary"
}
