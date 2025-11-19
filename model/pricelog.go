package model

import "time"

const (
	PricelogPayloadTypeId_SearchRaw        int = 1
	PricelogPayloadTypeId_SearchCache      int = 2
	PricelogPayloadTypeId_HotelMain        int = 3
	PricelogPayloadTypeId_HotelAdditionals int = 4
	PricelogPayloadTypeId_BookingPage        int = 5
)

type PricelogPayload struct {
	ActionTypeId      int
	ActionId          string
	ProfileId         int
	RequestedAt       time.Time
	RequestValue      interface{}
	ResponseValue     interface{}
	ResponseValueData interface{}
}
