package dida

import (
	roomresutils "roomres/utils"
)

const (
	DidaProviderId                  int = 27
	BookingErrorInvalidAvailability     = "Availability or price is invalid."
	BookingErrorFailedToConfirm         = "Failed to confirm the booking. Availability might have changed."
)

// error
type ErrorMessage struct {
	Error *Error `json:"Error"`
}

type Error struct {
	SessionID string `json:"SessionID"`
	Code      string `json:"Code"`
	Message   string `json:"Message"`
}

type ErrorType struct {
	Code    string `json:"Code"`
	Message string `json:"Message"`
}

type DidaResponseError struct {
	Error *ErrorItem `json:"Error"`
}

type ErrorItem struct {
	Code    string `json:"Code"`
	Message string `json:"Message"`
}

// header
type CommonHeader struct {
	Header *Header `json:"Header"`
}

type Header struct {
	ClientID   string `json:"ClientID"`
	LicenseKey string `json:"LicenseKey"`
}

// get countries
type GetCountryListRequest struct {
	CommonHeader
}

type GetCountryListResponse struct {
	GetCountryListResponseSuccess *GetCountryListResponseSuccess `json:"Success,omitempty"`
	ErrorType                     *ErrorType                     `json:"Error,omitempty"`
}

type GetCountryListResponseSuccess struct {
	CountryList []*CountryType `json:"Countries"`
}

type CountryType struct {
	CountryNameCN  string `json:"CountryName_CN"`
	CountryName    string `json:"CountryName"`
	ISOCountryCode string `json:"ISOCountryCode"`
}

// get cities
type GetCityListRequest struct {
	CommonHeader
	IncludeSubCity bool   `json:"IncludeSubCity"`
	CountryCode    string `json:"CountryCode"`
}

type GetCityListResponse struct {
	GetCityListResponseSuccess *GetCityListResponseSuccess `json:"Success,omitempty"`
	ErrorType                  *ErrorType                  `json:"Error,omitempty"`
}

type GetCityListResponseSuccess struct {
	CityList []*CityType `json:"Cities"`
}

type CityType struct {
	Type           string `json:"Type,omitempty"`
	CityLongNameCN string `json:"CityLongName_CN"`
	CityNameCN     string `json:"CityName_CN"`
	CityLongName   string `json:"CityLongName"`
	CityName       string `json:"CityName"`
	CityCode       string `json:"CityCode"`
	CountryCode    string `json:"CountryCode"`
	ParentCityCode string `json:"ParentCityCode,omitempty"`
}

// get bed types
type GetGetBedTypeListRequest struct {
	CommonHeader
}

type GetGetBedTypeListResponse struct {
	GetBedTypeListResponseSuccess *GetBedTypeListResponseSuccess `json:"Success,omitempty"`
	ErrorType                     *ErrorType                     `json:"Error,omitempty"`
}

type GetBedTypeListResponseSuccess struct {
	BedTypeList []*BedTypeType `json:"BedTypes"`
}

type BedTypeType struct {
	ID               int    `json:"ID"`
	DefaultOccupancy int    `json:"DefaultOccupancy"`
	NameCN           string `json:"Name_CN"`
	Name             string `json:"Name"`
}

// get breakfast types
type GetBreakfastTypeListRequest struct {
	CommonHeader
}

type GetBreakfastTypeListResponse struct {
	GetBreakfastTypeListResponseSuccess *GetBreakfastTypeListResponseSuccess `json:"Success,omitempty"`
	ErrorType                           *ErrorType                           `json:"Error,omitempty"`
}

type GetBreakfastTypeListResponseSuccess struct {
	BreakfastTypeList []*BreakfastType `json:"Breakfasts"`
}

type BreakfastType struct {
	ID     int    `json:"ID"`
	NameCN string `json:"Name_CN"`
	Name   string `json:"Name"`
}

// get property categories
type GetPropertyCategoryListRequest struct {
	CommonHeader
}

type GetPropertyCategoryListResponse struct {
	GetPropertyCategoryListResponseSuccess *GetPropertyCategoryListResponseSuccess `json:"Success,omitempty"`
	ErrorType                              *ErrorType                              `json:"Error,omitempty"`
}

