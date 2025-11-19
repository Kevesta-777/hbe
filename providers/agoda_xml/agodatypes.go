package agoda_xml

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"log"
	repository "roomres/repository"
	roomresutils "roomres/utils"
	"strings"
	"time"
)

const (
	AgodaStandardLanguage string = "en-au"
	AgodaProviderId       int    = 6
)

type ErrorMessage struct {
	Id          string `xml:"id,attr"`
	SubId       string `xml:"subid,attr"`
	MessageText string `xml:",chardata"`
}

type AvailabilityResponse struct {
	XMLName  xml.Name `xml:"AvailabilityLongResponseV2"`
	Xmlns    string   `xml:"xmlns,attr"`
	XmlnsXsi string   `xml:"xmlns:xsi,attr"`

	SearchId string `xml:"searchid,attr"`

	Hotels []*Hotel `xml:"Hotels>Hotel"`

	ErrorMessages []*ErrorMessage `xml:"ErrorMessages>ErrorMessage"`
}

type PaxSettings struct {
	Submit string `xml:"submit,attr"`
}

type Hotel struct {
	Id int `xml:"Id"`

	CheapestRoomRate *Rate        `xml:"CheapestRoom"`
	PaxSettings      *PaxSettings `xml:"PaxSettings"`
	RoomTypes        []*RoomType  `xml:"Rooms>Room"`

	HotelContent *repository.HotelContent `xml:"-"`
}

type Rate struct {
	Exclusive float32 `xml:"exclusive,attr" json:"exclusive"`
	Tax       float32 `xml:"tax,attr" json:"tax"`
	Fees      float32 `xml:"fees,attr" json:"fees"`
	Inclusive float32 `xml:"inclusive,attr" json:"inclusive"`
}

type RoomTypeOccupancy struct {
	NormalBedding int `xml:"normalbedding,attr"`
	ExtraBeds     int `xml:"extrabeds,attr"`
}

type Promotion struct {
	Savings       float32 `xml:"savings,attr"`
	PromotionText string  `xml:"text,attr"`
}

type ISurcharge interface {
	GetId() int
	SetId(value int)
	GetRate() *Rate
	SetRate(value *Rate)
}

type Surcharge struct {
	Id     int    `xml:"id,attr"`
	Method string `xml:"method,attr"`
	Margin string `xml:"margin,attr"`
	Charge string `xml:"charge,attr"`
	Name   string `xml:"Name"`
	Rate   *Rate  `xml:"Rate"`
}

func (m *Surcharge) GetId() int {
	return m.Id
}
func (m *Surcharge) SetId(value int) {
	m.Id = value
}
func (m *Surcharge) GetRate() *Rate {
	return m.Rate
}
func (m *Surcharge) SetRate(value *Rate) {
	m.Rate = value
}

type BookingSurcharge struct {
	Id   int   `xml:"id,attr"`
	Rate *Rate `xml:"Rate"`
}

func (m *BookingSurcharge) GetId() int {
	return m.Id
}
func (m *BookingSurcharge) SetId(value int) {
	m.Id = value
}
func (m *BookingSurcharge) SetRate(value *Rate) {
	m.Rate = value
}
func (m *BookingSurcharge) GetRate() *Rate {
	return m.Rate
}

type RateInfo struct {
	Rate       *Rate        `xml:"Rate"`
	Promotion  *Promotion   `xml:"Promotion"`
	Included   string       `xml:"Included"`
	Excluded   string       `xml:"Excluded"`
	Surcharges []*Surcharge `xml:"Surcharges>Surcharge"`
}

type CancellationPolicyText struct {
	Language        string `xml:"language,attr"`
	PolicyTextValue string `xml:",chardata"`
}

type CancellationPolicyParameter struct {
	Days                 int    `xml:"days,attr"`
	Charge               string `xml:"charge,attr"`
	PolicyParameterValue string `xml:",chardata"`
}

