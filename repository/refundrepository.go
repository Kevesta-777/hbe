package repository

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

const (
	RefundSearchFilterByZeroTotal              string = "filterByZeroTotal"
	RefundSearchFilterByNoPayment              string = "filterByNoPayment"
	RefundSearchFilterByZeroRefund             string = "filterByZeroRefund"
	RefundSearchFilterByZeroTotalANDZeroRefund string = "filterByZeroTotalANDZeroRefund"
	RefundSearchFilterByNoSupplierReference    string = "filterByNoSupplierReference"

	RefundSearchSortByRefIdDesc  string = "sortByRefIdDesc"
	RefundSearchSortByRefIdAsc   string = "sortByRefIdAsc"
	RefundSearchSortByCheckInAsc string = "sortByCheckInAsc"
)

type RefundSearch struct {
	Limit           int    `json:"limit"`
	Offset          int    `json:"offset"`
	AgencyId        int    `json:"agencyId"`
	Status          int    `json:"status"`
	SupplierId      int    `json:"supplierId"`
	FullyRefundable bool   `json:"fullyRefundable"`
	FilterBy        string `json:"filterBy"`
	SortBy          string `json:"sortBy"`
	PaymentMethod   string `json:"paymentMethod"`
	BookingStatus   int    `json:"bookingStatus"`
}

type RefundRequest struct {
	AgencyId   int       `json:"agencyId"`
	Status     int       `json:"status"`
	NameFilter string    `json:"nameFilter"`
	CodeFilter string    `json:"codeFilter"`
	DateFrom   time.Time `json:"dateFrom"`
	DateTo     time.Time `json:"dateTo"`
	CloneOnly  bool      `json:"cloneOnly"`
	ParentOnly bool      `json:"parentOnly"`
}

type Refund struct {
	RefundId                   int       `json:"refund_id" gorm:"column:refund_id"`
	BookingId                  int       `json:"booking_id" gorm:"column:booking_id"`
	SupplierConfirmationNumber string    `json:"supplier_confirmation_number" gorm:"column:supplier_confirmation_number"`
	Agency                     string    `json:"agency" gorm:"column:agency"`
	Status                     int       `json:"status" gorm:"column:status"`
	Supplier                   string    `json:"supplier" gorm:"column:supplier"`
	PaymentMethod              string    `json:"payment_method" gorm:"column:payment_method"`
	CCProvider                 string    `json:"cc_provider" gorm:"column:cc_provider"`
	Partial                    bool      `json:"partial" gorm:"column:partial"`
	OurCost                    string    `json:"our_cost" gorm:"column:our_cost"`
	RRRevenue                  string    `json:"rr_revenue" gorm:"column:rr_revenue"`
	TotalCommission            string    `json:"total_commission" gorm:"column:total_commission"`
	AgentCommission            string    `json:"agent_commission" gorm:"column:agent_commission"`
	RRCommission               string    `json:"rr_commission" gorm:"column:rr_commission"`
	RRProfit                   string    `json:"rr_profit" gorm:"column:rr_profit"`
	RefundToProcess            string    `json:"refund_to_process" gorm:"column:refund_to_process"`
	BookingDetail              string    `json:"booking_detail" gorm:"column:booking_detail"`
	BookingDate                time.Time `json:"booking_date" gorm:"column:booking_date"`
	CheckIn                    time.Time `json:"check_in" gorm:"column:check_in"`
	CancelDate                 time.Time `json:"cancel_date" gorm:"column:cancel_date"`
	RefundDetail               string    `json:"refund_detail" gorm:"column:refund_detail"`
	CurrencyCode               string    `json:"currency_code" gorm:"column:currency_code"`
	ProductTypeId              string    `json:"product_type_id" gorm:"column:product_type_id"`
	ProviderId                 int       `json:"provider_id" gorm:"column:provider_id"`
	Type                       int       `json:"refund_type" gorm:"column:refund_type"`
	AggregatedStatementTotal   float32   `json:"aggregatedStatementTotal" gorm:"column:aggregated_statement_total"`
	AggregatedStatementCount   int       `json:"aggregatedStatementCount" gorm:"column:aggregated_statement_count"`

	SupplierinfoBookingId      sql.NullInt64   `json:"-" gorm:"column:supplierinfo_booking_id"`
	SupplierinfoSupplierTotal  sql.NullFloat64 `json:"-" gorm:"column:supplierinfo_supplier_total"`
	SupplierinfoSupplierStatus sql.NullString  `json:"-" gorm:"column:supplierinfo_supplier_status"`

	BookingBalance sql.NullFloat64 `json:"-" gorm:"column:booking_balance"`
}
type PureRefund struct {
	Id          int64           `json:"id" gorm:"column:id"`
	BookingId   int             `json:"booking_id" gorm:"column:booking_id"`
	Status      int             `json:"status" gorm:"column:status"`
	Type        int             `json:"type" gorm:"column:type"`
	ApproverId  int             `json:"approver_id" gorm:"column:approver_id"`
	Amount      float32         `json:"amount" gorm:"column:amount"`
	PaymentRef  string          `json:"payment_ref" gorm:"column:payment_ref"`
	PaymentType string          `json:"payment_type" gorm:"column:payment_type"`
	RefundRef   string          `json:"payment_ref" gorm:"column:refund_ref"`
	CCProvider  string          `json:"cc_provider" gorm:"column:cc_provider"`
	Partial     bool            `json:"partial" gorm:"column:partial"`
	CompletedAt time.Time       `json:"completed_at" gorm:"column:completed_at"`
	Details     json.RawMessage `json:"details" gorm:"column:details"`
	CreatedAt   time.Time       `json:"created_at" gorm:"column:created_at"`
	UpdatedAt   time.Time       `json:"updated_at" gorm:"column:updated_at"`
}

