package ean

import (
	"bytes"
	"fmt"
	"net/url"
	roomresutils "roomres/utils"
	"strconv"
	"strings"
	"time"
)

const (
	EanProviderId        int = 1
	EanPackageProviderId int = 5

	RateType_MerchantPackage string = "MerchantPackage"
)

type BaseRequest struct {
	SiteId            string
	ApiKey            string
	SecretKey         string
	CustomerSessionId string
	CustomerIpAddress string
	CustomerUserAgent string

	MinorRev      string
	CurrencyCode  string
	ApiExperience string
}

func (m *BaseRequest) GenerateRequestedUrl() string {

	sig := GenerateSignature(m.ApiKey, m.SecretKey)

	var requestedUrl bytes.Buffer

	requestedUrl.WriteString("cid=")
	requestedUrl.WriteString(m.SiteId)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("apiKey=")
	requestedUrl.WriteString(m.ApiKey)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("minorRev=")
	requestedUrl.WriteString(m.MinorRev)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("customerSessionId=")
	requestedUrl.WriteString(m.CustomerSessionId)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("customerIpAddress=")
	requestedUrl.WriteString(m.CustomerIpAddress)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("customerUserAgent=")
	requestedUrl.WriteString(url.QueryEscape(m.CustomerUserAgent))
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("currencyCode=")
	requestedUrl.WriteString(m.CurrencyCode)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("apiExperience=")
	requestedUrl.WriteString(m.ApiExperience)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("sig=")
	requestedUrl.WriteString(sig)

	return requestedUrl.String()
}

type CancellationResponse struct {
	HotelRoomCancellationResponse *HotelRoomCancellationResponse `json:"HotelRoomCancellationResponse"`
}

type HotelRoomCancellationResponse struct {
	CustomerSessionId  string `json:"customerSessionId"`
	CancellationNumber string `json:"cancellationNumber"`
}

type CancellationRequest struct {
	BaseRequest

	ItineraryId        string
	Email              string
	ConfirmationNumber string
}

func (m *CancellationRequest) GenerateRequestedUrl() string {

	var requestedUrl bytes.Buffer

	requestedUrl.WriteString("cancel?")

	requestedUrl.WriteString(m.BaseRequest.GenerateRequestedUrl())

	requestedUrl.WriteString("&")

	requestedUrl.WriteString("itineraryId=")
	requestedUrl.WriteString(m.ItineraryId)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("email=")
	requestedUrl.WriteString(url.QueryEscape(m.Email))
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("confirmationNumber=")
	requestedUrl.WriteString(url.QueryEscape(m.ConfirmationNumber))

	return requestedUrl.String()
}

type BaseHotelRequest struct {
	BaseRequest

	CheckIn        time.Time
	CheckOut       time.Time
	RequestedRooms [][]int

	IsPackage bool

	CheckAvailability bool

	SpecificRoomRefs []string
}

func (m *BaseHotelRequest) RetreiveSpecificRoomRefs() bool {
	return len(m.SpecificRoomRefs) > 0
}

func (m *BaseHotelRequest) CheckSpecificRoomRefs(roomRef string) bool {

	for _, ref := range m.SpecificRoomRefs {

		if ref == roomRef {
			return true
		}
	}

	return false
}

type RoomGuest struct {
	FirstName string
	LastName  string
}

