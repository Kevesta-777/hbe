package model

import (
	"roomres/model/cloning"
)

type ItineraryCloneRequest struct {
	ItineraryId int               `json:"itineraryId"`
	Bookings    []*BookingContact `json:"bookings"`
	Transfers   []*BookingContact `json:"transfers"`
	Attractions []*BookingContact `json:"attractions"`
	CarRentals  []*BookingContact `json:"carrentals"`
	MultiTours  []*BookingContact `json:"multitours"`
}

type BookingContact struct {
	Id                int                        `json:"id"`
	Guests            []*ContactInfo             `json:"guests"`            //in case of transfer
	Rooms             []*RoomGuests              `json:"rooms"`             //in case of hotel
	AttractionToClone *cloning.AttractionToClone `json:"attractionToClone"` // in case of attraction
	CarRentalToClone  *cloning.CarRentalToClone  `json:"carRentalToClone"`
	MultiTourToClone  *cloning.MultiTourToClone  `json:"multiTourToClone"`
	FlightNumber      string                     `json:"flightNumber"`
	PickupTime        string                     `json:"pickupTime"`
	PickupOneway      string                     `json:"pickupOneway"`
	DepartureTime     string                     `json:"departureTime"`
}

type RoomGuests struct {
	Guests       []*ContactInfo `json:"guests"`
	MobileNumber string         `json:"mobileNumber"`

	BedTypeId2            string `json:"bedTypeId2,omitempty"`
	BedTypeId2Description string `json:"bedTypeId2Description,omitempty"`
}

type ContactInfo struct {
	FirstName            string `json:"firstName"`
	LastName             string `json:"lastName"`
	CountryCode          string `json:"countryCode"`
	Email                string `json:"email"`
	Title                string `json:"title"`
	MobileNumber         string `json:"mobileNumber"`
	Age                  int    `json:"age"`
	CountryResidenceCode string `json:"countryResidenceCode"`
}

type BookingClone struct {
	BookingId int `json:"id"`
	HotelId   int

	Status     int `json:"status"`
	ProviderId int

	RoomType string

	BookingDetails *HotelBookingDetails `json:"details"`

	Total         float32 `json:"total"`
	ProductTypeId int     `json:"productTypeId"`
}

type HotelBookingDetails struct {
	CancelPolicies             string         `json:"cancelPolicies"`
	CancellationDeadline       string         `json:"cancellationDeadline"`
	Breakfast                  bool           `json:"roomBreakfast"`
	HotelNotes                 string         `json:"hotelNotes"`
	Rooms                      []*BookingRoom `json:"rooms"`
	HotelName                  string         `json:"hotelName"`
	HotelAddress               string         `json:"hotelAddress"`
	Title                      string         `json:"title"`
	Firstname                  string         `json:"firstname"`
	Lastname                   string         `json:"lastname"`
	BookingEmail               string         `json:"bookingEmail"`
	RoomId                     string         `json:"roomId"`
	RoomRateCode               string         `json:"roomRateCode"`
	ActualRoomRateCode         string         `json:"actualRoomRateCode"`
	RoomNRF                    bool           `json:"roomNRF"`
	RoomPromo                  bool           `json:"roomPromo"`
	FreeCancellation           string         `json:"freeCancellation"`
	CancelReason               string         `json:"cancelReason"`
	PendingReason              string         `json:"pendingReason"`
	FailedReason               string         `json:"failedReason"`
	EanAffiliateConfirmationId string         `json:"eanAffiliateConfirmationId"`
	SpecialRequest             string         `json:"specialRequest"`
	BookingGroupCode           string         `json:"bookingGroupCode"`
	HotelExternalCode          string         `json:"hotelExternalCode"`
	GuestTotalPrice            float32        `json:"guestTotalPrice"`
	Balance                    *float32       `json:"balance,omitempty"`
	Notes                      string         `json:"notes"`
}