func (m *Refund) TableName() string {
	return "refunds"
}

func (m *PureRefund) TableName() string {
	return "refunds"
}

type RefundCount struct {
	Count int `gorm:"column:itinerary_count"`
}

type IRefundRepository interface {
	IBaseRepository
	GetPageList(searchRequest *RefundSearch) ([]*Refund, int)
	Save(purRefund *PureRefund) *PureRefund
	GetRefundsByBookingId(bookingId int) []*PureRefund
	Get(refundId int64) *PureRefund

	ListRefundsForInvoice(agencyId int, paymentType string, completedBy time.Time) []*PureRefund
}

type RefundRepository struct {
	BaseRepository
}

func NewRefundRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *RefundRepository {

	rep := &RefundRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}
func (m *RefundRepository) GetRefundsByBookingId(id int) []*PureRefund {

	ormDb := m.GetConnection()

	var refunds []*PureRefund
	var args []interface{}

	queryForList := fmt.Sprintf(
		`select *
		from refunds
		where 
			refunds.booking_id=%d
		order by id desc`, id)

	ormDb.Raw(queryForList, args...).Find(&refunds)

	return refunds
}
func (m *RefundRepository) GetPageList(searchRequest *RefundSearch) ([]*Refund, int) {

	ormDb := m.GetConnection()

	var totalCount int
	var refunds []*Refund
	var refundsCount RefundCount
	offset := searchRequest.Offset
	limit := searchRequest.Limit
	status := searchRequest.Status
	providerId := searchRequest.SupplierId
	agencyId := searchRequest.AgencyId
	fullyRefundable := searchRequest.FullyRefundable
	paymentMethod := searchRequest.PaymentMethod
	bookingStatus := searchRequest.BookingStatus

	var query bytes.Buffer
	var args []interface{}

	queryForCount := fmt.Sprintf(
		`select count(*)
		from refunds 
				left join bookings 						
						left join providers 
						on 	bookings.provider_id=providers.id 						
				on bookings.id = refunds.booking_id 						
				left join agencies 
				on	bookings.agency_id = agencies.id
				left outer join bookingsupplierinfo on refunds.booking_id = bookingsupplierinfo.booking_id
		where 
			refunds.status=%d`, status)
	if bookingStatus > -1 {
		queryForCount = queryForCount + fmt.Sprintf(` and bookings.status = %d`, bookingStatus)
	}
	//bookings.status in (%d,%d) and refunds.status=%d`, 10, 5, status)
	queryForList := fmt.Sprintf(
		`select 
		refunds.id as refund_id, 
		refunds.booking_id as booking_id,	
		bookings.booking_ref as supplier_confirmation_number,	
		bookings.check_in,
		agencies.name as agency,	
		bookings.status as status,	
		providers.name as supplier,	
		bookings.payment_type as payment_method,	
		bookings.cc_provider as cc_provider,	
		refunds.partial as partial,	
		bookings.provider_total as our_cost,
		bookings.total as rr_revenue,
		cast(cast(bookings.details::json->'balance' as varchar(100)) as float) as booking_balance,
		bookings.commission as total_commission,
		bookings.commission_payout as agent_commission,
		bookings.commission_rr as rr_profit,
		refunds.amount as refund_to_process,
		bookings.details as booking_detail,	
		COALESCE(bookings.paid_at,bookings.created_at) as booking_date,
		bookings.cancelled_at as cancel_date,
		refunds.details as refund_detail,
		refunds.type as refund_type,
		profile.currency_code as currency_code,
		bookings.product_type_id as product_type_id,
		bookings.provider_id as provider_id,
		bookingsupplierinfo.booking_id as supplierinfo_booking_id,
		bookingsupplierinfo.supplier_total as supplierinfo_supplier_total,
		bookingsupplierinfo.supplier_status as supplierinfo_supplier_status,
		(select SUM(supplierstatementbooking.amount_paid) from supplierstatementbooking where supplierstatementbooking.booking_id = bookings.id) as aggregated_statement_total,
		(select COUNT(supplierstatementbooking.id) from supplierstatementbooking where supplierstatementbooking.booking_id = bookings.id) as aggregated_statement_count
		from refunds 
				left join bookings 						
						left join providers 
						on 	bookings.provider_id=providers.id 						
				on bookings.id = refunds.booking_id
				left outer join bookingsupplierinfo on refunds.booking_id = bookingsupplierinfo.booking_id
				left join agencies 
				on	bookings.agency_id = agencies.id  
				left join profile 
				on profile.id = bookings.profile_id
		where  
		refunds.status=%d`, status)
	if bookingStatus > -1 {
		queryForList = queryForList + fmt.Sprintf(` and bookings.status = %d`, bookingStatus)
	}
	//bookings.status in (%d,%d) and refunds.status=%d`, 10, 5, status)
	if providerId > 0 {
		query.WriteString(" and bookings.provider_id = ?")
		args = append(args, providerId)
	}

	if agencyId > 0 {
		query.WriteString(" and bookings.agency_id = ?")
		args = append(args, agencyId)
	}
	fmt.Println("paymentMethod:", paymentMethod)
	if paymentMethod != "all" {
		query.WriteString(" and bookings.payment_type = ?")
		args = append(args, paymentMethod)
	}

	if status != -1 {
		if fullyRefundable {
			query.WriteString(" and refunds.type = 0")
		} else {
			query.WriteString(" and refunds.type = 1")
		}
	}

	switch searchRequest.FilterBy {

	case RefundSearchFilterByZeroTotal:
		query.WriteString(" and not bookingsupplierinfo.supplier_total is null and bookingsupplierinfo.supplier_total = 0.0")
		break

	case RefundSearchFilterByNoPayment:
		query.WriteString(" and bookings.payment_type = ''")
		break

	case RefundSearchFilterByZeroRefund:

		if status != -1 {
			if !fullyRefundable {
				query.WriteString(" and refunds.amount = 0.0")
			}
		}

		break

	case RefundSearchFilterByZeroTotalANDZeroRefund:

		if status != -1 {
			if !fullyRefundable {
				query.WriteString(" and not bookingsupplierinfo.supplier_total is null and bookingsupplierinfo.supplier_total = 0.0")
				query.WriteString(" and refunds.amount = 0.0")
			}
		}

		break

	case RefundSearchFilterByNoSupplierReference:

		query.WriteString(" and (bookings.booking_ref is null or bookings.booking_ref = '')")

		break
	}

	queryForList += query.String()
	queryForCount += query.String()

	switch searchRequest.SortBy {

	case RefundSearchSortByRefIdAsc:
		queryForList += fmt.Sprintf(` order by refunds.id`)
		break
	case RefundSearchSortByRefIdDesc:
		queryForList += fmt.Sprintf(` order by refunds.id desc`)
		break
	case RefundSearchSortByCheckInAsc:
		queryForList += fmt.Sprintf(` order by bookings.check_in`)
		break
	default:
		queryForList += fmt.Sprintf(` order by refunds.created_at DESC`)
	}

	ormDb.Raw(queryForCount, args...).Count(&totalCount)
	ormDb.Raw(queryForList, args...).Limit(limit).Offset(offset).Find(&refunds)
	refundsCount.Count = totalCount
	return refunds, refundsCount.Count
}

func (m *RefundRepository) Get(refundId int64) *PureRefund {
	ormDb := m.GetConnection()

	var refund *PureRefund = &PureRefund{}

	notFound := ormDb.Where(`"id"=?`, refundId).First(refund).RecordNotFound()

	if notFound {
		return nil
	} else {
		return refund
	}
}

func (m *RefundRepository) Save(refund *PureRefund) *PureRefund {

	ormDb := m.GetConnection()
	currentRecord := m.Get(refund.Id)
	if currentRecord == nil {
		ormDb.Create(refund)
	} else {
		ormDb.Save(refund)
	}

	return refund
}