func (m *BaseHotelRequest) GenerateRequestedUrl() string {

	var requestedUrl bytes.Buffer

	requestedUrl.WriteString(m.BaseRequest.GenerateRequestedUrl())

	requestedUrl.WriteString("&")

	requestedUrl.WriteString("arrivalDate=")
	requestedUrl.WriteString(url.QueryEscape(m.CheckIn.Format(MMDDYYYYLayout)))
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("departureDate=")
	requestedUrl.WriteString(url.QueryEscape(m.CheckOut.Format(MMDDYYYYLayout)))
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("includeRoomImages=false&includeHotelFeeBreakdown=false&")

	if m.CheckAvailability && len(m.SpecificRoomRefs) > 0 {

		requestedUrl.WriteString("includeDetails=")
		requestedUrl.WriteString("true")
		requestedUrl.WriteString("&")

		ref := m.SpecificRoomRefs[0]
		roomTypeCode, rateCode := UnMarshallRoomRef(ref)

		requestedUrl.WriteString("roomTypeCode=")
		requestedUrl.WriteString(strconv.FormatInt(roomTypeCode, 10))
		requestedUrl.WriteString("&")

		requestedUrl.WriteString("rateCode=")
		requestedUrl.WriteString(strconv.FormatInt(rateCode, 10))
		requestedUrl.WriteString("&")
	}

	requestedUrl.WriteString(m.SerializeRooms())

	if m.IsPackage {
		requestedUrl.WriteString("&")
		requestedUrl.WriteString("rateType=MerchantPackage")
	}

	return requestedUrl.String()
}

func (m *BaseHotelRequest) SerializeRooms() string {

	var roomsString bytes.Buffer

	for i, room := range m.RequestedRooms {

		if roomsString.Len() > 0 {
			roomsString.WriteString("&")
		}

		roomsString.WriteString(fmt.Sprintf("room%d=", i+1))

		var roomString bytes.Buffer

		for j, guest := range room {

			if guest == 0 {
				continue
			}

			if j > 0 {
				roomString.WriteString(",")
			}

			roomString.WriteString(strconv.Itoa(guest))
		}

		roomsString.WriteString(url.QueryEscape(roomString.String()))
	}

	return roomsString.String()
}

type BookingRequest struct {
	BaseHotelRequest

	HotelId string

	SupplierType            string
	RateKey                 string
	RoomTypeCode            string
	RateCode                string
	AffiliateConfirmationId string
	ChargeableRate          string
	SendReservationEmail    bool
	Email                   string
	FirstName               string
	LastName                string

	HomePhone string

	CreditCardType            string
	CreditCardNumber          string
	CreditCardIdentifier      string
	CreditCardExpirationMonth string
	CreditCardExpirationYear  string
	Address1                  string
	City                      string
	StateProvinceCode         string
	CountryCode               string
	PostalCode                string

	Rooms []*BookingRoomRequest
}

type BookingRoomRequest struct {
	RoomGuest *RoomGuest
	BedTypeId string
	Adults    int
	Children  int
	ChildAges []int
}

func (m *BookingRequest) SerializeRooms() string {

	var roomsString bytes.Buffer

	for i, room := range m.Rooms {

		if roomsString.Len() > 0 {
			roomsString.WriteString("&")
		}

		roomsString.WriteString(fmt.Sprintf("room%dFirstName=", i+1))
		roomsString.WriteString(url.QueryEscape(room.RoomGuest.FirstName))

		roomsString.WriteString("&")

		roomsString.WriteString(fmt.Sprintf("room%dLastName=", i+1))
		roomsString.WriteString(url.QueryEscape(room.RoomGuest.LastName))

		if room.BedTypeId != "" {
			roomsString.WriteString("&")
			roomsString.WriteString(fmt.Sprintf("room%dbedTypeId=", i+1))
			roomsString.WriteString(url.QueryEscape(room.BedTypeId))
		}

	}

	return roomsString.String()
}