type GetPropertyCategoryListResponseSuccess struct {
	PropertyCategoryList []*PropertyCategory `json:"PropertyCategorys"`
}

type PropertyCategory struct {
	ID            int    `json:"ID"`
	DescriptionCN string `json:"Description_CN"`
	DescriptionEN string `json:"Description_EN"`
}

// get static informations
type GetStaticInformationRequest struct {
	CommonHeader
	IsGetUrlOnly bool   `json:"IsGetUrlOnly"`
	StaticType   string `json:"StaticType"`
}

type GetStaticInformationResponse struct {
	Url string `json:"Url"`
}

// get meal types
type GetMealTypeListRequest struct {
	CommonHeader
}

type GetMealTypeListResponse struct {
	GetMealTypeListResponseSuccess *GetMealTypeListResponseSuccess `json:"Success,omitempty"`
	ErrorType                      *ErrorType                      `json:"Error,omitempty"`
}

type GetMealTypeListResponseSuccess struct {
	MealTypeListList []*MealType `json:"MealTypes"`
}

type MealType struct {
	ID     int    `json:"ID"`
	NameCN string `json:"Name_CN"`
	Name   string `json:"Name"`
}

// price search
type PriceSearchRequest struct {
	CommonHeader
	HotelIDList       []int              `json:"HotelIDList"`
	CheckOutDate      string             `json:"CheckOutDate"`
	CheckInDate       string             `json:"CheckInDate"`
	IsRealTime        *IsRealTime        `json:"IsRealTime"`
	RealTimeOccupancy *RealTimeOccupancy `json:"RealTimeOccupancy"`
	Nationality       string             `json:"Nationality"`
	Currency          string             `json:"Currency"`
}

func (m *PriceSearchRequest) Clone() *PriceSearchRequest {
	var searchRequest *PriceSearchRequest
	roomresutils.Clone(m, &searchRequest)
	return searchRequest
}

type IsRealTime struct {
	Value     bool `json:"Value"`
	RoomCount int  `json:"RoomCount"`
}

type RealTimeOccupancy struct {
	ChildCount      int   `json:"ChildCount"`
	AdultCount      int   `json:"AdultCount"`
	ChildAgeDetails []int `json:"ChildAgeDetails"`
}

type PriceSearchResponse struct {
	PriceSearchResponseSuccess *PriceSearchResponseSuccess `json:"Success,omitempty"`
	ErrorType                  *ErrorType                  `json:"Error,omitempty"`
}

type PriceSearchResponseSuccess struct {
	PriceDetails *PriceDetail `json:"PriceDetails"`
}

type PriceDetail struct {
	CheckOutDate string         `json:"CheckOutDate"`
	CheckInDate  string         `json:"CheckInDate"`
	HotelList    []*HotelDetail `json:"HotelList"`
	ReferenceNo  string         `json:"ReferenceNo,omitempty"`
}

type HotelDetail struct {
	HotelID                              int                   `json:"HotelID"`
	Destination                          *Destination          `json:"Destination"`
	TotalPriceWithoutSupplement          float32               `json:"TotalPriceWithoutSupplement,omitempty"`
	TotalSupplement                      float32               `json:"TotalSupplement,omitempty"`
	TotalPriceWithoutSupplementSpecified bool                  `json:"TotalPriceWithoutSupplementSpecified,omitempty"`
	TotalSupplementSpecified             bool                  `json:"TotalSupplementSpecified,omitempty"`
	TotalPriceSpecified                  bool                  `json:"TotalPriceSpecified,omitempty"`
	TotalPrice                           float32               `json:"TotalPrice,omitempty"`
	RatePlanList                         []*RatePlan           `json:"RatePlanList"`
	CancellationPolicyList               []*CancellationPolicy `json:"CancellationPolicyList,omitempty"`
	HotelName                            string                `json:"HotelName"`
}

type CancellationPolicy struct {
	Amount   float32 `json:"Amount"`
	FromDate string  `json:"FromDate"`
}

type Destination struct {
	CityCode string `json:"CityCode"`
}

