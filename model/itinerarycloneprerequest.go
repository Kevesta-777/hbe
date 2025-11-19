package model

import (
	"time"
)

type RequestItineraryCloneStep1Open struct {
	ItineraryId int `json:"itineraryId"`
}

type ResponseItineraryCloneStep1Open struct {
	Adults       int                           `json:"adults"`
	Children     int                           `json:"children"`
	FirstCheckIn time.Time                     `json:"firstCheckIn"`
	Guests       []*RoomGuest                  `json:"guests"`      //for hotel booking
	Transfers    []*TransferCloneBookingInfo   `json:"transfers"`   //for transfer
	Attractions  []*AttractionCloneBookingInfo `json:"attractions"` //for attraction
	CarRentals   []*CarRentalCloneBookingInfo  `json:"carrentals"`  //for carrental
	MultiTours   []*MultiTourCloneBookingInfo  `json:"multitours"`  //for multitour
}

type RequestItineraryCloneStep1Confirm struct {
	OldItineraryId int                           `json:"oldItineraryId"`
	FirstCheckIn   string                        `json:"firstCheckIn"`
	AdultGuests    []*RoomGuest                  `json:"adults"`
	ChildGuests    []*RoomGuest                  `json:"children"`
	Transfers      []*TransferCloneBookingInfo   `json:"transfers"`
	Attractions    []*AttractionCloneBookingInfo `json:"attractions"`
	CarRentals     []*CarRentalCloneBookingInfo  `json:"carrentals"`
	MultiTours     []*MultiTourCloneBookingInfo  `json:"multitours"`
}
type ResponseItineraryCloneStep1Confirm struct {
	ItineraryId                      int                               `json:"itineraryId"`
	CloneBooking                     *CloneBookingWithSummary          `json:"cloneBooking"`
	Available                        bool                              `json:"available"`
	ItineraryCloneUnavailableSummary *ItineraryCloneUnavailableSummary `json:"itineraryCloneUnavailableSummary,omitempty"`
}
type RequestItineraryCloneStep2Open struct {
	ItineraryId int `json:"itineraryId"`
	BookingId   int `json:"bookingId"`
	ProductType int `json:"productType"`
}
type ResponseItineraryCloneStep2Open struct {
	ItineraryId  int                      `json:"itineraryId"`
	BookingId    int                      `json:"bookingId"`
	ProductType  int                      `json:"productType"`
	Itinerary    interface{}              `json:"itinerary"`
	Booking      interface{}              `json:"booking"`
	Success      bool                     `json:"success"`
	HotelDetail  *HotelDetailResponse     `json:"hotelDetail"`
	CloneBooking *CloneBookingWithSummary `json:"cloneBooking"`
}

type RequestItineraryCloneStep2Confirm struct {
	ItineraryId        int    `json:"itineraryId"`
	BookingId          int    `json:"bookingId"`
	DefaultChanged     bool   `json:"defaultChanged"`
	SelectedRoomId     string `json:"selectedRoomId"`
	SelectedRoomCode   string `json:"selectedRoomCode"`
	SelectedProviderId int    `json:"selectedProviderId"`
}

type ResponseItineraryCloneStep2Confirm struct {
	ItineraryId   int  `json:"itineraryId"`
	NextBookingId int  `json:"nextBookingId"`
	ProductType   int  `json:"productType"`
	Finished      bool `json:"finished"`
}

type RequestItineraryUnavailableInformation struct {
	ItineraryId int `json:"itineraryId"`
}

type ItineraryCloneUnavailableSummary struct {
	OldItineraryCode string                     `json:"oldItineraryCode"`
	FirstCheckIn     string                     `json:"firstCheckIn"`
	CloneBookings    []*CloneBookingWithSummary `json:"cloneBookings"`
}

type CloneBookingWithSummary struct {
	BookingId     int       `json:"bookingId"`
	ProductTypeId int       `json:"productType"`
	Success       bool      `json:"success"`
	CheckIn       time.Time `json:"-"`
	CheckOut      time.Time `json:"-"`
	CloneSummary  string    `json:"cloneSummary"`
}

type CloneBooking struct {
	BookingId           int       `json:"bookingId"`
	ProductTypeId       int       `json:"productType"`
	Success             bool      `json:"success"`
	SupplierPriceChange bool      `json:"supplierPriceChange"`
	CheckIn             time.Time `json:"-"`
	CheckOut            time.Time `json:"-"`
	// BookingDetail       interface{} `json:"detail"`
}

type RoomGuest struct {
	FirstName          string `json:"firstName"`
	LastName           string `json:"lastName"`
	ResidencyCountry   string `json:"country_residence_code"`
	NationalityCountry string `json:"country_nationality_code"`

	Type string `json:"type"`
	Age  int    `json:"age"`

	Title string `json:"title"`

	Email        string `json:"email"`
	MobileNumber string `json:"mobileNumber"`
}

type ItineraryClonePreRequest struct {
	ItineraryId         int                 `json:"itineraryId"`
	CustomerForAdults   []*CustomerForAdult `json:"adults"`
	CustomerForChildren []*CustomerForChild `json:"children"`
	FirstCheckIn        string              `json:"firstCheckIn"`
}

type CustomerForAdult struct {
	Title        string `json:"title"`
	FirstName    string `json:"firstName"`
	LastName     string `json:"lastName"`
	Email        string `json:"email"`
	MobileNumber string `json:"mobileNumber"`
}
type CustomerForChild struct {
	Title     string `json:"title"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Age       string `json:"age"`
}
