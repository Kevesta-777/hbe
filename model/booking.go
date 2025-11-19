package model

import "time"

type BookingScopeRequest struct {
	BookingIds []int `json:"bookingIds"`
}

type BookingScopeResponse struct {
	BookingIds []int `json:"bookingIds"`
}

type SingleBookingScopeRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	BookingId int `json:"bookingId"`
}

type BookingCouponRequest struct {
	BookingId int `json:"bookingId"`
}
type BookingAgentRequest struct {
	RequestType    int       `json:"requestType"`
	RequestMessage string    `json:"requestMessage"`
	RequestAt      time.Time `json:"requestAt"`
}
