package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"roomres/utils"
	"strings"
	"time"

	"github.com/jinzhu/gorm"
)

const (
	BookingStatusNew                                int = 0
	BookingHistoricFailedPending                    int = 3
	BookingStatusConfirmed                          int = 5
	BookingStatusCancelled                          int = 10
	BookingStatusSupplierRequestCancellation        int = 11
	BookingStatusAgentRequestCancellation           int = 12
	BookingStatusCancelledWithCharges               int = 14
	BookingStatusItineraryDraft                     int = 100
	BookingStatusItineraryDeleted                   int = 101
	BookingStatusItineraryDraftUnavailable          int = 102
	BookingStatusItineraryDraftExpired              int = 103
	BookingStatusItineraryHold                      int = 104
	BookingStatusItineraryHoldNew                   int = 105
	BookingStatusItineraryHoldCancel                int = 106
	BookingStatusItineraryHoldPending               int = 107
	BookingStatusItineraryHoldFailed                int = 108
	BookingStatusItineraryDeferred                  int = 109
	BookingStatusItineraryDeferredNew               int = 110
	BookingStatusItineraryReadyToAutoCancel         int = 111
	BookingStatusItineraryPreRequest                int = 112
	BookingStatusItineraryTemplate                  int = 113
	BookingStatusItineraryTemplateDraft             int = 115
	BookingStatusItineraryCustomerSelectedDates     int = 116
	BookingStatusItineraryCustomerSubmitedSelection int = 117
	BookingStatusItineraryTMP                       int = 888
	BookingStatusDepositTaken                       int = 118

	BookingItineraryStatusActive       int = 0
	BookingItineraryStatusNotAvailable int = 1

	PaymentTypeStripe string = "stripe"
	PaymentTypeCc     string = "cc"
	PaymentTypeEnett  string = "enett"
	PaymentTypePoa    string = "poa"
)

const (
	ProductTypeIdHotel      int = 1
	ProductTypeIdTransfer   int = 2
	ProductTypeIdAttraction int = 3
	ProductTypeIdCarRental  int = 4
	ProductTypeIdMultiTour  int = 5
)

const (
	ProfileIdAU int = 1
	ProfileIdUS int = 2
	ProfileIdNZ int = 3
	ProfileIdIN int = 4
)

const (
	HotelCollectProviderId = 23
)

const (
	CreditPaymentReference = "credit"
)

var BookingStatuses = map[int]string{
	1:   "Booking Received",
	3:   "Booking Pending",
	5:   "Booking Confirmed",
	10:  "Booking Cancelled",
	12:  "Agent Cancelled",
	14:  "Cancelled With Charges",
	100: "Itinerary Draft",
	101: "Itinerary Deleted",
	102: "Itinerary Unavailable",
	103: "Itinerary Expired",
	104: "Itinerary Hold",
	105: "Itinerary Hold New",
	106: "Itinerary Hold Cancel",
	107: "Itinerary Hold Pending",
	108: "Itinerary Hold Failed",
	109: "Itinerary Deferred",
	118: "Booking Deposit Taken",
}

func GetBookingStatusName(status int) string {

	if name, ok := BookingStatuses[status]; ok {
		return name
	}

	return ""
}

func IsAu(provider *Provider, hotel *Hotel) bool {

	return provider.IsAuGst() && hotel.Country == "AU"
}

func IsAuNonGst(provider *Provider, hotel *Hotel) bool {

	return provider.Id != 1 && provider.Id != 5 && (!provider.IsAuGst() || hotel.Country != "AU")
}

type RefundingInvoice struct {
	AgencyId    int `gorm:"column:agency_id"`
	CompletedAt int `gorm:"column:completed_at"`
	BookingId   int `gorm:"column:booking_id"`
	Status      int `gorm:"column:status"`
}

type BookingForExcel struct {
	BookingId     int            `gorm:"column:id"`
	CheckIn       time.Time      `gorm:"column:check_in" json:"-"`
	CheckOut      time.Time      `gorm:"column:check_out" json:"-"`
	CustomerName  string         `gorm:"column:customer_name" json:"customerName"`
	ProviderTotal float32        `gorm:"column:provider_total" json:"-"`
	Hcn           string         `gorm:"column:hcn"`
	PaidAt        utils.NullTime `gorm:"column:paid_at"`
	HotelName     string         `gorm:"column:hotel_name"`
	AgencyId      int            `gorm:"column:agency_id"`
	IsFlexible    string         `gorm:"column:is_flexible"`
	PaymentRef    string         `gorm:"column:payment_ref"`
	StatusName    string         `gorm:"column:status_name"`
}