func (m *BookingRequest) GenerateRequestedUrl() string {

	var requestedUrl bytes.Buffer

	requestedUrl.WriteString("res?")

	requestedUrl.WriteString(m.BaseHotelRequest.GenerateRequestedUrl())

	requestedUrl.WriteString("&hotelId=")
	requestedUrl.WriteString(m.HotelId)

	requestedUrl.WriteString("&supplierType=")
	requestedUrl.WriteString(m.SupplierType)

	requestedUrl.WriteString("&rateKey=")
	requestedUrl.WriteString(m.RateKey)

	requestedUrl.WriteString("&roomTypeCode=")
	requestedUrl.WriteString(m.RoomTypeCode)

	requestedUrl.WriteString("&rateCode=")
	requestedUrl.WriteString(m.RateCode)

	requestedUrl.WriteString("&affiliateConfirmationId=")
	requestedUrl.WriteString(m.AffiliateConfirmationId)

	requestedUrl.WriteString("&chargeableRate=")
	requestedUrl.WriteString(url.QueryEscape(m.ChargeableRate))

	requestedUrl.WriteString("&sendReservationEmail=")
	requestedUrl.WriteString(strings.ToLower(strconv.FormatBool(m.SendReservationEmail)))

	requestedUrl.WriteString("&email=")
	requestedUrl.WriteString(url.QueryEscape(m.Email))

	requestedUrl.WriteString("&firstName=")
	requestedUrl.WriteString(url.QueryEscape(m.FirstName))

	requestedUrl.WriteString("&lastName=")
	requestedUrl.WriteString(url.QueryEscape(m.LastName))

	requestedUrl.WriteString("&homePhone=")
	requestedUrl.WriteString(url.QueryEscape(m.HomePhone))

	requestedUrl.WriteString("&creditCardType=")
	requestedUrl.WriteString(url.QueryEscape(m.CreditCardType))

	requestedUrl.WriteString("&creditCardNumber=")
	requestedUrl.WriteString(url.QueryEscape(m.CreditCardNumber))

	requestedUrl.WriteString("&creditCardIdentifier=")
	requestedUrl.WriteString(url.QueryEscape(m.CreditCardIdentifier))

	requestedUrl.WriteString("&creditCardExpirationMonth=")
	requestedUrl.WriteString(url.QueryEscape(m.CreditCardExpirationMonth))

	requestedUrl.WriteString("&creditCardExpirationYear=")
	requestedUrl.WriteString(url.QueryEscape(m.CreditCardExpirationYear))

	requestedUrl.WriteString("&address1=")
	requestedUrl.WriteString(url.QueryEscape(m.Address1))

	requestedUrl.WriteString("&city=")
	requestedUrl.WriteString(url.QueryEscape(m.City))

	requestedUrl.WriteString("&stateProvinceCode=")
	requestedUrl.WriteString(url.QueryEscape(m.StateProvinceCode))

	requestedUrl.WriteString("&countryCode=")
	requestedUrl.WriteString(url.QueryEscape(m.CountryCode))

	requestedUrl.WriteString("&postalCode=")
	requestedUrl.WriteString(url.QueryEscape(m.PostalCode))

	requestedUrl.WriteString("&")

	requestedUrl.WriteString(m.SerializeRooms())

	return requestedUrl.String()
}

type HotelRoomAvailabilityRequest struct {
	BaseHotelRequest

	HotelId string
}

func (m *HotelRoomAvailabilityRequest) GenerateRequestedUrl() string {

	var requestedUrl bytes.Buffer

	requestedUrl.WriteString("avail?")

	requestedUrl.WriteString(m.BaseHotelRequest.GenerateRequestedUrl())

	requestedUrl.WriteString("&includeDetails=true")

	requestedUrl.WriteString("&hotelId=")
	requestedUrl.WriteString(m.HotelId)

	return requestedUrl.String()
}

type SearchRequest struct {
	BaseHotelRequest

	HotelIds []string

	IncludeDetails           bool
	NumberOfResults          int
	IncludeHotelFeeBreakdown bool
}

func (m *SearchRequest) Clone() *SearchRequest {
	var searchRequest *SearchRequest
	roomresutils.Clone(m, &searchRequest)
	return searchRequest
}

var IsoLayout string = "2006-01-02"
var DDMMYYYYLayout string = "02/01/2006"
var MMDDYYYYLayout string = "01/02/2006"

func GetDateFromISOString(isoValue string) (time.Time, error) {

	return time.Parse(IsoLayout, isoValue)
}

