package model

import "time"

type BookingHeld struct {
	Id            int
	BookingRef    string    `json:"column:bookingRef"`
	PaymentRef    string    `json:"column:paymentRef"`
	Status        int       `json:"column:status"`
	RoomType      string    `json:"column:roomType"`
	CheckIn       time.Time `json:"column:checkIn"`
	CheckOut      time.Time `json:"column:checkOut"`
	CustomerName  string    `json:"column:customername"`
	Total         float32   `json:"column:total"`
	ProductTypeId int       `json:"column:producttypeId"`

	ItineraryCode                  string    `json:"column:itineraryCode"`
	UserName                       string    `json:"column:username"`
	HotelName                      string    `json:"column:hotelname"`
	HoldAt                         time.Time `json:"column:holdat"`
	AgencyName                     string    `json:"column:agencyname"`
	ProviderName                   string    `json:"column:providername"`
	ItineraryCancellactionDeadline time.Time `json:"column:itineraryCancellationDeadline"`
}
