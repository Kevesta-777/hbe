package hb

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	roomresutils "roomres/utils"
)

const (
	HBProviderId                      int = 3
	BookingErrorInsufficientAllotment     = "Insufficient allotment"
	BookingErrorMinimumStayViolated       = "Minimum stay violated"
)

type DestinationRequest struct {
	IndexFrom int
	IndexTo   int
}

type HbResponseError struct {
	Error *ErrorItem `json:"error"`
}

type ErrorItem struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (m *DestinationRequest) GenerateUrlParams() string {

	return fmt.Sprintf("/locations/destinations?fields=all&from=%d&to=%d", m.IndexFrom, m.IndexTo)
}

type DestinationResponse struct {
	Destinations []*Destination `json:"destinations"`
}

type Destination struct {
	Code    string       `json:"code"`
	Name    *ContentName `json:"name"`
	IsoCode string       `json:"isoCode"`
}

type ContentName struct {
	Content string `json:"content"`
}

type BookingReportRequest struct {
	DateFrom time.Time
	DateTo   time.Time

	From int
	To   int
}

func (m *BookingReportRequest) GenerateUrlParams() string {

	return fmt.Sprintf("/bookings?start=%s&end=%s&from=%d&to=%d&filterType=CREATION",
		m.DateFrom.Format(roomresutils.LayoutYYYYMMDD),
		m.DateTo.Format(roomresutils.LayoutYYYYMMDD),
		m.From,
		m.To)
}

type BookingDetailRequest struct {
	BookingId string
}

func (m *BookingDetailRequest) GenerateUrlParams() string {

	return fmt.Sprintf("/bookings/%s", m.BookingId)
}

type BookingReportResponse struct {
	Bookings *BookingReportItems `json:"bookings"`
}

type BookingReportItems struct {
	Items []*BookingReportItem `json:"bookings"`
}

type BookingDetailResponse struct {
	Booking *BookingReportItem `json:"booking"`
}

type BookingReportItem struct {
	Reference       string `json:"reference"`
	ClientReference string `json:"clientReference"`

	CreationDate string `json:"creationDate"`

	Hotel *BookingReportHotelItem `json:"hotel"`

	TotalNet      float32 `json:"totalNet"`
	PendingAmount float32 `json:"pendingAmount"`
	Status        string  `json:"status"`
	Currency      string  `json:"currency"`
}

type BookingReportHotelItem struct {
	CheckOut string `json:"checkOut"`
	CheckIn  string `json:"checkIn"`

	Name               string    `json:"name"`
	Code               int64     `json:"code"`
	CategoryCode       string    `json:"categoryCode"`
	CategoryName       string    `json:"categoryName"`
	DestinationCode    string    `json:"destinationCode"`
	DestinationName    string    `json:"destinationName"`
	ZoneCode           int       `json:"zoneCode"`
	Longitude          string    `json:"longitude"`
	Latitude           string    `json:"latitude"`
	TotalNet           string    `json:"totalNet"`
	Currency           string    `json:"currency"`
	CancellationAmount float32   `json:"cancellationAmount"`
	Supplier           *Supplier `json:"supplier"`
	Rooms              []*Room   `json:"rooms"`
}

func (m *BookingReportHotelItem) IsConfirmed() bool {

	if len(m.Rooms) == 0 {
		return false
	}

	for _, room := range m.Rooms {
		if !room.IsConfirmed() {
			return false
		}
	}

	return true
}

type BookingReportHotelRoomItem struct {
	Status string `json:"status"`
}

func (m *Room) IsConfirmed() bool {
	return strings.ToUpper(m.Status) == "CONFIRMED"
}

type HotelContentRequest struct {
	HotelId string
}

func (m *HotelContentRequest) GenerateUrlParams() string {

	return fmt.Sprintf("/hotels/%s", m.HotelId)
}

type HotelContentResponse struct {
	HotelContent *HotelContent `json:"hotel"`
}

type HotelContent struct {
	Phones []*Phone `json:"phones"`
}

type Phone struct {
	PhoneNumber string `json:"phoneNumber"`
	PhoneType   string `json:"phoneType"`
}

type AvailabilityRequest struct {
	Stay        *Stay        `json:"stay"`
	Occupancies []*Occupancy `json:"occupancies"`
	Hotels      *Hotels      `json:"hotels"`
	Filter      *Filter      `json:"filter"`
}

func (m *AvailabilityRequest) Clone() *AvailabilityRequest {
	var searchRequest *AvailabilityRequest
	roomresutils.Clone(m, &searchRequest)
	return searchRequest
}

type Stay struct {
	CheckIn  string `json:"checkIn"`
	CheckOut string `json:"checkOut"`
}

type Occupancy struct {
	Rooms    int `json:"rooms"`
	Adults   int `json:"adults"`
	Children int `json:"children"`

	Paxes []*Pax `json:"paxes"`
}

type Pax struct {
	Type string `json:"type"`
	Age  int    `json:"age"`
}

type Hotels struct {
	HotelIds []int `json:"hotel"`
}

type Filter struct {
	MaxRooms        int    `json:"maxRooms,omitempty"`
	MaxRatesPerRoom int    `json:"maxRatesPerRoom,omitempty"`
	MinCategory     int    `json:"minCategory,omitempty"`
	MaxCategory     int    `json:"maxCategory,omitempty"`
	PaymentType     string `json:"paymentType"`
	HotelPackage    string `json:"hotelPackage"`
	Packaging       bool   `json:"packaging"`
}