func ConvertToDDMMYYYYDateString(isoValue string, postProcess func(value time.Time) time.Time) string {

	dateTime, err := GetDateFromISOString(isoValue)

	if err != nil {
		return isoValue
	}

	if postProcess != nil {
		dateTime = postProcess(dateTime)
	}

	return dateTime.Format(DDMMYYYYLayout)
}

func (m *SearchRequest) GenerateRequestedUrl() string {

	var requestedUrl bytes.Buffer

	requestedUrl.WriteString("list?")

	requestedUrl.WriteString(m.BaseHotelRequest.GenerateRequestedUrl())

	requestedUrl.WriteString("&numberOfResults=")
	requestedUrl.WriteString(strconv.Itoa(m.NumberOfResults))

	requestedUrl.WriteString("&includeDetails=")
	requestedUrl.WriteString(strconv.FormatBool(m.IncludeDetails))

	requestedUrl.WriteString("&includeHotelFeeBreakdown=")
	requestedUrl.WriteString(strconv.FormatBool(m.IncludeHotelFeeBreakdown))

	requestedUrl.WriteString("&hotelIdList=")
	requestedUrl.WriteString(url.QueryEscape(strings.Join(m.HotelIds, ",")))

	return requestedUrl.String()
}

type HotelRoomReservationServiceResponse struct {
	HotelRoomReservationResponse *HotelRoomReservationResponse `json:"HotelRoomReservationResponse"`
	RequestString                string                        `json:"-"`
	ResponseString               string                        `json:"-"`
}

type HotelRoomReservationResponse struct {
	ItineraryId           int64   `json:"itineraryId"`
	ConfirmationNumbers   []int64 `json:"confirmationNumbers"`
	ReservationStatusCode string  `json:"reservationStatusCode"`

	RateInfos *RateInfos `json:"RateInfos"`

	EanWsError *EanWsError `json:"EanWsError"`
}

type HotelRoomAvailabilityServiceResponse struct {
	HotelRoomAvailabilityResponse *HotelRoomAvailabilityResponse `json:"HotelRoomAvailabilityResponse"`
}

type HotelRoomAvailabilityResponse struct {
	HotelRoomResponse []*RoomRateDetails `json:"HotelRoomResponse"`

	CheckInInstructions        string  `json:"checkInInstructions"`
	SpecialCheckInInstructions string  `json:"specialCheckInInstructions"`
	TripAdvisorRating          float32 `json:"tripAdvisorRating"`
	TripAdvisorReviewCount     int     `json:"tripAdvisorReviewCount"`
	TripAdvisorRatingUrl       string  `json:"tripAdvisorRatingUrl"`

	EanWsError     *EanWsError `json:"EanWsError"`
	RequestString  string      `json:"-"`
	ResponseString string      `json:"-"`
}

type EanWsError struct {
	ItineraryId int64  `json:"itineraryId"`
	Handling    string `json:"handling"`
	Category    string `json:"category"`

	PresentationMessage string `json:"presentationMessage"`
}

type ServiceResponse struct {
	HotelListResponse *SearchResponse `json:"HotelListResponse"`
}

type SearchResponse struct {
	HotelList *HotelList `json:"HotelList"`
}

type HotelList struct {
	HotelSummary []*HotelSummaryItem `json:"HotelSummary"`
}

type HotelSummaryItem struct {
	HotelId int64 `json:"hotelId"`

	TripAdvisorRating      float32 `json:"tripAdvisorRating"`
	TripAdvisorRatingUrl   string  `json:"tripAdvisorRatingUrl"`
	TripAdvisorReviewCount int     `json:"tripAdvisorReviewCount"`

	RoomRateDetailsList *RoomRateDetailsList `json:"RoomRateDetailsList"`
}

type RoomRateDetailsList struct {
	RoomRateDetails *RoomRateDetails `json:"RoomRateDetails"`
}

