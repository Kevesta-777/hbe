package model

import (
	"time"
)

type ItineraryRange struct {
	Id             int                         `json:"id"`
	AgencyId       int                         `json:"agencyId"`
	UserId         int                         `json:"userId"`
	ItineraryId    int                         `json:"itineraryId"`
	RangeDays      int                         `json:"rangeDays"`
	StartDate      string                      `json:"startDate"`
	Availability   *ItineraryRangeAvailability `json:"availability,omitempty"`
	Frequency      int                         `json:"frequency"`
	Enabled        bool                        `json:"enabled"`
	BookingTypeMap map[int]int                 `json:"bookingTypeMap"`
}

type ItineraryRangeAvailability struct {
	StartDate string                                  `json:"start_date"`
	Range     map[int]*ItineraryRangeAvailabilityItem `json:"range"`
}

type ItineraryRangeAvailabilityItem struct {
	Availability int                            `json:"a"`
	Price        float32                        `json:"p"`
	Commission   float32                        `json:"c"`
	Bookings     map[int]*ItineraryRangeBooking `json:"b"`
}

type ItineraryRangeAvailabilityItemWithIndex struct {
	Index int
	Item  *ItineraryRangeAvailabilityItem
}

type ItineraryRangeBooking struct {
	BookingId    int     `json:"-"`
	Availability int     `json:"a"`
	Price        float32 `json:"p"`
	Commission   float32 `json:"c"`
	BookingType  int     `json:"type,omitempty"`
}

type RequestItineraryRangeCreate struct {
	ItineraryTemplateId int           `json:"itineraryTemplateId"`
	RangeContext        *RangeContext `json:"rangeContext"`
	StartDate           string        `json:"startDate"`
	AgencyId            int           `json:"agencyId"`
	UserId              int           `json:"userId"`
}

type RequestItineraryRangeRefresh struct {
	ItineraryRangeId int `json:"itineraryRangeId"`
	AgencyId         int `json:"agencyId"`
	UserId           int `json:"userId"`
}

type RangeContext struct {
	RangeDays int `json:"rangeDays"`
}

type RequestItineraryRangeAvailability struct {
	StartDate   time.Time
	AgencyId    int
	UserId      int
	ItineraryId int
	Index       int
}

type ItineraryRangeRequest struct {
	Id               int    `json:"id"`
	ItineraryRangeId int    `json:"itineraryRangeId"`
	StartDate        string `json:"startDate"`
	RangeDays        int    `json:"rangeDays"`
	Frequency        int    `json:"frequency"`
}