type RatePlan struct {
	TotalPrice                      float32               `json:"TotalPrice"`
	PriceWithoutSupplement          float32               `json:"PriceWithoutSupplement"`
	Supplement                      float32               `json:"Supplement"`
	StandardOccupancySpecified      bool                  `json:"StandardOccupancySpecified,omitempty"`
	PriceWithoutSupplementSpecified bool                  `json:"PriceWithoutSupplementSpecified,omitempty"`
	SupplementSpecified             bool                  `json:"SupplementSpecified,omitempty"`
	InventoryCountSpecified         bool                  `json:"InventoryCountSpecified,omitempty"`
	MaxOccupancySpecified           bool                  `json:"MaxOccupancySpecified,omitempty"`
	RoomStatus                      int                   `json:"RoomStatus"`
	BreakfastType                   int                   `json:"BreakfastType"`
	BedType                         int                   `json:"BedType"`
	RoomOccupancy                   *RoomOccupancy        `json:"RoomOccupancy"`
	PriceList                       []*PriceInfo          `json:"PriceList"`
	RatePlanCancellationPolicyList  []*CancellationPolicy `json:"RatePlanCancellationPolicyList"`
	StandardOccupancy               int                   `json:"StandardOccupancy"`
	InventoryCount                  int                   `json:"InventoryCount"`
	MaxOccupancy                    int                   `json:"MaxOccupancy"`
	Currency                        string                `json:"Currency"`
	RatePlanName                    string                `json:"RatePlanName"`
	RoomName                        string                `json:"RoomName"`
	RoomTypeID                      int                   `json:"RoomTypeID"`
	RatePlanID                      string                `json:"RatePlanID"`
}
type RoomRef struct {
	BlockId string
	RoomId  int
}

type RoomOccupancy struct {
	ChildCount          int   `json:"ChildCount"`
	AdultCount          int   `json:"AdultCount"`
	RoomNum             int   `json:"RoomNum"`
	ChildAgeDetails     []int `json:"ChildAgeDetails"`
	ChildCountSpecified bool  `json:"ChildCountSpecified,omitempty"`
}

type PriceInfo struct {
	StayDate                string  `json:"StayDate"`
	Price                   float32 `json:"Price"`
	MealAmount              int     `json:"MealAmount"`
	MealType                int     `json:"MealType"`
	InventoryCount          int     `json:"InventoryCount"`
	InventoryCountSpecified bool    `json:"InventoryCountSpecified,omitempty"`
}

// price confirm
type PriceConfirmRequest struct {
	CommonHeader
	PreBook          bool             `json:"PreBook"`
	CheckOutDate     string           `json:"CheckOutDate"`
	CheckInDate      string           `json:"CheckInDate"`
	NumOfRooms       int              `json:"NumOfRooms"`
	HotelID          int              `json:"HotelID"`
	OccupancyDetails []*RoomOccupancy `json:"OccupancyDetails"`
	Nationality      string           `json:"Nationality"`
	Currency         string           `json:"Currency"`
	RatePlanID       string           `json:"RatePlanID"`
}

type PriceConfirmResponse struct {
	PriceConfirmResponseSuccess *PriceConfirmResponseSuccess `json:"Success,omitempty"`
	ErrorType                   *ErrorType                   `json:"Error,omitempty"`
}

type PriceConfirmResponseSuccess struct {
	PriceDetails *PriceDetail `json:"PriceDetails"`
}

type CheckRateRequest struct {
	Language  string      `json:"language"`
	Upselling string      `json:"upselling"`
	Rooms     []*RatePlan `json:"rooms"`
}

type CheckRateResponse struct {
	Hotel *HotelDetail `json:"hotel"`
}

type SimpleRate struct {
	RateKey string `json:"rateKey"`
}

// create booking
type CreateBookingRequest struct {
	CommonHeader
	CheckOutDate    string         `json:"CheckOutDate"`
	CheckInDate     string         `json:"CheckInDate"`
	NumOfRooms      int            `json:"NumOfRooms"`
	GuestList       []*GuestDetail `json:"GuestList"`
	Contact         *Contact       `json:"Contact"`
	ClientReference string         `json:"ClientReference"`
	ReferenceNo     string         `json:"ReferenceNo"`
}

type GuestDetail struct {
	RoomNum    int          `json:"RoomNum"`
	GuestInfos []*GuestInfo `json:"GuestInfo"`
}

