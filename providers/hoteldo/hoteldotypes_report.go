package hoteldo

import (
	"encoding/xml"
)

type BookingListRequest struct {
	FromDate string
	ToDate   string
}

type BookingListResponse struct {
	XMLName      xml.Name       `xml:"Bookings"`
	BookingItems []*BookingItem `xml:"Booking"`
}

type BookingItem struct {
	Affiliate            string  `xml:"Affiliate"`
	BookingId            string  `xml:"BookingId"`
	Type                 string  `xml:"Type"`
	Online               string  `xml:"Online"`
	BookingState         string  `xml:"BookingState"`
	PaymentState         string  `xml:"PaymentState"`
	ProductId            string  `xml:"ProductId"`
	ServiceId            string  `xml:"ServiceId"`
	ProductName          string  `xml:"ProductName"`
	ServiceName          string  `xml:"ServiceName"`
	BookingDate          string  `xml:"BookingDate"`
	BookingAmmount       float32 `xml:"BookingAmmount"`
	BookingAmmountUs     float32 `xml:"BookingAmmountUs"`
	LeavingDate          string  `xml:"LeavingDate"`
	ReturnDate           string  `xml:"ReturnDate"`
	Origin               string  `xml:"Origin"`
	Destination          string  `xml:"Destination"`
	Adults               int     `xml:"Adults"`
	Children             int     `xml:"Children"`
	CustomerFirstName    string  `xml:"CustomerFirstName"`
	CustomerLastName     string  `xml:"CustomerLastName"`
	CustomerCity         string  `xml:"CustomerCity"`
	CustomerState        string  `xml:"CustomerState"`
	CustomerCountry      string  `xml:"CustomerCountry"`
	CustomerPhone        string  `xml:"CustomerPhone"`
	CustomerEmail        string  `xml:"CustomerEmail"`
	Currency             string  `xml:"Currency"`
	Processed            string  `xml:"Processed"`
	ChangeDate           string  `xml:"ChangeDate"`
	ComissionAmount      float32 `xml:"ComissionAmount"`
	TaxAmount            float32 `xml:"TaxAmount"`
	ProviderConfirmation string  `xml:"ProviderConfirmation"`
	CardType             string  `xml:"CardType"`
	AgencyReference      string  `xml:"AgencyReference"`
}