type CancellationPolicyDate struct {
	Before string `xml:"before,attr"`
	After  string `xml:"after,attr"`
	Rate   *Rate  `xml:"Rate"`
}

type Cancellation struct {
	PolicyText           *CancellationPolicyText        `xml:"PolicyText"`
	PolicyTextTranslated *CancellationPolicyText        `xml:"PolicyTextTranslated"`
	Parameters           []*CancellationPolicyParameter `xml:"PolicyParameters>PolicyParameter"`
	DateRanges           []*CancellationPolicyDate      `xml:"PolicyDates>PolicyDate"`
}

type Benefit struct {
	Id          int    `xml:"id,attr"`
	Name        string `xml:"Name"`
	Translation string `xml:"Translation"`
}

type RoomType struct {
	Id                  string             `xml:"id,attr"`
	Name                string             `xml:"name,attr"`
	LineiItemId         string             `xml:"lineitemid,attr"`
	RatePlan            string             `xml:"rateplan,attr"`
	RateType            string             `xml:"ratetype,attr"`
	Model               string             `xml:"model,attr"`
	RateCategoryId      string             `xml:"ratecategoryid,attr"`
	BlockId             string             `xml:"blockid,attr"`
	Currency            string             `xml:"currency,attr"`
	BookNowPayLaterDate string             `xml:"booknowpaylaterdate,attr,omitempty"`
	Description         string             `xml:"StandardTranslation"`
	RoomTypeOccupancy   *RoomTypeOccupancy `xml:"MaxRoomOccupancy"`
	RemainingRooms      int                `xml:"RemainingRooms"`
	RateInfo            *RateInfo          `xml:"RateInfo"`
	Cancellation        *Cancellation      `xml:"Cancellation"`
	SearchId            string             `xml:"-"`
	Benefits            []*Benefit         `xml:"Benefits>Benefit"`
	RequestedAdults     int                `xml:"-"`
	RequestedChildren   int                `xml:"-"`

	RoomTypeContent *repository.HotelRoomType `xml:"-"`
}

func (m *RoomType) CheckB2BRate() bool {
	return m.Model == "Merchant" ///m.RatePlan == "B2B" && m.RateType == "B2B"
}

func (m *RoomType) GetId() string {
	return m.Id
}
func (m *RoomType) GetLineiItemId() string {
	return m.LineiItemId
}
func (m *RoomType) GetRatePlan() string {
	return m.RatePlan
}
func (m *RoomType) GetRateType() string {
	return m.RateType
}
func (m *RoomType) GetModel() string {
	return m.Model
}
func (m *RoomType) GetRateCategoryId() string {
	return m.RateCategoryId
}
func (m *RoomType) GetBlockId() string {
	return m.BlockId
}
func (m *RoomType) GetBookNowPayLaterDate() string {
	return m.BookNowPayLaterDate
}
func (m *RoomType) GetSearchId() string {
	return m.SearchId
}
func (m *RoomType) GetCurrency() string {
	return m.Currency
}
func (m *RoomType) GetRate() *Rate {
	return m.RateInfo.Rate
}
func (m *RoomType) GetSurcharges() []ISurcharge {
	a := []ISurcharge{}
	for _, surcharge := range m.RateInfo.Surcharges {

		/*
			if strings.ToUpper(m.RateInfo.Surcharges[i].Charge) == "MANDATORY" {
				continue
			}
		*/

		a = append(a, surcharge)
	}
	return a
}
func (m *RoomType) GetAdults() int {
	return m.RequestedAdults
}
func (m *RoomType) GetChildren() int {
	return m.RequestedChildren
}
func (m *RoomType) SetId(value string) {
	m.Id = value
}
func (m *RoomType) SetLineiItemId(value string) {
	m.LineiItemId = value
}
func (m *RoomType) SetRatePlan(value string) {
	m.RatePlan = value
}
func (m *RoomType) SetRateType(value string) {
	m.RateType = value
}
func (m *RoomType) SetModel(value string) {
	m.Model = value
}
func (m *RoomType) SetRateCategoryId(value string) {
	m.RateCategoryId = value
}
func (m *RoomType) SetBlockId(value string) {
	m.BlockId = value
}
func (m *RoomType) SetBookNowPayLaterDate(value string) {
	m.BookNowPayLaterDate = value
}
func (m *RoomType) SetCurrency(value string) {
	m.Currency = value
}
func (m *RoomType) SetSearchId(value string) {
	m.SearchId = value
}
func (m *RoomType) SetRate(rate *Rate) {
	if m.RateInfo == nil {
		m.RateInfo = &RateInfo{}
		m.RateInfo.Rate = rate
	}
}
func (m *RoomType) SetSurcharges(surcharges []ISurcharge) {
	if m.RateInfo == nil {
		m.RateInfo.Surcharges = []*Surcharge{}
		for _, surcharge := range surcharges {
			m.RateInfo.Surcharges = append(m.RateInfo.Surcharges,
				&Surcharge{
					Id:   surcharge.GetId(),
					Rate: surcharge.GetRate(),
				})
		}
	}
}
func (m *RoomType) SetAdults(value int) {
	m.RequestedAdults = value
}
func (m *RoomType) SetChildren(value int) {
	m.RequestedChildren = value
}

