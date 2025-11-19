package model

import (
	"roomres/model"
	"time"
)

type BookingTransferUpdateRequest struct {
	BookingUpdateRequest          *model.BookingUpdateRequest `json:"bookingUpdateRequest"`
	TransferSpecificUpdateRequest *Transfer                   `json:"transferSpecificUpdateRequest"`
}

type Transfer struct {
	Id                     int       `json:"id"`
	AgencyId               int       `json:"agencyId" gorm:"column:agency_id"`
	UserId                 int       `json:"userId" gorm:"column:user_id"`
	ItineraryId            int       `json:"itineraryId" gorm:"column:itinerary_id"`
	BookingRef             string    `json:"bookingRef" gorm:"column:booking_reference"`
	OrderRef               string    `json:"orderRef" gorm:"column:order_reference"`
	NoTransfers            int       `json:"noTransfers" gorm:"column:no_transfers"`
	PaymentType            string    `json:"paymentType" gorm:"column:payment_type"`
	DateEntered            time.Time `json:"dateEntered" gorm:"column:date_entered"`
	PdfVoucher             string    `json:"pdfVoucher" gorm:"column:pdf_voucher"`
	HtmlVoucher            string    `json:"htmlVoucher" gorm:"column:html_voucher"`
	Agency                 string    `json:"agency" gorm:"column:agency"`
	Email                  string    `json:"email" gorm:"column:email"`
	Title                  string    `json:"title" gorm:"column:title"`
	FirstName              string    `json:"firstName" gorm:"column:firstname"`
	LastName               string    `json:"lastName" gorm:"column:lastname"`
	Telephone              string    `json:"telephone" gorm:"column:telephone"`
	Currency               string    `json:"currency" gorm:"column:currency"`
	SalePrice              float32   `json:"salePrice" gorm:"column:sale_price"`
	TotalPrice             float32   `json:"totalPrice" gorm:"column:total_price"`
	TransactionFee         float32   `json:"transactionFee" gorm:"column:transaction_fee"`
	CarbonOffset           float32   `json:"carbonOffset" gorm:"column:carbon_offset"`
	OptionExtras           float32   `json:"optionExtras" gorm:"column:option_extras"`
	CreditAmount           float32   `json:"creditAmount" gorm:"column:credit_amount"`
	CreatedAt              time.Time `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt              time.Time `json:"updatedAt" gorm:"column:updated_at"`
	CancelledAt            time.Time `json:"cancelledAt" gorm:"column:cancelled_at"`
	ItineraryCode          string    `json:"itineraryCode" gorm:"column:itinerary_code"`
	Status                 int       `json:"status" gorm:"column:status"`
	HotelId                int       `json:"hotelId" gorm:"column:hotel_id"`
	ProfileId              int       `json:"profileId" gorm:"column:profile_id"`
	AffiliateProfileId     int       `json:"affiliateId" gorm:"column:affiliate_profile_id"`
	PickupOneway           time.Time `json:"pickupOneway" gorm:"column:pickup_oneway"`
	ProductTypeId          int       `json:"productTypeId" gorm:"column:product_type_id"`
	PaymentRef             string    `json:"paymentRef" gorm:"column:payment_ref"`
	PaidAt                 time.Time `json:"paidAt" gorm:"column:paid_at"`
	PayByDate              time.Time `json:"payByDate" gorm:"column:pay_by_date"`
	RequestedPaymentMethod string    `json:"requestedPaymentMethod" gorm:"requested_payment_method"`

	UserName                       string    `json:"userName" gorm:"column:username"`
	HotelName                      string    `json:"hotelName" gorm:"column:hotelname"`
	AgencyName                     string    `json:"agencyName" gorm:"column:agencyname"`
	ItineraryStatus                int       `json:"itineraryStatus" gorm:"itinerary_status"`
	HoldAt                         time.Time `json:"holdAt" gorm:"column:hold_at"`
	ItineraryCancellactionDeadline time.Time `json:"itineraryCancellationDeadline" gorm:"column:itinerary_cancellation_deadline"`
	Total                          float32   `json:"total" gorm:"column:total"`
	ProviderTotal                  float32   `json:"providerTotal" gorm:"column:provider_total"`

	DetailsJson  string            `gorm:"column:details" json:"details"`
	TransferInfo []*model.Transfer `json:"transfersInfo" gorm:"-"`

	AggregatedStatementTotal  float32                               `json:"aggregatedStatementTotal" gorm:"column:aggregated_statement_total"`
	AggregatedStatementCount  float32                               `json:"aggregatedStatementCount" gorm:"column:aggregated_statement_count"`
	SupplierBookingStatements []*model.SupplierStatementBookingFlat `json:"supplierBookingStatements" gorm:"-"`

	StripeInfoMessage string `json:"stripeInfoMessage" gorm:"-"`
}

type TransferPage struct {
	Total        int         `json:"total"`
	Offset       int         `json:"offset"`
	PageSize     int         `json:"pageSize"`
	TransferList []*Transfer `json:"transferList"`
}

func (m *Transfer) TableName() string {
	return "transfer_bookings"
}
