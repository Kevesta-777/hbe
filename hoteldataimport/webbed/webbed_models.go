package webbed

type WebBed_Destination struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type WebBed_Hotel struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type WebBed_Meal struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type WebBed_Transfer struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type WebBed_Resort struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type DestinationResponse struct {
	Destinations []*Destination `xml:"Destinations>Destination"`
}

type Destination struct {
	Id          string `xml:"destination_id"`
	Code        string `xml:"DestinationCode"`
	Code2       string `xml:"DestinationCode.2"`
	Code3       string `xml:"DestinationCode.3"`
	Code4       string `xml:"DestinationCode.4"`
	Name        string `xml:"DestinationName"`
	CountryId   string `xml:"CountryId"`
	CountryName string `xml:"CountryName"`
	CountryCode string `xml:"CountryCode"`
	TimeZone    string `xml:"TimeZone"`
}

type TransferResponse struct {
	TransferTypes []*TransferType `xml:"transferTypes>transferType"`
}

type TransferType struct {
	Id   string `xml:"id"`
	Name string `xml:"name"`
}

type ResortResponse struct {
	Resorts []*Resort `xml:"Resorts>Resort"`
}

type Resort struct {
	Id              string `xml:"ResortId"`
	Name            string `xml:"ResortName"`
	DestinationId   string `xml:"destination_id"`
	DestinationName string `xml:"DestinationName"`
	CountryName     string `xml:"CountryName"`
	CountryCode     string `xml:"CountryCode"`
}

type MealResponse struct {
	Meals []*MealType `xml:"meals>meal"`
}

type MealType struct {
	Id   string `xml:"id"`
	Name string `xml:"name"`
}

type HotelResponse struct {
	Hotels []*Hotel `xml:"hotels>hotel"`
}

type Hotel struct {
	Id             string      `xml:"hotel.id"`
	DestinationId  string      `xml:"destination_id"`
	ResortId       string      `xml:"resort_id"`
	Transfer       string      `xml:"transfer"`
	RoomTypes      []*RoomType `xml:"roomtypes>roomtype"`
	Type           string      `xml:"type"`
	Name           string      `xml:"name"`
	Address1       string      `xml:"hotel.addr.1"`
	Address2       string      `xml:"hotel.addr.2"`
	ZipCode        string      `xml:"hotel.addr.zip"`
	City           string      `xml:"hotel.addr.city"`
	State          string      `xml:"hotel.addr.state"`
	Country        string      `xml:"hotel.addr.country"`
	CountryCode    string      `xml:"hotel.addr.countrycode"`
	Address        string      `xml:"hotel.address"`
	Headline       string      `xml:"headline"`
	Description    string      `xml:"description"`
	Resort         string      `xml:"resort"`
	Destination    string      `xml:"destination"`
	Classification string      `xml:"classification"`
	TimeZone       string      `xml:"timeZone"`
	Latitude       string      `xml:"coordinates>latitude"`
	Longitude      string      `xml:"coordinates>longitude"`
	Images         []*Image    `xml:"images>image"`
	Features       []*Feature  `xml:"features>feature"`
}

type RoomType struct {
	RoomTypeID       string  `xml:"roomtype.ID"`
	RoomType         string  `xml:"room.type"`
	sharedRoom       bool    `xml:"sharedRoom"`
	sharedFacilities bool    `xml:"sharedFacilities"`
	Rooms            []*Room `xml:"rooms>room"`
}

type Room struct {
	Id                   string                `xml:"id"`
	Beds                 int                   `xml:"beds"`
	Extrabeds            int                   `xml:"extrabeds"`
	Meals                []*Meal               `xml:"meals>meal"`
	CancellationPolicies []*CancellationPolicy `xml:"cancellation_policies>cancellation_policy"`
}

type Meal struct {
	Id        string    `xml:"id"`
	Prices    []*Price  `xml:"prices>price"`
	Name      string    `xml:"name"`
	Discounts []*Amount `xml:"discount>amounts>amount"`
}

type Price struct {
	Currency       string  `xml:"currency,attr"`
	PaymentMethods string  `xml:"paymentMethods,attr"`
	Price          float32 `xml:",chardata"`
}

type Amount struct {
	Currency       string  `xml:"currency,attr"`
	PaymentMethods string  `xml:"paymentMethods,attr"`
	Amount         float32 `xml:",chardata"`
}

type CancellationPolicy struct {
	Deadline   string `xml:"deadline"`
	Percentage string `xml:"percentage"`
	Text       string `xml:"text"`
}

type PreBookNote struct {
	start_date string `xml:"start_date,attr"`
	end_date   string `xml:"end_date,attr"`
	text       string `xml:"text"`
}

type SpecialRequest struct {
	MealId string `json:"mealId"`
}

type Image struct {
	Id            string    `xml:"id,attr"`
	FullSizeImage ImageSize `xml:"fullSizeImage"`
	SmallImage    ImageSize `xml:"smallImage"`
}

type ImageSize struct {
	Url    string `xml:"url,attr"`
	Height string `xml:"height,attr"`
	Width  string `xml:"width,attr"`
}

type Feature struct {
	Id   string `xml:"id,attr"`
	Name string `xml:"name,attr"`
}
