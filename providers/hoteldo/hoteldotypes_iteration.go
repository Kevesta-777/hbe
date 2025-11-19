package hoteldo

import (
	"encoding/xml"
)

type BookingInfoRequest struct {
	BookingId string
}

type ItineraryResponse struct {
	XMLName   xml.Name   `xml:"ItineraryResponse"`
	Itinerary *Itinerary `xml:"Itinerary"`
}

type Itinerary struct {
	ContactType      string          `xml:"ContactType,attr"`
	Count            int             `xml:"Count,attr"`
	IsOnline         bool            `xml:"IsOnline,attr"`
	PaymentDirect    bool            `xml:"PaymentDirect,attr"`
	PaymentsCount    int             `xml:"PaymentsCount,attr"`
	ReservationId    string          `xml:"ReservationId,attr"`
	SaleDate         string          `xml:"SaleDate,attr"`
	ServicesCount    int             `xml:"ServicesCount,attr"`
	AgencyReference  string          `xml:"AgencyReference,attr"`
	BookingReference string          `xml:"BookingReference,attr"`
	ChargeAmount     float32         `xml:"ChargeAmount"`
	Currency         *Currency       `xml:"Currency"`
	CurrencyCharge   *Currency       `xml:"CurrencyCharge"`
	Guest            *Guest          `xml:"Guest"`
	HotelService     []*HotelService `xml:"Services>HotelServices>Hotel"`
}

type Currency struct {
	Id   string `xml:"Id"`
	Name string `xml:"Name"`
	ISO  string `xml:"ISO"`
}

type Guest struct {
	Age      int    `xml:"Age,attr"`
	LastName string `xml:"LastName,attr"`
	Name     string `xml:"Name,attr"`
	Id       int    `xml:"Id,attr"`
}

type HotelService struct {
	IsPackage     bool          `xml:"IsPackage,attr"`
	ReservationId string        `xml:"ReservationId,attr"`
	SaleDate      string        `xml:"SaleDate,attr"`
	TotalNights   int           `xml:"TotalNights,attr"`
	Saler         *Saler        `xml:"Agents>Saler"`
	Booking       *Booking      `xml:"Booking"`
	Cancellation  *Cancellation `xml:"Cancellation"`
	ChargeAmount  float32       `xml:"ChargeAmount"`
	Confirmation  *Confirmation `xml:"Confirmation"`
	Guest         *Guest        `xml:"Guest"`
	Hotel         *HotelData    `xml:"Hotel"`
	Nights        []*Night      `xml:"Nights>Night"`
	Notes         *Notes        `xml:"Notes"`
	Paxes         *Paxes        `xml:"Paxes"`
}
type Paxes struct {
	Adults   int `xml:"Adults"`
	Children int `xml:"Children"`
	Infant   int `xml:"Infant"`
	Senior   int `xml:"Senior"`
}

type Saler struct {
	Id    string `xml:"Id,attr"`
	Name  string `xml:"Name,attr"`
	Email string `xml:"Email,attr"`
}

type Booking struct {
	Availability string `xml:"Availability,attr"`
	Book         string `xml:"Book,attr"`
	Effective    string `xml:"Effective,attr"`
	Payment      string `xml:"Payment,attr"`
	Process      string `xml:"Process,attr"`
}

type Cancellation struct {
	Id                string  `xml:"Id"`
	Name              string  `xml:"Name"`
	Description       string  `xml:"Description"`
	OtherReason       string  `xml:"OtherReason"`
	PenaltyNights     int     `xml:"PenaltyNights"`
	PenaltyStartDate  string  `xml:"PenaltyStartDate"`
	PolicyId          string  `xml:"PolicyId"`
	NoShowDateFrom    string  `xml:"NoShow>DateFrom"`
	NoShowAmount      float32 `xml:"NoShow>Amount"`
	Amount            float32 `xml:"Amount"`
	DesciptionPolicy  string  `xml:"DesciptionPolicy"`
	IdPolicyInterface string  `xml:"IdPolicyInterface"`
}

type Confirmation struct {
	DateTime string `xml:"DateTime,attr"`
}
type HotelData struct {
	Id           string `xml:"Id"`
	Name         string `xml:"Name"`
	City         string `xml:"Address>City>Name"`
	Country      string `xml:"Address>Country>Name"`
	Latitude     string `xml:"Address>GeoLocation>Latitude"`
	Longitude    string `xml:"Address>GeoLocation>Longitude"`
	State        string `xml:"Address>State>Name"`
	Street       string `xml:"Address>Street"`
	ZipCode      string `xml:"Address>ZipCode"`
	Category     string `xml:"Category>Name"`
	MealPlanId   string `xml:"MealPlan>Id"`
	MealPlanName string `xml:"MealPlan>Name"`
	RoomId       string `xml:"Room>Id"`
	RoomName     string `xml:"Room>Name"`
}

type Night struct {
	Date        string  `xml:"Date"`
	GrossNormal float32 `xml:"GrossNormal"`
	GrossTotal  float32 `xml:"GrossTotal"`
	Normal      float32 `xml:"Normal"`
	PromoId     float32 `xml:"PromoId"`
	Total       float32 `xml:"Total"`
}

type Notes struct {
	Client   string `xml:"Client,attr"`
	Provider string `xml:"Provider,attr"`
}
