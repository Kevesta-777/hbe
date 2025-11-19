package hb

type HB_Hotel struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type HB_Country struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type HB_Destination struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type HB_Accommodation struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type HB_Board struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type HB_Category struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type HB_Chain struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type HB_Currency struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type HB_Facility struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type HB_FacilityGroup struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type HB_FacilityTypology struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type HB_Issue struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type HB_Language struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type HB_Promotion struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type HB_Room struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type HB_Segment struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type HB_Terminal struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type HB_ImageType struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type HB_GroupCategory struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type HB_RateComment struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type HB_RateCommentDetail struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type BaseSearchResult struct {
	From  int `json:"from"`
	To    int `json:"to"`
	Total int `json:"total"`
}

type HotelResponse struct {
	BaseSearchResult
	Hotels []interface{} `json:"hotels"`
}

type CountryResponse struct {
	BaseSearchResult
	Countries []interface{} `json:"countries"`
}

type DestinationResponse struct {
	BaseSearchResult
	Destinations []interface{} `json:"destinations"`
}

type AccommodationResponse struct {
	BaseSearchResult
	Accommodations []interface{} `json:"accommodations"`
}

type BoardResponse struct {
	BaseSearchResult
	Boards []interface{} `json:"boards"`
}

type CategoryResponse struct {
	BaseSearchResult
	Categories []interface{} `json:"categories"`
}

type ChainResponse struct {
	BaseSearchResult
	Chains []interface{} `json:"chains"`
}

type CurrencyResponse struct {
	BaseSearchResult
	Currencies []interface{} `json:"currencies"`
}

type FacilityResponse struct {
	BaseSearchResult
	Facilities []interface{} `json:"facilities"`
}

type FacilityGroupResponse struct {
	BaseSearchResult
	FacilityGroups []interface{} `json:"facilityGroups"`
}

type FacilityTypologyResponse struct {
	BaseSearchResult
	FacilityTypologies []interface{} `json:"facilityTypologies"`
}

type IssueResponse struct {
	BaseSearchResult
	Issues []interface{} `json:"issues"`
}

type LanguageResponse struct {
	BaseSearchResult
	Languages []interface{} `json:"languages"`
}

type PromotionResponse struct {
	BaseSearchResult
	Promotions []interface{} `json:"promotions"`
}

type RoomResponse struct {
	BaseSearchResult
	Rooms []interface{} `json:"rooms"`
}

type ImageTypeResponse struct {
	BaseSearchResult
	ImageTypes []interface{} `json:"imageTypes"`
}

type SegmentResponse struct {
	BaseSearchResult
	Segments []interface{} `json:"segments"`
}

type TerminalResponse struct {
	BaseSearchResult
	Terminals []interface{} `json:"terminals"`
}

type GroupCategoryResponse struct {
	BaseSearchResult
	GroupCategories []interface{} `json:"groupCategories"`
}

type RateCommentResponse struct {
	BaseSearchResult
	RateComments []interface{} `json:"rateComments"`
}

type RateCommentDetailResponse struct {
	BaseSearchResult
	RateCommentDetails []interface{} `json:"rateCommentDetails"`
}

type SearchRequest struct {
	From           int
	To             int
	LastUpdateTime string
}

type ProcessResponse struct {
	Result string
}

type Hotel struct {
	S2C               string             `json:"S2C"`
	Address           map[string]string  `json:"address"`
	CategoryCode      string             `json:"categoryCode"`
	CategoryGroupCode string             `json:"categoryGroupCode"`
	City              map[string]string  `json:"city"`
	Code              int                `json:"code"`
	Coordinates       map[string]float32 `json:"coordinates"`
	CountryCode       string             `json:"countryCode"`
	DestinationCode   string             `json:"destinationCode"`
	Name              map[string]string  `json:"name"`
	Description       map[string]string  `json:"description"`
	Web               string             `json:"web"`
	Email             string             `json:"email"`
	License           string             `json:"license"`
	PostalCode        string             `json:"postalCode"`
	//SegmentCodes      []string           `json:"segmentCodes"`
	//ZoneCode          string             `json:"zoneCode"`
	Facilities []*Facility `json:"facilities"`
	Images     []*Image    `json:"images"`
	Phones     []*Phone    `json:"phones"`
	Rooms      []*Room     `json:"rooms"`
}

type Facility struct {
	FacilityCode      int `json:"facilityCode"`
	FacilityGroupCode int `json:"facilityGroupCode"`
	Number            int `json:"number"`
	Order             int `json:"order"`
}

type FacilityType struct {
	Code                 int               `json:"code"`
	Description          map[string]string `json:"description"`
	FacilityGroupCode    int               `json:"facilityGroupCode"`
	FacilityTypologyCode int               `json:"facilityTypologyCode"`
}

type FacilityGroup struct {
	Code        int               `json:"code"`
	Description map[string]string `json:"description"`
}

type Image struct {
	ImageTypeCode string `json:"imageTypeCode"`
	Order         int    `json:"order"`
	Path          string `json:"path"`
}

type ImageType struct {
	Code        string            `json:"code"`
	Description map[string]string `json:"description"`
}

type Phone struct {
	PhoneNumber string `json:"phoneNumber"`
	PhoneType   string `json:"phoneType"`
}

type Room struct {
	CharacteristicCode string      `json:"characteristicCode"`
	RoomTypeCode       string      `json:"roomCode"`
	Facilities         []*Facility `json:"roomFacilities"`
	RoomStays          []*RoomStay `json:"roomStays"`
	RoomType           string      `json:"roomType"`
}

type RoomStay struct {
	CharacteristicCode string      `json:"description"`
	RoomCode           string      `json:"order"`
	Facilities         []*Facility `json:"roomStayFacilities"`
	StayType           string      `json:"stayType"`
}

type Country struct {
	Code        string            `json:"code"`
	Description map[string]string `json:"description"`
}

type RoomType struct {
	Characteristic            string            `json:"characteristic"`
	CharacteristicDescription map[string]string `json:"characteristicDescription"`
	Code                      string            `json:"code"`
	Description               string            `json:"description"`
	MaxAdults                 int               `json:"maxAdults"`
	MaxChildren               int               `json:"maxChildren"`
	MaxPax                    int               `json:"maxPax"`
	MinAdults                 int               `json:"minAdults"`
	MinChildren               int               `json:"minChildren"`
	MinPax                    int               `json:"minPax"`
	Type                      string            `json:"type"`
	TypeDescription           map[string]string `json:"typeDescription"`
}

type Category struct {
	AccommodationType string            `json:"accommodationType"`
	Code              string            `json:"code"`
	Description       map[string]string `json:"description"`
	Group             string            `json:"group"`
	SimpleCode        int               `json:"simpleCode"`
}
