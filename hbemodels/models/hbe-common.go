package models

import (
	"bytes"
	"encoding/json"
	"fmt"
	"roomres/repository"
	"roomres/utils"
	roomresutils "roomres/utils"
	"sort"
	"strconv"
	"strings"
	"time"

	. "github.com/ahmetb/go-linq"
)

const LayoutYYYMMDD string = "2006-01-02"

const (
	EAN               = 1
	GTA               = 2
	Hotelbeds         = 3
	EANPKG            = 5
	Agoda             = 6
	JAC               = 7
	DOTW              = 9
	TeamAmerica       = 10
	Restel            = 11
	Hoteldo           = 12
	Webbeds           = 14
	DerbyFlightcentre = 15
	RapidOTA          = 18
	RapidPKG          = 19
	GetARoom          = 21
	DOTWPromo         = 25
	CarRental         = 22
	HotelCollect      = 23
	DirectSupplier    = 26
	Dida              = 27
)

func IsConfirmationCancellationRequired(providerId int) bool {
	return providerId == JAC || providerId == Agoda
}

const (
	GenderMaleEnum        = 1
	GenderFemaleEnum      = 2
	GenderUnspecifiedEnum = 3
)

const (
	BookingStatusConfirmedEnum     = 5
	BookingStatusPendingEnum       = 3
	BookingStatusFailedEnum        = 7
	BookingStatusFailedRestartEnum = 8
)

type ICommissionProvider interface {
	ReloadCommissions()
	CalculateSellRate(netRate float32) float32
	CalculateCommission(commission float32) float32
}

type HotelProviderSettings struct {
	ProviderId int
	UserName   string
	SecretKey  string
	SiteId     string
	ApiKey     string

	ProfileCurrency string
	ProfileCountry  string

	AuthEndPoint       string
	AuthRefreshEndPont string
	ServiceEndPoint    string

	Metadata string

	SearchEndPoint                          string
	PreBookEndPoint                         string
	BookingConfirmationEndPoint             string
	BookingCancellationEndPoint             string
	BookingCancellationConfirmationEndPoint string
	BookingSpecialRequestEndPoint           string
	BookingDetailsEndpoint                  string
	BookingReportEndpoint                   string
	PropertyDetailsEndpoint                 string
	CheckRatesEndPoint                      string

	HotelsPerBatch  int
	NumberOfThreads int
	SmartTimeout    int

	CreditCardInfo *CreditCardInfo

	CommissionProvider                  ICommissionProvider
	RepositoryFactory                   *repository.RepositoryFactory
	ProviderActivityLogTaskQueueManager *utils.TaskManager
}

type IHotelBookingProvider interface {
	Init()
	SearchRequest(hotelSearchRequest *HotelSearchRequest) *HotelSearchResponse
	MakeBooking(bookingRequest *BookingRequest) *BookingResponse
	CancelBooking(bookingCancelRequest *BookingCancelRequest) *BookingCancelResponse
	CancelBookingConfirm(bookingCancelConfirmationRequest *BookingCancelConfirmationRequest) *BookingCancelConfirmationResponse
	SendSpecialRequest(specialRequestRequest *BookingSpecialRequestRequest) *BookingSpecialRequestResponse
	GetRoomCxl(roomCxlRequest *RoomCxlRequest) *RoomCxlResponse
	GetBookingInfo(request *BookingInfoRequest) *BookingInfoResponse
	FindBookingInfo(request *FindBookingInfoRequest) *BookingInfoResponse
	ListBookingReport(request *BookingReportRequest) *BookingReportResponse
}

type BookingReportRequest struct {
	BaseRequest

	BookingDateFrom time.Time
	BookingDateTo   time.Time

	BookingIndexFrom int
	BookingIndexTo   int
}

type BookingReportResponse struct {
	Bookings     []*BookingReport
	MoreBookings bool
}

