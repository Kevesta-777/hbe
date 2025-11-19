package model

import (
	"roomres/repository"
	resource "roomres/resource/email"
	"time"
)

type RequestItineraryCustomerUrlStep1Open struct {
	ItineraryId int `json:"itineraryId"`
	UserId      int `json:"userId"`
	AgencyId    int `json:"agencyId"`
}

type ResponseItineraryCustomerUrlStep1Open struct {
	Itinerary          *ItineraryForCustomerUrl `json:"itinerary"`
	DestinationCity    string                   `json:"destinationCity"`
	DestinationCountry string                   `json:"destinationCountry"`
}

type RequestItineraryCustomerUrlStep1Confirm struct {
	ItineraryId                  int     `json:"itineraryId"`
	QuoteId                      int     `json:"quoteId"`
	UserId                       int     `json:"userId"`
	AgencyId                     int     `json:"agencyId"`
	NewTotal                     float32 `json:"newTotal"`
	FromPrice                    float32 `json:"fromPrice"`
	ShowEachPrice                bool    `json:"showEachPrice"`
	ShowDetail                   bool    `json:"showDetail"`
	ShowCancelPolicy             bool    `json:"showCancelPolicy"`
	ShowTotalPrice               bool    `json:"showTotalPrice"`
	ShowAgentNotes               bool    `json:"showAgentNotes"`
	ShowCustomerName             bool    `json:"showCustomerName"`
	ShowAddName                  bool    `json:"showAddName"`
	ShowAddDescription           bool    `json:"showAddDescription"`
	ShowItineraryDate            bool    `json:"showItineraryDate"`
	ShowFlightDetail             bool    `json:"showFlightDetail"`
	ShowContentForAnotherElement bool    `json:"showContentForAnotherElement"`
	PackageName                  string  `json:"packageName"`
	PackageDescription           string  `json:"packageDescription"`
	PackageDescription2          string  `json:"packageDescription2"`
	PackageDescription3          string  `json:"packageDescription3"`
	AgentNotes                   string  `json:"agentNotes"`
	HoldBooking                  bool    `json:"holdBooking"`
	AgencyLogo                   string  `json:"agencyLogo"`

	MarginPercentage         float32 `json:"marginPercentage"`
	ShowFromPriceForTemplate bool    `json:"showFromPriceForTemplate"`
	ShowTemplateCustomize    bool    `json:"showTemplateCustomize"`
	ShowMap                  bool    `json:"showMap"`
	ShowIncludeIntro         bool    `json:"showIncludeIntro"`
	MutlipleHotelMode        bool    `json:"mutlipleHotelMode"`
	ShowIncludeTerms         bool    `json:"showIncludeTerms"`
	IncludeIntro             string  `json:"includeIntro"`
	IncludeTerms             string  `json:"includeTerms"`

	ShowItineraryDateMode int      `json:"showItineraryDateMode"`
	TemplateDateOption    int      `json:"templateDateOption"`
	TemplateStartDate     string   `json:"templateStartDate"`
	TemplateEndDate       string   `json:"templateEndDate"`
	TemplateDates         []string `json:"templateDates"`

	NewPriceList    []*NewPriceInfo   `json:"newPrices"`
	Flights         []*FlightInfo     `json:"flights"`
	AnotherElements []*AnotherElement `json:"anotherElements"`
}

type ResponseItineraryCustomerUrlStep1Confirm struct {
	Id                        int                   `json:"id"`
	Guid                      string                `json:"guid"`
	AgencyName                string                `json:"agencyName"`
	SocialNetworkSettingValue *SocialNetworkSetting `json:"socialNetworkSetting"`
}

type SocialNetworkSetting struct {
	FacebookAppId        string `json:"facebookAppId"`
	FacebookInterPageUrl string `json:"facebookInterPageUrl"`
}

type RequestItineraryCustomerQuoteByGuid struct {
	Id string `json:"id"`
}

type RequestCustomerQuoteLike struct {
	Id            string `json:"id"`
	CustomerName  string `json:"customerName"`
	CustomerEmail string `json:"customerEmail"`
}

type RequestCustomizeQuote1 struct {
	Id           string `json:"id"`
	FirstCheckIn string `json:"firstCheckIn"`
}

type ResponseCustomizeQuote1 struct {
	Id             int    `json:"id"`
	Guid           string `json:"guid"`
	Adults         int    `json:"adults"`
	Children       int    `json:"chldren"`
	Available      bool   `json:"available"`
	UseAlternative int    `json:"useAlternative"`
}

