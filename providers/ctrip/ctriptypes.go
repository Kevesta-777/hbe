package ctrip

import (
	"time"
	"strings"
	"bytes"
	roomresutils "roomres/utils"
	. "github.com/ahmetb/go-linq"
)

const (
	CtripProviderId int = 8
)

type CtripMethods struct {
	Uuid string `json:"UUID"`
	PingTest               string `json:"PingTest"`
	AvailabilityCitySearch string `json:"AvailabilityCitySearch"`
	AvailabilityHotelSearch string `json:"AvailabilityHotelSearch"`
	PreReservationCheck string `json:"PreReservationCheck"`
	ReservationSave string `json:"ReservationSave"`
	ReservationSubmit string `json:"ReservationSubmit"`
	Cancellation string `json:"Cancellation"`
	HotelDescriptiveInfo string `json:"HotelDescriptiveInfo"`
	RoomDescriptiveInfo string `json:"RoomDescriptiveInfo"`
}


type BaseRequest struct {
	AllianceId string `json:"-"`
	SiteId     string `json:"-"`
	ApiKey     string `json:"-"`
	AccessToken string `json:"-"`

	ServiceEndPoint string `json:"-"`
}

func (m *BaseRequest) GenerateRequestedUrl() string {

	return roomresutils.MultiReplaceAll(
		m.ServiceEndPoint,
		[]string{"{aid}", "{sid}", "{key}", "{Access_Token}"},
		[]string{m.AllianceId, m.SiteId, m.ApiKey, m.AccessToken})
}

type AuthRequest struct {
	BaseRequest
}

func (m *AuthRequest) GenerateRequestedUrl() string {

	return m.BaseRequest.GenerateRequestedUrl()
}

type AuthResponse struct {
	Aid          int    `json:"AID"`
	Sid          int    `json:"SID"`
	AccessToken  string `json:"Access_Token"`
	ExpiresIn    int    `json:"Expires_In"`
	RefreshToken string `json:"Refresh_Token"`
}

type ServiceRequest struct {
	BaseRequest

	ServiceCode string `json:"-"`
	Uuid string `json:"-"`
}

func (m *ServiceRequest) GenerateRequestedUrl() string {
	return roomresutils.MultiReplaceAll(
		m.BaseRequest.GenerateRequestedUrl(),
		[]string{"{ICODE}", "{GUID}", "{format}"},
		[]string{m.ServiceCode, m.Uuid, "json"})
}

type SearchCandidate struct {
	HotelId int64 `json:"HotelID"`
	Rooms int `json:"Rooms"`

	DateRange *DateRange `json:"DateRange"`
	Occupancy *Occupancy `json:"Occupancy"`
}

type DateRange struct {
	CheckIn string `json:"Start"`
	CheckOut string `json:"End"`
}

type Occupancy struct {
	Children int `json:"Children"`
	Adults int `json:"Adult"`
}

type HotelInfoRequestSettings struct {

	PrimaryLangId string `json:"PrimaryLangID"`
	ExtendedNodes []string `json:"ExtendedNodes"`
}

type HotelInfoRequestSearchCandidate struct {

	HotelId int64 `json:"HotelID"`
}

type HotelRoomInfoRequest struct {
	ServiceRequest

	SearchCandidate *HotelInfoRequestSearchCandidate `json:"SearchCandidate"`
	Settings *HotelInfoRequestSettings `json:"Settings"`
}

type HotelRoomInfoResponse struct {

	ResponseStatus *ResponseStatus `json:"ResponseStatus"`

	HotelRoomStaticInfos []*HotelRoomStaticInfo `json:"RoomStaticInfos"`
}

type HotelRoomStaticInfo struct {

	RoomTypeStaticInfo *RoomTypeStaticInfo `json:"RoomTypeInfo"`
	RoomStaticInfo []*RoomStaticInfo `json:"RoomInfos"`
}

type RoomTypeStaticInfo struct {

	RoomTypeId int64 `json:"RoomTypeID"`
	MaxOccupancy int `json:"MaxOccupancy"`
}