type BookingReport struct {
	Ref         string
	InternalRef string

	CheckIn     time.Time
	CheckOut    time.Time
	BookingDate time.Time

	HotelSupplierRef string
	HotelName        string
	CityName         string

	StatusRaw string
	Status    BookingReportStatus

	NoRooms int

	Total              float32
	Refunded           float32
	Currency           string
	Detail             string
	SupplierBookingUrl string

	CancellationPolicy string
	FreeCancellation   string

	BookNowPayLaterDate roomresutils.NullTime
}

type BookingReportStatus int

const (
	BookingReportStatusConfirmed    BookingReportStatus = 0
	BookingReportStatusNotConfirmed BookingReportStatus = 1
	BookingReportStatusUndefined    BookingReportStatus = 2
)

type BookingInfoDetails int

const (
	BookingInfoDetailsBookingUrl = 1 << iota
)

type BaseRequest struct {
	SessionId string `json:"SessionId"`
	IpAddress string `json:"IpAddress"`
	UserAgent string `json:"UserAgent"`

	AgencyId   int `json:"AgencyId"`
	UserId     int `json:"UserId"`
	ProviderId int `json:"ProviderId"`
}

type BookingInfoRequest struct {
	BaseRequest

	InternalBookingId int `json:"InternalBookingId"`

	BookingId    string `json:"BookingId"`
	BookingEmail string `json:"BookingEmail"`
	HotelId      int    `json:"HotelId"`
	CurrencyCode string `json:"CurrencyCode"`
	SupplierRef  string `json:"SupplierRef"`

	BookingInfoDetails int `json:"BookingInfoDetails"`

	CancelledAt roomresutils.NullTime `gorm:"column:cancelled_at"`
}

type FindBookingInfoRequest struct {
	BaseRequest

	RoomResBookingId string `json:"RoomResBookingId"`
	BookingDate      string `json:"BookingDate"`
}

type BookingInfoResponse struct {
	HotelSupplierId  string `xml:"HotelSupplierId"`
	HotelPhoneNumber string `xml:"HotelPhoneNumber"`

	BookingUrl string `xml:"BookingUrl"`

	BookingId               string                    `json:"BookingId"`
	CancellationId          string                    `json:"CancellationId"`
	Status                  string                    `json:"Status"`
	Country                 string                    `json:"Country"`
	City                    string                    `json:"City"`
	Hotel                   string                    `json:"Hotel"`
	HotelId                 string                    `json:"HotelId"`
	CheckIn                 string                    `json:"CheckIn"`
	CheckOut                string                    `json:"CheckOut"`
	RoomType                string                    `json:"RoomType"`
	RoomsNo                 int                       `json:"RoomsNo"`
	RatePlan                string                    `json:"RatePlan"`
	RateType                string                    `json:"RateType"`
	NetAmount               float32                   `json:"NetAmount"`
	Tax                     float32                   `json:"Tax"`
	Fee                     float32                   `json:"Fee"`
	TotalAmount             float32                   `json:"TotalAmount"`
	Currency                string                    `json:"Currency"`
	Detail                  string                    `json:"Detail"`
	PaidAmount              float32                   `json:"PaidAmount"`
	PaidCurrency            string                    `json:"PaidCurrency"`
	Guests                  []*Guest                  `json:"Guests"`
	Contact                 *Guest                    `json:"Contact"`
	PaxInfo                 *PaxInfo                  `json:"PaxInfo"`
	NonRefundableDateRanges []*NonRefundableDateRange `json:"nonrefundable_date_ranges"`
	BookNowPayLaterDate     string                    `json:"bookNowPayLater"`

	VehRetResponse *VehRetResponse `json:"vehRetResponse"`
}

