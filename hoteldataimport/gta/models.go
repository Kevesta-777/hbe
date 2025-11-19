package gta

import "encoding/xml"

type Gta_Hotel struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type Gta_Country struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type Gta_Currency struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type Gta_City struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type Gta_Area struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type ProcessResponse struct {
	Result string
}

type Source struct {
	RequestorId          *RequestorId          `xml:"RequestorID"`
	RequestorPreferences *RequestorPreferences `xml:"RequestorPreferences"`
}
type RequestorId struct {
	Client       string `xml:"Client,attr"`
	EmailAddress string `xml:"EMailAddress,attr"`
	Password     string `xml:"Password,attr"`
}

type RequestorPreferences struct {
	Language    string `xml:"Language,attr"`
	Currency    string `xml:"Currency,attr,omitempty"`
	Country     string `xml:"Country,attr,omitempty"`
	RequestMode string `xml:"RequestMode"`
}
type BaseGtaRequest struct {
	XMLName xml.Name `xml:"Request"`
	Source  *Source  `xml:"Source"`
}

type CurrencyRequest struct {
	BaseGtaRequest
	RequestDetail *SearchCurrencyRequest `xml:"RequestDetails>SearchCurrencyRequest"`
}

type SearchCurrencyRequest struct {
	CurrencyName string `xml:"CurrencyName"`
}

type CountryRequest struct {
	BaseGtaRequest
	RequestDetail *SearchCountryRequest `xml:"RequestDetails>SearchCountryRequest"`
}

type SearchCountryRequest struct {
	CountryName string `xml:"CountryName"`
}

type AreaRequest struct {
	BaseGtaRequest
	RequestDetail *SearchAreaRequest `xml:"RequestDetails>SearchAreaRequest"`
}

type SearchAreaRequest struct {
	AreaName string `xml:"AreaName"`
}

type CityRequest struct {
	BaseGtaRequest
	RequestDetail *SearchCityRequest `xml:"RequestDetails>SearchCityRequest"`
}

type SearchCityRequest struct {
	CountryCode string `xml:"CountryCode,attr"`
	CityName    string `xml:"CityName"`
}

type HotelRequest struct {
	BaseGtaRequest
	RequestDetail *SearchItemInformationRequest `xml:"RequestDetails>SearchItemInformationRequest"`
}

type SearchItemInformationRequest struct {
	ItemType        string           `xml:"ItemType,attr"`
	ItemDestination *ItemDestination `xml:"ItemDestination"`
}

type ItemDestination struct {
	DestinationType string `xml:"DestinationType,attr"`
	DestinationCode string `xml:"DestinationCode,attr"`
}

type Hotel struct {
	City             map[string]string `json:"City"`
	Copyright        string            `json:"Copyright"`
	HotelInformation *HotelInformation `json:"HotelInformation"`
	Item             map[string]string `json:"Item"`
	LocationDetails  map[string]string `json:"LocationDetails"`
}

type HotelInformation struct {
	AddressLines   map[string]string   `json:"AddressLines"`
	AreaDetails    map[string][]string `json:"AreaDetails"`
	Category       string              `json:"Category"`
	Facilities     *Facilities         `json:"Facilities"`
	GeoCodes       map[string]string   `json:"GeoCodes"`
	Links          *Links              `json:"Links"`
	Reports        *Reports            `json:"Reports"`
	RoomCategories map[string]string   `json:"RoomCategories"`
	RoomFacilities *Facilities         `json:"RoomFacilities"`
	RoomTypes      *RoomTypes          `json:"RoomTypes"`
	StarRating     string              `json:"StarRating"`
}

type Links struct {
	ImageLinks *ImageLinks `json:"ImageLinks"`
	MapLinks   *MapLinks   `json:"MapLinks"`
}

type ImageLinks struct {
	ImageLink []*ImageLink `json:"ImageLink"`
}

type ImageLink struct {
	Height    string `json:"Height"`
	Width     string `json:"Width"`
	Image     string `json:"Image"`
	Text      string `json:"Text"`
	ThumbNail string `json:"ThumbNail"`
}

type MapLinks struct {
	MapPageLink string `json:"MapPageLink"`
}

type Facilities struct {
	Facility []*Facility `json:"Facility"`
}

type Facility struct {
	Value string `json:"Value"`
	Code  string `json:"Code"`
}

type Reports struct {
	Report []*Report `json:"Report"`
}

type Report struct {
	Value string `json:"Value"`
	Type  string `json:"Type"`
}

type RoomTypes struct {
	RoomCount string      `json:"RoomCount"`
	RoomType  []*RoomType `json:"RoomType"`
}

type RoomType struct {
	Value string `json:"Value"`
	Code  string `json:"Code"`
}