type RoomStaticInfo struct {

	RoomId int64 `json:"RoomID"`
	MaxOccupancy int `json:"MaxOccupancy"`
	ApplicabilityInfo *ApplicabilityInfo `json:"ApplicabilityInfo"`
}

type ApplicabilityInfo struct {

	Applicability string `json:"Applicability"`
}


type HotelInfoRequest struct {
	ServiceRequest

	SearchCandidate *HotelInfoRequestSearchCandidate `json:"SearchCandidate"`
	Settings *HotelInfoRequestSettings `json:"Settings"`
}

func (m *HotelInfoRequest) GenerateRequestedUrl() string {
	return m.ServiceRequest.GenerateRequestedUrl()
}

type HotelInfoResponse struct {

	ResponseStatus *ResponseStatus `json:"ResponseStatus"`

	HotelStaticInfo *HotelStaticInfo `json:"HotelStaticInfo"`
}

type HotelStaticInfo struct {

	GeoInfo *HotelStaticGeoInfo `json:"GeoInfo"`
}

type HotelStaticGeoInfo struct {

	City *HotelStaticGeoInfoCity `json:"City"`
}

type HotelStaticGeoInfoCity struct {

	Code string `json:"Code"`
	Name string `json:"Name"`
}

type AvailabilityHotelRequest struct {
	ServiceRequest

	SearchCandidate *SearchCandidate `json:"SearchCandidate"`
	Settings *Settings `json:"Settings"`
}

func (m *AvailabilityHotelRequest) GenerateRequestedUrl() string {
	return m.ServiceRequest.GenerateRequestedUrl()
}


type ReservationSaveResponse struct {

	ResponseStatus *ResponseStatus `json:"ResponseStatus"`

	HotelReservations *HotelReservationResponses `json:"HotelReservations"`
}

func (m *ReservationSaveResponse) IsSuccess() bool {
	return m.ResponseStatus.IsSuccess() && strings.ToUpper(m.HotelReservations.HotelReservation.ResStatus ) == "S"
}

type HotelReservationResponses struct {

	HotelReservation *HotelReservationResponse `json:"HotelReservation"`
}

type HotelReservationResponse struct {

	ResGlobalInfo *ResGlobalInfoResponse `json:"ResGlobalInfo"`
	ResStatus string `json:"ResStatus"`
}

type ResGlobalInfoResponse struct {

	CancelPenalties []*CancelPenalty `json:"CancelPenalties"`
	Total *Total `json:"Total"`
	ReservationIds []*ReservationId `json:"HotelReservationIDs"`
}

type ReservationId struct {

	Type string `json:"ResID_Type"`
	Value string `json:"ResID_Value"`
}

type CancelPenalty struct {

	AmountPercent *AmountPercent `json:"AmountPercent"`
	Start string `json:"Start"`
	End string `json:"End"`
}

type AmountPercent struct {

	Amount float32 `json:"Amount"`
	CurrencyCode string `json:"CurrencyCode"`
}


type ReservationSubmitRequest struct {
	ServiceRequest

	ReservationPayment *ReservationPayment `json:"ReservationPayment"`

	TimeStamp string `json:"TimeStamp"`
	Version float32 `json:"Version"`
	PrimaryLangId string `json:"PrimaryLangID"`
}

func (m *ReservationSubmitRequest) GenerateRequestedUrl() string {
	return m.ServiceRequest.GenerateRequestedUrl()
}

type CancellationRequest struct {
	ServiceRequest

	UniqueId []*UniqueId `json:"UniqueID"`

	TimeStamp string `json:"TimeStamp"`
	Version float32 `json:"Version"`
	PrimaryLangId string `json:"PrimaryLangID"`
}

func (m *CancellationRequest) GenerateRequestedUrl() string {
	return m.ServiceRequest.GenerateRequestedUrl()
}

type CancellationResponse struct {

	ResponseStatus *ResponseStatus `json:"ResponseStatus"`

	Errors []*ResponseError `json:"Errors"`
}

func (m *CancellationResponse) IsSuccess() bool {
	return m.ResponseStatus.IsSuccess() && len(m.Errors) == 0
}

