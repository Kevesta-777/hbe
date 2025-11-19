package dotw

import (
	"encoding/xml"
	roomresutils "roomres/utils"
	"strings"
	"time"
)

const (
	DotwProviderId      int = 9
	DotwPromoProviderId int = 25
	//CurrencyCode       int = 373
	RateBasisBreakfast int = 1331

	DotwHotelPrefix string = "dotw_"
)

var IsoLayout string = "2006-01-02"
var DDMMYYYYLayout string = "02/01/2006"
var DateTimeLayout string = "2006-01-02 15:04:05"
var CxlEndDate string = "2099-12-31T00:00:00"

type CxlPolicyItem struct {
	FromDefined bool
	From        time.Time

	ToDefined bool
	To        time.Time

	Charge           float32
	CancelRestricted bool
}

type RoomTypeRef struct {
	Allocation        string             `json:"allocation"`
	RoomTypeCode      string             `json:"roomtypecode"`
	RateBasisId       int                `json:"ratebasisid"`
	RateBasisRunNo    int                `json:"ratebasisrunno"`
	ValidForOccupancy *ValidForOccupancy `json:"validForOccupancy"`
	RequiredPaxNames  int                `json:"RequiredPaxNames"`
}

type RoomTypeRefs struct {
	Refs []*RoomTypeRef `json:"refs"`
}

type BasicRequest struct {
	XMLName xml.Name `xml:"customer"`

	UserName    string `xml:"username"`
	Password    string `xml:"password"`
	CompanyCode string `xml:"id"`
	Source      string `xml:"source"`
	Product     string `xml:"product,omitempty"`
}

type BasicAction struct {
	ActionName string `xml:"command,attr"`
}

type BookingCancelRequest struct {
	BasicRequest

	ActionBookingCancel *ActionBookingCancel `xml:"request"`
}

type ActionBookingCancel struct {
	BasicAction

	BookingCancelDetails *BookingCancelDetails `xml:"bookingDetails"`
}

type BookingCancelDetails struct {
	BookingType int    `xml:"bookingType"`
	BookingCode string `xml:"bookingCode"`
	Confirm     string `xml:"confirm"`

	Service *RequestService `xml:"testPricesAndAllocation>service,omitempty"`
}

type RequestService struct {
	ReferenceNumber string  `xml:"referencenumber,attr"`
	PenaltyApplied  float32 `xml:"penaltyApplied"`
}

type BookingConfirmRequest struct {
	BasicRequest

	ActionBookingConfirm *ActionBookingConfirm `xml:"request"`
}

type ActionBookingConfirm struct {
	BasicAction

	BookingRequestDetails *BookingRequestDetails `xml:"bookingDetails"`
}

type BookingSaveRequest struct {
	BasicRequest

	ActionBookingSave *ActionBookingSave `xml:"request"`
}

type ActionBookingSave struct {
	BasicAction

	BookingRequestDetails *BookingRequestDetails `xml:"bookingDetails"`
}

type HotelSearchRequest struct {
	BasicRequest

	ActionGetRooms *ActionGetRooms `xml:"request"`
}

type ActionGetRooms struct {
	BasicAction

	BookingDetails *BookingDetails `xml:"bookingDetails"`
}

type SearchRequest struct {
	BasicRequest

	ActionSearchHotels *ActionSearchHotels `xml:"request"`
}

func (m *SearchRequest) Clone() *SearchRequest {
	var searchRequest *SearchRequest
	roomresutils.Clone(m, &searchRequest)
	return searchRequest
}

type ActionSearchHotels struct {
	BasicAction

	BookingDetails  *BookingDetails  `xml:"bookingDetails"`
	RequestedResult *RequestedResult `xml:"return"`

	CityCode string   `xml:"-"`
	HotelIds []string `xml:"-"`
}

func (m *ActionSearchHotels) PopulateRequestedHotelIds() {

	m.RequestedResult = &RequestedResult{
		Filters: &Filters{

			XmlnsA: "http://us.dotwconnect.com/xsd/atomicCondition",
			XmlnsC: "http://us.dotwconnect.com/xsd/complexCondition",

			Condition: &ComplexCondition{
				Conditions: func() []*AtomicCondition {

					conditions := []*AtomicCondition{}

					conditions = append(conditions, &AtomicCondition{
						FieldName: "hotelId",
						FieldTest: "in",
						FieldValues: func() []string {

							hotelIds := []string{}

							for _, supplierHotelId := range m.HotelIds {

								hotelId, _ := ExtractDotwHotelId(supplierHotelId)

								hotelIds = append(hotelIds, hotelId)
							}

							return hotelIds
						}(),
					})

					return conditions
				}(),
			},
		},
	}
}

