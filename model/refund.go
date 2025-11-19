package model

import (
	"database/sql"
	"encoding/json"
	"roomres/repository"
	"roomres/utils"
	"time"
)

type RefundSearch struct {
	Limit           int    `json:"limit"`
	Offset          int    `json:"offset"`
	AgencyId        int    `json:"agencyId"`
	Status          int    `json:"status"`
	BookingStatus   int    `json:"bookingStatus"`
	SupplierId      int    `json:"supplierId"`
	FullyRefundable bool   `json:"fullyRefundable"`
	FilterBy        string `json:"filterBy"`
	SortBy          string `json:"sortBy"`
	PaymentMethod   string `json:"paymentMethod"`
}

type RefundRequest struct {
	AgencyId   int    `json:"agencyId"`
	Status     int    `json:"status"`
	SupplierId string `json:"supplierId"`
}
type RefundDetails struct {
	FullyRefundable int `json:"fully_refundable"`
	// BookingPrevMonth    int `json:"booking_prev_month"`
	// AgentCommissionPaid int `json:"agent_commission_paid"`
}
type Refund struct {
	RefundId                   int       `json:"refundId"`
	BookingId                  int       `json:"bookingId"`
	SupplierConfirmationNumber string    `json:"supplierConfirmationNumber"`
	CheckIn                    string    `json:"checkIn"`
	Agency                     string    `json:"agency"`
	Status                     int       `json:"status"`
	Supplier                   string    `json:"supplier"`
	PaymentMethod              string    `json:"paymentMethod"`
	CCProvider                 string    `json:"ccProvider"`
	Partial                    bool      `json:"partial"`
	OurCost                    string    `json:"ourCost"`
	RRRevenue                  string    `json:"rrRevenue"`
	TotalCommission            string    `json:"totalCommission"`
	AgentCommission            string    `json:"agentCommission"`
	RRCommission               string    `json:"rrCommission"`
	RRProfit                   string    `json:"rrProfit"`
	RefundToProcess            string    `json:"refundToProcess"`
	BookingDetail              string    `json:"bookingDetail"`
	BookingDate                time.Time `json:"bookingDate"`
	CancelDate                 time.Time `json:"cancelDate"`
	CancelPolicy               string    `json:"cancelPolicy"`
	Comment                    string    `json:"comment"`
	CurrencyCode               string    `json:"currencyCode"`
	ProductTypeId              string    `json:"productTypeId"`
	ProviderId                 int       `json:"providerId"`

	SupplierInfoFound  bool   `json:"supplierInfoFound"`
	SupplierInfoTotal  string `json:"supplierInfoTotal"`
	SupplierInfoStatus string `json:"supplierInfoStatus"`

	RefundBalance            float32 `json:"refundBalance"`
	AggregatedStatementTotal float32 `json:"aggregatedStatementTotal"`
	AggregatedStatementCount int     `json:"aggregatedStatementCount"`
}

type PureRefund struct {
	Id                  int64           `json:"id"`
	BookingId           int             `json:"booking_id"`
	Status              int             `json:"status"`
	Type                int             `json:"type"`
	ApproverId          int             `json:"approver_id"`
	Amount              float32         `json:"amount"`
	PaymentRef          string          `json:"payment_ref"`
	PaymentType         string          `json:"payment_type"`
	CCProvider          string          `json:"cc_provider"`
	Partial             bool            `json:"partial"`
	CompletedAt         time.Time       `json:"completed_at"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
	Details             json.RawMessage `json:"details"`
	IsRefundable        bool            `json:"isRefundable"`
	AgentCommissionPaid bool            `json:"agentCommissionPaid"`
	RefundRef           string          `json:"refundRef"`
}

type RefundPage struct {
	Total            int       `json:"total"`
	Offset           int       `json:"offset"`
	PageSize         int       `json:"pageSize"`
	Refunds          []*Refund `json:"refundList"`
	RefundsForManual []*Refund `json:"refundListForManual"`
}

type RefundDetailRequest struct {
	Id int `json:"id"`
}

type RefundDetail struct {
	Id int `json:"id"`

	UserId    int `json:"userId"`
	AgencyId  int `json:"agencyId"`
	ProfileId int `json:"profileId"`

	UserName   string `json:"userName"`
	AgencyName string `json:"agencyName"`

	Name string `json:"name"`
	Code string `json:"code"`

	Status int `json:"status"`

	DetailsJson string `json:"-"`

	ItineraryDetails *repository.ItineraryDetails `json:"details"`

	// Bookings         []*repository.Booking         `json:"-"`
	// TransferBookings []*repository.TransferBooking `json:"-"`

	AllBookings []interface{} `json:"allBookings,omitempty"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	PaidAt utils.NullTime `json:"paidAt"`
	HoldAt utils.NullTime `json:"holdAt"`

	PayDeadline string `json:"payDeadline"`

	FirstCheckIn utils.NullTime `json:"firstCheckIn"`
	LastCheckIn  utils.NullTime `json:"lastCheckIn"`

	CancellationDeadline utils.NullTime `json:"cancellationDeadLine"`

	AllowBookHold    bool   `json:"allowBookHold"`
	AllowDefer       bool   `json:"allowDefer"`
	DeferPaymentDate string `json:"deferPaymentDate"`

	NumHotels  int    `json:"numHotels"`
	HotelNames string `json:"hotelNames"`

	PaymentRef        string  `json:"paymentRef"`
	TotalChargeAmount float32 `json:"totalChargeAmount"`

	PaymentMethods  []string `json:"paymentMethods"`
	ProfileCurrency string   `json:"profileCurrency"`

	OriginalItineraryId sql.NullInt64 `json:"originalItineraryId"`

	LoyaltySpendInfo   *repository.LoyaltySpendInfo   `json:"loyaltySpendInfo"`
	LoyaltyEarningInfo *repository.LoyaltyEarningInfo `json:"loyaltyEarningInfo"`

	ParentItineraries   []*repository.Refund `json:"parentItineraries,omitempty"`
	ChildrenItineraries []*repository.Refund `json:"childrenItineraries,omitempty"`
}