type ReservationSubmitResponse struct {

	ResponseStatus *ResponseStatus `json:"ResponseStatus"`
	ReservationPayment *ReservationPayment `json:ReservationPayment`

	Errors []*ResponseError `json:"Errors"`
}

func (m *ReservationSubmitResponse) IsSuccess() bool {
	return m.ResponseStatus.IsSuccess() && len(m.Errors) == 0  &&  m.ReservationPayment != nil && m.ReservationPayment.ReservationId != nil
}

type ResponseError struct {

	Type string `json:"Type"`
	ShortText string `json:"ShortText"`
	Code string `json:"Code"`
	Value string `json:"Value"`
}

type ReservationPayment struct {

	ReservationId *UniqueId `json:"ReservationID"`
	PaymentDetail []*PaymentDetail `json:"PaymentDetail"`
}

type PaymentDetail struct {

	ChannelAccount *ChannelAccount `json:"ChannelAccount"`
	PaymentAmount *PaymentAmount `json:"PaymentAmount"`
	GuaranteeIndicator bool `json:"GuaranteeIndicator"`
	GuaranteeTypeCode string `json:"GuaranteeTypeCode"`
	PaymentType string `json:"PaymentType"`
}

type PaymentAmount struct {

	Amount float32 `json:"Amount"`
	CurrencyCode string `json:"CurrencyCode"`
}

type ChannelAccount struct {

	ChannelAccountIndicator bool `json:"ChannelAccountIndicator"`
}


type ReservationSaveRequest struct {
	ServiceRequest

	UniqueIds []*UniqueId `json:"UniqueID"`
	HotelReservations *HotelReservations `json:"HotelReservations"`

	TimeStamp string `json:"TimeStamp"`
	Version float32 `json:"Version"`
	PrimaryLangId string `json:"PrimaryLangID"`
}

func (m *ReservationSaveRequest) GenerateRequestedUrl() string {
	return m.ServiceRequest.GenerateRequestedUrl()
}

type UniqueId struct {
	Type string `json:"Type"`
	Id string `json:"ID"`
}

type HotelReservations struct {

	HotelReservation *HotelReservation `json:"HotelReservation"`
}

type HotelReservation struct {

	RoomStays *RoomStays `json:"RoomStays"`
	ResGuests *ResGuests `json:"ResGuests"`
	ResGlobalInfo *ResGlobalInfo `json:"ResGlobalInfo"`
}

type ResGlobalInfo struct {

	GuestCounts *GuestCounts `json:"GuestCounts"`
	TimeSpan *TimeSpan `json:"TimeSpan"`
	SpecialRequests []*SpecialRequest `json:"SpecialRequests"`
	Total *Total `json:"Total"`
	Extension *ResGlobalInfoExtension `json:"TPA_Extensions"`
}

type ResGlobalInfoExtension struct {

	Invoice *Invoice `json:"Invoice"`
	Deposit *Deposit `json:"Deposit"`
}

type Deposit struct {
	IsUseAnticipation bool `json:"IsUseAnticipation"`
}

type Invoice struct {

	ContactInfo *ContactInfo `json:"ContactInfo"`
}

type ContactInfo struct {

	PersonName string `json:"PersonName"`
	Telephone []*Telephone `json:"Telephone"`
	Email string `json:"Email"`
	PostAddress *PostAddress `json:"PostAddress"`
	Body string `json:"Body"`
	FullDescription string `json:"FullDescription"`
	ShortDescription string `json:"ShortDescription"`
	Title string `json:"Title"`

}

type PostAddress struct {
	AddressLine string `json:"AddressLine"`
	PostalCode string `json:"PostalCode"`
}

type Total struct {

	Extensions []*TotalExtension `json:"Extensions"`

	ExclusiveAmount float32 `json:"ExclusiveAmount"`
	InclusiveAmount float32 `json:"InclusiveAmount"`
	CurrencyCode string `json:"CurrencyCode"`
}

