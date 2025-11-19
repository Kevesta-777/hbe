package model

import (
	"bytes"
	attraction2 "roomres/model/attraction"
	"strings"
	"time"
)

type AttractionDestinationSearchRequest struct {
	Query string `json:"query"`
}

type GetAttractionBookingRequest struct {
	BookingId string
}

type AttractionSearchRequest struct {
	From string `json:"from"`
	To   string `json:"to"`

	Paxes []*attraction2.Pax `json:"paxes"`

	Destination  string  `json:"destination"`
	ActivityCode string  `json:"activityCode"`
	ActivityName string  `json:"ActivityName"`
	HotelCode    string  `json:"hotelCode"`
	Latitude     float32 `json:"latitude"`
	Longitude    float32 `json:"longitude"`

	SegmentCodes             []int `json:"segmentCodes"`
	ActivityTypeCode         int   `json:"activityType"`
	DurationCode             int   `json:"durationCode"`
	RecommendActivityCode    int   `json:"recommendActivityCode"`
	ThemeCode                int   `json:"themeCode"`
	SpecialistTourTargetCode int   `json:"specialistTourTargetCode"`
	SupplierCode             int   `json:"supplierCode"`

	MaxPrice float32 `json:"maxPrice"`
	MinPrice float32 `json:"minPrice"`

	PageIndex int `json:"pageIndex"`
	PageSize  int `json:"pageSize"`

	Order string `json:"order"`
}

type AttractionSearchResponse struct {
	Result *AttractionSearchResult `json:"result"`
	Error  interface{}             `json:"errors"`
}

type AttractionDetailRequest struct {
	From string `json:"from"`
	To   string `json:"to"`

	ActivityCode string        `json:"activityCode"`
	ModalityCode string        `json:"modalityCode"`
	Paxes        []*PaxRequest `json:"paxes"`
}

type AttractionDetailResponse struct {
	Result *ActivityDetail `json:"result"`
	Error  interface{}     `json:"errors"`
}

type AttractionSummaryResponse struct {
	AttractionId    int              `json:"attractionId"`
	AttractionName  string           `json:"attractionName"`
	AttractionCode  string           `json:"attractionCode"`
	DestinationCode string           `json:"destinationCode"`
	Description     string           `json:"description"`
	Images          []*ActivityImage `json:"images"`
}

type AttractionBookingRequest struct {
	AgencyId          int           `json:"agencyId"`
	UserId            int           `json:"userId"`
	BookingGroupCode  string        `json:"bookingGroupCode"`
	GuestTotalPrice   float32       `json:"guestTotalPrice"`
	HotelExternalCode string        `json:"hotelExternalCode"`
	ItineraryId       int           `json:"itineraryId"`
	ItineraryCode     string        `json:"itineraryCode"`
	From              string        `json:"from"`
	To                string        `json:"to"`
	RateKey           string        `json:"rateKey"`
	ActivityCode      string        `json:"activityCode"`
	ModalityCode      string        `json:"modalityCode"`
	Sessions          string        `json:"sessions"`
	Paxes             []*PaxRequest `json:"paxes"`
	Email             string        `json:"email"`
	Phone             string        `json:"phone"`
	Title             string        `json:"title"`
	Currency          string        `json:"currency"`
	Total             float32       `json:"total"`
	UseTemplate       bool          `json:"useTemplate"`

	Answers []*attraction2.Answer `json:"answers"`
}

type AttractionBookingResponse struct {
	Booking *attraction2.Booking `json:"booking"`
	Errors  []*attraction2.Error `json:"errors"`
}

type AttractionBooking struct {
}

type PaxRequest struct {
	Age       int    `json:"age"`
	Firstname string `json:"firstname,omitempty"`
	Lastname  string `json:"lastname,omitempty"`
	Type      string `json:"type,omitempty"`
}

type AttractionSearchResult struct {
	Pagination *ActivityPagination `json:"pagination"`
	Activities []*ActivitySimple   `json:"activities"`
}

type ActivityPagination struct {
	ItemsPerPage int `json:"itemsPerPage"`
	Page         int `json:"page"`
	TotalItems   int `json:"totalItems,omitempty"`
}

