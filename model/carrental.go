package model

import "roomres/model/carrental"

type CarRentalLocationSearchRequest struct {
	Query string `json:"query"`
}

type CarRentalGetLocationRequest struct {
	Id int `json:"id"`
}

type GetCarRentalBookingRequest struct {
	BookingId string
}

type CarRentalSearchRequest struct {
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`

	FromGeo string `json:"fromGeo"`
	ToGeo   string `json:"toGeo"`

	DriverAge     int    `json:"driverAge"`
	DriverCountry string `json:"driverCountry"`

	FromLocationCode string
	ToLocationCode   string
	VehicleClassSize int
	VendorPrefCode   string
}

type CarRentalRateSearchRequest struct {
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`

	FromGeo string `json:"fromGeo"`
	ToGeo   string `json:"toGeo"`

	DriverAge     int    `json:"driverAge"`
	DriverCountry string `json:"driverCountry"`

	FromLocationCode string
	ToLocationCode   string

	VendorCarType string
	VendorRateID  string

	VehicleClassSize int
	VendorPrefCode   string
	ExcessHash       string
}

type CarRentalSearchRequestWithContext struct {
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`

	FromCode        string `json:"fromCode"`
	FromCodeContext string `json:"fromCodeContext"`
	ToCode          string `json:"toCode"`
	ToCodeContext   string `json:"toCodeContext"`

	DriverAge     int    `json:"driverAge"`
	DriverCountry string `json:"driverCountry"`
}
type CarRentalRateRuleRequest struct {
	IdContext string `json:"idContext"`
}

type CarRentalSearchResponse struct {
	Result *CarRentalSearchResult `json:"result"`
	Error  interface{}            `json:"errors"`
}

type CarRentalRateRuleResponse struct {
	Result *CarRentalRateRuleResult `json:"result"`
	Error  interface{}              `json:"errors"`
}

type CarRentalSearchResult struct {
	Quantity  int
	VehAvails []*carrental.VehAvail
}
type CarRentalRateRuleResult struct {
	Result *carrental.VehRateRuleRS
}

type CarRentalDetailRequest struct {
	From string `json:"from"`
	To   string `json:"to"`

	ActivityCode string        `json:"activityCode"`
	ModalityCode string        `json:"modalityCode"`
	Paxes        []*PaxRequest `json:"paxes"`
}

type CarRentalDetailResponse struct {
	Error interface{} `json:"errors"`
}

type CarRentalBookingRequest struct {
	AgencyId         int    `json:"agencyId"`
	UserId           int    `json:"userId"`
	BookingGroupCode string `json:"bookingGroupCode"`
	ItineraryId      int    `json:"itineraryId"`
	ItineraryCode    string `json:"itineraryCode"`
	IdContext        string `json:"idContext"`
	DriverAge        int    `json:"driverAge"`
	DriverCountry    string `json:"driverCountry"`
	FromLocationGeo  string `json:"fromLocationGeo"`
	ToLocationGeo    string `json:"toLocationGeo"`
	From             string `json:"from"`
	To               string `json:"to"`
	VechicleCode     string `json:"vechicleCode"`

	Firstname         string              `json:"firstname"`
	Lastname          string              `json:"lastname"`
	Email             string              `json:"email"`
	Phone             string              `json:"phone"`
	Birthdate         string              `json:"birthdate"`
	Street            string              `json:"street"`
	Address           string              `json:"address"`
	City              string              `json:"city"`
	PostalCode        string              `json:"postalCode"`
	StateCode         string              `json:"stateCode"`
	Country           string              `json:"country"`
	UseTemplate       bool                `json:"useTemplate"`
	HasAdditional     bool                `json:"hasAdditional"`
	Firstname2        string              `json:"firstname2"`
	Lastname2         string              `json:"lastname2"`
	Birthdate2        string              `json:"birthdate2"`
	SpecialEquipPrefs []*SpecialEquipPref `json:"SpecialEquipPrefs"`

	Currency          string  `json:"currency"`
	Total             float32 `json:"total"`
	GuestTotalPrice   float32 `json:"guestTotalPrice"`
	HotelExternalCode string  `json:"hotelExternalCode"`
}

type SpecialEquipPref struct {
	EquipType int    `json:"equipType"`
	Quantity  int    `json:"quantity"`
	Item      string `json:"item"`
}