func (m *Total) GetTotal(currencyCode string)(inclusive, exclusive float32) {

	if strings.ToUpper(m.CurrencyCode) == strings.ToUpper(currencyCode) {
		inclusive, exclusive = m.InclusiveAmount, m.ExclusiveAmount
	} else {

		if extension := m.GetExtension(currencyCode); extension != nil {
			inclusive, exclusive = extension.InclusiveAmount, extension.ExclusiveAmount
		}
	}

	return
}

func (m *Total) GetExtension(currencyCode string) *TotalExtension {

	extension := From(m.Extensions).Where(func(item interface{}) bool {
	 return strings.ToUpper(item.(*TotalExtension).CurrencyCode) == strings.ToUpper(currencyCode)
	}).First()

	if extension == nil {
		return nil
	} else {
		return extension.(*TotalExtension)
	}
}

type TotalExtension struct {

	ExclusiveAmount float32 `json:"ExclusiveAmount"`
	InclusiveAmount float32 `json:"InclusiveAmount"`
	CurrencyCode string `json:"CurrencyCode"`
}

type TimeSpan struct {

	Start string `json:"Start"`
	End string `json:"End"`
}

type GuestCounts struct {

	GuestCount *GuestCount `json:"GuestCount"`
}

type GuestCount struct {

	Count int `json:"Count"`
}

type ResGuests struct {

	ResGuest *ResGuest `json:"ResGuest"`
}

type ResGuest struct {

	Profiles *Profiles `json:"Profiles"`
	Extension *ResGuestExtension `json:"TPA_Extensions"`
	ArrivalTime string `json:"ArrivalTime"`
}

type ResGuestExtension struct {

	LateArrivalTime string `json:"LateArrivalTime"`
}

type Profiles struct {

	ProfileInfo *ProfileInfo `json:"ProfileInfo"`
}

type ProfileInfo struct {

	Profile *Profile `json:"Profile"`
}

type Profile struct {

	Customer *Customer `json:"Customer"`
}

type Customer struct {

	Names []*PersonName `json:"PersonName"`
	ContactPerson *ContactPerson `json:"ContactPerson"`
}

type ContactPerson struct {

	PersonName *PersonName `json:"PersonName"`
	Telephone []*Telephone `json:"Telephone"`
	Email string `json:"Email"`
	ContactType string `json:"ContactType"`
}

type Telephone struct {

	PhoneTechType string `json:"PhoneTechType"`
	PhoneNumber string `json:"PhoneNumber"`
}

type PersonName struct {

	Name string `json:"Name"`
}

type RoomStays struct {

	RoomStay *RoomStay `json:"RoomStay"`
}

type RoomStay struct {

	RoomTypes *RoomTypes `json:"RoomTypes"`
	RatePlans *RatePlans `json:"RatePlans"`
	BasicPropertyInfo *BasicPropertyInfo  `json:"BasicPropertyInfo"`
}

type BasicPropertyInfo struct {
	HotelCode string `json:"HotelCode"`
}

type RatePlans struct {

	RatePlan *RatePlan `json:"RatePlan"`
}

type RatePlan struct {

	RoomId string `json:"RoomID"`
	RatePlanCategory string `json:"RatePlanCategory"`
	PrepaidIndicator string `json:"PrepaidIndicator"`
	//RatePlanCode string `json:"RatePlanCode"`
}

type RoomTypes struct {

	RoomType *RoomType
}

type RoomType struct {

	NumberOfUnits int
}

type PreReservationCheckRequest struct {
	ServiceRequest

	AvailRequestSegments *AvailRequestSegments `json:"AvailRequestSegments"`
}

func (m *PreReservationCheckRequest) GenerateRequestedUrl() string {
	return m.ServiceRequest.GenerateRequestedUrl()
}


type AvailRequestSegments struct {

	AvailRequestSegment *AvailRequestSegment `json:"AvailRequestSegment"`

	TimeStamp string `json:"TimeStamp"`
	Version float32 `json:"Version"`
	PrimaryLangId string `json:"PrimaryLangID"`
	TransactionIdentifier string `json:"TransactionIdentifier"`
}

