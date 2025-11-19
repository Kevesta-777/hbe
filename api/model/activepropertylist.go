package model

import (
	"roomres/model"
	"time"
)

type Activepropertylist struct {
	EANHotelId       int       `json:"eanHotelId" gorm:"column:EANHotelID"`
	SequenceNumber   int       `json:"sequenceNumber" gorm:"column:SequenceNumber"`
	Name             string    `json:"name" gorm:"column:Name"`
	Address1         string    `json:"address1" gorm:"column:Address1"`
	Address2         string    `json:"address2" gorm:"column:Address2"`
	City             string    `json:"city" gorm:"column:City"`
	StateProvince    string    `json:"stateProvince" gorm:"column:StateProvince"`
	Country          string    `json:"country" gorm:"column:Country"`
	PostalCode       string    `json:"postalCode" gorm:"column:PostalCode"`
	StarRating       float32   `json:"starRating" gorm:"column:StarRating"`
	Latitude         float64   `json:"latitude" gorm:"column:Latitude"`
	Longitude        float64   `json:"longitude" gorm:"column:Longitude"`
	AirportCode      string    `json:"airportCode" gorm:"column:AirportCode"`
	PropertyCategory string    `json:"propertyCategory" gorm:"column:PropertyCategory"`
	PropertyCurrency string    `json:"propertyCurrency" gorm:"column:PropertyCurrency"`
	Confidence       int       `json:"confidence" gorm:"column:Confidence"`
	SupplierType     string    `json:"supplierType" gorm:"column:SupplierType"`
	Location         string    `json:"location" gorm:"column:Location"`
	ChainCodeID      int       `json:"chainCodeID" gorm:"column:ChainCodeID"`
	RegionID         int       `json:"regionID" gorm:"column:RegionID"`
	HighRate         float32   `json:"highRate" gorm:"column:HighRate"`
	LowRate          float32   `json:"lowRate" gorm:"column:LowRate"`
	CheckInTime      string    `json:"checkInTime" gorm:"column:CheckInTime"`
	CheckOutTime     string    `json:"checkOutTime" gorm:"column:CheckOutTime"`
	TimeStamp        time.Time `json:"timestamp" gorm:"column:TimeStamp"`

	TripAdvisorInfo    *model.TripAdvisorInfo                 `json:"tripAdvisorInfo"`
	HotelStat          *model.HotelStat                       `json:"hotelStat"`
	DestinationInfo    *model.AutocompleteDestinationResponse `json:"destinationInfo"`
	HotelProviderStats []*model.HotelProviderStat             `json:"hotelProviderStats"`
}

type ActivepropertylistPage struct {
	Total               int                   `json:"total"`
	Offset              int                   `json:"offset"`
	PageSize            int                   `json:"pageSize"`
	Activepropertylists []*Activepropertylist `json:"activepropertylists"`
}

func (Activepropertylist) TableName() string {
	return "activepropertylist"
}