type ActivitySimple struct {
	Code            string                 `json:"code"`
	Name            string                 `json:"name"`
	ActivityCode    string                 `json:"activityCode"`
	TopModalityCode string                 `json:"topModalityCode"`
	Type            string                 `json:"type"`
	CountryCode     string                 `json:"countryCode"`
	CountryName     string                 `json:"countryName"`
	DestinationCode string                 `json:"destinationCode"`
	DestinationName string                 `json:"destinationName"`
	Currency        string                 `json:"currency"`
	CurrencyName    string                 `json:"currencyName"`
	ModalityCount   int                    `json:"modalityCount"`
	Content         *ActivityContentSimple `json:"content"`
	PaxAmounts      []*ActivityPaxAmount   `json:"amountsFrom"`
}

type ActivityDetail struct {
	Code            string               `json:"code"`
	Name            string               `json:"name"`
	ActivityCode    string               `json:"activityCode"`
	Type            string               `json:"type"`
	CountryCode     string               `json:"countryCode"`
	CountryName     string               `json:"countryName"`
	DestinationCode string               `json:"destinationCode"`
	DestinationName string               `json:"destinationName"`
	Currency        string               `json:"currency"`
	CurrencyName    string               `json:"currencyName"`
	ModalityCount   int                  `json:"modalityCount"`
	PaxAmounts      []*ActivityPaxAmount `json:"amountsFrom"`
	Modalities      []*Modality          `json:"modalities"`
	Content         *ActivityContent     `json:"content"`
	OperationDays   []string             `json:"operationDays"`

	GstInfo     *GstResponse      `json:"gstInfo,omitempty"`
	LoyaltyInfo *LoyaltyHotelInfo `json:"loyaltyInfo,omitempty"`
}

func (m *ActivityDetail) GetMainImage() *ActivityImageUrl {

	if len(m.Modalities) == 0 ||
		m.Content == nil ||
		len(m.Content.Images) == 0 {

		return nil
	}

	for _, imageUrl := range m.Content.Images[0].Urls {

		if imageUrl.SizeType == "LARGE2" || imageUrl.SizeType == "LARGE" {

			return imageUrl
		}
	}

	return nil
}

func (m *ActivityDetail) GetMainImageUrl() string {

	if mainImage := m.GetMainImage(); mainImage != nil {

		return mainImage.Resource
	}

	return ""
}

func (m *ActivityDetail) GetAddress() string {

	var address bytes.Buffer

	address.WriteString(m.DestinationName)
	address.WriteString(", ")
	address.WriteString(m.CountryName)

	return address.String()
}

type Modality struct {
	Code                 string                        `json:"code"`
	Name                 string                        `json:"name"`
	DurationValue        float32                       `json:"durationValue"`
	DurationMetric       string                        `json:"durationMetric"`
	Questions            []*attraction2.Question       `json:"questions"`
	Comments             []string                      `json:"comments"`
	SupplierInformation  string                        `json:"supplierInformation"`
	ProviderInformation  string                        `json:"providerInformation"`
	DestinationCode      string                        `json:"destinationCode"`
	RateCode             string                        `json:"rateCode"`
	Rates                []*ActivityRate               `json:"rates"`
	Languages            []string                      `json:"languages"`
	Contract             *ActivityContract             `json:"contract"`
	PaxAmount            []*ActivityPaxAmount          `json:"amountsFrom"`
	CancellationPolicies []*ActivityCancellationPolicy `json:"cancellationPolicies"`
	UniqueIdentifier     string                        `json:"uniqueIdentifier"`
	AmountUnitType       string                        `json:"amountUnitType"`
}

type ActivityRate struct {
	RateCode    string        `json:"rateCode"`
	RateClass   string        `json:"rateClass"`
	Name        string        `json:"name"`
	RateDetails []*RateDetail `json:"rateDetails"`
}

type RateDetail struct {
	RateKey             string               `json:"rateKey"`
	OperationDates      []*OperationDate     `json:"operationDates"`
	MinimumDuration     string               `json:"minimumDuration"`
	MaximumDuration     string               `json:"maximumDuration"`
	TotalProviderAmount *TotalAmount         `json:"-"`
	TotalAmount         *TotalAmount         `json:"totalAmount"`
	PaxAmounts          []*ActivityPaxAmount `json:"paxAmounts"`
	Sessions            []*Session           `json:"sessions"`
	Languages           []*Language          `json:"languages"`
}

type Language struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type Session struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type TotalAmount struct {
	Amount               float32 `json:"amount"`
	BoxOfficeAmount      float32 `json:"boxOfficeAmount"`
	MandatoryApplyAmount bool    `json:"mandatoryApplyAmount"`
}

type OperationDate struct {
	From                 string                        `json:"from"`
	To                   string                        `json:"to"`
	CancellationPolicies []*ActivityCancellationPolicy `json:"cancellationPolicies"`
}

