package agoda

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	repository "roomres/repository"
	roomresutils "roomres/utils"
	"strconv"
	"strings"
	"time"
)

const (
	AgodaStandardLanguage string = "en-au"
	AgodaProviderId       int    = 6
)

type ErrorMessage struct {
	Id          string `json:"id"`
	SubId       string `json:"subId"`
	Code        int    `json:"code"`
	MessageText string `json:"message"`
}

type AvailabilityResponse struct {
	SearchId int64 `json:"searchId"`

	Hotels []*Hotel `json:"properties"`
}

type PaxSettings struct {
	Submit string `json:"submit"`
}

type Hotel struct {
	Id                     int                      `json:"propertyId"`
	PropertyName           string                   `json:"propertyName"`
	TranslatedPropertyName string                   `json:"translatedPropertyName"`
	RoomTypes              []*RoomType              `json:"rooms"`
	HotelContent           *repository.HotelContent `json:"-"`
}

type Rate struct {
	Currency  string  `json:"currency,omitempty"`
	Exclusive float32 `json:"exclusive,omitempty"`
	Inclusive float32 `json:"inclusive,omitempty"`
	Tax       float32 `json:"tax,omitempty"`
	Fees      float32 `json:"fees,omitempty"`
	Method    string  `json:"method,omitempty"`
}

type DailyRate struct {
	Date      string  `json:"date"`
	Exclusive float32 `json:"exclusive"`
	Inclusive float32 `json:"inclusive"`
	Tax       float32 `json:"tax"`
	Fees      float32 `json:"fees"`
}

type PromotionDetail struct {
	PromotionId  int     `json:"promotionId"`
	CodeEligible bool    `json:"codeEligible"`
	Description  string  `json:"description"`
	SavingAmount float32 `json:"savingAmount"`
}

type RoomTypeOccupancy struct {
	NormalBedding int `json:"normalbedding"`
	ExtraBeds     int `json:"extrabeds"`
}

type Promotion struct {
	Savings       float32 `json:"savings"`
	PromotionText string  `json:"text"`
}

type ISurcharge interface {
	GetId() int
	SetId(value int)
	GetRate() *Rate
	SetRate(value *Rate)
}

type Surcharge struct {
	Id     int    `json:"id"`
	Method string `json:"method"`
	Margin string `json:"margin"`
	Charge string `json:"charge"`
	Name   string `json:"name"`
	Rate   *Rate  `json:"rate"`
}

type TaxBreakdown struct {
	Id                       string  `json:"id"`
	TypeValue                string  `json:"typeValue"`
	TaxDescription           string  `json:"taxDescription"`
	TranslatedTaxDescription string  `json:"translatedTaxDescription"`
	Method                   string  `json:"method"`
	Currency                 string  `json:"currency"`
	Base                     string  `json:"base"`
	Taxable                  string  `json:"taxable"`
	Percent                  float32 `json:"percent"`
	Amount                   float32 `json:"amount"`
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
	Id   int   `json:"id"`
	Rate *Rate `json:"rate"`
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
	Rate       *Rate        `json:"rate"`
	Promotion  *Promotion   `json:"promotion"`
	Included   string       `json:"included"`
	Excluded   string       `json:"excluded"`
	Surcharges []*Surcharge `json:"surcharges"`
}

type CancellationPolicyText struct {
	Language        string `json:"language"`
	PolicyTextValue string `json:",chardata"`
}

type CancellationPolicyParameter struct {
	Days   int    `json:"days"`
	Charge string `json:"charge"`
	Value  int    `json:"value"`
}

type CancellationPolicyDate struct {
	Before string `json:"before"`
	After  string `json:"onward"`
	Rate   *Rate  `json:"Rate"`
}

type Cancellation struct {
	Code                       string                         `json:"code"`
	CancellationText           string                         `json:"cancellationText"`
	TranslatedCancellationText string                         `json:"translatedCancellationText"`
	Parameters                 []*CancellationPolicyParameter `json:"parameter"`
	Dates                      []*CancellationPolicyDate      `json:"date"`
}

type Benefit struct {
	Id          int    `json:"id"`
	Name        string `json:"benefitName"`
	Translation string `json:"TranslatedBenefitName"`
}

