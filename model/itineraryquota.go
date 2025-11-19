package model

import (
	"roomres/repository"
	"time"
)

type TransferBookingFlightInfo struct {
	PickupTime   string
	FlightTime   string
	FlightNumber string
	CruiseLabel  string
	CruiseTime   string
}

type TemplateBooking struct {
	ProductTypeId int

	Booking                  *CustomBooking
	TransferBooking          *repository.TransferBooking
	Transfer                 *repository.Transfer
	Attraction               *ActivityDetail
	AttractionBookingRequest *AttractionBookingRequest

	NonRefundable bool

	TransferInfo *TransferBookingFlightInfo
}

type ItineraryQuota struct {
	ItineraryId                  int
	UserId                       int
	AgencyId                     int
	FirstCheckIn                 string
	LastCheckOut                 string
	CustomerName                 string
	CustomerFirstName            string
	CustomerLastName             string
	CustomerEmail                string
	CustomerMobileNumber         string
	Total                        string
	ProfileCurrency              string
	ProfileCurrencySign          string
	ProviderInfo                 string
	NumberOfBooking              int
	Coupon                       string
	ShowEachPrice                bool
	ShowDetail                   bool
	ShowCancelPolicy             bool
	ShowTotalPrice               bool
	ShowAgentNotes               bool
	AgentNotes                   string
	HoldBooking                  bool
	AgencyLogo                   string
	ShowCustomerName             bool
	ShowAddName                  bool
	ShowAddDescription           bool
	NoShowItineraryDate          bool
	ShowFlightDetail             bool
	ShowContentForAnotherElement bool
	PackageName                  string
	PackageDescription           string
	PackageDescription2          string
	PackageDescription3          string
	DestinationImageUrl          string

	Adults   int
	Children int

	MarginPercentage         float32
	ShowFromPriceForTemplate bool
	ShowTemplateCustomize    bool
	ShowMap                  bool
	ShowIncludeIntro         bool
	ShowIncludeTerms         bool
	MutlipleHotelMode        bool
	IncludeIntro             string
	IncludeTerms             string
	ShowItineraryDateMode    int
	TemplateDateOption       int
	TemplateStartDate        string
	TemplateEndDate          string
	TemplateDates            []string
	FromPrice                string

	Flights         []*FlightInfo            `json:"flights"`
	AnotherElements []*AnotherElementBooking `json:"anotherElements"`

	Hotels      []*HotelInfoForCustomer
	Transfers   []*TransferInfoForCustomer
	Attractions []*AttractionInfoForCustomer
	CarRentals  []*CarRentalInfoForCustomer
	Multitours  []*MultitourInfoForCustomer
}

type HotelInfoForCustomer struct {
	BookingId             int
	HotelName             string
	HotelAddress          string
	HotelNotes            string
	HotelDescription      string
	Adults                int
	Children              int
	NoRooms               int
	Total                 float32
	TotalWithMargine      float32
	ProfileCurrency       string
	Country               string
	Address1              string
	Address2              string
	Lat                   float32
	Lon                   float32
	FullAddress           string
	City                  string
	CheckIn               string
	CheckOut              string
	CheckInDisplay        string
	CheckOutDisplay       string
	HotelImageUrl         string
	HotelImages           []string
	RoomType              string
	BoardType             string
	Breakfast             bool
	BreakfastDescription  string
	RoomNRF               bool
	CancelPolicies        string
	ProductTypeId         int
	NonRefundable         bool
	Rooms                 []*SimpleRoomInfo
	AdditionalDescription string
}

type SimpleRoomInfo struct {
	Adults    int
	Children  int
	BoardType string

	Guests []*RoomGuest
}

type TransferInfoForCustomer struct {
	BookingId          int
	ProductType        string
	Total              float32
	TotalWithMargine   float32
	Currency           string
	CancelPolicy       string
	FromName           string
	ToName             string
	PickupOneway       time.Time
	PickupTime         string
	ProductImage       string
	CheckIn            string
	CheckOut           string
	ProductTypeId      int
	NonRefundable      bool
	MaxPax             int
	TransferTime       int
	Luggage            int
	Firstname          string
	Lastname           string
	Email              string
	FlightNumber       string
	FlightTime         string
	CruiseLabel        string
	CruiseTime         string
	Terminal           string
	OriginAirport      string
	DestinationAirport string
	Lat                float32
	Lon                float32
}
type AttractionInfoForCustomer struct {
	BookingId        int
	Image            string
	Images           []string
	Name             string
	ModalityName     string
	Address          string
	From             string
	To               string
	DurationValue    string
	DurationMetric   string
	Summary          string
	Description      string
	CheckIn          string
	CheckOut         string
	CheckInDisplay   string
	CheckOutDisplay  string
	ProductTypeId    int
	Total            float32
	TotalWithMargine float32
	ProfileCurrency  string
	NonRefundable    bool
	Lat              float32
	Lon              float32

	Paxes []*PaxInfo
}

type CarRentalInfoForCustomer struct {
	BookingId        int
	VehicleName      string
	VehicleCode      string
	PickupTime       string
	DropoffTime      string
	FromLocation     string
	ToLocation       string
	Image            string
	SupplierImage    string
	ProductTypeId    int
	Total            float32
	TotalWithMargine float32
	Currency         string
	Passengers       int
	Doors            int
	Bags             int
	Automatic        string
	AirCondition     string
	CheckIn          string
	CheckOut         string
	CheckInDisplay   string
	CheckOutDisplay  string
}

type MultitourInfoForCustomer struct {
	BookingId          int
	ProductTypeId      int
	Total              float32
	TotalWithMargine   float32
	CheckIn            string
	CheckOut           string
	CheckInDisplay     string
	CheckOutDisplay    string
	Title              string
	Description        string
	Excerpt            string
	CancellationPolicy string
	MainImage          interface{}
	Images             interface{}
	AgendaItems        interface{}
	CustomFields       interface{}
	Vendor             string
	IncludedHtml       string
	ExcludedHtml       string
	RequirementsHtml   string
	AttentionHtml      string
	Location           string
	Country            string
	City               string
	Latitude           float32
	Longitude          float32
	SelectedRate       string
}
type PaxInfo struct {
	Firstname string
	Lastname  string
}

type SimpleItineraryQuota struct {
	Id            int    `json:"id"`
	ItineraryId   int    `json:"itineraryId"`
	AgencyId      int    `json:"agencyId"`
	AgencyName    string `json:"agencyName"`
	UserId        int    `json:"userId"`
	QuotaGuid     string `json:"quotaGuid"`
	CustomerViews int    `json:"customerViews"`
	CustomerLikes int    `json:"customerLikes"`
}