type ActivityCancellationPolicy struct {
	DateFrom time.Time `json:"dateFrom"`
	Amount   float32   `json:"amount"`
}

type ActivityContract struct {
	IncomingOffice int    `json:"incomingOffice"`
	Code           int    `json:"code"`
	Name           string `json:"name"`
}

type ActivityContentSimple struct {
	Name                  string              `json:"name"`
	Images                []*ActivityImage    `json:"images"`
	Scheduling            *ActivityScheduling `json:"scheduling"`
	ActivityFactsheetType string              `json:"activityFactsheetType"`
	ActivityCode          string              `json:"activityCode"`
	ModalityCode          string              `json:"modalityCode"`
	ModalityName          string              `json:"modalityName"`
	ContentId             string              `json:"contentId"`
	Description           string              `json:"description"`
	Summary               string              `json:"summary"`
}

type ActivityContent struct {
	Name                  string              `json:"name"`
	Images                []*ActivityImage    `json:"images"`
	Scheduling            *ActivityScheduling `json:"scheduling"`
	ActivityFactsheetType string              `json:"activityFactsheetType"`
	ActivityCode          string              `json:"activityCode"`
	ModalityCode          string              `json:"modalityCode"`
	ModalityName          string              `json:"modalityName"`
	ContentId             string              `json:"contentId"`
	Description           string              `json:"description"`
	Summary               string              `json:"summary"`
	Highlights            []string            `json:"highlights"`
	Location              *ActivityLocation   `json:"location"`
	Lat                   float32             `json:"lat"`
	Lon                   float32             `json:"lon"`
}

type ActivityLocation struct {
	EndPoints      []*LocationPoint `json:"endPoints"`
	StartingPoints []*LocationPoint `json:"startingPoints"`
}

type LocationPoint struct {
	Type         string        `json:"type"`
	MeetingPoint *MeetingPoint `json:"meetingPoint"`
}

type MeetingPoint struct {
	Type        string  `json:"type"`
	Latitude    float32 `json:"latitude"`
	Longitude   float32 `json:"longitude"`
	Address     string  `json:"address"`
	Country     string  `json:"country"`
	Destination string  `json:"destination"`
	City        string  `json:"city"`
	Zip         string  `json:"zip"`
	Description string  `json:"description"`
}

type ActivityImage struct {
	Urls []*ActivityImageUrl `json:"urls"`
}

func (m *ActivityImage) FilterImageUrls() {

	if len(m.Urls) < 2 {
		return
	}

	filtersUrls := []*ActivityImageUrl{}

	for _, urlImage := range m.Urls {

		if strings.ToUpper(urlImage.SizeType) == "SMALL" {
			continue
		}

		filtersUrls = append(filtersUrls, urlImage)
	}

	m.Urls = filtersUrls
}

type ActivityImageUrl struct {
	Dpi      int    `json:"dpi"`
	Height   int    `json:"height"`
	Width    int    `json:"width"`
	Resource string `json:"resource"`
	SizeType string `json:"sizeType"`
}

type ActivityScheduling struct {
	DurationValue  float32           `json:"durationValue"`
	DurationMetric string            `json:"durationMetric"`
	Opened         []*ActivityOpened `json:"opened"`
}

type ActivityOpened struct {
	OpeningTime string    `json:"openingTime"`
	CloseTime   string    `json:"closeTime"`
	WeekDays    []*string `json:"weekDays"`
}

type ActivityPaxAmount struct {
	PaxType              string  `json:"paxType"`
	AgeFrom              int     `json:"ageFrom"`
	AgeTo                int     `json:"ageTo"`
	Amount               float32 `json:"amount"`
	BoxOfficeAmount      float32 `json:"boxOfficeAmount"`
	MandatoryApplyAmount bool    `json:"mandatoryApplyAmount"`
}

func (m *ActivityPaxAmount) GetPaxType() string {
	return m.PaxType
}

type IPaxType interface {
	GetPaxType() string
}

func IsAdult(paxType IPaxType) bool {
	return strings.ToUpper(paxType.GetPaxType()) == "ADULT"
}

type AttractionDestination struct {
	Id          string `json:"id"`
	Type        string `json:"type"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	CountryCode string `json:"countryCode"`
	CountryName string `json:"column:countryName"`
	GeoCodes    string `json:"geoCodes"`
}

type SegmentationGroup struct {
	Code     int        `json:"code"`
	Name     string     `json:"name"`
	Segments []*Segment `json:"segments"`
}

type Segment struct {
	Code int    `json:"code"`
	Name string `json:"name"`
}
