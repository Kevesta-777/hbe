package model

import (
	"database/sql"
	"encoding/json"
	"roomres/model"
	"roomres/utils"
	"time"
)

type Booking struct {
	Id                     int       `json:"id"`
	AgencyId               int       `json:"agencyId" gorm:"column:agency_id"`
	UserId                 int       `json:"userId" gorm:"column:user_id"`
	ProviderId             int       `json:"providerId" gorm:"column:provider_id"`
	HotelId                int       `json:"hotelId" gorm:"column:hotel_id"`
	BookingRef             string    `json:"bookingRef" gorm:"column:booking_ref"`
	PaymentRef             string    `json:"paymentRef" gorm:"column:payment_ref"`
	CcId                   int       `json:"cclId" gorm:"column:cc_id"`
	Status                 int       `json:"status" gorm:"column:status"`
	RoomType               string    `json:"roomType" gorm:"column:room_type"`
	CheckIn                time.Time `json:"checkIn" gorm:"column:check_in"`
	CheckOut               time.Time `json:"checkOut" gorm:"column:check_out"`
	CustomerName           string    `json:"customerName" gorm:"column:customer_name"`
	Email                  string    `json:"email"`
	Total                  float32   `json:"total" gorm:"column:total"`
	ProviderTotal          float32   `json:"providerTotal" gorm:"column:provider_total"`
	Commission             float32   `json:"commission" gorm:"column:commission"`
	PaidAt                 time.Time `json:"paidAt" gorm:"column:paid_at"`
	CancelledAt            time.Time `json:"cancelledAt" gorm:"column:cancelled_at"`
	CreatedAt              time.Time `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt              time.Time `json:"updatedAt" gorm:"column:updated_at"`
	CommissionPayout       float32   `json:"commissionPayout" gorm:"column:commission_payout"`
	CommissionRr           float32   `json:"commissionRr" gorm:"column:commission_rr"`
	SpecialRequest         string    `json:"specialRequest" gorm:"column:special_request"`
	CancelRequestedAt      time.Time `json:"cancelRequestedAt" gorm:"column:cancel_requested_at"`
	CancelRef              string    `json:"cancelRef" gorm:"column:cancel_ref"`
	CancelReasonIndex      int       `json:"cancelReasonIndex" gorm:"column:cancel_reason_index"`
	CancelData             string    `json:"cancelData" gorm:"column:cancel_data"`
	PaymentType            string    `json:"paymentType" gorm:"column:payment_type"`
	CcProvider             string    `json:"ccProvider" gorm:"column:cc_provider"`
	SupplierName           string    `json:"supplierName" gorm:"column:supplier_name"`
	HotelPhoneNumber       string    `json:"hotelPhoneNumber" gorm:"column:hotel_phone_number"`
	BookingGroupCode       string    `json:"bookingGroupCode" gorm:"column:booking_group_code"`
	HotelExternalCode      string    `json:"hotelExternalCode" gorm:"column:hotel_external_code"`
	GuestTotalPrice        float32   `json:"guestTotalPrice" gorm:"column:guest_total_price"`
	ProfileId              int       `json:"profileId" gorm:"column:profile_id"`
	AffiliateProfileId     int       `json:"affiliateProfileId" gorm:"column:affiliate_profile_id"`
	ItineraryId            int       `json:"itineraryId" gorm:"column:itinerary_id"`
	BookingItineraryStatus int       `json:"bookingItineraryStatus" gorm:"column:booking_itinerary_status"`
	PointsEarned           float32   `json:"pointsEarned" gorm:"column:points_earned"`
	PaidByPoints           float32   `json:"paidByPoints" gorm:"column:paid_by_points"`
	LoyaltyScope           string    `json:"loyaltyScope" gorm:"column:loyalty_scope"`
	ProductTypeId          int       `json:"productTypeId" gorm:"column:product_type_id"`

	ItineraryCode                  string    `json:"itineraryCode" gorm:"column:itinerary_code"`
	UserName                       string    `json:"userName" gorm:"column:username"`
	UserFirstName                  string    `json:"userFirstName" gorm:"column:user_firstname"`
	UserLastName                   string    `json:"userLastName" gorm:"column:user_lastname"`
	BoardType                      string    `json:"boardType" gorm:"column:board_type"`
	HotelName                      string    `json:"hotelName" gorm:"column:hotelname"`
	HoldAt                         time.Time `json:"holdAt" gorm:"column:hold_at"`
	AgencyName                     string    `json:"agencyName" gorm:"column:agencyname"`
	Profile                        string    `json:"profile" gorm:"column:profile"`
	ProviderName                   string    `json:"providerName" gorm:"column:providername"`
	ItineraryStatus                int       `json:"itineraryStatus" gorm:"column:itinerary_status"`
	ItineraryCancellactionDeadline time.Time `json:"itineraryCancellationDeadline" gorm:"column:itinerary_cancellation_deadline"`
	DeferPaymentDate               time.Time `json:"deferPaymentDate" gorm:"column:defer_payment_date"`
	DeferDays                      int       `json:"deferDays" gorm:"column:defer_days"`
	Hcn                            string    `json:"hcn" gorm:"column:hcn"`
	HcnSentAt                      time.Time `json:"hcnSentAt" gorm:"column:hcn_sent_at"`

	Details          json.RawMessage         `json:"details" sql:"type:json"`
	DetailInfo       *BookingDetails         `json:"detailInfo"`
	AttractionDetail *AttractionDetails      `json:"attractionDetails" gorm:"-"`
	CarRentalDetail  *model.CarRentalDetails `json:"carrentalDetails" gorm:"-"`
	MultiTourDetail  *model.MultiTourDetails `json:"multitourDetails" gorm:"-"`

	ActivityDetails sql.NullString `gorm:"column:activity_details" json:"-"`

	SupplierCheckIn            time.Time  `json:"supplier_check_in" gorm:"column:supplier_checkin"`
	SupplierCheckOut           time.Time  `json:"supplier_check_out" gorm:"column:supplier_checkout"`
	SupplierFreeCancellation   string     `json:"supplier_freeCancellation" gorm:"column:supplier_freeCancellation"`
	SupplierCancelPolicies     string     `json:"supplier_cancelPolicies" gorm:"column:supplier_cancelPolicies"`
	SupplierTotal              float32    `json:"supplier_total" gorm:"column:supplier_total"`
	AgentBookingFee            float32    `json:"agentBookingFee" gorm:"column:agent_booking_fee"`
	AggregatedStatementTotal   float32    `json:"aggregatedStatementTotal" gorm:"column:aggregated_statement_total"`
	AggregatedStatementCount   float32    `json:"aggregatedStatementCount" gorm:"column:aggregated_statement_count"`
	Address1                   string     `json:"address1" gorm:"column:address1"`
	Address2                   string     `json:"address2" gorm:"column:address2"`
	City                       string     `json:"city" gorm:"column:city"`
	Country                    string     `json:"country" gorm:"column:country"`
	AffiliateProfile           string     `json:"affilateprofile" gorm:"column:affilateprofile"`
	RefundStatus               int        `json:"refundStatus"`
	IsPartialRefund            bool       `json:"isPartialRefund"`
	Score1                     int        `json:"score1" gorm:"column:score1"`
	ActionId                   string     `json:"action_id" gorm:"column:action_id"`
	Score2                     int        `json:"score2" gorm:"column:score2"`
	Score3                     int        `json:"score3" gorm:"column:score3"`
	Score4                     int        `json:"score4" gorm:"column:score4"`
	AgentActivationDate        *time.Time `json:"agentActivationDate" gorm:"column:agent_activation_date"`
	UsersTotalNumberOfBookings int        `json:"usersTotalNumberOfBookings" gorm:"column:users_total_number_of_bookings"`
	NativeProviderTotal        float32    `json:"nativeProviderTotal" gorm:"column:native_provider_total"`
	DepositTotal               float32    `json:"deposit_total" gorm:"column:deposit_total"`
	SecondaryPaymentRef        string     `json:"secondary_payment_ref" gorm:"column:secondary_payment_ref"`
	SecondaryPaidAt            time.Time  `json:"secondary_paid_at" gorm:"column:secondary_paid_at"`
	NativeProviderCurrency     string     `json:"nativeProviderCurrency" gorm:"column:native_provider_currency"`

	SupplierBookingStatements []*model.SupplierStatementBookingFlat `json:"supplierBookingStatements" gorm:"-"`

	CheckInText  string `json:"checkInText" gorm:"-"`
	CheckOutText string `json:"checkOutText" gorm:"-"`

	StripeInfoMessage             string         `json:"stripeInfoMessage" gorm:"-"`
	StripeInfoMessageForSecondary string         `json:"stripeInfoMessageForSecondary" gorm:"-"`
	FullPaymentDeadlineDate       string         `json:"fullPaymentDeadlineDate" gorm:"-"` //valid for multitour
	PayByDate                     utils.NullTime `json:"-" gorm:"column:itinerary_pay_by_date"`
	PayByDateText                 string         `json:"payByDate" gorm:"-"`
	RequestedPaymentMethod        string         `json:"requestedPaymentMethod" gorm:"requested_payment_method"`
	CustomerPan                   string         `json:"customerPan" gorm:"customer_pan"`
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
	RoomNRF                    bool                        `json:"roomNRF"`
	RoomPromo                  bool                        `json:"roomPromo"`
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
	Balance                    float32                     `json:"balance"`
	PaymentSource              *PaymentSource              `json:"paymentSource"`
	Notes                      string                      `json:"notes"`
}

type BookingRoom struct {
	ConfirmationRef int64  `json:"confirmationRef"`
	CancellationRef string `json:"cancellationRef"`
	BedTypeId       int    `json:"bedTypeId,omitempty"`
	BedType         string `json:"bedType"`
	RateCode        string `json:"rateCode"`
	Phone           string `json:"phone"`
	Adults          int    `json:"adults"`
	Children        int    `json:"children"`
	BoardType       string `json:"boardType"`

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

type PaymentSource struct {
	Brand string `json:"brand"`
	Last4 string `json:"last4"`
}

type BookingPage struct {
	Total       int        `json:"total"`
	Offset      int        `json:"offset"`
	PageSize    int        `json:"pageSize"`
	BookingList []*Booking `json:"bookingList"`
}

type BookingSearch struct {
	Query  string `json:"query"`
	Limit  int    `json:"limit"`
	Offset int    `json:"offset"`
}

type HeldAndDefferedBookingSearch struct {
	UserId int `json:"userId"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type BookingAllSearch struct {
	Query      string      `json:"query"`
	Limit      int         `json:"limit"`
	Offset     int         `json:"offset"`
	Field      string      `json:"field"`
	FilterList *FilterList `json:"filterList"`
}

type FilterList struct {
	ProductTypeId      int       `json:"productTypeId" gorm:"column:product_type_id"`
	AgencyId           int       `json:"agencyId"`
	UserId             int       `json:"userId,omitempty"`
	ProviderId         int       `json:"providerId"`
	ProfileId          int       `json:"profileId"`
	AffiliateProfileId int       `json:"affiliateProfileId"`
	PaymentType        int       `json:"paymentType"`
	Status             int       `json:"status"`
	DateFrom           time.Time `json:"dateFrom"`
	DateTo             time.Time `json:"dateTo"`
	StayedOnly         bool      `json:"stayedOnly"`
	GroupBy            string    `json:"groupBy"`
	WhichDate          string    `json:"whichDate"`
	HotelNameFilter    string    `json:"hotelNameFilter"`
}

type BookingForSupplierSearch struct {
	QueryList *BookingForSupplierRequest `json:"queryList"`
	Limit     int                        `json:"limit"`
	Offset    int                        `json:"offset"`
}

type ProviderAndRefSearchRequest struct {
	ProviderId int    `json:"providerId"`
	BookingRef string `json:"bookingRef"`
}

type ProviderAndRefSearchResponse struct {
	BookingId      int        `json:"bookingId"`
	BookingDate    time.Time  `json:"bookingDate"`
	FoundCount     int        `json:"foundCount"`
	PartialMatches []*Booking `json:"partialMatches"`
}

type BookingForSupplierRequest struct {
	ProfileId  int       `json:"profileId"`
	ProviderId int       `json:"providerId"`
	DateFrom   time.Time `json:"dateFrom"`
	DateTo     time.Time `json:"dateTo"`
	Search     string    `json:"search"`
}

type BookingForPayment struct {
	Id                 int       `json:"id"`
	AgencyId           int       `json:"agencyId" gorm:"column:agency_id"`
	UserId             int       `json:"userId" gorm:"column:user_id"`
	ProviderId         int       `json:"providerId" gorm:"column:provider_id"`
	ProfileId          int       `json:"profileId" gorm:"column:profile_id"`
	AffiliateProfileId int       `json:"affiliateProfileId" gorm:"column:affiliate_profile_id"`
	ProductTypeId      int       `json:"productTypeId" gorm:"column:product_type_id"`
	HotelId            int       `json:"hotelId" gorm:"column:hotel_id"`
	CcId               int       `json:"cclId" gorm:"column:cc_id"`
	Status             int       `json:"status" gorm:"column:status"`
	CheckIn            time.Time `json:"checkIn" gorm:"column:check_in"`
	CheckOut           time.Time `json:"checkOut" gorm:"column:check_out"`
	CustomerName       string    `json:"customerName" gorm:"column:customer_name"`
	Total              float32   `json:"total" gorm:"column:total"`
	CreatedAt          time.Time `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt          time.Time `json:"updatedAt" gorm:"column:updated_at"`
	PaymentType        string    `json:"paymentType" gorm:"column:payment_type"`
	HotelName          string    `json:"hotelName" gorm:"column:hotelname"`
	CardType           string    `json:"cardType" gorm:"column:card_type"`
	CardDigits         string    `json:"cardDigits" gorm:"column:card_digits"`
}

type BookingForPaymentPage struct {
	Total              int                  `json:"total"`
	Offset             int                  `json:"offset"`
	PageSize           int                  `json:"pageSize"`
	BookingPaymentList []*BookingForPayment `json:"bookingPaymentList"`
}

type BookingCommentRequest struct {
	AgencyId  int `json:"agencyId"`
	UserId    int `json:"userId"`
	BookingId int `json:"bookingId"`
}

type BookingCommentResponse struct {
	BookingId      int    `json:"bookingId"`
	BookingComment string `json:"bookingComment"`
}