type VehRetResponse struct {
	RoomresID            string  `json:"roomresID"`
	Vendor               string  `json:"vendor"`
	VendorCompanyName    string  `json:"vendorCompanyName"`
	VendorTravelSelector string  `json:"vendorTravelSelector"`
	PickupTime           string  `json:"pickupTime"`
	ReturnTime           string  `json:"returnTime"`
	PickupLocation       string  `json:"pickupLocation"`
	ReturnLocation       string  `json:"returnLocation"`
	VehicleModel         string  `json:"vehicleModel"`
	VehiclePicture       string  `json:"vehiclePicture"`
	TotalChargeCurrency  string  `json:"totalChargeCurrency"`
	TotalChargeAmount    float32 `json:"totalChargeAmount"`
	PaymentRule          string  `json:"paymentRule"`
	BookingStatus        string  `json:"bookingStatus"`
	ProductInformation   string  `json:"productInformation"`
}

type NonRefundableDateRange struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

type RoomCxlRequest struct {
	BaseRequest

	HotelId string `json:"HotelId"`
	RoomRef string `json:"RoomRef"`
}

type RoomCxlResponse struct {
	Description string `json:"Description"`
}

type BookingCancelRequest struct {
	BaseRequest

	Email string `json:"email"`

	InternalRef string `json:"InternalRef"`
	Ref         string `json:"Ref"`

	RoomConfirmationRefs []string `json:"RoomConfirmationRefs"`
}

type BookingCancelResponse struct {
	Status         string          `json:"Status"`
	InternalRef    string          `json:"InternalRef"`
	Ref            string          `json:"Ref"`
	CancelRef      string          `json:"CancelRef"`
	RoomCancelRefs []string        `json:"RoomCancelRefs"`
	PolicyText     string          `json:"PolicyText"`
	Payment        *Payment        `json:"Payment"`
	Refund         *Payment        `json:"Refund"`
	ErrorMessages  []*ErrorMessage `json:"ErrorMessages"`
}

type Payment struct {
	Currency        string  `json:"Currency"`
	AmountInclusive float32 `json:"AmountInclusive"`
}

type BookingCancelConfirmationRequest struct {
	BaseRequest

	InternalRef          string   `json:"InternalRef"`
	Ref                  string   `json:"Ref"`
	CancelRef            string   `json:"CancelRef"`
	RoomConfirmationRefs []string `json:"RoomConfirmationRefs"`
	CancelReason         int      `json:"CancelReason"`
	Refund               *Payment `json:"Refund"`
}

type BookingCancelConfirmationResponse struct {
	Status        string          `json:"Status"`
	ErrorMessages []*ErrorMessage `json:"ErrorMessages"`

	CancelRef      string   `json:"CancelRef"`
	RoomCancelRefs []string `json:"RoomCancelRefs"`
}

type BookingRequest struct {
	BaseRequest

	InternalRef string        `json:"InternalRef"`
	CheckIn     string        `json:"CheckIn"`
	CheckOut    string        `json:"CheckOut"`
	Total       float32       `json:"Total"`
	Hotel       *BookingHotel `json:"Hotel"`

	CancellationDeadline string `json:"CancellationDeadline"`

	IdAddress      string          `json:"IP"`
	Customer       *Customer       `json:"Customer"`
	CreditCardInfo *CreditCardInfo `json:"CreditCardInfo"`

	StrategyGroupId int `json:"strategyGroupId"`
}

func (m *BookingRequest) GetLos() int {
	los, _ := roomresutils.CalculateLos(m.CheckIn, m.CheckOut)
	return los
}

type BookingResponse struct {
	BookingStatus   int                         `json:"BookingStatus"`
	Booking         *Booking                    `json:"Booking"`
	Category        string                      `json:"Category"`
	NewTotalPrice   float32                     `json:"NewTotalPrice"`
	ErrorMessages   []*ErrorMessage             `json:"ErrorMessages"`
	ProviderBooking map[string]*json.RawMessage `json:"ProviderBooking"`
	BookingLog      map[string]*json.RawMessage `json:"BookingLog"`
}

type BookingSpecialRequestRequest struct {
	BaseRequest

	InternalRef    string `json:"InternalRef"`
	Ref            string `json:"Ref"`
	SpecialRequest string `json:"SpecialRequest"`
}

type BookingSpecialRequestResponse struct {
	Status        string          `json:"Status"`
	ErrorMessages []*ErrorMessage `json:"ErrorMessages"`
}