type BasicResponse struct {
	XMLName xml.Name `xml:"result"`

	Command     string  `xml:"command,attr"`
	ElapsedTime float64 `xml:"elapsedTime,attr"`

	Successful string `xml:"successful"`

	BasicResponseRequest *BasicResponseRequest `xml:"request"`
}

func (m *BasicResponse) IsSuccesful() bool {
	return strings.ToUpper(m.Successful) == "TRUE"
}

func (m *BasicResponse) IsFailure() bool {
	return m.BasicResponseRequest != nil && strings.ToUpper(m.BasicResponseRequest.Successful) == "FALSE"
}

type BasicResponseRequest struct {
	Successful string `xml:"successful"`
}

type BookingCancelResponse struct {
	BasicResponse

	Services []*Service `xml:"services>service"`
}

type Service struct {
	RunNo int    `xml:"runno,attr"`
	Code  string `xml:"code,attr"`

	CancellationPenalty *CancellationPenalty `xml:"cancellationPenalty"`
}

type CancellationPenalty struct {
	Charge *Amount `xml:"charge"`
}

type BookingConfirmResponse struct {
	BasicResponse

	ReturnedCode string `xml:"returnedCode"`

	Bookings []*Booking `xml:"bookings>booking"`
}

type Booking struct {
	RunNo                  int     `xml:"runno,attr"`
	BookingCode            string  `xml:"bookingCode"`
	BookingReferenceNumber string  `xml:"bookingReferenceNumber"`
	BookingStatus          int     `xml:"bookingStatus"`
	Price                  *Amount `xml:"price"`
}

type BookingSaveResponse struct {
	BasicResponse

	ReturnedCode         string                `xml:"returnedCode"`
	ReturnedServiceCodes *ReturnedServiceCodes `xml:"returnedServiceCodes"`
}

type ReturnedServiceCodes struct {
	Count               int                    `xml:"count"`
	ReturnedServiceCode []*ReturnedServiceCode `xml:"returnedServiceCode"`
}

type ReturnedServiceCode struct {
	RunNo int    `xml:"runno"`
	Code  string `xml:",chardata"`
}

type HotelSearchResponse struct {
	BasicResponse

	CurrencyCode string `xml:"currencyShort"`
	Hotel        *Hotel `xml:"hotel"`
}

type Hotel struct {
	HotelId   string       `xml:"id,attr"`
	AllowBook string       `xml:"allowBook"`
	Rooms     []*HotelRoom `xml:"rooms>room"`
}

type SearchResponse struct {
	BasicResponse

	Items []*SearchResultItem `xml:"hotels>hotel"`
}

type SearchResultItem struct {
	HotelId string       `xml:"hotelid,attr"`
	Rooms   []*HotelRoom `xml:"rooms>room"`
}

func (m *SearchResultItem) FindBestRateBasis() (bestRoom *HotelRoom, bestRoomType *HotelRoomType, bestRateBasis *RateBasis) {

	for _, room := range m.Rooms {
		for _, roomType := range room.RoomTypes {
			for _, rateBasis := range roomType.RateBases {

				if bestRateBasis == nil || rateBasis.Total.Value < bestRateBasis.Total.Value {

					bestRoom = room
					bestRoomType = roomType
					bestRateBasis = rateBasis
				}
			}
		}
	}

	return
}

type HotelRoom struct {
	Adults    int `xml:"adults,attr"`
	Children  int `xml:"children,attr"`
	Extrabeds int `xml:"extrabeds,attr"`

	RoomTypes []*HotelRoomType `xml:"roomType"`
}

type HotelRoomType struct {
	RoomTypeCode string       `xml:"roomtypecode,attr"`
	Name         string       `xml:"name"`
	RateBases    []*RateBasis `xml:"rateBases>rateBasis"`
	Twin         string       `xml:"twin"`
	RoomInfo     *RoomInfo    `xml:"roomInfo"`
}