type AvailRequestSegment struct {

	HotelSearchCriteria *HotelSearchCriteria `json:"HotelSearchCriteria"`
}

type HotelSearchCriteria struct {

	Criterion *Criterion `json:"Criterion"`
}

type Criterion struct {

	HotelRef *HotelRef `json:"HotelRef"`
	StayDateRange *StayDateRange `json:"StayDateRange"`

	RatePlanCandidates *RatePlanCandidates `json:"RatePlanCandidates"`
	RoomStayCandidates *RoomStayCandidates `json:"RoomStayCandidates"`

	Extension *CriterionExtension `json:"TPA_Extensions"`
}

type CriterionExtension struct {

	LateArrivalTime string `json:"LateArrivalTime"`
	DisplayCurrency string `json:"DisplayCurrency"`
	SpecialRequests []*SpecialRequest `json:"SpecialRequests"`
}

type SpecialRequest struct {

	Text string `json:"Text"`
	Name string `json:"Name"`
	ParagraphNumber string `json:"ParagraphNumber"`
	RequestCode string `json:"RequestCode"`
	CodeContext string `json:"CodeContext"`
}

type RoomStayCandidates struct {

	RoomStayCandidate *RoomStayCandidate `json:"RoomStayCandidate"`
}

type RoomStayCandidate struct {

	GuestCounts *GuestCounts `json:"GuestCounts"`

	Quantity int `json:"Quantity"`
}

type RatePlanCandidates struct {

	RatePlanCandidate *RatePlanCandidate `json:"RatePlanCandidate"`
}

type RatePlanCandidate struct {

	RoomId string `json:"RoomID"`
	RatePlanCategory string `json:"RatePlanCategory"`
	PrepaidIndicator bool `json:"PrepaidIndicator"`
}

type StayDateRange struct {

	Start string `json:"Start"`
	End string `json:"End"`
}

type HotelRef struct {

	HotelCode string `json:"HotelCode"`
}


type PreReservationCheckResponse struct {

	ResponseStatus *ResponseStatus `json:"ResponseStatus"`

	RoomStays *PreReservationRoomStays `json:"RoomStays"`
}

func (m *PreReservationCheckResponse) IsSuccess() bool {
	return m.ResponseStatus.IsSuccess() && m.RoomStays != nil
}

type PreReservationRoomStays struct {

	RoomStay *PreReservationRoomStay `json:"RoomStay"`
}

type PreReservationRoomStay struct {

	RatePlans *PreReservationRatePlans `json:"RatePlans"`
	RoomRates *RoomRates `json:"RoomRates"`
	RoomStayTotal *RoomStayTotal `json:"Total"`
}

type PreReservationRatePlans struct {

	RatePlan *PreReservationRatePlan `json:"RatePlan"`
}

type PreReservationRatePlan struct {

	RoomId string `json:"RoomID"`
}

type RoomRates struct {
}

type RoomStayTotal struct {

	ExclusiveAmount float32 `json:"ExclusiveAmount"`
	InclusiveAmount float32 `json:"InclusiveAmount"`
	CurrencyCode string `json:"CurrencyCode"`
}

type AvalabilityCityRequest struct {
	ServiceRequest

	SearchTypeEntity      *SearchTypeEntity      `json:"SearchTypeEntity"`
	PublicSearchParameter *PublicSearchParameter `json:"PublicSearchParameter"`
	Settings              *Settings              `json:"Settings"`

	FacilityEntity *FacilityEntity `json:"FacilityEntity"`

	SupplierHotelIds []string `json:"-"`
	International bool `json:"-"`
}

func (m *AvalabilityCityRequest) PopulateHotelList() {

	var hotelList bytes.Buffer

	for _, supplierHotelId := range m.SupplierHotelIds {

		hotelId, _, _ := ExtractCtripHotelId(supplierHotelId)

		if hotelId != "" {
			if hotelList.Len() > 0 {
				hotelList.WriteString(",")
			}
			hotelList.WriteString(hotelId)
		}
	}

	m.PublicSearchParameter.HotelList = hotelList.String()
}