func (m *RoomType) GetCombinedId() string {

	return EncodeRoomTypeRef(IRoomRef(m))
}

type SurchargeRef struct {
	Id   int   `json:"id"`
	Rate *Rate `json:"rate"`
}

func (m *SurchargeRef) GetId() int {
	return m.Id
}
func (m *SurchargeRef) SetId(value int) {
	m.Id = value
}
func (m *SurchargeRef) GetRate() *Rate {
	return m.Rate
}
func (m *SurchargeRef) SetRate(value *Rate) {
	m.Rate = value
}

type RoomRef struct {
	Id                  string `json:"id"`
	LineiItemId         string `json:"lineiitemid"`
	RatePlan            string `json:"rateplan"`
	RateType            string `json:"ratetype"`
	Model               string `json:"model"`
	RateCategoryId      string `json:"ratecategoryid"`
	BlockId             string `json:"blockid"`
	SearchId            string `json:"searchid"`
	Currency            string `json:"currency"`
	BookNowPayLaterDate string `json:"bookNowPayLaterDate"`

	Rate            *Rate           `json:"rate"`
	Surcharges      []*SurchargeRef `json:"surcharges"`
	AdultsPerRoom   int             `json:"adults"`
	ChildrenPerRoom int             `json:"children"`
}

func EncodeRoomTypeRef(roomRef IRoomRef) string {

	roomRefKey := &RoomRef{
		Id:                  roomRef.GetId(),
		LineiItemId:         roomRef.GetLineiItemId(),
		RatePlan:            roomRef.GetRatePlan(),
		RateType:            roomRef.GetRateType(),
		Model:               roomRef.GetModel(),
		RateCategoryId:      roomRef.GetRateCategoryId(),
		BlockId:             roomRef.GetBlockId(),
		SearchId:            roomRef.GetSearchId(),
		Currency:            roomRef.GetCurrency(),
		Rate:                roomRef.GetRate(),
		Surcharges:          []*SurchargeRef{},
		AdultsPerRoom:       roomRef.GetAdults(),
		ChildrenPerRoom:     roomRef.GetChildren(),
		BookNowPayLaterDate: roomRef.GetBookNowPayLaterDate(),
	}

	for _, surcharge := range roomRef.GetSurcharges() {
		roomRefKey.Surcharges = append(roomRefKey.Surcharges,
			&SurchargeRef{
				Id:   surcharge.GetId(),
				Rate: surcharge.GetRate(),
			})
	}

	outputBuffer := new(bytes.Buffer)

	json.NewEncoder(outputBuffer).Encode(roomRefKey)

	encryptedRoomRefKey, err := roomresutils.EncryptText(outputBuffer.String())

	if err != nil {
		log.Print(err)
	}

	return encryptedRoomRefKey
}