func (m *HotelRoomType) IsTwin() bool {
	return strings.ToUpper(m.Twin) == "YES"
}

type RoomInfo struct {
	MaxOccupancy         int `xml:"maxOccupancy"`
	MaxAdult             int `xml:"maxAdult"`
	MaxAdultWithChildren int `xml:"maxAdultWithChildren"`
	MaxChildren          int `xml:"maxChildren"`
}

type RateBasis struct {
	Id                  int       `xml:"id,attr"`
	RateType            *RateType `xml:"rateType"`
	Total               *Amount   `xml:"total"`
	TotalMinimumSelling *Amount   `xml:"totalMinimumSelling"`

	RunNo int `xml:"runno,attr"`

	Status string `xml:"status"`

	PassengerNamesRequired int    `xml:"passengerNamesRequiredForBooking"`
	AllocationDetails      string `xml:"allocationDetails"`

	CancellationRules []*CancellationRule `xml:"cancellationRules>rule"`

	Notes *TariffNotes `xml:"tariffNotes"`

	ValidForOccupancy *ValidForOccupancy `xml:"validForOccupancy"`

	ChangedOccupancy string `xml:"changedOccupancy"`

	MealInclusions []*MealInclusion `xml:"dates>date>including>includedMeal"`

	RoomType *HotelRoomType `xml:"-"`
}

func (m *RateBasis) IsChecked() bool {
	return strings.ToUpper(m.Status) == "CHECKED"
}

type MealInclusion struct {
	MealName string `xml:"mealName"`
}

type TariffNotes struct {
	Text string `xml:",chardata"`
}

type ValidForOccupancy struct {
	Adults           int    `xml:"adults" json:"adults"`
	Children         int    `xml:"children" json:"children"`
	ExtraBed         int    `xml:"extraBed" json:"extraBed"`
	ExtraBedOccupant string `xml:"extraBedOccupant" json:"extraBedOccupant"`
}

func (m *ValidForOccupancy) IsAdultExtraBed() bool {
	return strings.ToUpper(m.ExtraBedOccupant) == "ADULT"
}

type CancellationRule struct {
	DateFromRaw      string    `xml:"fromDate"`
	DateFromDetails  string    `xml:"fromDateDetails"`
	DateFrom         time.Time `xml:"-"`
	DateToRaw        string    `xml:"toDate"`
	DateToDetails    string    `xml:"toDateDetails"`
	DateTo           time.Time `xml:"-"`
	CancelCharge     *Amount   `xml:"cancelCharge"`
	Charge           *Amount   `xml:"charge"`
	NoShowPolicy     string    `xml:"noShowPolicy"`
	CancelRestricted bool      `xml:"cancelRestricted"`
}

func (m *CancellationRule) GetChargeAmount() float32 {

	if m.Charge != nil {
		return m.Charge.Value
	} else if m.CancelCharge != nil {
		return m.CancelCharge.Value
	}

	return 0.0
}

func (m *CancellationRule) IsNonRefundable(now time.Time) bool {

	if len(m.DateToRaw) > 0 {

		return m.IsFOC()

	} else if len(m.DateFromRaw) > 0 {

		return m.IsFOC()

	}

	return m.IsFOC()
}

func (m *CancellationRule) IsFOC() bool {

	return (m.Charge == nil || m.Charge.Value == 0) &&
		(m.CancelCharge == nil || m.CancelCharge.Value == 0)
}

type Amount struct {
	Value float32 `xml:",chardata"`
}

type RateType struct {
	Currency int `xml:"currencyid,attr"`
	Code     int `xml:",chardata"`
}

type RequestedResult struct {
	Filters *Filters `xml:"filters"`
}

type Filters struct {
	XmlnsA string `xml:"xmlns:a,attr"`
	XmlnsC string `xml:"xmlns:c,attr"`

	Condition *ComplexCondition `xml:"c:condition"`
}

type AtomicCondition struct {
	FieldName   string   `xml:"fieldName"`
	FieldTest   string   `xml:"fieldTest"`
	FieldValues []string `xml:"fieldValues>fieldValue"`
}

type ComplexCondition struct {
	Conditions []*AtomicCondition `xml:"a:condition"`
}

