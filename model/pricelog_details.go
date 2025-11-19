package model

import "time"

type PriceLogDetails struct {
	ProfileId     int                          `json:"pId"`
	AgencyId      int                          `json:"aId"`
	UserId        int                          `json:"uId"`
	RequestTypeId int                          `json:"rId"`
	RequestedAt   time.Time                    `json:"rAt"`
	CheckIn       string                       `json:"cIn"`
	Los           int                          `json:"los"`
	SortOrder     int                          `json:"so,omitempty"`
	DestinationId int                          `json:"d,omitempty"`
	SingleHotelId int                          `json:"sh,omitempty"`
	HotelFilterId int                          `json:"hf,omitempty"`
	HotelPrices   []*PriceLogDetailsHotelPrice `json:"p"`
}

type PriceLogDetailsHotelPrice struct {
	HotelId   int `json:"h"`
	SortIndex int `json:"si,omitempty"`

	ProviderRates []*ProviderRate `json:"p"`
}

type ProviderRate struct {
	ProviderId     int     `json:"p"`
	ProviderTotal  float32 `json:"pt"`
	UserTotal      float32 `json:"ut,omitempty"`
	UserCommission float32 `json:"uc,omitempty"`

	ProviderRoomRates []*ProviderRoomRate `json:"rr,omitempty"`
}

type ProviderRoomRate struct {
	RoomName       string  `json:"n,omitempty"`
	ProviderTotal  float32 `json:"pt"`
	UserTotal      float32 `json:"ut,omitempty"`
	UserCommission float32 `json:"uc,omitempty"`
	BoardType      string  `json:"bt,omitempty"`
	Breakfast      bool    `json:"b,omitempty"`
	NonRefundable  bool    `json:"nr,omitempty"`
}
