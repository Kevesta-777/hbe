package unicaapi

import (
	"time"
)

type VerifiedBookingFile struct {
	Filename         string             `json:"filename"`
	VerifiedBookings []*VerifiedBooking `json:"verifiedBooking"`
}

type VerifiedBooking struct {
	Id               int       `json:"id"`
	UnicaId          int       `json:"unicaId" csv:"UnicaId"`
	BookingRef       string    `json:"bookingRef" csv:"BookingReferenceId"`
	ProviderId       int       `json:"providerId" csv:"-"`
	ProviderHotelId  string    `json:"providerHotelId" csv:"ProviderHotelId"`
	CheckIn          time.Time `json:"checkIn" csv:"CheckInDate"`
	CheckOut         time.Time `json:"checkOut" csv:"CheckOutDate"`
	CheckInText      string    `json:"checkInText" csv:"-"`
	CheckOutText     string    `json:"checkOutText" csv:"-"`
	IsCorrectMapping bool      `json:"isCorrectMapping" csv:"IsCorrectMapping"`
	RrVerified       bool      `json:"rrVerified" csv:"-"`
	Comment          string    `json:"comment" csv:"Comment"`
	Status           int       `json:"status" csv:"-"`
	CreatedAt        time.Time `json:"createdAt" csv:"-"`
	ProviderName     string    `json:"providername" csv:"-"`
	BookingId        int       `json:"bookingId" csv:"-"`
}

type VerificationBookingSearch struct {
	Query      string      `json:"query"`
	Limit      int         `json:"limit"`
	Offset     int         `json:"offset"`
	FilterList *FilterList `json:"filterList"`
}

// FilterList struct
type FilterList struct {
	RrVerified bool `json:"rrVerified"`
}
type VerificationBookingPage struct {
	Total                   int                `json:"total"`
	Offset                  int                `json:"offset"`
	PageSize                int                `json:"pageSize"`
	VerificationBookingList []*VerifiedBooking `json:"verificationbookingList"`
}