type ErrorMessage struct {
	Code    string `json:"Code"`
	Message string `json:"Message"`
}

type Booking struct {
	Ref               string  `json:"BookingRef"`
	ItineraryId       string  `json:"ItineraryId"`
	SupplierReference string  `json:"SupplierReference"`
	SupplierName      string  `json:"SupplierName"`
	SelfServiceUrl    string  `json:"SelfServiceUrl"`
	Total             float32 `json:"Total"`

	Rooms []*BookingResponseRoom `json:"Rooms"`

	CancellationPolicy     string `json:"CancellationPolicy"`
	FreeCancellationPolicy string `json:"FreeCancellationPolicy"`

	Notes []string `json:"Notes"`
}

type BookingResponseRoom struct {
	ConfirmationNumber string `json:"ConfirmationNumber"`
	BedType            string `json:"BedType"`
	RateCode           string `json:"RateCode"`
}

type CreditCardInfo struct {
	CardType       string `json:"CardType"`
	Number         string `json:"Number"`
	Last4          string `json:"last4"`
	ExpiryDate     string `json:"ExpiryDate"`
	Cvc            string `json:"Cvc"`
	HolderName     string `json:"HolderName"`
	CountryOfIssue string `json:"CountryOfIssue"`
	IssuingBank    string `json:"IssuingBank"`
}

type BookingHotel struct {
	HotelId string `json:"HotelId"`

	Rooms []*BookingRoom `json:"Rooms"`
}

type BookingRoom struct {
	Ref       string `json:"Ref"`
	BedTypeId string `json:"bedTypeId"`

	Count          int    `json:"Count"`
	Adults         int    `json:"Adults"`
	Children       int    `json:"Children"`
	Cots           int    `json:"Cots"`
	SpecialRequest string `json:"SpecialRequest"`

	Guests []*Guest `json:"Guests"`
}

type Guest struct {
	Primary              bool   `json:"Primary"`
	Title                string `json:"Title"`
	FirstName            string `json:"FirstName"`
	LastName             string `json:"LastName"`
	Email                string `json:"Email,omitempty"`
	Phone                string `json:"Phone,omitempty"`
	Address              string `json:"Address,omitempty"`
	CountryOfPassport    string `json:"CountryOfPassport"`
	CountryOfNationality string `json:"CountryOfNationality"`
	Gender               int    `json:"Gender"`
	IsAdult              bool   `json:"IsAdult"`
	Age                  int    `json:"Age"`

	CountryOfResidencyInternalCode   string `json:"-"`
	CountryOfNationalityInternalCode string `json:"-"`

	OriginalOrderIndex int `json:"-"`
}

func PopulateOriginalOrderIndex(guests []*Guest) []*Guest {

	for i, v := range guests {

		v.OriginalOrderIndex = i
	}

	return guests
}

type PaxInfo struct {
	RoomCount int   `json:"RoomCount"`
	Adults    int   `json:"Adults"`
	Children  int   `json:"Children"`
	ChildAges []int `json:"ChildAges"`
}

type Customer struct {
	Title     string `json:"Title"`
	FirstName string `json:"FirstName"`
	LastName  string `json:"LastName"`
	Email     string `json:"Email"`

	PhoneCountryCode string `json:"PhoneCountryCode"`
	PhoneAreaCode    string `json:"PhoneAreaCode"`
	PhoneNumber      string `json:"PhoneNumber"`
}

type Rate struct {
	PerNight     float32
	PerNightBase float32
	Total        float32
	CurrecyCode  string

	BillableTotal float32

	NightlyRateTotal    float32
	SurchargeTotal      float32
	CommissionableTotal float32
	GrossProfitOnline   float32

	MinimumSellingTotal float32

	LoyaltyPoints     float32
	EarningRate       float32
	CommissionMessage string

	OriginalTotal          float32
	OriginalSurchargeTotal float32
}

