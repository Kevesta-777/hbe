package model

import (
	"roomres/hbemodels/models"
	"time"
)

type BaseRequest struct {
	SessionId string `json:"sessionId"`
	IpAddress string `json:"ipAddress"`
	UserAgent string `json:"userAgent"`
}

type SearchRequest struct {
	BaseRequest

	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	AutocompleteId     int  `json:"autocompleteId"`
	HotelFilterId      int  `json:"hotelFilterId"`
	RecommendationOnly bool `json:"recommendationOnly"`

	Packaging bool `json:"packaging"`

	CheckIn     string    `json:"checkIn"`
	CheckInTime time.Time `json:"-"`

	CheckOut     string    `json:"checkOut"`
	CheckOutTime time.Time `json:"-"`

	RequestedRooms []*models.RoomRequest `json:"rooms"`

	MaxPrice    float32   `json:"maxPrice"`
	MinPrice    float32   `json:"minPrice"`
	StarRatings []float32 `json:"starRatings"`

	SortType string `json:"sortType"`

	PageIndex int `json:"pageIndex"`
	PageSize  int `json:"pageSize"`

	Eancsid string `json:"eancsid"`

	Filter *models.HotelSearchRequestFilter `json:"filter"`

	Destination string `json:"destination"`

	PriceCategories *models.PriceCategories `json:"priceCategories"`
}