func DecodeRoomTypeRefObject(value string, roomRef *RoomRef) {

	decryptedValue, err := roomresutils.DecryptText(value)

	if err != nil {
		log.Print(err)
	}

	err = json.NewDecoder(bytes.NewBuffer([]byte(decryptedValue))).Decode(roomRef)
	if err != nil {
		log.Print(err)
	}
}

func DecodeRoomTypeRef(value string, roomRef IRoomRef) {

	var roomRefKey RoomRef

	DecodeRoomTypeRefObject(value, &roomRefKey)

	roomRef.SetId(roomRefKey.Id)
	roomRef.SetLineiItemId(roomRefKey.LineiItemId)
	roomRef.SetRatePlan(roomRefKey.RatePlan)
	roomRef.SetRateType(roomRefKey.RateType)
	roomRef.SetModel(roomRefKey.Model)
	roomRef.SetRateCategoryId(roomRefKey.RateCategoryId)
	roomRef.SetBlockId(roomRefKey.BlockId)
	roomRef.SetSearchId(roomRefKey.SearchId)
	roomRef.SetCurrency(roomRefKey.Currency)
	roomRef.SetRate(roomRefKey.Rate)
	roomRef.SetAdults(roomRefKey.AdultsPerRoom)
	roomRef.SetChildren(roomRefKey.ChildrenPerRoom)
	roomRef.SetBookNowPayLaterDate(roomRefKey.BookNowPayLaterDate)

	a := make([]ISurcharge, len(roomRefKey.Surcharges))
	for i := range roomRefKey.Surcharges {
		a[i] = roomRefKey.Surcharges[i]
	}

	roomRef.SetSurcharges(a)
}

type IRoomRef interface {
	GetId() string
	GetLineiItemId() string
	GetRatePlan() string
	GetRateType() string
	GetModel() string
	GetRateCategoryId() string
	GetBlockId() string
	GetSearchId() string
	GetCurrency() string
	GetRate() *Rate
	GetSurcharges() []ISurcharge
	GetAdults() int
	GetChildren() int
	GetBookNowPayLaterDate() string

	SetId(value string)
	SetLineiItemId(value string)
	SetRatePlan(value string)
	SetRateType(value string)
	SetModel(value string)
	SetRateCategoryId(value string)
	SetBlockId(value string)
	SetSearchId(value string)
	SetCurrency(value string)
	SetRate(rate *Rate)
	SetSurcharges(surcharges []ISurcharge)
	SetAdults(value int)
	SetChildren(value int)
	SetBookNowPayLaterDate(value string)
}

func CompareRoomRefs(a, b *RoomRef) bool {

	return a.Id == b.Id &&
		a.LineiItemId == b.LineiItemId &&
		a.RatePlan == b.RatePlan &&
		a.RateType == b.RateType &&
		a.Model == b.Model &&
		a.RateCategoryId == b.RateCategoryId &&
		a.BlockId == b.BlockId &&
		a.Currency == b.Currency &&
		a.BookNowPayLaterDate == b.BookNowPayLaterDate

}

func CompareRoomRefsAsText(a, b string) bool {

	var roomRefA, roomRefB RoomRef

	DecodeRoomTypeRefObject(a, &roomRefA)
	DecodeRoomTypeRefObject(b, &roomRefB)

	return CompareRoomRefs(&roomRefA, &roomRefB)
}

type BookingDetailsRequestMulti struct {
	XMLName  xml.Name `xml:"BookingDetailsRequestV2"`
	Xmlns    string   `xml:"xmlns,attr"`
	XmlnsXsi string   `xml:"xmlns:xsi,attr"`

	SiteId string `xml:"siteid,attr"`
	ApiKey string `xml:"apikey,attr"`

	BookingIds []string `xml:"BookingID"`
}