type RoomType struct {
	Id                  int    `json:"roomId"`
	SearchId            int64  `json:"searchId"`
	BlockId             string `json:"blockId"`
	RoomName            string `json:"roomName"`
	ParentRoomName      string `json:"parentRoomName"`
	TranslatedRoomName  string `json:"translatedRoomName"`
	BlockIdBackup       string `json:"blockIdBackup"`
	ParentRoomId        int    `json:"parentRoomId"`
	RatePlanId          int    `json:"ratePlanId"`
	FreeWifi            bool   `json:"freeWifi"`
	RemainingRooms      int    `json:"remainingRooms"`
	BookNowPayLaterDate string `json:"bookNowPayLaterDate"`
	NormalBedding       int    `json:"normalBedding"`
	ExtraBeds           int    `json:"extraBeds"`

	FreeBreakfast    bool          `json:"freeBreakfast"`
	FreeCancellation bool          `json:"freeCancellation"`
	TotalPayment     *TotalPayment `json:"totalPayment"`

	RoomTypeNotGuaranteed bool             `json:"roomTypeNotGuaranteed"`
	Model                 string           `json:"paymentModel"`
	Rate                  *Rate            `json:"rate"`
	DailyRate             []*DailyRate     `json:"dailyRate"`
	Promotion             *PromotionDetail `json:"promotionDetail"`
	Surcharges            []*Surcharge     `json:"surcharges"`
	TaxBreakdown          []*TaxBreakdown  `json:"taxBreakdown"`
	Cancellation          *Cancellation    `json:"cancellationPolicy"`
	Benefits              []*Benefit       `json:"benefits"`

	// RoomTypeContent   *repository.HotelRoomType `json:"-"`
	RequestedAdults   int `json:"-"`
	RequestedChildren int `json:"-"`
}

func (m *RoomType) CheckB2BRate() bool {
	return m.Model == "Merchant" ///m.RatePlan == "B2B" && m.RateType == "B2B"
}

func (m *RoomType) GetId() string {
	return fmt.Sprintf("%d", m.Id)
}

func (m *RoomType) GetModel() string {
	return m.Model
}

func (m *RoomType) GetCurrency() string {
	return m.Rate.Currency
}

func (m *RoomType) GetRatePlan() int {
	return m.RatePlanId
}

func (m *RoomType) GetRate() *Rate {
	return m.Rate
}

func (m *RoomType) GetBlockId() string {
	return m.BlockId
}

func (m *RoomType) GetSearchId() int64 {
	return m.SearchId
}

func (m *RoomType) GetAdults() int {
	return m.RequestedAdults
}

func (m *RoomType) GetChildren() int {
	return m.RequestedChildren
}

func (m *RoomType) GetBookNowPayLaterDate() string {
	return m.BookNowPayLaterDate
}

func (m *RoomType) GetSurcharges() []ISurcharge {
	a := []ISurcharge{}
	for _, surcharge := range m.Surcharges {

		/*
			if strings.ToUpper(m.RateInfo.Surcharges[i].Charge) == "MANDATORY" {
				continue
			}
		*/

		a = append(a, surcharge)
	}
	return a
}

func (m *RoomType) SetModel(value string) {
	m.Model = value
}

func (m *RoomType) SetBlockId(value string) {
	m.BlockId = value
}

func (m *RoomType) SetCurrency(value string) {
	m.Rate.Currency = value
}

func (m *RoomType) SetRatePlan(value int) {
	m.RatePlanId = value
}

func (m *RoomType) SetSearchId(value int64) {
	m.SearchId = value
}

func (m *RoomType) SetAdults(value int) {
	m.RequestedAdults = value
}

func (m *RoomType) SetChildren(value int) {
	m.RequestedChildren = value
}

func (m *RoomType) SetId(value string) {
	m.Id, _ = strconv.Atoi(value)
}

func (m *RoomType) SetRate(value *Rate) {
	m.Rate = value
}

func (m *RoomType) SetBookNowPayLaterDate(value string) {
	m.BookNowPayLaterDate = value
}