type RoomRateDetails struct {
	RoomTypeCode        int64  `json:"roomTypeCode"`
	RateCode            int64  `json:"rateCode"`
	RateDescription     string `json:"rateDescription"`
	RoomTypeDescription string `json:"roomTypeDescription"`

	BedTypes *BedTypes `json:"BedTypes"`

	RateInfos *RateInfos `json:"RateInfos"`
	ValueAdds *ValueAdds `json:"ValueAdds"`
}

func (m *RoomRateDetails) IncludesBreakfast() bool {

	if m.ValueAdds != nil {
		return m.ValueAdds.IncludesBreakfast()
	}

	return false
}

type BedTypes struct {
	BedType []*BedType `json:"BedType"`
}

type BedType struct {
	Id          string `json:"@id"`
	Description string `json:"description"`
}

type ValueAdds struct {
	ValueAdd []*ValueAdd `json:"ValueAdd"`
}

func (m *ValueAdds) IncludesBreakfast() bool {

	for _, valueAdd := range m.ValueAdd {
		if strings.Contains(strings.ToLower(valueAdd.Description), "breakfast") {
			return true
		}
	}

	return false
}

type ValueAdd struct {
	Id          string `json:"@id"`
	Description string `json:"description"`
}

type RateInfos struct {
	RateInfo []*RateInfo `json:"RateInfo"`
}

type RateInfo struct {
	RateType string `json:"rateType"`

	ChargeableRateInfo *ChargeableRateInfo `json:"ChargeableRateInfo"`

	CancellationPolicy   string                `json:"cancellationPolicy"`
	CancelPolicyInfoList *CancelPolicyInfoList `json:"CancelPolicyInfoList"`

	NonRefundable bool `json:"nonRefundable"`
	Promo         bool `json:"promo"`

	RoomGroup *RoomGroup `json:"RoomGroup"`
}

type RoomGroup struct {
	Room []*Room `json:"Room"`
}

type Room struct {
	NumberOfAdults   int    `json:"numberOfAdults"`
	NumberOfChildren int    `json:"numberOfChildren"`
	RateKey          string `json:"rateKey"`
}

type CancelPolicyInfoList struct {
	CancelPolicyInfo []*CancelPolicyInfo `json:"CancelPolicyInfo"`
}

type CancelPolicyInfo struct {
	CancelTime          string `json:"cancelTime"`
	StartWindowHours    int    `json:"startWindowHours"`
	NightCount          int    `json:"nightCount"`
	TimeZoneDescription string `json:"timeZoneDescription"`
	Percent             int    `json:"percent"`
}

type ChargeableRateInfo struct {
	AverageBaseRate string `json:"@averageBaseRate"`
	AverageRate     string `json:"@averageRate"`
	Total           string `json:"@total"`
	CurrencyCode    string `json:"@currencyCode"`

	NightlyRateTotal    string `json:"@nightlyRateTotal"`
	SurchargeTotal      string `json:"@surchargeTotal"`
	CommissionableTotal string `json:"@commissionableUsdTotal"`
	GrossProfitOnline   string `json:"@grossProfitOnline"`

	Surcharges *Surcharges `json:"Surcharges"`
}

type Surcharges struct {
	Surcharge interface{} `json:"Surcharge"`
}

type Surcharge struct {
	Type   string `json:"@type"`
	Amount string `json:"@amount"`
}

type HotelListByGeoCodesRequest struct {
	BaseRequest

	MinorRev      string
	CurrencyCode  string
	ApiExperience string

	Lat          float32
	Lon          float32
	SearchRadius int

	DestinationString string
}