type Hotel struct {
	HotelId                    string
	AllPaxNamesRequired        bool
	CheapestRoom               *RoomType
	RoomTypes                  []*RoomType
	Notes                      string
	TripAdvisorRating          float32
	TripAdvisorRatingUrl       string
	TripAdvisorReviewCount     int
	CheckInInstructions        string
	SpecialCheckInInstructions string
	PoliciesText               string `json:"policiesText"`
	FeesText                   string `json:"feesText"`
	RenovationsText            string `json:"renovationsText"`

	BillableCurrency string

	CustomTag string

	PaymentOptions []*repository.CardOption

	ProviderId int
}

func (m *Hotel) GetTripAdvisorRatingUrl() string {
	return strings.Replace(m.TripAdvisorRatingUrl, "http://", "https://", 1)
}

func (m *Hotel) IsRateDefined() bool {
	return m.CheapestRoom != nil && m.CheapestRoom.Rate != nil
}

type HotelSearchResponse struct {
	Hotels        []*Hotel
	ErrorMessages []*ErrorMessage `json:"ErrorMessages"`
}

func (m *HotelSearchResponse) LowestRate() float32 {
	if m.Hotels == nil || len(m.Hotels) == 0 {
		return 0
	}

	hotel := m.Hotels[0]
	if hotel == nil || hotel.CheapestRoom == nil || hotel.CheapestRoom.Rate == nil {
		return 0
	}

	return hotel.CheapestRoom.Rate.Total
}

func (m *HotelSearchResponse) ProviderId() int {
	if m.Hotels == nil || len(m.Hotels) == 0 {
		return 0
	}

	hotel := m.Hotels[0]

	if hotel == nil {
		return 0
	}

	return hotel.ProviderId
}

type RoomRequest struct {
	Adults             int         `json:"adults"`
	Children           int         `json:"children"`
	Cots               int         `json:"cots"`
	ChildAges          []*ChildAge `json:"childages"`
	RequestedBedTypeId string      `json:"requestedBedTypeId"`
}

func CheckDifferentCapacities(roomRequests []*RoomRequest) bool {

	roomRequest := roomRequests[0]

	for i := 1; i < len(roomRequests); i++ {

		item := roomRequests[i]

		if item.Adults != roomRequest.Adults ||
			item.Children != roomRequest.Children ||
			item.Cots != roomRequest.Cots ||
			len(item.ChildAges) != len(roomRequest.ChildAges) ||
			func() bool {

				var itemAges, requestAges []*ChildAge

				From(item.ChildAges).Sort(func(i interface{}, j interface{}) bool {
					return i.(*ChildAge).Age > j.(*ChildAge).Age
				}).ToSlice(&itemAges)

				From(roomRequest.ChildAges).Sort(func(i interface{}, j interface{}) bool {
					return i.(*ChildAge).Age > j.(*ChildAge).Age
				}).ToSlice(&requestAges)

				for i := 0; i < len(itemAges); i++ {
					if itemAges[i].Age != requestAges[i].Age {
						return true
					}
				}
				return false

			}() {

			return true
		}
	}

	return false
}

func FindMaxCapacityRoomRequest_old(roomRequests []*RoomRequest) *RoomRequest {

	if len(roomRequests) == 0 {
		return nil
	}

	roomRequest := roomRequests[0]

	for i := 1; i < len(roomRequests); i++ {

		tmp := roomRequests[i]

		if roomRequest.Adults < tmp.Adults ||
			(roomRequest.Adults == tmp.Adults && roomRequest.Children < tmp.Children) ||
			(roomRequest.Adults == tmp.Adults && roomRequest.Children == tmp.Children &&
				len(roomRequest.ChildAges) < len(tmp.ChildAges)) ||
			(roomRequest.Adults == tmp.Adults && roomRequest.Children == tmp.Children &&
				len(roomRequest.ChildAges) == len(tmp.ChildAges) && roomRequest.Cots < tmp.Cots) {

			roomRequest = tmp
		}
	}

	return roomRequest
}