type BookingDetailsResponseMulti struct {
	XMLName xml.Name `xml:"BookingDetailsResponseV2"`
	Status  string   `xml:"status,attr"`

	Bookings []*BookingDetailsItem `xml:"Bookings>Booking"`
}

type BookingDetailsItem struct {
	BookingId    string        `xml:"BookingID"`
	Tag          string        `xml:"Tag"`
	Status       string        `xml:"Status"`
	Country      string        `xml:"Country"`
	City         string        `xml:"City"`
	Hotel        string        `xml:"Hotel"`
	CheckInDate  string        `xml:"CheckInDate"`
	CheckOutDate string        `xml:"CheckOutDate"`
	RoomType     string        `xml:"Room>RoomType"`
	RoomsBooked  int           `xml:"Room>RoomsBooked"`
	TotalRateUSD *TotalRateUSD `xml:"TotalRateUSD"`

	PaymentRateInclusive *Payment `xml:"Payment>PaymentRateInclusive"`
	Guests               []*Guest `xml:"GuestDetails>GuestDetail"`

	SelfServiceURL string `xml:"SelfServiceURL"`

	BookNowPayLaterDate string `xml:"BookNowPayLaterDate"`
}

type TotalRateUSD struct {
	RatePlan  string `xml:"rateplan,attr"`
	RateType  string `xml:"ratetype,attr"`
	Exclusive string `xml:"exclusive,attr"`
	Tax       string `xml:"tax,attr"`
	Fees      string `xml:"fees,attr"`
	Inclusive string `xml:"inclusive,attr"`
}

type BookingListRequest struct {
	XMLName  xml.Name `xml:"BookingListRequestV2"`
	Xmlns    string   `xml:"xmlns,attr"`
	XmlnsXsi string   `xml:"xmlns:xsi,attr"`

	SiteId string `xml:"siteid,attr"`
	ApiKey string `xml:"apikey,attr"`

	DateRange *BookingListDateRange `xml:"DateRange"`
}

type BookingListDateRange struct {
	FromDate string `xml:"FromDate"`
	ToDate   string `xml:"ToDate"`
}

type BookingListResponse struct {
	XMLName xml.Name `xml:"BookingListResponseV2"`
	Status  string   `xml:"status,attr"`

	Bookings []*BookingListItem `xml:"Bookings>Booking"`
}

type BookingListItem struct {
	Id          string `xml:"id,attr"`
	Status      string `xml:"status,attr"`
	Tag         string `xml:"tag,attr"`
	HotelId     string `xml:"hotelid,attr"`
	HotelName   string `xml:"hotelname,attr"`
	CityName    string `xml:"cityname,attr"`
	BookingDate string `xml:"received,attr"`
	CheckIn     string `xml:"arrival,attr"`
	CheckOut    string `xml:"departure,attr"`
	Amount      string `xml:"usdamount,attr"`
}

type CancelRequest struct {
	XMLName  xml.Name `xml:"CancellationRequestV2"`
	Xmlns    string   `xml:"xmlns,attr"`
	XmlnsXsi string   `xml:"xmlns:xsi,attr"`

	SiteId string `xml:"siteid,attr"`
	ApiKey string `xml:"apikey,attr"`

	Ref string `xml:"BookingID"`
}

type CancelResponse struct {
	XMLName xml.Name `xml:"CancellationResponseV2"`
	Status  string   `xml:"status,attr"`

	Ref          string                   `xml:"CancellationSummary>BookingID"`
	CancelRef    string                   `xml:"CancellationSummary>Reference"`
	Cancellation *CancellationReponseInfo `xml:"CancellationSummary>Cancellation"`

	PaymentRateInclusive *Payment `xml:"CancellationSummary>Payment>PaymentRateInclusive"`
	RefundRateInclusive  *Payment `xml:"CancellationSummary>Refund>RefundRateInclusive"`

	ErrorMessages []*ErrorMessage `xml:"ErrorMessages>ErrorMessage"`
}

type CancellationReponseInfo struct {
	PolicyText string `xml:"PolicyText"`
}

