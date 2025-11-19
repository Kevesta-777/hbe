package model

import (
	"roomres/hbemodels/models"
	"time"
)

type SearchForAvailabilityHotelRequest struct {
	AgencyId       int                   `json:"agencyId"`
	UserId         int                   `json:"userId"`
	ProviderId     int                   `json:"providerId"`
	HotelFilterId  int                   `json:"hotelFilterId"`
	CheckIn        string                `json:"checkIn"`
	CheckInTime    time.Time             `json:"-"`
	CheckOut       string                `json:"checkOut"`
	CheckOutTime   time.Time             `json:"-"`
	RequestedRooms []*models.RoomRequest `json:"rooms"`
	RoomRateCode   string                `json:"roomRateCode"`
	ActionId       string                `json:"actid"`
}
type CreditCardInfo struct {
	CardType       string `json:"CardType"`
	Number         string `json:"Number"`
	Last4          string `json:"last4"`
	ExpiryDate     string `json:"ExpiryDate"`
	Cvc            string `json:"Cvc"`
	HolderName     string `json:"HolderName"`
	CountryOfIssue string `json:"CountryOfIssue"`
	IssuingBank    string `json:"IssuingBank"`
}

type BookingHotel struct {
	HotelId string `json:"HotelId"`

	Rooms []*ReBookingRoom `json:"Rooms"`
}

type ReBookingRoom struct {
	Ref       string `json:"Ref"`
	BedTypeId string `json:"bedTypeId"`

	Count          int    `json:"Count"`
	Adults         int    `json:"Adults"`
	Children       int    `json:"Children"`
	Cots           int    `json:"Cots"`
	SpecialRequest string `json:"SpecialRequest"`

	Guests []*ReGuest `json:"Guests"`
}

type ReGuest struct {
	Primary              bool   `json:"Primary"`
	Title                string `json:"Title"`
	FirstName            string `json:"FirstName"`
	LastName             string `json:"LastName"`
	Email                string `json:"Email,omitempty"`
	Phone                string `json:"Phone,omitempty"`
	Address              string `json:"Address,omitempty"`
	CountryOfPassport    string `json:"CountryOfPassport"`
	CountryOfNationality string `json:"CountryOfNationality"`
	Gender               int    `json:"Gender"`
	IsAdult              bool   `json:"IsAdult"`
	Age                  int    `json:"Age"`

	CountryOfResidencyInternalCode   string `json:"-"`
	CountryOfNationalityInternalCode string `json:"-"`

	OriginalOrderIndex int `json:"-"`
}
type BaseReRequest struct {
	SessionId string `json:"SessionId"`
	IpAddress string `json:"IpAddress"`
	UserAgent string `json:"UserAgent"`

	AgencyId   int `json:"AgencyId"`
	UserId     int `json:"UserId"`
	ProviderId int `json:"ProviderId"`
}

type ReBookRequest struct {
	BaseReRequest

	InternalRef string        `json:"InternalRef"`
	CheckIn     string        `json:"CheckIn"`
	CheckOut    string        `json:"CheckOut"`
	Total       float32       `json:"Total"`
	Hotel       *BookingHotel `json:"Hotel"`

	CancellationDeadline string `json:"CancellationDeadline"`

	IdAddress string `json:"IP"`
	//Customer       *Customer       `json:"Customer"`
	CreditCardInfo *CreditCardInfo `json:"CreditCardInfo"`

	StrategyGroupId int `json:"strategyGroupId"`
}