type Booking struct {
	BookingId         int    `gorm:"primary_key;column:id" json:"id"`
	AgencyId          int    `gorm:"column:agency_id"`
	UserId            int    `gorm:"column:user_id"`
	HotelId           int    `gorm:"column:hotel_id"`
	HotelExternalCode string `gorm:"column:hotel_external_code"`

	Hotel *Hotel `gorm:"column:-" json:"hotel"`

	Status int `gorm:"column:status" json:"status"`
	//ItineraryStatus int `gorm:"column:booking_itinerary_status"`

	Email        string `gorm:"column:email"`
	CustomerName string `gorm:"column:customer_name" json:"customerName"`

	ProviderId int `gorm:"column:provider_id"`

	BookingGroupCode   string    `gorm:"column:booking_group_code"`
	ProviderBookingRef string    `gorm:"column:booking_ref"`
	RoomType           string    `gorm:"column:room_type"`
	CheckIn            time.Time `gorm:"column:check_in" json:"-"`
	CheckOut           time.Time `gorm:"column:check_out" json:"-"`

	CheckInFormat   string  `gorm:"-" json:"checkInFormat"`
	CheckOutFormat  string  `gorm:"-" json:"checkOutFormat"`
	CheckInDisplay  string  `gorm:"-" json:"checkInDisplay"`
	CheckOutDisplay string  `gorm:"-" json:"checkOutDisplay"`
	RatePerNight    float32 `gorm:"-" json:"ratePerNight"`
	Nights          int     `gorm:"-" json:"nights"`

	NumOfRoomsDisplay  int `gorm:"-" json:"numOfRooms"`
	NumOfGuestsDisplay int `gorm:"-" json:"numOfGuests"`

	IsConfirmedDisplay bool `gorm:"-" json:"isConfirmed"`

	Details        string          `gorm:"column:details"`
	BookingDetails *BookingDetails `gorm:"-" json:"details"`

	Total           float32 `gorm:"column:total" json:"total"`
	ProviderTotal   float32 `gorm:"column:provider_total" json:"-"`
	GuestTotalPrice float32 `gorm:"column:guest_total_price" json:"guestTotalPrice"`
	Commission      float32 `gorm:"column:commission" json:"-"`

	NativeProviderTotal    float32 `gorm:"column:native_provider_total" json:"native_provider_total"`
	NativeProviderCurrency string  `gorm:"column:native_provider_currency" json:"native_provider_currency"`

	CommissionForAdmin float32 `gorm:"-" json:"commission"`

	CommissionPayout float32 `gorm:"column:commission_payout" json:"commissionPayout"`
	CommissionRr     float32 `gorm:"column:commission_rr" json:"-"`

	DepositTotal float32 `gorm:"column:deposit_total" json:"depositTotal"`

	PaidByPoints float32 `gorm:"column:paid_by_points" json:"-"`

	ProfileId          int     `gorm:"column:profile_id"`
	ProfileCurrency    string  `gorm:"-" json:"profileCurrency"`
	AgentBookingFee    float32 `gorm:"column:agent_booking_fee" json:"agentBookingFee"`
	AffiliateProfileId int     `gorm:"column:affiliate_profile_id"`
	ItineraryId        int     `gorm:"column:itinerary_id"`

	SpecialRequest string `gorm:"column:special_request"`

	PaymentRef          string         `gorm:"column:payment_ref"`
	SecondaryPaymentRef string         `gorm:"column:secondary_payment_ref"`
	PaymentStatus       int            `gorm:"column:payment_status"`
	CcId                int            `gorm:"column:cc_id"`
	PaidAt              utils.NullTime `gorm:"column:paid_at"`
	SecondaryPaidAt     utils.NullTime `gorm:"column:secondary_paid_at"`
	PaymentType         string         `gorm:"column:payment_type"`
	CcProvider          string         `gorm:"column:cc_provider"`

	SupplierName string `gorm:"column:supplier_name"`
	SupplierRef  string `gorm:"column:supplier_ref"`

	CancelledAt       utils.NullTime `gorm:"column:cancelled_at"`
	CancelRequestedAt utils.NullTime `gorm:"column:cancel_requested_at"`
	CancelReasonIndex int            `gorm:"column:cancel_reason_index"`
	CancelData        string         `gorm:"column:cancel_data"`
	CancelRef         string         `gorm:"column:cancel_ref"`

	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`

	HotelPhoneNumber string `gorm:"column:hotel_phone_number"`

	//LoyaltyEarningId sql.NullInt64 `gorm:"column:loyalty_earning_id"  json:"-"`

	PointsEarned float32 `gorm:"column:points_earned" json:"pointsEarned"`

	LoyaltyScopeJson string        `gorm:"column:loyalty_scope" json:"-"`
	LoyaltyScope     *LoyaltyScope `gorm:"-" json:"-"`

	ProductTypeId int `gorm:"column:product_type_id" json:"productTypeId"`

	GstType  int     `gorm:"column:gst_type" json:"-"`
	GstValue float32 `gorm:"column:gst_value" json:"-"`

	OriginalBookingId sql.NullInt64 `gorm:"column:original_booking_id" json:"-"`

	DisplayGstMessage bool   `gorm:"-" json:"displayGstMessage"`
	GstMessage        string `gorm:"-" json:"gstMessage"`

	ActivityDetails sql.NullString `gorm:"column:activity_details" json:"-"`
	Activities      interface{}    `gorm:"-" json:"activities"`

	AttractionToCloneGeneric interface{} `gorm:"-" json:"attractionToClone"` // to be removed

	AttractionDestination *AttractionDestination `gorm:"-" json:"attractionDestination"`

	CarRentalToCloneGeneric interface{} `gorm:"-" json:"carRentalToClone"` // to be removed

	MultiTourToCloneGeneric interface{} `gorm:"-" json:"multiTourToClone"` // to be removed

	TemplatePricing interface{} `gorm:"-" json:"templatePricing"`

	ActionId             string `gorm:"column:action_id" json:"-"`
	TopRoomCategoryIndex int    `gorm:"column:top_room_category_id"`
	StrategyGroupId      int    `gorm:"column:strategy_group_id"`
	StrategyGroupIds     string `gorm:"column:strategy_group_ids"`

	HcnSentAt utils.NullTime `gorm:"column:hcn_sent_at"`
	Hcn       string         `gorm:"column:hcn"`
	PayByDate utils.NullTime `gorm:"column:pay_by_date"`

	CustomerPan string `gorm:"column:customer_pan"`
}

type BookingInterface struct {
	ProductTypeId int `gorm:"column:product_type_id" json:"productTypeId"`
}

type UpcomingPayment struct {
	Id                     int            `gorm:"primary_key;column:id"`
	CheckIn                time.Time      `gorm:"column:check_in"`
	ProviderName           string         `gorm:"column:providername"`
	CancellationDeadline   time.Time      `gorm:"column:itinerary_cancellation_deadline"`
	RequestedPaymentMethod string         `gorm:"column:requested_payment_method"`
	BookingPayByDate       utils.NullTime `gorm:"column:booking_pay_by_date"`
	ItineraryPayByDate     utils.NullTime `gorm:"column:itinerary_pay_by_date"`
}

type BnplBooking struct {
	Id                   int             `gorm:"primary_key;column:id"`
	ProviderName         string          `gorm:"column:providername"`
	CheckIn              time.Time       `gorm:"column:check_in"`
	PayByDate            time.Time       `gorm:"column:pay_by_date"`
	CancellationDeadline string          `gorm:"column:cancellation_deadline"`
	BookingDetails       *BookingDetails `gorm:"-" json:"details"`
	Details              string          `gorm:"column:details"`
}

func (m *Booking) TableName() string {
	return "bookings"
}

func (m *Booking) GetStartDate() time.Time {
	return m.CheckIn
}

func (m *Booking) GetChargeCashAmount() float32 {
	return m.Total - m.PaidByPoints
}

func (m *Booking) GetChargeCashAmountForMultiTour() float32 {
	return m.Total - m.PaidByPoints - m.DepositTotal
}

func (m *Booking) GetLos() int {

	return int(m.CheckOut.Sub(m.CheckIn).Hours() / 24)

	//los, _ := utils.CalculateLosLayout(m.CheckIn, m.CheckOut, time.RFC3339)
	//return los
}

func (m *Booking) GetRefundBalance() float32 {

	if m.BookingDetails != nil && m.BookingDetails.Balance != nil {
		return *m.BookingDetails.Balance
	}

	return m.Total
}

/*
public function getCreatedAtLocalDateAttribute()
{
	$dt = new DateTime($this->created_at, new DateTimeZone('UTC'));
	$dt->setTimezone(new DateTimeZone('Australia/Sydney'));

	return $dt->format('d/m/Y');
}

*/

func (m *Booking) Phone() string {

	if len(m.BookingDetails.Rooms) > 0 {
		return m.BookingDetails.Rooms[0].Phone
	}

	return ""
}

func (m *Booking) VoucherBookingRef() string {

	if m.ProviderId == 21 {
		return m.SupplierRef
	}

	return m.ProviderBookingRef
}

func (m *Booking) ConfirmationNumbers() string {

	/* do not add m.ProviderId == 18 || m.ProviderId == 19  */
	if m.ProviderId == 1 || m.ProviderId == 5 {

		roomConfNumbers := []string{}

		for _, room := range m.BookingDetails.Rooms {
			roomConfNumbers = append(roomConfNumbers, fmt.Sprintf("%d", room.ConfirmationRef))
		}

		return strings.Join(roomConfNumbers, "<br />")
	}

	return ""
}

func (m *Booking) GetCreatedAtLocalDate() string {

	return utils.GetLocalCompanyTime(m.CreatedAt).Format(utils.LayoutDDMMYYYY)
}

func (m *Booking) IsPaid() bool {
	return m.PaidAt.Valid
}

func (m *Booking) GetBookingDateLocal() time.Time {

	if m.PaidAt.Valid {

		return utils.GetLocalCompanyTime(m.PaidAt.Time)
	}

	return utils.GetLocalCompanyTime(m.CreatedAt)
}

func (m *Booking) IsAu() bool {
	return m.ProfileId == 1
}

func (m *Booking) IsConfirmed() bool {

	return m.Status == BookingStatusConfirmed || m.Status == BookingStatusItineraryDeferred
}

func (m *Booking) IsHeld() bool {

	return m.Status == BookingStatusItineraryHold
}

func (m *Booking) IsDefer() bool {

	return m.Status == BookingStatusItineraryDeferred
}

func (m *Booking) IsOnCredit() bool {
	return m.PaymentRef == CreditPaymentReference
}

func (m *Booking) GetBookedRoomsDescription() string {

	parts := []string{}

	for _, room := range m.BookingDetails.Rooms {

		guests := []string{}

		if room.Adults > 0 {
			guests = append(guests, fmt.Sprintf("%d %s", room.Adults, utils.Plural("adult", room.Adults)))
		}

		if room.Children > 0 {
			guests = append(guests, fmt.Sprintf("%d %s", room.Children, utils.Plural("child", room.Children)))
		}

		roomType := strings.ToUpper(m.RoomType)
		if len(room.BedType) > 0 {
			roomType += " " + room.BedType
		}

		if m.ProviderId == HotelCollectProviderId {

			if room.BedTypeId2Description != "" {
				roomType += fmt.Sprintf(" %s", room.BedTypeId2Description)
			}
		}

		parts = append(parts, fmt.Sprintf("a %s for %s", roomType, strings.Join(guests, " and ")))
	}

	return fmt.Sprintf("You have booked %s", strings.Join(parts, " and "))
}

func (m *Booking) GetBeddingMessage() string {

	for _, room := range m.BookingDetails.Rooms {

		if room.BedTypeId2Description != "" {

			if m.ProviderId == HotelCollectProviderId {
				return "Bedding requests cannot be guaranteed. Please contact the property to confirm."
			}
		}
	}

	return ""
}

func (m *Booking) GetBreakfastDescription() string {

	const (
		breakfastIncluded = "Breakfast Included"
		roomOnly          = "Room Only"
	)

	if m.BookingDetails == nil || len(m.BookingDetails.Rooms) == 0 {
		return roomOnly
	}

	if m.BookingDetails.Rooms[0].BoardType == "" {

		if m.BookingDetails.Breakfast {
			return breakfastIncluded
		} else {
			return roomOnly
		}
	}

	return m.BookingDetails.Rooms[0].BoardType
}

func (m *Booking) GetDisplayCurrencyCode() string {
	return GetProfileCurrencyCode(m.ProfileId) //"AUD"
}

func (m *Booking) GetPricePerNight() float32 {
	return m.Total / float32(m.GetLos())
}

func (m *Booking) GetBillablePricePerNight() float32 {
	if m.BookingDetails != nil {
		return m.BookingDetails.BillableTotal / float32(m.GetLos())
	}

	return 0
}

func (m *Booking) GetSurchargeTotal() float32 {
	var surchargeTotal float32 = 0.0
	for _, surcharge := range m.GetSurcharges() {
		surchargeTotal += surcharge.Amount
	}
	return surchargeTotal
}

func (m *Booking) GetSurchargePerNight() float32 {
	return m.GetSurchargeTotal() / float32(m.GetLos())
}

func (m *Booking) GetNumRooms() int {
	return len(m.BookingDetails.Rooms)
}

func (m *Booking) GetNumOfGuests() int {

	guests := 0
	for _, room := range m.BookingDetails.Rooms {
		guests += room.Adults + room.Children
	}

	return guests
}

func (m *Booking) GetNumNights() int {
	return m.GetNumRooms() * m.GetLos()
}

func (m *Booking) GetSurcharges() []*BookingSurcharge {
	if m.BookingDetails != nil {
		return m.BookingDetails.Surcharges
	} else {
		return []*BookingSurcharge{}
	}
}

func (m *Booking) GetHotelFees() []*BookingSurcharge {
	if m.BookingDetails != nil {
		return m.BookingDetails.HotelFees
	} else {
		return []*BookingSurcharge{}
	}

}

func (m *Booking) IsNonRefundable() bool {

	if m.BookingDetails == nil {
		return true
	}

	return m.BookingDetails.RoomNRF

}

func (m *Booking) IsEnett() bool {

	return m.PaymentType == PaymentTypeEnett
}

func (m *Booking) IsPoa() bool {

	return m.PaymentType == PaymentTypePoa
}

func (m *Booking) IsCc() bool {

	return m.PaymentType == PaymentTypeCc
}

func (m *Booking) GetProductType() int {

	return m.ProductTypeId
}

type BookingDetails struct {
	CancelPolicies             string                      `json:"cancelPolicies"`
	CancellationDeadline       string                      `json:"cancellationDeadline"`
	Breakfast                  bool                        `json:"roomBreakfast"`
	HotelNotes                 string                      `json:"hotelNotes"`
	Rooms                      []*BookingRoom              `json:"rooms"`
	HotelName                  string                      `json:"hotelName"`
	HotelAddress               string                      `json:"hotelAddress"`
	Title                      string                      `json:"title"`
	Firstname                  string                      `json:"firstname"`
	Lastname                   string                      `json:"lastname"`
	BookingEmail               string                      `json:"bookingEmail"`
	RoomId                     string                      `json:"roomId"`
	RoomRateCode               string                      `json:"roomRateCode"`
	AvailableBedTypes          []*BedType                  `json:"availableBedTypes"`
	RoomNRF                    bool                        `json:"roomNRF"`
	RoomPromo                  bool                        `json:"roomPromo"`
	Surcharges                 []*BookingSurcharge         `json:"surcharges"`
	HotelFees                  []*BookingSurcharge         `json:"hotelFees"`
	FreeCancellation           string                      `json:"freeCancellation"`
	CancelReason               string                      `json:"cancelReason"`
	PendingReason              string                      `json:"pendingReason"`
	FailedReason               string                      `json:"failedReason"`
	ProviderBooking            map[string]*json.RawMessage `json:"providerBooking"`
	EanAffiliateConfirmationId string                      `json:"eanAffiliateConfirmationId"`
	SpecialRequest             string                      `json:"specialRequest"`
	BookingGroupCode           string                      `json:"bookingGroupCode"`
	HotelExternalCode          string                      `json:"hotelExternalCode"`
	GuestTotalPrice            float32                     `json:"guestTotalPrice"`
	Balance                    *float32                    `json:"balance,omitempty"`
	Notes                      string                      `json:"notes"`
	PaymentOptions             []*CardOption               `json:"paymentOptions"`
	DepositPolicies            []*DepositPolicy            `json:"depositPolicies"`
	BillableCurrency           string                      `json:"billableCurrency"`
	BillableTotal              float32                     `json:"billableTotal"`
	ProviderPayByDate          string                      `json:"providerPayByDate"`
	//PaymentSource              string                      `json:"paymentSource"`
	DetailedCancellationPolicy *DetailedCancellationPolicy `json:"detailedCancellationPolicy"`
}

type DetailedCancellationPolicy struct {
	Items []*DetailedCancellationPolicyItem `json:"items"`
}

type DetailedCancellationPolicyItem struct {
	FromDate        string  `json:"fromDate"`
	PenaltyValue    float32 `json:"penaltyValue"`
	PenaltyCurrency string  `json:"penaltyCurrency"`
}

type CardOption struct {
	Name              string `json:"name"`
	CardType          string `json:"card_type"`
	ProcessingCountry string `json:"processing_country"`
}

type DepositPolicy struct {
	Amount float32 `json:"amount"`
	Due    string  `json:"due"`
}

func (m *BookingDetails) ExtractProviderBookingInfo() *ProviderBooking {

	providerBooking := &ProviderBooking{}

	if m.ProviderBooking == nil {
		return providerBooking
	}

	if _, ok := m.ProviderBooking["hotel"]; ok {

		supplierJson := string(*m.ProviderBooking["hotel"])

		var hotel ProviderBookingHotel
		err := json.Unmarshal([]byte(supplierJson), &hotel)
		if err != nil {
			panic(err)
		}

		providerBooking.Hotel = &hotel
	}

	return providerBooking
}

func (m *BookingDetails) GetHotelNoteItems() []string {
	if m.HotelNotes == "" {
		return []string{}
	}

	items := strings.Split(m.HotelNotes, "</ul>")

	results := []string{}
	for i, item := range items {

		if i == len(items)-1 {
			if item != "" {
				results = append(results, item)
			}
		} else {
			results = append(results, item+"</ul>")
		}
	}

	return results
}

type BedType struct {
	Id          string `json:"id"`
	Description string `json:"description"`
}

type ProviderBooking struct {
	Hotel *ProviderBookingHotel `json:"hotel"`
}

type ProviderBookingHotel struct {
	Supplier *ProviderBookingSupplier `json:"supplier"`
}

type ProviderBookingSupplier struct {
	Name      string `json:"name"`
	VatNumber string `json:"vatNumber"`
}

type BookingSurcharge struct {
	Type           string  `json:"type"`
	Amount         float32 `json:"amount"`
	Name           string  `json:"name"`
	BillableAmount float32 `json:"billableAmount"`
}

type BookingRoom struct {
	ConfirmationRef       int64  `json:"confirmationRef"`
	CancellationRef       string `json:"cancellationRef"`
	BedTypeId             int    `json:"bedTypeId,omitempty"`
	BedTypeId2            string `json:"bedTypeId2,omitempty"`
	BedTypeId2Description string `json:"bedTypeId2Description,omitempty"`
	BedType               string `json:"bedType"`
	RateCode              string `json:"rateCode"`
	Phone                 string `json:"phone"`
	Adults                int    `json:"adults"`
	Children              int    `json:"children"`
	BoardType             string `json:"boardType"`

	Guests []*BookingRoomGuest `json:"guests"`
}

type BookingRoomGuest struct {
	Type                   string `json:"type"`
	FirstName              string `json:"firstname"`
	LastName               string `json:"lastname"`
	Age                    int    `json:"age"`
	Title                  string `json:"title"`
	CountryResidenceCode   string `json:"country_residence_code"`
	CountryNationalityCode string `json:"country_nationality_code"`
}

func (m *BookingRoomGuest) IsChild() bool {
	return m.Type == "CH"
}

type BookingExtView struct {
	Booking

	User  *User
	Hotel *Hotel
}

type BookingGst struct {
	BookingId int     `gorm:"primary_key;column:id" json:"id"`
	GstType   int     `gorm:"column:gst_type" json:"-"`
	GstValue  float32 `gorm:"column:gst_value" json:"-"`
	ProfileId int     `gorm:"column:profile_id" json:"-"`
}

func (m *BookingGst) TableName() string {
	return "bookings"
}

type IBaseRepository interface {
	SetActiveTransaction(activeTransaction *gorm.DB)
}

type IBookingRepository interface {
	IBaseRepository

	GetBySupplierRef(providerId int, supplierRef string) *Booking
	GetBySupplierRefFuzzy(providerId int, supplierRef string) *Booking
	Get(bookingId int) *Booking
	GetSecurity(bookingId int) *BookingSecurity
	GetBookings(bookingIds []int) []*Booking
	GetExtView(bookingId int) *BookingExtView
	SaveSpecialRequest(bookingId int, specialrequest string) error
	GetBookingAgentRequest(id int) *BookingAgentRequest
	Save(booking *Booking) *Booking
	UpdateAttractionDetails(booking *Booking) error
	ListByItineraryId(itineraryId int, statuses []int) []*Booking
	CountByItineraryIdAndStatus(itineraryId int, statuses []int) int
	ListAllByItineraryId(itineraryId int, statuses []int) []*Booking
	BnplListByItineraryId(itineraryId int, statuses []int) []*BnplBooking
	ListByItineraryIdProductAndStatus(itineraryId int, productIds []int, statuses []int) []*Booking
	ListByCreatedDate(createdFrom, createdTo time.Time) []*Booking
	ListAllProductsByItineraryId(itineraryId int, statuses []int) []*Booking
	DecodeJson(detailsJson string) (*BookingDetails, error)
	ListBookingsByIds(bookingIds []int) []*BookingReport
	ListCreatedPayAtHotelBookingsByIds(bookingIds []int) []*Booking
	ListBookingsByItineraryCodes(agencyId int, itineraryCodes []string, statuses []int) []*BookingReportShort
	ListBookingsReport(agencyId int, userId int,
		searchFirst string,
		searchSecond string,
		statuses []int,
		rateType string,
		filterBy string,
		dateFrom, dateTo string) []*BookingReportShort

	ListToCalculateEarnings(agencyId int, fromDate, toDate time.Time) []*Booking
	GetBnplBookingList(currentDate string, itineraryId int) []*Booking
	UpdateLoyaltyScope(booking *Booking) *Booking
	UpdatePointAmountEarned(bookingId int, pointAmountEarned float32) int
	UpdatePaidByPoints(bookingId int, paidByPoints float32) int
	UpdateBookingGroupCodeByItineraryId(itineraryId int, code string, statuses []int) int

	UpdateRefPaidAt(bookingId int, paymentRef string, paidAt utils.NullTime) int

	UpdateHcnSentAt(bookingId int, hcnSentAt utils.NullTime) int

	UpdatePayDateAndType(itineraryId int, paymentType string, payDate time.Time) int

	UpdateBooking(bookingUpdate *BookingUpdate) error

	GetConfirmedBookingsCounter(agencyId, userId int, fromDate time.Time) int

	GetHeldBookings(searchItem *BookingHeldSearch) ([]*BookingHeld, int, error)

	GetBookingGst(bookingId int) *BookingGst

	GetDeferBookings() []*DeferBookingReport

	GetDeferBookingsV2() []*DeferBookingReportV2

	ListBookingWithNoSupplierInfoByRefundStatuses(refundStatuses []int) []*BookingReportShort

	ListDashboardStatusesReportItems(profileIds []int) []*DashboardStatusesReportItem

	UpdateBookingDetails(updateFlags uint32, bookingId int, bookingDetails *BookingDetails) error
	UpdateBookingDetailsAll(updateFlags uint32, bookingId int, bookingDetails *BookingDetails, roomIndexToDelete int) error

	ListByProductTypeStatusCreatedDate(productTypeIds []int, statuses []int, createdFrom, createdTo time.Time) []*Booking

	UpdateBookingStatus(bookingId, status int) error

	ListBookingVerificationReport(createdAtFrom, checkInFrom time.Time) []*BookingVerificationReport
	ListByAgencyIdAndPaymentType(agencyId int, paymentType string) []*Booking
	GetRefundInvoice(agencyId int, completedAt time.Time) []*Booking

	ListBookingsForInvoice(agencyId int, paymentType string, paidBy time.Time) []*Booking
	UpdateGuestTotalPrice(bookingId int, guestTotalPrice float32) bool

	ListDsBookingsForExcel() []*BookingForExcel
	ListDsBookings(providerId int) []*Booking
	ListDsBookingsNoHcn(providerId int) []*Booking

	ListByStatusCreationDatesProviders(statuses []int, createdAtFrom, createdAtTo string, providerIds []int) []*Booking
	ListByStatusCheckInDatesProvidersProfiles(
		statuses []int,
		checkInFrom, checkInTo string,
		providerIds []int,
		profileIds []int) []*Booking
	FindBookingsWithUpcomingPayment(query string, offset, limit int) ([]*UpcomingPayment, int, error)

	UpdatePayByDate(bookingId int, payByDate utils.NullTime) error
	Decode(booking *Booking) *Booking
}

type BookingRepository struct {
	BaseRepository
}

func NewBookingRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *BookingRepository {

	rep := &BookingRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *BookingRepository) Encode(booking *Booking) *Booking {

	{
		b, err := json.Marshal(booking.BookingDetails)
		if err != nil {
			log.Print(err)
		} else {
			booking.Details = string(b)

			fmt.Printf("Booking Details %s ---- %v \n", string(b), booking.Details)
		}

	}

	{
		b, err := json.Marshal(booking.LoyaltyScope)
		if err != nil {
			log.Print(err)
		} else {
			booking.LoyaltyScopeJson = string(b)
		}

	}

	return booking
}

func (m *BookingRepository) Decode(booking *Booking) *Booking {

	booking.BookingDetails, _ = m.DecodeJson(booking.Details)

	{
		json.Unmarshal([]byte(booking.LoyaltyScopeJson), &booking.LoyaltyScope)
	}

	return booking
}

func (m *BookingRepository) DecodeBnplBooking(booking *BnplBooking) *BnplBooking {

	booking.BookingDetails, _ = m.DecodeJson(booking.Details)

	return booking
}

func (m *BookingRepository) DecodeJson(detailsJson string) (*BookingDetails, error) {

	var bookingDetails BookingDetails

	err := json.Unmarshal([]byte(detailsJson), &bookingDetails)
	//if err != nil {
	//log.Print(err)
	//}

	return &bookingDetails, err
}

func (m *BookingRepository) GetRefundInvoice(agencyId int, completedAt time.Time) []*Booking {

	ormDb := m.GetConnection()
	var refundingBookings []*Booking
	// res := ormDb.Model(&Booking{})

	err := ormDb.Exec(`select b.id, b.gst_type, -sum(amount) as total
	from bookings b
		join refunds r on b.id = r.booking_id
	where r.completed_at >= '2021-01-31' and b.status in (10, 5, 14) and b.agency_id = 1
	group by b.id, b.gst_type
	having sum(amount) > 0 `)

	if err.Error != nil {
		fmt.Println("err on bgs--->", err.Error)
	}
	// ZERO_TIME := "0001-01-01T00:00:00Z"
	// res.Select(`bookings.gst_type as gsttype,bookings.status`).
	// res.Select(`bookings.agency_id as agency_id, refunds.completed_at as completed_at, bookings.id as booking_id, bookings.status as status`).
	// 	Joins(`left join refunds on refunds.booking_id = bookings.id`).
	// 	Where(`refunds.completed_at >? and bookings.agency_id = ? and bookings.status in (?,?,?)`, ZERO_TIME, 1, 10, 5, 14).
	// 	// Group(("bookings")).
	// 	Find(&refundingBookings)
	// refundInvoiceJson, _ := json.Marshal(refundingBookings[0])
	// fmt.Printf("bookings---->> repo---->%s", refundInvoiceJson)
	// res.Where("completed_at > ?", completedAt).Find(&payableInvoiceGroupBookings)
	return refundingBookings

}

func (m *BookingRepository) Save(booking *Booking) *Booking {

	ormDb := m.GetConnection()

	m.Encode(booking)

	if booking.BookingId == 0 {

		err := ormDb.Create(booking)

		if err.Error != nil {
			fmt.Println("Save(booking *Booking) error ", err.Error, booking)
		}

	} else {

		ormDb.Save(booking)
	}

	return booking
}

func (m *BookingRepository) GetBySupplierRef(providerId int, supplierRef string) *Booking {

	ormDb := m.GetConnection()

	var booking *Booking = &Booking{}

	notFound := ormDb.Where(`provider_id=? and booking_ref=?`, providerId, supplierRef).First(booking).RecordNotFound()

	if notFound {
		return nil
	} else {
		return m.Decode(booking)
	}
}

func (m *BookingRepository) GetBySupplierRefFuzzy(providerId int, supplierRef string) *Booking {

	ormDb := m.GetConnection()

	var booking *Booking = &Booking{}

	notFound := ormDb.Where(`provider_id=? and (booking_ref=? or booking_ref like ? or booking_ref like ?)`,
		providerId,
		supplierRef,
		fmt.Sprintf("%s|%s%s", "%", supplierRef, "%"),
		fmt.Sprintf("%s%s|%s", "%", supplierRef, "%"),
	).First(booking).RecordNotFound()

	if notFound {
		return nil
	} else {
		return m.Decode(booking)
	}
}

func (m *BookingRepository) Get(bookingId int) *Booking {

	ormDb := m.GetConnection()

	var booking *Booking = &Booking{}
	notFound := ormDb.Where(bookingId).First(booking).RecordNotFound()
	if notFound {
		return nil
	} else {
		return m.Decode(booking)
	}
}

func (m *BookingRepository) GetBookingAgentRequest(id int) *BookingAgentRequest {

	ormDb := m.GetConnection()
	var record *BookingAgentRequest = &BookingAgentRequest{}
	ormDb.Model(&BookingAgentRequest{}).Where(`id = ?`, id).First(record)
	return record

}

func (m *BookingRepository) ListDsBookings(providerId int) []*Booking {

	ormDb := m.GetConnection()
	var bookings []*Booking

	ormDb.Where("provider_id = 26 and status=5 and hcn is null order by check_in").Find(&bookings)

	return bookings
}

func (m *BookingRepository) ListDsBookingsForExcel() []*BookingForExcel {

	ormDb := m.GetConnection()
	var bookings []*BookingForExcel

	ormDb.Raw(`
		select
			apl."Name" as hotel_name,
			b.details->'firstname' as first_name,
			b.details->'lastname' as last_name,
			b.check_in,
			b.check_out,
			case
			    when b.status in (5, 109) then 'Confirmed'
			    when b.status in (14) then 'Cancelled With Charges'
			    when b.status in (10,106) then 'Cancelled'
			    else ''
			end as status_name,
			b.id,
			b.customer_name ,
			b.provider_total ,
			coalesce(b.paid_at, i.hold_at) as paid_at,
			b.agency_id,
			array_to_json(array[b.details::json->'freeCancellation'])->>0 as is_flexible,
			b.hcn,
			b.payment_ref
		from bookings b
			join activepropertylist apl on b.hotel_id = apl."EANHotelID"
		    join itinerary i on b.itinerary_id = i.id
		where b.provider_id = 26 and (b.status in (5,10,14) or (b.status in (106, 109) and i.requested_payment_method != ''))
		order by b.check_in ,apl."Name"
	`).Find(&bookings)

	return bookings
}

func (m *BookingRepository) ListDsBookingsNoHcn(providerId int) []*Booking {

	ormDb := m.GetConnection()
	var bookings []*Booking

	//ormDb.Where("provider_id = ? and status = 5 and (hcn = '' or hcn is null)", providerId).Find(&bookings)

	ormDb.Raw(`
		select b.*
		from bookings b
			join itinerary i on b.itinerary_id = i.id
		where b.provider_id = ? and (b.status = 5 or (b.status in (109) and i.requested_payment_method != '')) 
			and (b.hcn = '' or b.hcn is null)
	`, providerId).Find(&bookings)

	return bookings
}

func (m *BookingRepository) GetBookings(bookingIds []int) []*Booking {

	ormDb := m.GetConnection()
	var bookings []*Booking

	ormDb.Where("id in (?)", bookingIds).Find(&bookings)

	return bookings
}

func (m *BookingRepository) GetBookingGst(bookingId int) *BookingGst {

	ormDb := m.GetConnection()

	var booking = &BookingGst{}

	notFound := ormDb.Where(bookingId).First(booking).RecordNotFound()

	if notFound {
		return nil
	} else {
		return booking
	}
}

func (m *BookingRepository) GetExtView(bookingId int) *BookingExtView {

	booking := m.Get(bookingId)

	if booking == nil {
		return &BookingExtView{Booking: Booking{}, Hotel: nil, User: nil}
	}

	hotelRepository := m.BaseRepository.RepositoryFactory.CreateHotelRepository()
	hotelChannel := make(chan *Hotel)

	go func() {
		hotel := hotelRepository.Get(booking.HotelId)
		hotelChannel <- hotel
	}()

	userRepository := m.BaseRepository.RepositoryFactory.CreateUserRepository()
	userChannel := make(chan *User)

	go func() {
		user := userRepository.Get(booking.UserId)
		userChannel <- user
	}()

	hotel := <-hotelChannel
	user := <-userChannel

	return &BookingExtView{Booking: *booking, Hotel: hotel, User: user}
}

func (m *BookingRepository) ListByStatusCreationDatesProviders(statuses []int, createdAtFrom, createdAtTo string, providerIds []int) []*Booking {

	ormDb := m.GetConnection()

	var bookings []*Booking

	ormDb.Where(`provider_id in (?) and status in (?) and created_at between ? and ?`,
		providerIds, statuses, createdAtFrom, createdAtTo).Find(&bookings)

	for _, booking := range bookings {
		m.Decode(booking)
	}

	return bookings
}

func (m *BookingRepository) ListByStatusCheckInDatesProvidersProfiles(
	statuses []int,
	checkInFrom, checkInTo string,
	providerIds []int,
	profileIds []int) []*Booking {

	ormDb := m.GetConnection()

	var bookings []*Booking

	ormDb.Where(`profile_id in (?) and provider_id in (?) and status in (?) and check_in between ? and ?`,
		profileIds, providerIds, statuses, checkInFrom, checkInTo).Find(&bookings)

	for _, booking := range bookings {
		m.Decode(booking)
	}

	return bookings
}

func (m *BookingRepository) FindBookingsWithUpcomingPayment(query string, offset, limit int) ([]*UpcomingPayment, int, error) {

	var sqlForList, sqlForCount string

	var err error

	upcomingPayments := []*UpcomingPayment{}

	db := m.GetConnection()

	count := 0

	if len(query) > 0 {
		sqlForList = `
			SELECT
				b.id AS id,
				b.check_in,
				i.requested_payment_method,
				b.pay_by_date AS booking_pay_by_date,
				i.cancellation_deadline AS itinerary_cancellation_deadline,
				i.pay_by_date AS itinerary_pay_by_date,
				p.name AS providername
			FROM
				bookings b
				LEFT JOIN itinerary i ON i.id = b.itinerary_id
				LEFT JOIN providers p ON p.id = b.provider_id
			WHERE
				b.status = 109
				AND b.paid_at IS NULL
				AND i.requested_payment_method != ''
				AND i.requested_payment_method = ?
			ORDER BY
				i.pay_by_date ASC
			LIMIT ?
			OFFSET ?;
			`

		sqlForCount = `
			SELECT count(*)
			FROM
				bookings b
				LEFT JOIN itinerary i ON i.id = b.itinerary_id
				LEFT JOIN providers p ON p.id = b.provider_id
			WHERE
				b.status = 109
				AND b.paid_at IS NULL
				AND i.requested_payment_method != ''
				AND i.requested_payment_method = ?
				`
		db.Raw(sqlForCount, query).Count(&count)
		err = db.Raw(sqlForList, query, limit, offset).Scan(&upcomingPayments).Error
	} else {
		sqlForList = `
			SELECT
				b.id AS id,
				b.check_in,
				i.requested_payment_method,
				b.pay_by_date AS booking_pay_by_date,
				i.cancellation_deadline AS itinerary_cancellation_deadline,
				i.pay_by_date AS itinerary_pay_by_date,
				p.name AS providername
			FROM
				bookings b
				LEFT JOIN itinerary i ON i.id = b.itinerary_id
				LEFT JOIN providers p ON p.id = b.provider_id
			WHERE
				b.status = 109
				AND b.paid_at IS NULL
				AND i.requested_payment_method != ''
				AND i.requested_payment_method in ('cc', 'poa')
			ORDER BY
				i.pay_by_date ASC
			LIMIT ?
			OFFSET ?;
				`

		sqlForCount = `
			SELECT count(*)
			FROM
				bookings b
				LEFT JOIN itinerary i ON i.id = b.itinerary_id
				LEFT JOIN providers p ON p.id = b.provider_id
			WHERE
				b.status = 109
				AND b.paid_at IS NULL
				AND i.requested_payment_method != ''
				AND i.requested_payment_method in ('cc', 'poa')
				`
		db.Raw(sqlForCount).Count(&count)
		err = db.Raw(sqlForList, limit, offset).Scan(&upcomingPayments).Error
	}

	return upcomingPayments, count, err
}

func (m *BookingRepository) ListByItineraryId(itineraryId int, statuses []int) []*Booking {

	ormDb := m.GetConnection()

	var bookings []*Booking

	ormDb.Where(`product_type_id = 1 and itinerary_id = ? and status in (?)`, itineraryId, statuses).Find(&bookings)

	for _, booking := range bookings {
		m.Decode(booking)
	}

	return bookings
}

func (m *BookingRepository) CountByItineraryIdAndStatus(itineraryId int, statuses []int) int {
	ormDb := m.GetConnection()
	var numBookings int
	ormDb.Model(&Booking{}).Where(`itinerary_id = ? and status in (?)`, itineraryId, statuses).Count(&numBookings)
	return numBookings
}

func (m *BookingRepository) ListAllByItineraryId(itineraryId int, statuses []int) []*Booking {

	ormDb := m.GetConnection()

	var bookings []*Booking

	ormDb.Where(`itinerary_id = ? and status in (?)`, itineraryId, statuses).Find(&bookings)

	for _, booking := range bookings {
		m.Decode(booking)
	}

	return bookings
}

func (m *BookingRepository) BnplListByItineraryId(itineraryId int, statuses []int) []*BnplBooking {

	ormDb := m.GetConnection()
	var bnplBookings []*BnplBooking
	ormDb.Raw(`select
					b.id AS id,
					b.check_in,
					b.status as status,
					b.itinerary_id as itinerary_id,
					b.pay_by_date AS pay_by_date,
					b.details as details,
					p.name AS providername
				from 
					bookings b
					LEFT JOIN providers p ON p.id = b.provider_id
				where b.itinerary_id = ? and b.status = ?
			`, itineraryId, BookingStatusDeferredConfirmed).Find(&bnplBookings)
	for _, booking := range bnplBookings {
		m.DecodeBnplBooking(booking)
	}

	return bnplBookings
}

func (m *BookingRepository) ListByItineraryIdProductAndStatus(itineraryId int, productIds []int, statuses []int) []*Booking {

	ormDb := m.GetConnection()

	var bookings []*Booking

	ormDb.Where(`product_type_id in (?) and itinerary_id = ? and status in (?)`,
		productIds, itineraryId, statuses).Find(&bookings)

	for _, booking := range bookings {
		m.Decode(booking)
	}

	return bookings
}

func (m *BookingRepository) ListAllProductsByItineraryId(itineraryId int, statuses []int) []*Booking {

	ormDb := m.GetConnection()

	var bookings []*Booking

	ormDb.Where(`itinerary_id = ? and status in (?)`, itineraryId, statuses).Find(&bookings)

	for _, booking := range bookings {
		m.Decode(booking)
	}

	return bookings
}

func (m *BookingRepository) ListToCalculateEarnings(agencyId int, fromDate, toDate time.Time) []*Booking {

	ormDb := m.GetConnection()

	var bookings []*Booking

	ormDb.Raw(`
		select b.*
		from bookings b
			left outer join loyalty_earning le on b.id = le.object_id and le.object_type = 1 and le.status = 1
		where le.id is null and b.agency_id = ? and b.status = 5 and not b.paid_at is null and b.product_type_id in (1, 2, 3, 4, 5)
			and b.created_at between ? and ? and b.check_out <  (now() + interval '1 day')
    	`, agencyId, fromDate, toDate).Find(&bookings)

	for _, booking := range bookings {
		m.Decode(booking)
	}

	return bookings
}

func (m *BookingRepository) ListByCreatedDate(createdFrom, createdTo time.Time) []*Booking {

	ormDb := m.GetConnection()

	var bookings []*Booking

	ormDb.Raw(`
		select distinct b.id, b.product_type_id, b.status 
		from bookings b
			join refunds r on b.id = r.booking_id
		where r.created_at between ? and ?`, createdFrom, createdTo).Find(&bookings)

	return bookings
}

func (m *BookingRepository) UpdateLoyaltyScope(booking *Booking) *Booking {

	ormDb := m.GetConnection()

	m.Encode(booking)

	//fmt.Printf("%s \n", booking.LoyaltyScopeJson)

	err := ormDb.Exec(`update bookings set loyalty_scope = ? where id = ?`, booking.LoyaltyScopeJson, booking.BookingId)

	if err.Error != nil {
		log.Fatal(err.Error)
	}

	return booking
}

func (m *BookingRepository) UpdatePointAmountEarned(bookingId int, pointAmountEarned float32) int {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`update bookings set points_earned = ? where id = ?`, pointAmountEarned, bookingId)

	if err.Error != nil {
		log.Fatal(err.Error)
	}

	return 1
}

func (m *BookingRepository) UpdatePaidByPoints(bookingId int, paidByPoints float32) int {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`update bookings set paid_by_points = ? where id = ?`, paidByPoints, bookingId)

	if err.Error != nil {
		log.Fatal(err.Error)
	}

	return 1
}

func (m *BookingRepository) UpdateBookingStatus(bookingId, status int) error {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`update bookings set status = ? where id = ?`, status, bookingId)

	if err.Error != nil {
		return err.Error
	}

	return nil
}

func (m *BookingRepository) UpdateRefPaidAt(bookingId int, paymentRef string, paidAt utils.NullTime) int {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`update bookings set paid_at = ?, payment_ref = ? where id = ?`, paidAt, paymentRef, bookingId)

	if err.Error != nil {
		log.Fatal(err.Error)
	}

	return 1
}

func (m *BookingRepository) UpdateHcnSentAt(bookingId int, hcnSentAt utils.NullTime) int {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`update bookings set hcn_sent_at = ? where id = ?`, hcnSentAt, bookingId)

	if err.Error != nil {
		log.Fatal(err.Error)
		return 0
	}

	return 1
}

func (m *BookingRepository) UpdatePayDateAndType(itineraryId int, paymentType string, payDate time.Time) int {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`update itinerary set pay_by_date = ? , requested_payment_method = ?  where id = ?`, payDate, paymentType, itineraryId)

	if err.Error != nil {
		log.Fatal(err.Error)
		return 0
	}
	return 1
}

func (m *BookingRepository) UpdateBookingGroupCodeByItineraryId(itineraryId int, code string, statuses []int) int {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`
			update bookings set booking_group_code = ? where itinerary_id = ? and status in (?)`,
		code, itineraryId, statuses)

	if err.Error != nil {
		log.Fatal(err.Error)
	}

	err = ormDb.Exec(`update transfer_bookings set itinerary_code = ? where itinerary_id = ? and status in (?)`,
		code, itineraryId, statuses)

	if err.Error != nil {
		log.Fatal(err.Error)
	}

	return 1
}

func (m *BookingRepository) UpdateAttractionDetails(booking *Booking) error {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`update bookings set activity_details = ? where id = ?`, booking.ActivityDetails.String, booking.BookingId)

	if err.Error != nil {
		return err.Error
	}

	return nil
}

func (m *BookingRepository) GetConfirmedBookingsCounter(agencyId, userId int, fromDate time.Time) int {

	ormDb := m.GetConnection()

	var counter int = 0
	var booking Booking

	ormDb.Model(&booking).Where(`agency_id = ? and user_id = ? and status = 5 and paid_at >= ?`, agencyId, userId, fromDate).Count(&counter)

	return counter
}

func (m *BookingRepository) ListByProductTypeStatusCreatedDate(productTypeIds []int, statuses []int, createdFrom, createdTo time.Time) []*Booking {

	ormDb := m.GetConnection()

	var bookings []*Booking

	ormDb.Where(`product_type_id in (?) and status in (?) and created_at between ? and ?`,
		productTypeIds, statuses, createdFrom, createdTo).Find(&bookings)

	return bookings
}