type BookingRequestDetails struct {
	FromDate string `xml:"fromDate"`
	ToDate   string `xml:"toDate"`
	Currency int    `xml:"currency"`

	ProductId          string `xml:"productId"`
	InternalBookingRef string `xml:"customerReference"`

	Rooms *BookingRooms `xml:"rooms"`

	CityCode string `xml:"-"`
}

type BookingRooms struct {
	No        string         `xml:"no,attr"`
	RoomItems []*BookingRoom `xml:"room"`
}

type BookingRoom struct {
	RunNo string `xml:"runno,attr"`

	RoomTypeCode      string `xml:"roomTypeCode"`
	SelectedRateBasis int    `xml:"selectedRateBasis"`
	AllocationDetails string `xml:"allocationDetails"`

	Adults         int             `xml:"adultsCode"`
	ActualAdults   int             `xml:"actualAdults"`
	Children       *Children       `xml:"children"`
	ActualChildren *ActualChildren `xml:"actualChildren"`

	ExtraBed int `xml:"extraBed"`

	Passengers        []*Passenger     `xml:"passengersDetails>passenger"`
	SpecialRequests   *SpecialRequests `xml:"specialRequests"`
	BeddingPreference int              `xml:"beddingPreference"`
}

type Passenger struct {
	Leading    string `xml:"leading,attr"`
	Salutation int    `xml:"salutation"`
	FirstName  string `xml:"firstName"`
	LastName   string `xml:"lastName"`
	//PassengerNationality string `xml:"passengerNationality"`
}

type SpecialRequests struct {
	Count int `xml:"count,attr"`
}

type BookingDetails struct {
	FromDate string `xml:"fromDate"`
	ToDate   string `xml:"toDate"`
	Currency int    `xml:"currency"`

	Rooms *Rooms `xml:"rooms"`

	ProductId string `xml:"productId,omitempty"`

	CityCode string `xml:"-"`
}

type Rooms struct {
	No        string  `xml:"no,attr"`
	RoomItems []*Room `xml:"room"`
}

type Room struct {
	RunNo string `xml:"runno,attr"`

	Adults                      int       `xml:"adultsCode"`
	Children                    *Children `xml:"children"`
	RateBasis                   int       `xml:"rateBasis"`
	PassengerNationality        int       `xml:"passengerNationality"`
	PassengerCountryOfResidence int       `xml:"passengerCountryOfResidence"`

	RoomTypeSelected *RoomTypeSelected `xml:"roomTypeSelected,omitempty"`
}

type RoomTypeSelected struct {
	RateTypeCode      string `xml:"code"`
	SelectedRateBasis int    `xml:"selectedRateBasis"`
	AllocationDetails string `xml:"allocationDetails"`
}

type Children struct {
	No string `xml:"no,attr"`

	Items []*Child `xml:"child"`
}

type ActualChildren struct {
	No string `xml:"no,attr"`

	Items []*Child `xml:"actualChild"`
}

type Child struct {
	RunNo string `xml:"runno,attr"`
	Age   int    `xml:",chardata"`
}

type SearchBookingsRequest struct {
	BasicRequest

	ActionSearchBookings *ActionSearchBookings `xml:"request"`
}

type ActionSearchBookings struct {
	BasicAction

	SearchBookingsRequestDetail *SearchBookingsRequestDetail `xml:"bookingDetails"`
}

type SearchBookingsRequestDetail struct {
	BookingType int          `xml:"bookingType"`
	ServiceDate *ServiceDate `xml:"serviceDate"`
}

type BookingDetailRequest struct {
	BasicRequest

	ActionBookingDetail *ActionBookingDetail `xml:"request"`
}

type ActionBookingDetail struct {
	BasicAction

	BookingsDetailRequestParam *BookingsDetailRequestParam `xml:"bookingDetails"`
}

type BookingsDetailRequestParam struct {
	BookingType int    `xml:"bookingType"`
	BookingCode string `xml:"bookingCode"`
}

type ServiceDate struct {
	Type string `xml:"type,attr"`
	From string `xml:"from"`
	To   string `xml:"to"`
}
type SearchBookingsResponse struct {
	BasicResponse

	Bookings []*BookingItem `xml:"bookings>booking"`
}