type Payment struct {
	Amount   float32 `xml:",chardata"`
	Currency string  `xml:"currency,attr"`
}

type CancelConfirmationRequest struct {
	XMLName  xml.Name `xml:"ConfirmCancellationRequestV2"`
	Xmlns    string   `xml:"xmlns,attr"`
	XmlnsXsi string   `xml:"xmlns:xsi,attr"`

	SiteId string `xml:"siteid,attr"`
	ApiKey string `xml:"apikey,attr"`

	BookingId string `xml:"BookingID"`
	CancelRef string `xml:"Reference"`

	CancelReason int      `xml:"CancelReason"`
	Refund       *Payment `xml:"Refund>RefundRateInclusive"`
}

type CancelConfirmationResponse struct {
	XMLName xml.Name `xml:"ConfirmCancellationResponseV2"`
	Status  string   `xml:"status,attr"`

	ErrorMessages []*ErrorMessage `xml:"ErrorMessages>ErrorMessage"`
}

type SpecialRequestRequest struct {
	XMLName  xml.Name `xml:"SendSpecialRequest"`
	Xmlns    string   `xml:"xmlns,attr"`
	XmlnsXsi string   `xml:"xmlns:xsi,attr"`

	SiteId string `xml:"siteid,attr"`
	ApiKey string `xml:"apikey,attr"`

	BookingId      string `xml:"BookingID"`
	SpecialRequest string `xml:"SpecialRequest"`
}

type SpecialRequestResponse struct {
	XMLName xml.Name `xml:"SendSpecialResponse"`
	Status  string   `xml:"status,attr"`

	ErrorMessages []*ErrorMessage `xml:"ErrorMessages>ErrorMessage"`
}

type AvailabilityRequest struct {
	XMLName  xml.Name `xml:"AvailabilityRequestV2"`
	Xmlns    string   `xml:"xmlns,attr"`
	XmlnsXsi string   `xml:"xmlns:xsi,attr"`

	SiteId   string `xml:"siteid,attr"`
	ApiKey   string `xml:"apikey,attr"`
	Async    string `xml:"async,attr"`
	WaitTime int    `xml:"waittime,attr"`

	Type       int     `xml:"Type"`
	IdsElement string  `xml:"Id"`
	Ids        []int   `xml:"-"`
	Radius     float32 `xml:"Radius"`
	Latitude   float32 `xml:"Latitude"`
	Longitude  float32 `xml:"Longitude"`
	CheckIn    string  `xml:"CheckIn"`
	CheckOut   string  `xml:"CheckOut"`
	Rooms      int     `xml:"Rooms"`
	Adults     int     `xml:"Adults"`
	Children   int     `xml:"Children"`
	Language   string  `xml:"Language"`
	Currency   string  `xml:"Currency"`

	Details bool `xml:"-"`
}

type BookingRequest struct {
	XMLName  xml.Name `xml:"BookingRequestV3"`
	Xmlns    string   `xml:"xmlns,attr"`
	XmlnsXsi string   `xml:"xmlns:xsi,attr"`

	SiteId string `xml:"siteid,attr"`
	ApiKey string `xml:"apikey,attr"`

	BookingDetails  *BookingDetails  `xml:"BookingDetails"`
	CustomerDetails *CustomerDetails `xml:"CustomerDetail"`
	PaymentDetails  *PaymentDetails  `xml:"PaymentDetails"`
}

type BookingDetails struct {
	Searchid         string `xml:"searchid,attr"`
	Tag              string `xml:"tag,attr"`
	AllowDuplication bool   `xml:"AllowDuplication,attr"`
	CheckIn          string `xml:"CheckIn,attr"`
	CheckOut         string `xml:"CheckOut,attr"`

	Hotel *BookingHotel `xml:"Hotel"`
}