func (m *RoomType) SetSurcharges(surcharges []ISurcharge) {
	m.Surcharges = []*Surcharge{}
	for _, surcharge := range surcharges {
		m.Surcharges = append(m.Surcharges,
			&Surcharge{
				Id:   surcharge.GetId(),
				Rate: surcharge.GetRate(),
			})
	}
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
	Id                  string          `json:"id"`
	BlockId             string          `json:"blockid"`
	RatePlan            int             `json:"rateplan"`
	Model               string          `json:"model"`
	SearchId            int64           `json:"searchid"`
	Currency            string          `json:"currency"`
	BookNowPayLaterDate string          `json:"bookNowPayLaterDate"`
	Rate                *Rate           `json:"rate"`
	Surcharges          []*SurchargeRef `json:"surcharges"`
	AdultsPerRoom       int             `json:"adults"`
	ChildrenPerRoom     int             `json:"children"`
	// LineiItemId         string `json:"lineiitemid"`
	// RateType            string `json:"ratetype"`
	// RateCategoryId      string `json:"ratecategoryid"`
}

func EncodeRoomTypeRef(roomRef IRoomRef) string {

	roomRefKey := &RoomRef{
		Id:                  roomRef.GetId(),
		RatePlan:            roomRef.GetRatePlan(),
		Model:               roomRef.GetModel(),
		BlockId:             roomRef.GetBlockId(),
		SearchId:            roomRef.GetSearchId(),
		Currency:            roomRef.GetCurrency(),
		Rate:                roomRef.GetRate(),
		Surcharges:          []*SurchargeRef{},
		BookNowPayLaterDate: roomRef.GetBookNowPayLaterDate(),
		AdultsPerRoom:       roomRef.GetAdults(),
		ChildrenPerRoom:     roomRef.GetChildren(),
		// LineiItemId:         roomRef.GetLineiItemId(),
		// RateType:            roomRef.GetRateType(),
		// RateCategoryId:      roomRef.GetRateCategoryId(),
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
	// roomRef.SetLineiItemId(roomRefKey.LineiItemId)
	roomRef.SetRatePlan(roomRefKey.RatePlan)
	// roomRef.SetRateType(roomRefKey.RateType)
	roomRef.SetModel(roomRefKey.Model)
	// roomRef.SetRateCategoryId(roomRefKey.RateCategoryId)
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
	// GetLineiItemId() string
	GetRatePlan() int
	// GetRateType() string
	GetModel() string
	// GetRateCategoryId() string
	GetBlockId() string
	GetSearchId() int64
	GetCurrency() string
	GetRate() *Rate
	GetSurcharges() []ISurcharge
	GetAdults() int
	GetChildren() int
	GetBookNowPayLaterDate() string

	SetId(value string)
	// SetLineiItemId(value string)
	SetRatePlan(value int)
	// SetRateType(value string)
	SetModel(value string)
	// SetRateCategoryId(value string)
	SetBlockId(value string)
	SetSearchId(value int64)
	SetCurrency(value string)
	SetRate(rate *Rate)
	SetSurcharges(surcharges []ISurcharge)
	SetAdults(value int)
	SetChildren(value int)
	SetBookNowPayLaterDate(value string)
}

func CompareRoomRefs(a, b *RoomRef) bool {

	return a.Id == b.Id &&
		// a.LineiItemId == b.LineiItemId &&
		a.RatePlan == b.RatePlan &&
		// a.RateType == b.RateType &&
		a.Model == b.Model &&
		// a.RateCategoryId == b.RateCategoryId &&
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
	BookingIds []int `json:"bookingIds"`
}

type BookingDetailsResponseMulti struct {
	Bookings []*BookingDetailsItem `json:"bookings"`
}

type BookingDetailsItem struct {
	BookingId          int    `json:"bookingId"`
	Tag                string `json:"tag"`
	Status             string `json:"status"`
	CheckInDate        string `json:"checkIn"`
	CheckOutDate       string `json:"checkOut"`
	AgodaPromotion     bool   `json:"agodaPromotion"`
	Source             string `json:"source"`
	SupplierName       string `json:"supplierName"`
	SupplierReference  string `json:"supplierReference"`
	CancellationPolicy string `json:"cancellationPolicy"`
	SpecialRequest     string `json:"specialRequest"`

	Property   *Property    `json:"property"`
	Room       *RoomSimple  `json:"room"`
	TotalRates []*Rate      `json:"totalRates"`
	Payment    *PaymentRate `json:"payment"`
	Occupancy  *Occupancy   `json:"occupancy"`

	SelfServiceUrl string `json:"selfService"`

	GuestDetails []*GuestDetailsItem `json:"guestDetails"`
}

type GuestDetailsItem struct {
	Title             string `json:"title"`
	FirstName         string `json:"firstName"`
	LastName          string `json:"lastName"`
	CountryOfPassport string `json:"countryOfPassport"`
	Primary           bool   `json:"primary"`
}

type RoomSimple struct {
	RoomType    string `json:"roomType"`
	RoomsBooked int    `json:"roomsBooked"`
	RatePlan    string `json:"ratePlan"`
	RateType    string `json:"rateType"`
}

type Occupancy struct {
	NumberOfAdults   int `json:"numberOfAdults"`
	NumberOfChildren int `json:"numberOfChildren"`
}

type Property struct {
	PropertyName string `json:"propertyName"`
	Country      string `json:"country"`
	City         string `json:"city"`
}

type PaymentRate struct {
	Rates []*Rate `json:"rates"`
}

type TotalPayment struct {
	Exclusive      float32 `json:"exclusive"`
	Inclusive      float32 `json:"inclusive"`
	Tax            float32 `json:"tax"`
	Fees           float32 `json:"fees"`
	TaxDueSupplier int     `json:"taxDueSupplier"`
}

type TotalRateUSD struct {
	RatePlan  string `json:"rateplan"`
	RateType  string `json:"ratetype"`
	Exclusive string `json:"exclusive"`
	Tax       string `json:"tax"`
	Fees      string `json:"fees"`
	Inclusive string `json:"inclusive"`
}

type BookingListRequest struct {
	DateRange *BookingListDateRange `json:"dateTimeRange"`
}

type BookingListDateRange struct {
	FromDate string `json:"from"`
	ToDate   string `json:"to"`
}

type BookingListResponse struct {
	Bookings []*BookingListItem `json:"bookings"`
}

type BookingListItem struct {
	Id          int              `json:"id"`
	Status      string           `json:"status"`
	Tag         string           `json:"tag"`
	HotelId     int              `json:"propertyId"`
	HotelName   string           `json:"propertyName"`
	CityName    string           `json:"cityName"`
	BookingDate string           `json:"received"`
	CheckIn     string           `json:"checkIn"`
	CheckOut    string           `json:"checkOut"`
	SelfService string           `json:"selfService"`
	Payment     *PaymentRateItem `json:"payment"`
}

type PaymentRateItem struct {
	paymentRate *Rate `json:"paymentRate"`
}

type CancelRequest struct {
	Ref int `json:"bookingId"`
}

type CancelResponse struct {
	CancellationSummary *CancellationSummary `json:"cancellationSummary"`
	ErrorMessage        *ErrorMessage        `json:"errorMessage"`
}

type CancellationSummary struct {
	Ref          int                        `json:"bookingId"`
	CancelRef    int                        `json:"reference"`
	Cancellation []*CancellationReponseInfo `json:"cancellationPolicy"`

	PaymentRateInclusive []*Payment `json:"paymentRate"`
	RefundRateInclusive  []*Payment `json:"refundRate"`
}

type CancellationReponseInfo struct {
	PolicyText string `json:"policyText"`
}

type Payment struct {
	Amount   float32 `json:"inclusive"`
	Currency string  `json:"currency"`
}

type CancelConfirmationRequest struct {
	BookingId    int      `json:"bookingId"`
	CancelRef    int      `json:"reference"`
	CancelReason int      `json:"cancelReason"`
	Refund       *Payment `json:"refundRate"`
}

type CancelConfirmationResponse struct {
	ErrorMessage *ErrorMessage `json:"errorMessage"`
}

type SpecialRequestRequest struct {
	BookingId      int    `json:"bookingId"`
	SpecialRequest string `json:"specialRequest"`
}

type SpecialRequestResponse struct {
	ErrorMessage *ErrorMessage `json:"errorMessage"`
}

type AvailabilityRequest struct {
	WaitTime int       `json:"waitTime"`
	Criteria *Criteria `json:"criteria"`
	Features *Features `json:"features"`
	Details  bool      `json:"-"`
}

type Criteria struct {
	PropertyIds  []int  `json:"propertyIds"`
	CheckIn      string `json:"checkIn"`
	CheckOut     string `json:"checkOut"`
	Rooms        int    `json:"rooms"`
	Adults       int    `json:"adults"`
	Children     int    `json:"children"`
	ChildrenAges []int  `json:"childrenAges,omitempty"`
	Language     string `json:"language"`
	Currency     string `json:"currency"`
	UserCountry  string `json:"userCountry"`
}

type Features struct {
	RatesPerProperty int      `json:"ratesPerProperty"`
	Extra            []string `json:"extra"`
}

type PreCheckRequest struct {
	PreCheckDetails *PreCheckDetails `json:"precheckDetails"`
}

type PreCheckResponse struct {
	Status        int             `json:"status"`
	Message       string          `json:"message"`
	ErrorMessages []*ErrorMessage `json:"errorList"`
}

type PreCheckDetails struct {
	SearchId         int64         `json:"searchId"`
	Tag              string        `json:"tag,omitempty"`
	AllowDuplication bool          `json:"allowDuplication"`
	CheckIn          string        `json:"checkIn"`
	CheckOut         string        `json:"checkOut"`
	Hotel            *BookingHotel `json:"property"`
	Language         string        `json:"language"`
	UserCountry      string        `json:"userCountry"`
}

type BookingRequest struct {
	WaitTime        int              `json:"waitTime"`
	BookingDetails  *BookingDetails  `json:"bookingDetails"`
	CustomerDetails *CustomerDetails `json:"customerDetail"`
	PaymentDetails  *PaymentDetails  `json:"paymentDetails"`
}

type BookingDetails struct {
	SearchId         int64         `json:"searchId"`
	Tag              string        `json:"tag"`
	AllowDuplication bool          `json:"allowDuplication"`
	CheckIn          string        `json:"checkIn"`
	CheckOut         string        `json:"checkOut"`
	Language         string        `json:"language"`
	UserCountry      string        `json:"userCountry"`
	Hotel            *BookingHotel `json:"property"`
}

type CustomerDetails struct {
	Language   string `json:"language"`
	Title      string `json:"title"`
	FirstName  string `json:"firstName"`
	LastName   string `json:"lastName"`
	Email      string `json:"email"`
	Phone      *Phone `json:"phone"`
	Newsletter bool   `json:"newsletter"`
	IpAddress  string `json:"ipAddress,omitempty"`
}

type Phone struct {
	CountryCode string `json:"countryCode,omitempty"` //`json:"CountryCode"`
	AreaCode    string `json:"areaCode,omitempty"`    //`json:"AreaCode"`
	Number      string `json:"number"`
}

type PaymentDetails struct {
	CreditCardInfo *CreditCardInfo `json:"creditCardInfo"`
}

type CreditCardInfo struct {
	CardType       string `json:"cardType"`
	Number         string `json:"number"`
	ExpiryDate     string `json:"expiryDate"`
	Cvc            string `json:"cvc"`
	HolderName     string `json:"holderName"`
	CountryOfIssue string `json:"countryOfIssue"`
	IssuingBank    string `json:"issuingBank"`
}

type BookingResponse struct {
	Status string `json:"status"`

	Booking        []*Booking `json:"bookingDetails"`
	RequestString  string     `json:"-"`
	ResponseString string     `json:"-"`

	ErrorMessage *ErrorMessage `json:"errorMessage"`
}

type Booking struct {
	Id          int    `json:"id"`
	ItineraryID int    `json:"itineraryID"`
	SelfService string `json:"selfService"`
	Processing  bool   `json:"processing"`
}

type BookingHotel struct {
	Id int `json:"propertyId"`

	Rooms []*BookingRoom `json:"rooms"`
}

type BookingRoom struct {
	Id                  string `json:"-"`
	SearchId            int64  `json:"-"`
	RatePlan            int    `json:"-"`
	BookNowPayLaterDate string `json:"-"`

	BlockId  string `json:"blockId"`
	Currency string `json:"currency"`
	Model    string `json:"paymentModel"`

	Count    int `json:"count"`
	Adults   int `json:"adults"`
	Children int `json:"children"`

	RequestedAdults   int `json:"-"`
	RequestedChildren int `json:"-"`

	ChildrenAges []int `json:"childrenAges,omitempty"`

	SpecialRequest string `json:"specialRequest,omitempty"`

	Rate       *Rate           `json:"rate"`
	Surcharges []*SurchargeRef `json:"surcharges,omitempty"`
	Guests     []*Guest        `json:"guestDetails,omitempty"`
}

type BookingSurcharges struct {
	Surcharges []*BookingSurcharge `json:"surcharge"`
}

func (m *BookingRoom) SetRoomRef(roomRefKey string) {

	DecodeRoomTypeRef(roomRefKey, IRoomRef(m))
}

func (m *BookingRoom) GetId() string {
	return m.Id
}

//	func (m *BookingRoom) GetLineiItemId() string {
//		return m.LineiItemId
//	}
func (m *BookingRoom) GetRatePlan() int {
	return m.RatePlan
}

//	func (m *BookingRoom) GetRateType() string {
//		return m.RateType
//	}
func (m *BookingRoom) GetModel() string {
	return m.Model
}

//	func (m *BookingRoom) GetRateCategoryId() string {
//		return m.RateCategoryId
//	}
func (m *BookingRoom) GetBlockId() string {
	return m.BlockId
}
func (m *BookingRoom) GetBookNowPayLaterDate() string {
	return m.BookNowPayLaterDate
}
func (m *BookingRoom) GetSearchId() int64 {
	return m.SearchId
}
func (m *BookingRoom) GetCurrency() string {
	return m.Currency
}
func (m *BookingRoom) GetAdults() int {
	return m.RequestedAdults
}
func (m *BookingRoom) GetChildren() int {
	return m.RequestedChildren
}
func (m *BookingRoom) GetRate() *Rate {
	return m.Rate
}
func (m *BookingRoom) GetSurcharges() []ISurcharge {

	if m.Surcharges == nil {
		return []ISurcharge{}
	}

	a := make([]ISurcharge, len(m.Surcharges))
	for i := range m.Surcharges {
		a[i] = m.Surcharges[i]
	}
	return a
}
func (m *BookingRoom) SetId(value string) {
	m.Id = value
}

//	func (m *BookingRoom) SetLineiItemId(value string) {
//		m.LineiItemId = value
//	}
func (m *BookingRoom) SetRatePlan(value int) {
	m.RatePlan = value
}

//	func (m *BookingRoom) SetRateType(value string) {
//		m.RateType = value
//	}
func (m *BookingRoom) SetModel(value string) {
	m.Model = value
}

//	func (m *BookingRoom) SetRateCategoryId(value string) {
//		m.RateCategoryId = value
//	}
func (m *BookingRoom) SetBlockId(value string) {
	m.BlockId = value
}
func (m *BookingRoom) SetBookNowPayLaterDate(value string) {
	m.BookNowPayLaterDate = value
}
func (m *BookingRoom) SetSearchId(value int64) {
	m.SearchId = value
}
func (m *BookingRoom) SetCurrency(value string) {
	m.Currency = value
}
func (m *BookingRoom) SetAdults(adults int) {
	m.RequestedAdults = adults
}
func (m *BookingRoom) SetChildren(children int) {
	m.RequestedChildren = children
}
func (m *BookingRoom) SetRate(rate *Rate) {
	m.Rate = rate
}

func (m *BookingRoom) SetSurcharges(surcharges []ISurcharge) {

	if len(surcharges) > 0 {

		m.Surcharges = []*SurchargeRef{}
		for _, surcharge := range surcharges {
			m.Surcharges = append(m.Surcharges,
				&SurchargeRef{
					Id:   surcharge.GetId(),
					Rate: surcharge.GetRate(),
				})
		}
	} else {
		m.Surcharges = nil
	}
}

type Guest struct {
	Primary           bool   `json:"primary"`
	Title             string `json:"title"`
	FirstName         string `json:"firstName"`
	LastName          string `json:"lastName"`
	CountryOfPassport string `json:"countryOfResidence"`
	Gender            string `json:"gender"`
	Age               int    `json:"age"`
}

type CancellationDateRange struct {
	RangeDateFrom time.Time
	RangeDateTo   time.Time
	Charge        float32
}

type BookingDetailsRequest struct {
	BookingId string `json:"bookingID"`
}

type BookingDetailsResponse struct {
	Status string `json:"status"`

	BookingItems []*BookingItem `json:"booking"`

	ErrorMessages []*ErrorMessage `json:"errorMessage"`
}

type BookingItem struct {
	BookingId string `json:"bookingID"`
	Status    string `json:"status"`
}

func (m *BookingItem) IsConfirmed() bool {

	return strings.ToUpper(m.Status) == "BOOKINGCHARGED" ||
		strings.ToUpper(m.Status) == "BOOKINGCONFIRMED"
}