func FindMaxCapacityRoomRequest(roomRequests []*RoomRequest) *RoomRequest {

	if len(roomRequests) == 0 {
		return nil
	}

	roomRequest := roomRequests[0]
	maxCapacityRoomRequest := roomRequests[0]

	for i := 1; i < len(roomRequests); i++ {

		tmp := roomRequests[i]

		if roomRequest.Adults < tmp.Adults ||
			(roomRequest.Adults == tmp.Adults && roomRequest.Children < tmp.Children) ||
			(roomRequest.Adults == tmp.Adults && roomRequest.Children == tmp.Children &&
				len(roomRequest.ChildAges) < len(tmp.ChildAges)) ||
			(roomRequest.Adults == tmp.Adults && roomRequest.Children == tmp.Children &&
				len(roomRequest.ChildAges) == len(tmp.ChildAges) && roomRequest.Cots < tmp.Cots) {

			roomRequest = tmp
		}

		if maxCapacityRoomRequest.Adults+maxCapacityRoomRequest.Children < tmp.Adults+tmp.Children {

			maxCapacityRoomRequest = tmp
		}
	}

	maxChildAges := []int{}
	for _, roomRequest := range roomRequests {

		for i, age := range roomRequest.ChildAges {

			if i >= len(maxChildAges) {
				maxChildAges = append(maxChildAges, age.Age)
			} else {

				if maxChildAges[i] < age.Age {
					maxChildAges[i] = age.Age
				}
			}
		}
	}

	sort.Ints(maxChildAges)

	maxRoomRequest := &RoomRequest{
		Adults:             roomRequest.Adults,
		Children:           roomRequest.Children,
		Cots:               roomRequest.Cots,
		ChildAges:          []*ChildAge{},
		RequestedBedTypeId: roomRequest.RequestedBedTypeId,
	}

	if roomRequest.ChildAges != nil {
		maxRoomRequest.ChildAges = append(maxRoomRequest.ChildAges, roomRequest.ChildAges...)
	}

	if maxRoomRequest.Adults+maxRoomRequest.Children < maxCapacityRoomRequest.Adults+maxCapacityRoomRequest.Children {

		if maxRoomRequest.Children < maxCapacityRoomRequest.Children {

			maxRoomRequest.Children += maxCapacityRoomRequest.Adults + maxCapacityRoomRequest.Children - maxRoomRequest.Adults - maxRoomRequest.Children
		}

		for len(maxRoomRequest.ChildAges) < maxRoomRequest.Children {

			minMaxAge := 5

			if len(maxChildAges) > 0 {

				minMaxAge = maxChildAges[0]

				if len(maxChildAges) > 1 {

					maxChildAges = maxChildAges[1:]
				}
			}

			maxRoomRequest.ChildAges = append(maxRoomRequest.ChildAges, &ChildAge{Age: minMaxAge})
		}
	}

	return maxRoomRequest
}

type ChildAge struct {
	Age int `json:"age"`
}

type HotelSearchRequest struct {
	BaseRequest

	CheckIn          string         `json:"CheckIn"`
	CheckOut         string         `json:"CheckOut"`
	RequestedRooms   []*RoomRequest `json:"Rooms"`
	Lat              float32        `json:"Lat"`
	Lon              float32        `json:"Lon"`
	HotelIds         []string       `json:"HotelIds"`
	ExternalRefs     []string       `json:"ExternalRefs"`
	CurrencyCode     string         `json:"CurrencyCode"`
	SpecificRoomRefs []string       `json:"SpecificRoomRefs"`
	Details          bool           `json:"Details"`
	Packaging        bool           `json:"Packaging"`

	SortType string `json:"SortType"`

	AutocompleteId     string `json:"AutocompleteId"`
	HotelFilterId      string `json:"HotelFilterId"`
	RecommendationOnly bool   `json:"RecommendationOnly"`

	SingleHotelSearch bool `json:"-"`
	SingleHotelFilter bool `json:"-"`
	SingleHotelId     int  `json:"-"`

	MaxPrice    float32   `json:"MaxPrice"`
	MinPrice    float32   `json:"MinPrice"`
	StarRatings []float32 `json:"StarRatings"`

	PageIndex int `json:"PageIndex"`
	PageSize  int `json:"PageSize"`

	RoomId       string `json:"RoomId"`
	RoomRateCode string `json:"RoomRateCode"`

	ForceRate bool `json:"forceRate"`
	Check     bool `json:"check"`

	ActionId        string `json:"actId"`
	StrategyGroupId int    `json:"strategyGroupId"`

	Filter *HotelSearchRequestFilter `json:"filter"` //poi23423423|fac3453456|nbr34545

	PriceCategories *PriceCategories `json:"priceCategories"`
}

