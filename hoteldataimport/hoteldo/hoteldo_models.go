package hoteldo

import "encoding/xml"

type HotelDO_Destination struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type HotelDO_Hotel struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type HotelDO_HotelInformation struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type HotelDO_AvailabilityStatus struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type HotelDO_Meal struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type HotelDO_Country struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type HotelDO_City struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type HotelDO_CountryFromIp struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type HotelDO_QuoteHotel struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type HotelDO_HotelRateRule struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type HotelDO_CancelItineraryHotel struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type HotelDO_HotelComplete struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type DestinationResponse struct {
	XMLName      xml.Name      `xml:"Destinations"`
	Destinations []interface{} `xml:"Destination"`
}

type AvailabilityResponse struct {
	XMLName xml.Name      `xml:"Availabilities"`
	Status  []interface{} `xml:"Status"`
}

type MealResponse struct {
	XMLName xml.Name      `xml:"Meals"`
	Meal    []interface{} `xml:"Meal"`
}

type CountryResponse struct {
	XMLName xml.Name      `xml:"Countries"`
	Country []interface{} `xml:"Country"`
}

type CityResponse struct {
	XMLName xml.Name      `xml:"Cities"`
	City    []interface{} `xml:"City"`
}

type HotelCompleteResponse struct {
	XMLName xml.Name      `xml:"Hotels"`
	Hotels  []interface{} `xml:"Hotel"`
}

type HotelResponse struct {
	XMLName    xml.Name      `xml:"HotelsList"`
	HotelsList []interface{} `xml:"Hotel"`
}

type Hotel struct {
	Activities        *Activities       `json:"Activities"`
	AdditionalCharges string            `json:"AdditionalCharges"`
	Address           *Address          `json:"Address"`
	AdultOnly         string            `json:"AdultOnly"`
	AirportReference  map[string]string `json:"AirportReference"`
	AllInclusive      map[string]string `json:"AllInclusive"`
	Bars              *Bars             `json:"Bars"`
	Category          string            `json:"Category"`
	Chain             map[string]string `json:"Chain"`
	CheckIn           string            `json:"CheckIn"`
	CheckOut          string            `json:"CheckOut"`
	Description       string            `json:"Description"`
	DestinationId     string            `json:"DestinationId"`
	DestinationPath   string            `json:"DestinationPath"`
	Facilities        *Facilities       `json:"Facilities"`
	Galleries         *Galleries        `json:"Galleries"`
	HotelPath         string            `json:"HotelPath"`
	Id                string            `json:"Id"`
	Image             string            `json:"Image"`
	Location          map[string]string `json:"Location"`
	Name              string            `json:"Name"`
	PointsOfInterest  *PointsOfInterest `json:"PointsOfInterest"`
	Restaurants       *Restaurants      `json:"Restaurants"`
	Reviews           *Reviews          `json:"Reviews"`
	Services          *Services         `json:"Services"`
	ShortDescription  string            `json:"ShortDescription"`
	Themes            *Themes           `json:"Themes"`
	ThumbnailUrl      string            `json:"ThumbnailUrl"`
	TotalRooms        string            `json:"TotalRooms"`
}

type Activities struct {
	Activity []*Activity `json:"Activity"`
}

type Activity struct {
	Description string `json:"Description"`
	ExtraCharge string `json:"ExtraCharge"`
	Id          string `json:"Id"`
	Name        string `json:"Name"`
	Order       string `json:"Order"`
}

type Address struct {
	City         map[string]string `json:"City"`
	Country      map[string]string `json:"Country"`
	GeoLocation  map[string]string `json:"GeoLocation"`
	State        map[string]string `json:"State"`
	Neighborhood string            `json:"Neighborhood"`
	Street       string            `json:"Street"`
	ZipCode      string            `json:"ZipCode"`
}

type Bars struct {
	Bar map[string]string `json:"Bar"`
}

type Facilities struct {
	Comfort []*Facility `json:"Comfort"`
}

type Facility struct {
	Description string `json:"Description"`
	ExtraCharge string `json:"ExtraCharge"`
	Id          string `json:"Id"`
	Image       string `json:"Image"`
	Name        string `json:"Name"`
	Order       string `json:"Order"`
}

type Galleries struct {
	Image []*Image `json:"Image"`
}

type Image struct {
	Description string `json:"Description"`
	GroupId     string `json:"GroupId"`
	GroupName   string `json:"GroupName"`
	Title       string `json:"Title"`
	URL         string `json:"URL"`
}

type PointsOfInterest struct {
	PointOfInterest []*Interest `json:"PointOfInterest"`
}

type Interest struct {
	Address *ShortAddress     `json:"Address"`
	Id      string            `json:"Id"`
	Name    string            `json:"Name"`
	Type    map[string]string `json:"Type"`
}

type ShortAddress struct {
	City        map[string]string `json:"City"`
	GeoLocation map[string]string `json:"GeoLocation"`
}

type Restaurants struct {
	Restaurant []*Restaurant `json:"Restaurant"`
}

type Restaurant struct {
	Description string `json:"Description"`
	Id          string `json:"Id"`
	Image       string `json:"Image"`
	Name        string `json:"Name"`
	Schedule    string `json:"Schedule"`
}

type Reviews struct {
	Review map[string]string `json:"Review"`
}

type Services struct {
	Service []*Service `json:"Service"`
}

type Service struct {
	Description string `json:"Description"`
	Id          string `json:"Id"`
	ExtraCharge string `json:"ExtraCharge"`
	Name        string `json:"Name"`
	Order       string `json:"Order"`
}

type Themes struct {
	Theme []*Theme `json:"Theme"`
}
type Theme struct {
	Id   string `json:"Id"`
	Name string `json:"Name"`
	Path string `json:"Path"`
}