type RequestCustomizeQuote2 struct {
	Id                   string       `json:"id"`
	IsMultiHotelMode     bool         `json:"isMultiHotelMode"`
	Guests               []*RoomGuest `json:"guests"`
	SelectedBookings     []int        `json:"selectedBookings"`
	MultipleBookingDates []string     `json:"multipleBookingDates"`
}

type ResponseCustomizeQuote2 struct {
	Id           int    `json:"id"`
	Guid         string `json:"guid"`
	CustomerName string `json:"customerName"`
}

type RequestCustomizeQuoteErrorReport struct {
	Id        string `json:"id"`
	UserName  string `json:"userName"`
	Email     string `json:"email"`
	StartDate string `json:"startDate"`
}

type ResponseCustomizeQuoteErrorReport struct {
	Success bool `json:"success"`
}
type RequestItineraryCustomerQuote struct {
	Id int `json:"id"`
}

type ResponseItineraryCustomerQuota struct {
	AgencyLogo      string `json:"agencyLogo"`
	CustomerLikes   int    `json:"customerLikes"`
	CustomerViews   int    `json:"customerViews"`
	AgencyName      string `json:"agencyName"`
	ItineraryStatus int    `json:"itineraryStatus"`
	CustomizeStep   int    `json:"customizeStep"`

	CustomerQuote *ItineraryQuota `json:"customerQuote"`
}

type ItineraryCustomerQuotaForPDF struct {
	AgencyLogo       string
	AgencyName       string
	User             *repository.User
	Profile          *repository.Profile
	AffiliateProfile *repository.AffiliateProfile
	ResourceHelper   *resource.ResourceHelper
	CustomerQuote    *ItineraryQuota
	AgencySettings   *repository.AgencySettings
	TemplateBookings []*CustomerTemplateBooking
}

type CustomerTemplateBooking struct {
	ProductTypeId  int
	CheckIn        string
	Booking        *HotelInfoForCustomer
	Transfer       *TransferInfoForCustomer
	Attraction     *AttractionInfoForCustomer
	CarRental      *CarRentalInfoForCustomer
	AnotherElement *AnotherElementBooking
	Flight         *FlightInfo
}

type ItineraryForCustomerUrl struct {
	Id int `json:"id"`

	UserId int `json:"userId"`

	Name       string   `json:"name"`
	Code       string   `json:"code"`
	AgencyLogo string   `json:"agencyLogo"`
	Logos      []string `json:"logos"`

	Status int `json:"status"`

	AllBookings []*SimpleGeneralBooking `json:"allBookings,omitempty"`
}

type SimpleGeneralBooking struct {
	BookingId     int       `json:"id"`
	ProductTypeId int       `json:"productTypeId"`
	ProviderId    int       `json:"providerId"`
	StartTime     time.Time `json:"startTime"`

	Total            float32 `json:"total"`
	CommissionPayout float32 `json:"commissionPayout"`

	Address        string  `json:"address"`
	Name           string  `json:"name"`
	Summary        string  `json:"summary"`
	CheckInDisplay string  `json:"checkInDisplay"`
	PickupOneway   string  `json:"pickupOneway"`
	Nights         int     `json:"nights"`
	Rating         float32 `json:"rating"`
	AttractionType string  `json:"attractionType"`
}

type FlightInfo struct {
	DateOfFlight    string  `json:"dateOfFlight"`
	CheckInDisplay  string  `json:"_"`
	TimeOfDeparture string  `json:"timeOfDeparture"`
	From            string  `json:"from"`
	To              string  `json:"to"`
	DateOfArrival   string  `json:"dateOfArrival"`
	TimeOfArrival   string  `json:"timeOfArrival"`
	FlightNumber    string  `json:"flightNumber"`
	ClassOfSeat     string  `json:"classOfSeat"`
	Price           float32 `json:"price,ommitempty"`
}

type AnotherElement struct {
	Title       string  `json:"title"`
	CheckIn     string  `json:"checkin"`
	Description string  `json:"description"`
	Picture     string  `json:"picture,ommitempty"`
	Price       float32 `json:"price,ommitempty"`
}

type AnotherElementBooking struct {
	Title          string
	CheckIn        string
	CheckInDisplay string
	Description    string
	Picture        string
	ProductTypeId  int
	Price          float32
}
