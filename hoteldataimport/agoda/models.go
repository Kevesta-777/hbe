package agoda

import "encoding/xml"

type AGODA_Continent struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type AGODA_Country struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type AGODA_City struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type AGODA_Area struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type AGODA_Hotel struct {
	Id          string `json:"id"`
	Content     string `json:"content"`
	Description string `json:"description"`
	Address     string `json:"address"`
	RoomTypes   string `json:"roomTypes"`
	Pictures    string `json:"pictures"`
	Facilities  string `json:"facilities"`
}
type AGODA_RoomType struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type AGODA_Picture struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type AGODA_Facility struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type AGODA_Language struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type AGODA_Code struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type AGODA_HotelChain struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type AGODA_HotelBrand struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type AGODA_State struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type AGODA_Benefit struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type ContinentResponse struct {
	XMLName    xml.Name      `xml:"Continent_feed"`
	Continents []interface{} `xml:"continents>continent"`
}

type c struct {
	XMLName   xml.Name      `xml:"Country_feed"`
	Countries []interface{} `xml:"countries>country"`
}

type MapData struct {
	Datas map[string]interface{} `xml:",any"`
}

type CityResponse struct {
	XMLName xml.Name      `xml:"City_feed"`
	Cities  []interface{} `xml:"cities>city"`
}

type AreaResponse struct {
	XMLName xml.Name      `xml:"Area_feed"`
	Cities  []interface{} `xml:"areas>area"`
}

type HotelResponse struct {
	XMLName xml.Name      `xml:"Hotel_feed"`
	Hotels  []interface{} `xml:"hotels>hotel"`
}

type RoomTypeResponse struct {
	XMLName   xml.Name      `xml:"Roomtype_feed"`
	RoomTypes []interface{} `xml:"roomtypes>roomtype"`
}

type PictureResponse struct {
	XMLName  xml.Name      `xml:"Picture_feed"`
	Pictures []interface{} `xml:"pictures>picture"`
}

type FacilityResponse struct {
	XMLName    xml.Name      `xml:"Facility_feed"`
	Facilities []interface{} `xml:"facilities>facilitie"`
}

type LanguageResponse struct {
	XMLName   xml.Name      `xml:"Language_feed"`
	Languages []interface{} `xml:"languages>language"`
}

type HotelChainResponse struct {
	XMLName     xml.Name      `xml:"Hotel_chains_feed"`
	HotelChains []interface{} `xml:"hotel_chains>hotel_chain"`
}

type HotelDescriptionResponse struct {
	XMLName           xml.Name      `xml:"Hotel_description_feed"`
	HotelDescriptions []interface{} `xml:"hotel_descriptions>hotel_description"`
}

type HotelAddressResponse struct {
	XMLName        xml.Name      `xml:"Hotel_address_feed"`
	HotelAddresses []interface{} `xml:"hotel_addresses>hotel_address"`
}

type HotelFullResponse struct {
	XMLName xml.Name      `xml:"Hotel_feed_full"`
	Hotels  []interface{} `xml:"hotels>hotel"`
}

type HotelBrandResponse struct {
	XMLName     xml.Name      `xml:"Hotel_brands_feed"`
	HotelBrands []interface{} `xml:"hotel_brands>hotel_brand"`
}

type StateResponse struct {
	XMLName xml.Name      `xml:"State_feed"`
	States  []interface{} `xml:"states>state"`
}

type BenefitResponse struct {
	XMLName  xml.Name      `xml:"Benefit_feed"`
	Benefits []interface{} `xml:"benefits>benefit"`
}

type SearchRequest struct {
	From int
	To   int
}

type ProcessResponse struct {
	Result string
}

type ID struct {
	Id string `json:"id"`
}

type Image struct {
	URL                 string `json:"URL"`
	Caption             string `json:"caption"`
	CaptionTranslated   string `json:"caption_translated"`
	HotelId             string `json:"hotel_id"`
	PictureCaptionTitle string `json:"picture_caption_title"`
}

type Description struct {
	Overview string `json:"overview"`
	HotelId  string `json:"hotel_id"`
}

type Address struct {
	Address1   string `json:"address_line_1"`
	Address2   string `json:"address_line_2"`
	Type       string `json:"address_type"`
	City       string `json:"city"`
	Country    string `json:"country"`
	HotelId    string `json:"hotel_id"`
	PostalCode string `json:"postal_code"`
	State      string `json:"state"`
}

type Facility struct {
	HotelId      string `json:"hotel_id"`
	GroupName    string `json:"property_group_description"`
	PropertyName string `json:"property_name"`
}

type RoomType struct {
	BedType             string `json:"bed_type"`
	HotelId             string `json:"hotel_id"`
	RoomTypeId          string `json:"hotel_room_type_id"`
	RoomTypeName        string `json:"hotel_room_type_name"`
	RoomTypePicture     string `json:"hotel_room_type_picture"`
	MaxChildren         string `json:"max_children_in_room"`
	MaxExtraBed         string `json:"max_extrabeds"`
	MaxInfant           string `json:"max_infant_in_room"`
	MaxOccupancyPerRoom string `json:"max_occupancy_per_room"`
	RoomNo              string `json:"no_of_room"`
	RoomSize            string `json:"size_of_room"`
	StandardCaption     string `json:"standard_caption"`
	Views               string `json:"views"`
}

type Hotel struct {
	AccommodationType string `json:"accommodation_type"`
	AreaId            string `json:"area_id"`
	ChildrenAgeFrom   int    `json:"child_and_extra_bed_policy>children_age_from"`
	ChildrenAgeTo     int    `json:"child_and_extra_bed_policy>children_age_to"`
	ChildrenStayFree  bool   `json:"child_and_extra_bed_policy>children_stay_free"`
	InfantAge         int    `json:"child_and_extra_bed_policy>infant_age"`
	MinGuestAge       string `json:"child_and_extra_bed_policy>min_guest_age"`
	CityId            string `json:"city_id"`
	ContinentId       string `json:"continent_id"`
	CountryId         string `json:"country_id"`
	HotelId           string `json:"hotel_id"`
	HotelName         string `json:"hotel_name"`
	HotelUrl          string `json:"hotel_url"`
	Latitude          string `json:"latitude"`
	Longitude         string `json:"longitude"`
	Remark            string `json:"remark"`
	StarRating        string `json:"star_rating"`
	TranslatedName    string `json:"translated_name"`
	NumberOfReviews   string `json:"number_of_reviews"`
	PopularityScore   string `json:"popularity_score"`
}