type BookingItem struct {
	BookingCode   string        `xml:"bookingCode"`
	StatusCode    string        `xml:"status"`
	BookingDate   string        `xml:"bookingDate"`
	ItineraryCode string        `xml:"itineraryCode"`
	Passesngers   []*Passenger2 `xml:"passengersDetails"`
}

type BookingDetailResponse struct {
	BasicResponse

	Product *Product `xml:"product"`
}

type Product struct {
	Booked                 string              `xml:"booked"`
	BookingCode            string              `xml:"code"`
	BookingReferenceNumber string              `xml:"bookingReferenceNumber"`
	SupplierConfirmation   string              `xml:"supplierConfirmation"`
	Price                  string              `xml:"servicePrice>formatted"`
	Currency               string              `xml:"currencyShort"`
	EmergencyContacts      interface{}         `xml:"emergencyContacts"`
	Invoiced               string              `xml:"invoiced"`
	StatusCode             string              `xml:"status"`
	Service                string              `xml:"service"`
	ServiceId              string              `xml:"serviceId"`
	ServiceName            string              `xml:"serviceName"`
	AllowAmmend            string              `xml:"allowAmmend"`
	OnRequest              string              `xml:"onRequest"`
	Adults                 int                 `xml:"adults"`
	Children               *Children           `xml:"children"`
	ActualAdults           int                 `xml:"actualAdults"`
	ActualChildren         *ActualChildren     `xml:"actualChildren"`
	CancellationRules      []*CancellationRule `xml:"cancellationRules>rule"`
	ServiceLocation        string              `xml:"serviceLocation"`
	Cancel                 string              `xml:"cancel"`
	CustomerReference      string              `xml:"customerReference"`
	Passengers             []*Passenger        `xml:"passengersDetails>passenger"`
	RateType               int                 `xml:"rateType"`
	From                   string              `xml:"from"`
	To                     string              `xml:"to"`
	NumberOfNights         int                 `xml:"numberOfNights"`
	Voucher                string              `xml:"voucher"`
	RoomTypeCode           string              `xml:"roomTypeCode"`
	RateBasis              string              `xml:"rateBasis"`
	RoomName               string              `xml:"roomName"`
	RoomCategory           string              `xml:"roomCategory"`
	PenaltiesApplied       *PenaltiesApplied   `xml:"penaltiesApplied"`
	Dates                  *Dates              `xml:"dates"`
}

type Dates struct {
	Count    int         `xml:"count,attr"`
	DateItem []*DateItem `xml:"date"`
}

type DateItem struct {
	RunNo    int    `xml:"runno,attr"`
	DateTime string `xml:"datetime,attr"`
	Day      string `xml:"day,attr"`
	Wday     string `xml:"wday,attr"`
	// Price          float32 `xml:"price"`
	PriceFormatted string `xml:"price>formatted"`
	FreeStay       string `xml:"freeStay"`
	DayOnRequest   int    `xml:"dayOnRequest"`
}

type PenaltiesApplied struct {
	Count          int               `xml:"count,attr"`
	PenaltyApplied []*PenaltyApplied `xml:"penaltyApplied"`
}

type PenaltyApplied struct {
	RunNo       int     `xml:"runno,attr"`
	Type        string  `xml:"type,attr"`
	DateApplied string  `xml:"dateApplied"`
	Value       *Amount `xml:"value"`
	Currency    int     `xml:"currency"`
}

func (m *BookingItem) GetStatus() string {
	switch m.StatusCode {
	case "1666":
		return "Confirmed"
	case "1667":
		return "Cancelled"
	case "1669":
		return "Amended Confirmed"
	case "1705":
		return "Aborted"
	}

	return "Unknown"
}

func (m *Product) GetStatus() string {
	switch m.StatusCode {
	case "1666":
		return "Confirmed"
	case "1667":
		return "Cancelled"
	case "1669":
		return "Amended Confirmed"
	case "1705":
		return "Aborted"
	}

	return "Unknown"
}

func (m *BookingItem) GetBookingDate() time.Time {
	ret, _ := time.Parse(IsoLayout, m.BookingDate)
	return ret
}

type Passenger2 struct {
	Leading   string `xml:"leading,attr"`
	FirstName string `xml:"passengerFirstName"`
	LastName  string `xml:"passengerLastName"`
}