type HotelSearchRequestFilter struct {
	Pois            []string `json:"p"`
	Neighbours      []string `json:"n"`
	Facilities      []string `json:"f"`
	PropertyTypes   []string `json:"pt"`
	Accessibilities []string `json:"a"`
}

type PriceCategories struct {
	PriceCategoryItems []*PriceCategory `json:"items"`
}

type PriceCategory struct {
	From       int `json:"from"`
	To         int `json:"to"`
	ItemsCount int `json:"itemsCount"`
}

func (m *HotelSearchRequest) RetreiveSpecificRoomRefs() bool {
	return len(m.SpecificRoomRefs) > 0
}

func (m *HotelSearchRequest) SpecificRoomRefsOk(roomRef string) bool {

	if len(m.SpecificRoomRefs) == 0 {
		return true
	}

	return m.CheckSpecificRoomRefs(roomRef)
}

func (m *HotelSearchRequest) CheckSpecificRoomRefs(roomRef string) bool {

	for _, ref := range m.SpecificRoomRefs {

		if ref == roomRef {
			return true
		}
	}

	return false
}

func ConvertToDate(dateStr string) time.Time {
	date, _ := time.Parse(roomresutils.LayoutYYYYMMDD, dateStr)
	return date
}

func (m *HotelSearchRequest) CheckInTime() time.Time {
	return ConvertToDate(m.CheckIn)
}

func (m *HotelSearchRequest) CheckOutTime() time.Time {
	return ConvertToDate(m.CheckOut)
}

func (m *HotelSearchRequest) GetCacheKeyLevel1() string {

	keyItems := []string{
		strconv.Itoa(m.AgencyId),
		m.AutocompleteId,
		m.HotelFilterId,
		strconv.FormatBool(m.RecommendationOnly),
		strconv.FormatBool(m.Packaging),
		m.SortType,
		m.CheckIn,
		m.CheckOut,
		strconv.Itoa(m.PageIndex),
		strconv.Itoa(m.PageSize),
		fmt.Sprintf("%.2f", m.MinPrice),
		fmt.Sprintf("%.2f", m.MaxPrice),
		m.GetStarRatingsKey(),
		m.GetRequestedRoomsKey(),
		m.GetFilterKey(),
		m.GetPriceCategoriesKey(),
		strconv.Itoa(m.StrategyGroupId),
	}

	return strings.Join(keyItems, "-")
}

func (m *HotelSearchRequest) GetCacheKeyLevel2() string {

	keyItems := []string{
		strconv.Itoa(m.AgencyId),
		m.AutocompleteId,
		m.CheckIn,
		m.CheckOut,
		strconv.FormatBool(m.Packaging),
		m.GetRequestedRoomsKey(),
		strconv.Itoa(m.StrategyGroupId),
	}

	return strings.Join(keyItems, "-")
}

