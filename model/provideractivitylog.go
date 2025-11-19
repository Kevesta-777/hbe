package model

import "time"

const (
	ProviderActivityType_HotelDetailsRequest    int = 1
	ProviderActivityType_HotelDetailsResponse   int = 2
	ProviderActivityType_BookingDetailsRequest  int = 3
	ProviderActivityType_BookingDetailsResponse int = 4
)

const (
	ProviderLogTypeName_HotelDetailsRequest    string = "Hotel Page Request"
	ProviderLogTypeName_HotelDetailsResponse   string = "Hotel Page Response"
	ProviderLogTypeName_BookingDetailsRequest  string = "Booking Page Request"
	ProviderLogTypeName_BookingDetailsResponse string = "Booking Page Response"
)

type ProviderActivityLogPayload struct {
	ActionTypeId int
	ActionId     string
	ProfileId    int
	AgencyId     int
	UserId       int
	ProviderId   int
	AcquiredAt   time.Time
	LogData      string
}