func (m *HotelListByGeoCodesRequest) GenerateRequestedUrl() string {

	sig := GenerateSignature(m.ApiKey, m.SecretKey)

	var requestedUrl bytes.Buffer

	requestedUrl.WriteString("list?")

	requestedUrl.WriteString("cid=")
	requestedUrl.WriteString(m.SiteId)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("apiKey=")
	requestedUrl.WriteString(m.ApiKey)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("minorRev=")
	requestedUrl.WriteString(m.MinorRev)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("customerSessionId=")
	requestedUrl.WriteString(m.CustomerSessionId)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("customerIpAddress=")
	requestedUrl.WriteString(m.CustomerIpAddress)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("customerUserAgent=")
	requestedUrl.WriteString(url.QueryEscape(m.CustomerUserAgent))
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("currencyCode=")
	requestedUrl.WriteString(m.CurrencyCode)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("sig=")
	requestedUrl.WriteString(sig)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("apiExperience=")
	requestedUrl.WriteString(m.ApiExperience)
	requestedUrl.WriteString("&")

	if m.DestinationString == "" {

		requestedUrl.WriteString("latitude=")
		requestedUrl.WriteString(fmt.Sprintf("%.6f", m.Lat))
		requestedUrl.WriteString("&")

		requestedUrl.WriteString("longitude=")
		requestedUrl.WriteString(fmt.Sprintf("%.6f", m.Lon))
		requestedUrl.WriteString("&")

		requestedUrl.WriteString("searchRadius=")
		requestedUrl.WriteString(fmt.Sprintf("%d", m.SearchRadius))

	} else {

		requestedUrl.WriteString("destinationString=")
		requestedUrl.WriteString(url.QueryEscape(m.DestinationString))
	}

	return requestedUrl.String()
}

type ItineraryInfoRequest struct {
	BaseRequest

	ItineraryId  string
	BookingEmail string
	CurrencyCode string
}

func (m *ItineraryInfoRequest) GenerateRequestedUrl() string {

	sig := GenerateSignature(m.ApiKey, m.SecretKey)

	var requestedUrl bytes.Buffer

	requestedUrl.WriteString("itin?")

	requestedUrl.WriteString("cid=")
	requestedUrl.WriteString(m.SiteId)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("apiKey=")
	requestedUrl.WriteString(m.ApiKey)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("customerSessionId=")
	requestedUrl.WriteString(m.CustomerSessionId)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("customerIpAddress=")
	requestedUrl.WriteString(m.CustomerIpAddress)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("customerUserAgent=")
	requestedUrl.WriteString(url.QueryEscape(m.CustomerUserAgent))
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("apiExperience=")
	requestedUrl.WriteString(m.ApiExperience)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("sig=")
	requestedUrl.WriteString(sig)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("itineraryId=")
	requestedUrl.WriteString(m.ItineraryId)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("currencyCode=")
	requestedUrl.WriteString(m.CurrencyCode)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("email=")
	requestedUrl.WriteString(m.BookingEmail)

	return requestedUrl.String()
}

type ItineraryListRequest struct {
	BaseRequest

	CreationDateStart string
	CreationDateEnd   string
}

func (m *ItineraryListRequest) GenerateRequestedUrl() string {

	sig := GenerateSignature(m.ApiKey, m.SecretKey)

	var requestedUrl bytes.Buffer

	requestedUrl.WriteString("itin?")

	requestedUrl.WriteString("cid=")
	requestedUrl.WriteString(m.SiteId)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("apiKey=")
	requestedUrl.WriteString(m.ApiKey)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("customerSessionId=")
	requestedUrl.WriteString(m.CustomerSessionId)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("customerIpAddress=")
	requestedUrl.WriteString(m.CustomerIpAddress)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("customerUserAgent=")
	requestedUrl.WriteString(url.QueryEscape(m.CustomerUserAgent))
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("apiExperience=")
	requestedUrl.WriteString(m.ApiExperience)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("sig=")
	requestedUrl.WriteString(sig)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("currencyCode=")
	requestedUrl.WriteString(m.CurrencyCode)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("creationDateStart=")
	requestedUrl.WriteString(m.CreationDateStart)
	requestedUrl.WriteString("&")

	requestedUrl.WriteString("creationDateEnd=")
	requestedUrl.WriteString(m.CreationDateEnd)

	return requestedUrl.String()
}