type GuestInfo struct {
	IsAdult      bool  `json:"IsAdult"`
	Name         *Name `json:"Name"`
	Age          int   `json:"Age,omitempty"`
	AgeSpecified bool  `json:"AgeSpecified,omitempty"`
}

type Contact struct {
	Name  *Name  `json:"Name"`
	Email string `json:"Email"`
	Phone string `json:"Phone"`
}

type Name struct {
	First string `json:"First"`
	Last  string `json:"Last"`
}

type CreateBookingResponse struct {
	CreateBookingResponseSuccess *CreateBookingResponseSuccess `json:"Success,omitempty"`
	ErrorType                    *ErrorType                    `json:"Error,omitempty"`
}

type CreateBookingResponseSuccess struct {
	BookingDetails *BookingDetail `json:"BookingDetails"`
}

type BookingDetail struct {
	TotalPrice      float32        `json:"TotalPrice"`
	OrderDate       string         `json:"OrderDate"`
	CheckOutDate    string         `json:"CheckOutDate"`
	CheckInDate     string         `json:"CheckInDate"`
	NumOfRooms      int            `json:"NumOfRooms"`
	Status          int            `json:"Status"`
	GuestList       []*GuestDetail `json:"GuestList"`
	Contact         *Contact       `json:"Contact"`
	Hotel           *HotelDetail   `json:"Hotel"`
	ClientReference string         `json:"ClientReference"`
	CustomerRequest string         `json:"CustomerRequest"`
	BookingID       string         `json:"BookingID"`
}

// search booking
type SearchBookingRequest struct {
	CommonHeader
	SearchBy *SearchBy `json:"SearchBy"`
}

type SearchBy struct {
	BookingID   string       `json:"BookingID"`
	BookingInfo *BookingInfo `json:"BookingInfo,omitempty"`
}

type BookingInfo struct {
	CheckInDateRange  *DateRange `json:"CheckInDateRange,omitempty"`
	CheckOutDateRange *DateRange `json:"CheckOutDateRange,omitempty"`
	BookDateRange     *DateRange `json:"BookDateRange,omitempty"`
}

type DateRange struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type SearchBookingResponse struct {
	SearchBookingResponseSuccess *SearchBookingResponseSuccess `json:"Success,omitempty"`
	ErrorType                    *ErrorType                    `json:"Error,omitempty"`
}

type SearchBookingResponseSuccess struct {
	BookingDetailsList []*BookingDetail `json:"BookingDetailsList"`
}

// cancel booking
type CancelBookingRequest struct {
	CommonHeader
	BookingID string `json:"BookingID"`
}

type CancelBookingResponse struct {
	CancelBookingResponseSuccess *CancelBookingResponseSuccess `json:"Success,omitempty"`
	ErrorType                    *ErrorType                    `json:"Error,omitempty"`
}

type CancelBookingResponseSuccess struct {
	Amount    float32 `json:"Amount"`
	Currency  string  `json:"Currency"`
	ConfirmID string  `json:"ConfirmID"`
	BookingID string  `json:"BookingID"`
}

// confirm booking
type CancelBookingConfirmRequest struct {
	CommonHeader
	BookingID string `json:"BookingID"`
	ConfirmID string `json:"ConfirmID"`
}

type CancelBookingConfirmResponse struct {
	CancelBookingConfirmResponseSuccess *CancelBookingConfirmResponseSuccess `json:"Success,omitempty"`
	ErrorType                           *ErrorType                           `json:"Error,omitempty"`
}

type CancelBookingConfirmResponseSuccess struct {
}

func (m *RatePlan) IncludesBreakfast() bool {
	if m.BreakfastType == 1 {
		return false
	} else {
		return true
	}
}

func (m *RatePlan) GetBedType() string {
	return GetBedTypeName(m.BedType)
}

func (m *PriceInfo) GetMealType() string {
	return GetMealTypeName(m.MealType)
}

// ListBookingReport
type BookingListRequest struct {
	DateRange *BookingListDateRange `json:"dateTimeRange"`
}

type BookingListDateRange struct {
	FromDate string `json:"from"`
	ToDate   string `json:"to"`
}

type BookingListResponse struct {
	Bookings []*BookingDetail `json:"bookings"`
}
