package model

import "time"

type SendEmailofHCNRequest struct {
	BookingId    int       `json:"bookingId"`
	UserId       int       `json:"userId"`
	Hcn          string    `json:"hcn"`
	CheckIn      time.Time `json:"checkIn"`
	CheckOut     time.Time `json:"checkOut"`
	CustomerName string    `json:"customerName"`
	UserName     string    `json:"userName"`
	HotelName    string    `json:"hotelName"`
}