type CustomerDetails struct {
	Language   string `xml:"Language"`
	Title      string `xml:"Title"`
	FirstName  string `xml:"FirstName"`
	LastName   string `xml:"LastName"`
	Email      string `xml:"Email"`
	Phone      *Phone `xml:"Phone"`
	Newsletter bool   `xml:"Newsletter"`
	IpAddress  string `xml:"IpAddress"`
}

type Phone struct {
	CountryCode string `xml:"-"` //`xml:"CountryCode"`
	AreaCode    string `xml:"-"` //`xml:"AreaCode"`
	Number      string `xml:"Number"`
}

type PaymentDetails struct {
	CreditCardInfo *CreditCardInfo `xml:"CreditCardInfo"`
}

type CreditCardInfo struct {
	CardType       string `xml:"Cardtype"`
	Number         string `xml:"Number"`
	ExpiryDate     string `xml:"ExpiryDate"`
	Cvc            string `xml:"Cvc"`
	HolderName     string `xml:"HolderName"`
	CountryOfIssue string `xml:"CountryOfIssue"`
	IssuingBank    string `xml:"IssuingBank"`
}

type BookingResponse struct {
	XMLName xml.Name `xml:"BookingResponseV3"`
	Status  string   `xml:"status,attr"`

	Booking        *Booking `xml:"BookingDetails>Booking"`
	RequestString  string   `xml:"-"`
	ResponseString string   `xml:"-"`

	ErrorMessages []*ErrorMessage `xml:"ErrorMessages>ErrorMessage"`
}

type Booking struct {
	Id          string `xml:"id,attr"`
	ItineraryID string `xml:"ItineraryID,attr"`
	SelfService string `xml:"selfservice,attr"`
}

type BookingHotel struct {
	Id string `xml:"id,attr"`

	Rooms []*BookingRoom `xml:"Rooms>Room"`
}

type BookingRoom struct {
	Id                  string `xml:"id,attr"`
	Name                string `xml:"name,attr"`
	LineiItemId         string `xml:"lineitemid,attr"`
	RatePlan            string `xml:"rateplan,attr"`
	RateType            string `xml:"ratetype,attr"`
	Model               string `xml:"model,attr"`
	RateCategoryId      string `xml:"ratecategoryid,attr"`
	BlockId             string `xml:"blockid,attr"`
	SearchId            string `xml:"-"`
	Currency            string `xml:"currency,attr"`
	BookNowPayLaterDate string `xml:"booknowpaylaterdate,attr,omitempty"`

	Count    int `xml:"count,attr"`
	Adults   int `xml:"adults,attr"`
	Children int `xml:"children,attr"`

	RequestedAdults   int `xml:"-"`
	RequestedChildren int `xml:"-"`

	Rate *Rate `xml:"Rate"`

	Surcharges *BookingSurcharges `xml:"Surcharges,omitempty"`

	Guests []*Guest `xml:"GuestDetails>GuestDetail"`

	SpecialRequest string `xml:"SpecialRequest,omitempty"`
}

type BookingSurcharges struct {
	Surcharges []*BookingSurcharge `xml:"Surcharge"`
}

func (m *BookingRoom) SetRoomRef(roomRefKey string) {

	DecodeRoomTypeRef(roomRefKey, IRoomRef(m))
}