type AvailabilityResponse struct {
	Hotels *ResponseHotels `json:"hotels"`
}

type ResponseHotels struct {
	Hotels []*Hotel `json:"hotels"`
}

type Hotel struct {
	HotelId         int     `json:"code"`
	DestinationCode string  `json:"destinationCode"`
	Rooms           []*Room `json:"rooms"`
	CurrencyCode    string  `json:"currency"` //Added by Hu Bing
}

type Room struct {
	Status            string     `json:"status"`
	Code              string     `json:"code"`
	Name              string     `json:"name"`
	SupplierReference string     `json:"supplierReference"`
	Paxes             []*PaxInfo `json:"paxes"`
	Rates             []*Rate    `json:"rates"`
}

type PaxInfo struct {
	RoomId  int    `json:"roomId"`
	Type    string `json:"type"`
	Name    string `json:"name"`
	Surname string `json:"surname"`
}

type Rate struct {
	Adults               int                  `json:"adults"`
	Children             int                  `json:"children"`
	RateType             string               `json:"rateType"`
	RateKey              string               `json:"rateKey"`
	Net                  string               `json:"net"`
	CancellationPolicies []*CancelationPolicy `json:"cancellationPolicies"` //added by Hu Bing
	RateComments         string               `json:"rateComments"`
	BoardCode            string               `json:"boardCode"`
	BoardName            string               `json:"boardName"`
	Promotions           []*Promotion         `json:"promotions"`
	NetValue             float32              `json:"-"`
	Taxes                *Taxes               `json:"taxes"`
}

type Promotion struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Remark string `json:"remark"`
}

func (m *Rate) IncludesBreakfast() bool {
	return roomresutils.SetFuncIn(m.BoardCode, []interface{}{
		BOARD_CODE_FULL,
		BOARD_CODE_HALF,
		BOARD_CODE_BNB,
		BOARD_CODE_ALL_INCLUSIVE,
		BOARD_CODE_BUFFET_BREAKFAST,
		BOARD_CODE_CONTINENTAL})
}

func (m *Rate) GetBoardType() string {
	return roomresutils.MakeWordsCapital(strings.ToLower(m.BoardName))
}

const (
	BOARD_CODE_FULL             string = "FB"
	BOARD_CODE_HALF             string = "HB"
	BOARD_CODE_BNB              string = "BB"
	BOARD_CODE_ALL_INCLUSIVE    string = "AI"
	BOARD_CODE_BUFFET_BREAKFAST string = "DB"
	BOARD_CODE_CONTINENTAL      string = "CB"
)

/*

const BREAKFAST_CODES = [
	Hotelbeds::BOARD_CODE_FULL,
	Hotelbeds::BOARD_CODE_HALF,
	Hotelbeds::BOARD_CODE_BNB,
	Hotelbeds::BOARD_CODE_ALL_INCLUSIVE,
	Hotelbeds::BOARD_CODE_BUFFET_BREAKFAST,
	Hotelbeds::BOARD_CODE_CONTINENTAL,
];

const BOARD_CODE_ROOM_ONLY = 'RO';
const BOARD_CODE_FULL = 'FB';
const BOARD_CODE_HALF = 'HB';
const BOARD_CODE_BNB = 'BB';
const BOARD_CODE_ALL_INCLUSIVE = 'AI';
const BOARD_CODE_BUFFET_BREAKFAST = 'DB';
const BOARD_CODE_CONTINENTAL = 'CB';

*/

type CheckRateRequest struct {
	Language  string        `json:"language"`
	Upselling string        `json:"upselling"`
	Rooms     []*SimpleRate `json:"rooms"`
}

type CheckRateResponse struct {
	Hotel *Hotel `json:"hotel"`
}

// added by Li, 20180917
type SimpleRate struct {
	RateKey string `json:"rateKey"`
}

// added by Li, 20180917
type Taxes struct {
	AllIncluded bool       `json:"allIncluded"`
	Taxes       []*TaxItem `json:"taxes"`
}

// added by Li, 20180917
type TaxItem struct {
	Included bool `json:"included"`
	//Percent        string `json:"percent"`
	Type           string `json:"type"` //TAX or FEE
	Amount         string `json:"amount"`
	Currency       string `json:"currency"`
	ClientAmount   string `json:"clientAmount"`
	ClientCurrency string `json:"clientCurrency"`
}

// added by Hu bing
type CancelationPolicy struct {
	Amount string `json:"amount"`
	From   string `json:"from"`
}

func (m *Rate) GetNet() float32 {

	value, err := strconv.ParseFloat(m.Net, 32)

	if err != nil {
		panic(err)
	}

	return float32(value)
}

func (m *Rate) GetOccupancyHash() string {
	return m.GetHash(9)
}

func (m *Rate) GetHash(index int) string {

	return strings.Split(m.RateKey, "|")[index]
}

type ClosableChannelPayload func(channel chan interface{})

type ClosableChannel struct {
	Channel  chan interface{}
	IsClosed bool
	Lock     sync.Mutex
}

func NewClosableChannel() *ClosableChannel {
	return &ClosableChannel{IsClosed: false, Channel: make(chan interface{})}
}

func (m *ClosableChannel) Close() {
	m.Lock.Lock()
	m.IsClosed = true
	close(m.Channel)
	m.Lock.Unlock()
}

func (m *ClosableChannel) Execute(payload ClosableChannelPayload) {

	m.Lock.Lock()
	if !m.IsClosed {
		payload(m.Channel)
	}
	m.Lock.Unlock()
}