func (m *HotelSearchRequest) GetFilterKey() string {

	items := []string{}

	if m.Filter != nil {

		if len(m.Filter.Pois) > 0 {

			items = append(items, "poi")

			for _, poi := range m.Filter.Pois {

				items = append(items, poi)
			}
		}

		if len(m.Filter.Neighbours) > 0 {

			items = append(items, "nbr")

			for _, nbr := range m.Filter.Neighbours {

				items = append(items, nbr)
			}
		}

		if len(m.Filter.Facilities) > 0 {

			items = append(items, "fac")

			for _, fac := range m.Filter.Facilities {

				items = append(items, fac)
			}
		}

		if len(m.Filter.PropertyTypes) > 0 {

			items = append(items, "pt")

			for _, pt := range m.Filter.PropertyTypes {

				items = append(items, pt)
			}
		}

		if len(m.Filter.Accessibilities) > 0 {

			items = append(items, "a")

			for _, a := range m.Filter.Accessibilities {

				items = append(items, a)
			}
		}
	}

	return strings.Join(items, "-")
}

func (m *HotelSearchRequest) GetPriceCategoriesKey() string {

	var key bytes.Buffer

	if m.PriceCategories != nil {

		if len(m.PriceCategories.PriceCategoryItems) > 0 {

			for _, priceCategory := range m.PriceCategories.PriceCategoryItems {
				key.WriteString(strconv.Itoa(priceCategory.From))
				key.WriteString("-")
				key.WriteString(strconv.Itoa(priceCategory.To))
				key.WriteString("-")
				key.WriteString(strconv.Itoa(priceCategory.ItemsCount))
				key.WriteString("-")
			}
		}
	}

	return key.String()
}

func (m *HotelSearchRequest) GetStarRatingsKey() string {

	var key bytes.Buffer

	for _, starRating := range m.StarRatings {
		key.WriteString(fmt.Sprintf("%.2f-", starRating))
	}

	return key.String()
}

func (m *HotelSearchRequest) GetRequestedRoomsKey() string {

	var key bytes.Buffer

	for _, room := range m.RequestedRooms {
		key.WriteString(strconv.Itoa(room.Adults))
		key.WriteString("-")
		key.WriteString(strconv.Itoa(room.Children))
		key.WriteString("-")
		key.WriteString(strconv.Itoa(room.Cots))
		key.WriteString("-")
		for _, age := range room.ChildAges {
			key.WriteString(strconv.Itoa(age.Age))
			key.WriteString("-")
		}
	}

	return key.String()
}

func (m *HotelSearchRequest) GetLos() int {
	los, _ := roomresutils.CalculateLos(m.CheckIn, m.CheckOut)
	return los
}

func (m *HotelSearchRequest) Clone() *HotelSearchRequest {
	var searchRequest *HotelSearchRequest
	roomresutils.Clone(m, &searchRequest)
	return searchRequest
}

func (m *HotelSearchRequest) CheckTreshold(hours int) bool {

	var checkInTime time.Time
	var err error

	checkInTime, err = time.Parse(LayoutYYYMMDD, m.CheckIn)

	if err != nil {
		panic(err.Error())
	}

	loc, err1 := time.LoadLocation("Australia/Sydney")
	if err1 != nil {
		panic(err1.Error())
	}

	now := time.Now().In(loc)

	return checkInTime.After(now.Add(time.Duration(int64(time.Hour) * int64(hours))))
}

func PopulateHotelTotals(hotels []*Hotel, numOfRooms int, numOfNights int) {

	for _, hotel := range hotels {

		if hotel.CheapestRoom != nil {
			PopulateRoomTotals([]*RoomType{hotel.CheapestRoom}, numOfRooms, numOfNights)
		}
		PopulateRoomTotals(hotel.RoomTypes, numOfRooms, numOfNights)
	}
}

func PopulateRoomTotals(roomTypes []*RoomType, numOfRooms int, numOfNights int) {

	for _, roomType := range roomTypes {

		roomType.Nights = numOfNights

		PopulateRateTotals(roomType.Rate, numOfRooms, numOfNights)
	}
}

func PopulateRateTotals(rate *Rate, numOfRooms int, numOfNights int) {

	rate.Total = CalculateTotal(numOfRooms, numOfNights, rate.PerNight)
}

func CalculateTotal(numOfRooms int, numOfNights int, ratePerNight float32) float32 {
	return float32(numOfRooms*numOfNights) * ratePerNight
}