func (m *AvalabilityCityRequest) Clone() *AvalabilityCityRequest {
	var avalabilityCityRequest *AvalabilityCityRequest
	roomresutils.Clone(m, &avalabilityCityRequest)
	return avalabilityCityRequest
}

func (m *AvalabilityCityRequest) GenerateRequestedUrl() string {
	return m.ServiceRequest.GenerateRequestedUrl()
}

type FacilityEntity struct {
	IsJustifyConfirm string `json:"IsJustifyConfirm"`
}

type SearchTypeEntity struct {
	SearchType string `json:"SearchType"`

	HotelCount int    `json:"HotelCount"`
	/*
	not required as per new spec

	PageIndex  int    `json:"PageIndex"`
	*/
}

type PublicSearchParameter struct {
	CityCode int    `json:"City"`
	CheckIn  string `json:"CheckInDate"`
	CheckOut string `json:"CheckOutDate"`
	HotelList string `json:"HotelList"`
	FilterRoomByPerson string `json:"FilterRoomByPerson"`
	OnlyPPPrice bool `json:"OnlyPPPrice"`
	OnlyFGPrice bool `json:"OnlyFGPrice"`
}

type Settings struct {
	DisplayCurrency   string `json:"DisplayCurrency"`
	IsShowNonBookable string `json:"IsShowNonBookable"`
	PrimaryLangID     string `json:"PrimaryLangID"`
}


type AvailabilityCityResponse struct {

	ResponseStatus *ResponseStatus `json:"ResponseStatus"`

	Items []*HotelSearchItem `json:"HotelDataLists"`
}

type ResponseStatus struct {
	Status string `json:"Ack"`
}

func (m *ResponseStatus) IsSuccess() bool {
	return strings.ToUpper(m.Status) == "SUCCESS"
}

type HotelSearchItem struct {
	Details *HotelSearchItemDetails `json:"HotelStatusEntity"`
}

type HotelSearchItemDetails struct {

	HotelId int64 `json:"Hotel"`
	MinPrice float32 `json:"MinPrice_MyCurrency"`
	MinPriceRoomRef int64 `json:"MinPriceRoom"`

	SupplierHotelId string `json:"-"`
}

type AvailabilityHotelResponse struct {

	ResponseStatus *ResponseStatus `json:"ResponseStatus"`

	RoomPriceItems []*RoomPriceItem `json:"RoomPriceItems"`
}

type RoomPriceItem struct {

	RoomTypeId int64 `json:"RoomTypeID"`

	RoomPriceInfos []*RoomPriceInfo `json:"RoomPriceInfos"`
}

type RoomPriceInfo struct {

	CancelPolicyInfos []*CancelPolicyInfo `json:"CancelPolicyInfos"`

	PriceInfos []*PriceInfo `json:"PriceInfos"`

	DailyPrices []*DailyPrice `json:"DailyPrices"`

	RoomId int64 `json:"RoomID"`
	RoomName string `json:"RoomName"`
}

type DailyPrice struct {

	MealInfo *MealInfo `json:"MealInfo"`
}

type MealInfo struct {

	NumberOfBreakfast int `json:"NumberOfBreakfast"`
	NumberOfLunch int `json:"NumberOfLunch"`
	NumberOfDinner int `json:"NumberOfDinner"`
}

type CancelPolicyInfo struct {

	Start string `json:"Start"`
	End string `json:"End"`

	StartDate time.Time `json:"-"`
	EndDate time.Time `json:"-"`

	PenaltyAmount []*PenaltyAmount `json:"PenaltyAmount"`
}

type PenaltyAmount struct {

	Type string `json:"Type"`
	Amount float32 `json:"Amount"`
	Currency string `json:"Currency"`
}

type PriceInfo struct {

	Prices []*Price `json:"Prices"`

	PayType string `json:"PayType"`
	RatePlanCategory string `json:"RatePlanCategory"`
}

type Price struct {

	Type string `json:"Type"`
	ExclusiveAmount float32 `json:"ExclusiveAmount"`
	InclusiveAmount float32 `json:"InclusiveAmount"`
	Currency string `json:"Currency"`
}