func (m *BookingRoom) GetId() string {
	return m.Id
}
func (m *BookingRoom) GetLineiItemId() string {
	return m.LineiItemId
}
func (m *BookingRoom) GetRatePlan() string {
	return m.RatePlan
}
func (m *BookingRoom) GetRateType() string {
	return m.RateType
}
func (m *BookingRoom) GetModel() string {
	return m.Model
}
func (m *BookingRoom) GetRateCategoryId() string {
	return m.RateCategoryId
}
func (m *BookingRoom) GetBlockId() string {
	return m.BlockId
}
func (m *BookingRoom) GetBookNowPayLaterDate() string {
	return m.BookNowPayLaterDate
}
func (m *BookingRoom) GetSearchId() string {
	return m.SearchId
}
func (m *BookingRoom) GetCurrency() string {
	return m.Currency
}
func (m *BookingRoom) GetRate() *Rate {
	return m.Rate
}
func (m *BookingRoom) GetSurcharges() []ISurcharge {

	if m.Surcharges == nil {
		return []ISurcharge{}
	}

	a := make([]ISurcharge, len(m.Surcharges.Surcharges))
	for i := range m.Surcharges.Surcharges {
		a[i] = m.Surcharges.Surcharges[i]
	}
	return a
}
func (m *BookingRoom) GetAdults() int {
	return m.RequestedAdults
}
func (m *BookingRoom) GetChildren() int {
	return m.RequestedChildren
}
func (m *BookingRoom) SetId(value string) {
	m.Id = value
}
func (m *BookingRoom) SetLineiItemId(value string) {
	m.LineiItemId = value
}
func (m *BookingRoom) SetRatePlan(value string) {
	m.RatePlan = value
}
func (m *BookingRoom) SetRateType(value string) {
	m.RateType = value
}
func (m *BookingRoom) SetModel(value string) {
	m.Model = value
}
func (m *BookingRoom) SetRateCategoryId(value string) {
	m.RateCategoryId = value
}
func (m *BookingRoom) SetBlockId(value string) {
	m.BlockId = value
}
func (m *BookingRoom) SetBookNowPayLaterDate(value string) {
	m.BookNowPayLaterDate = value
}
func (m *BookingRoom) SetSearchId(value string) {
	m.SearchId = value
}
func (m *BookingRoom) SetCurrency(value string) {
	m.Currency = value
}
func (m *BookingRoom) SetRate(rate *Rate) {
	m.Rate = rate
}
func (m *BookingRoom) SetSurcharges(surcharges []ISurcharge) {

	if len(surcharges) > 0 {

		m.Surcharges = &BookingSurcharges{Surcharges: []*BookingSurcharge{}}
		for _, surcharge := range surcharges {
			m.Surcharges.Surcharges = append(m.Surcharges.Surcharges,
				&BookingSurcharge{
					Id:   surcharge.GetId(),
					Rate: surcharge.GetRate(),
				})
		}
	} else {
		m.Surcharges = nil
	}
}
func (m *BookingRoom) SetAdults(value int) {
	m.RequestedAdults = value
}
func (m *BookingRoom) SetChildren(value int) {
	m.RequestedChildren = value
}

type Guest struct {
	Primary           bool   `xml:"Primary,attr"`
	Title             string `xml:"Title"`
	FirstName         string `xml:"FirstName"`
	LastName          string `xml:"LastName"`
	CountryOfPassport string `xml:"CountryOfPassport"`
	Gender            string `xml:"-"` //`xml:"Gender"`
	Age               int    `xml:"-"` //`xml:"Age"`
}

type CancellationDateRange struct {
	RangeDateFrom time.Time
	RangeDateTo   time.Time
	Charge        float32
}

type BookingDetailsRequest struct {
	XMLName  xml.Name `xml:"BookingDetailsRequestV2"`
	Xmlns    string   `xml:"xmlns,attr"`
	XmlnsXsi string   `xml:"xmlns:xsi,attr"`

	SiteId string `xml:"siteid,attr"`
	ApiKey string `xml:"apikey,attr"`

	BookingId string `xml:"BookingID"`
}

type BookingDetailsResponse struct {
	XMLName xml.Name `xml:"BookingDetailsResponseV2"`
	Status  string   `xml:"status,attr"`

	BookingItems []*BookingItem `xml:"Bookings>Booking"`

	ErrorMessages []*ErrorMessage `xml:"ErrorMessages>ErrorMessage"`
}

type BookingItem struct {
	BookingId string `xml:"BookingID"`
	Status    string `xml:"Status"`
}

func (m *BookingItem) IsConfirmed() bool {

	return strings.ToUpper(m.Status) == "BOOKINGCHARGED" ||
		strings.ToUpper(m.Status) == "BOOKINGCONFIRMED"
}