type ItinerarInfoServiceResponse struct {
	ItineraryInfoResponse *ItineraryInfoResponse `json:"HotelItineraryResponse"`
}

type ItineraryInfoResponse struct {
	Itinerary *Itinerary `json:"Itinerary"`
}

type ItinerarListServiceResponse struct {
	ItineraryListResponse *ItineraryListResponse `json:"HotelItineraryResponse"`
}

type ItineraryListResponse struct {
	ItineraryList interface{} `json:"Itinerary"`
}

type Itinerary struct {
	ItineraryId        int64       `json:"itineraryId"`
	AffiliateId        int64       `json:"affiliateId"`
	CreationDate       string      `json:"creationDate"`
	CreationTime       string      `json:"creationTime"`
	ItineraryStartDate string      `json:"itineraryStartDate"`
	ItineraryEndDate   string      `json:"itineraryEndDate"`
	Customer           *Customer   `json:"Customer"`
	HotelConfirmation  interface{} `json:"HotelConfirmation"`
}

type HotelConfirmation struct {
	SupplierId              int    `json:"supplierId"`
	ChainCode               string `json:"chainCode"`
	ArrivalDate             string `json:"arrivalDate"`
	DepartureDate           string `json:"departureDate"`
	ConfirmationNumber      int    `json:"confirmationNumber"`
	CancellationNumber      string `json:"cancellationNumber"`
	NumberOfAdults          int    `json:"numberOfAdults"`
	NumberOfChildren        int    `json:"numberOfChildren"`
	CancellationPolicy      string `json:"cancellationPolicy"`
	AffiliateConfirmationId string `json:"affiliateConfirmationId"`
	SmokingPreference       string `json:"smokingPreference"`
	SupplierPropertyId      int    `json:"supplierPropertyId"`
	RoomType                string `json:"roomType"`
	RateType                string `json:"rateType"`
	RateDescription         string `json:"rateDescription"`
	Status                  string `json:"status"`
	NonRefundable           bool   `json:"nonRefundable"`
	Locale                  string `json:"locale"`
	// ReservationGuest        *ReservationGuest `json:"ReservationGuest"`
	RateInfo         *RateInfo         `json:"RateInfo"`
	HotelBookingInfo *HotelBookingInfo `json:"Hotel"`
	GenericRefund    *GenericRefund    `json:"GenericRefund"`
}

type Customer struct {
	Email             string             `json:"email"`
	FirstName         string             `json:"firstName"`
	LastName          string             `json:"lastName"`
	CustomerAddresses *CustomerAddresses `json:"CustomerAddresses"`
}

type HotelBookingInfo struct {
	HotelId                int         `json:"hotelId"`
	Phone                  interface{} `json:"phone"`
	StatusCode             string      `json:"statusCode"`
	Name                   string      `json:"name"`
	Address1               string      `json:"address1"`
	Address2               string      `json:"address2"`
	City                   string      `json:"city"`
	CountryCode            string      `json:"countryCode"`
	Fax                    interface{} `json:"fax"`
	Latitude               float32     `json:"latitude"`
	Longitude              float32     `json:"longitude"`
	CoordinateAccuracyCode int         `json:"coordinateAccuracyCode"`
	LowRate                float32     `json:"lowRate"`
	HighRate               float32     `json:"highRate"`
	Confidence             int         `json:"confidence"`
}

type CustomerAddresses struct {
	Address1          string `json:"address1"`
	City              string `json:"city"`
	StateProvinceCode string `json:"stateProvinceCode"`
	CountryCode       string `json:"countryCode"`
	PostalCode        int    `json:"postalCode"`
	IsPrimary         bool   `json:"isPrimary"`
	Type              int    `json:"type"`
}

type ReservationGuest struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

type GenericRefund struct {
	RefundAmount float32 `json:"refundAmount"`
	CurrencyCode string  `json:"currencyCode"`
}
