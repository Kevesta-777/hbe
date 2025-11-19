package repository

import (
	"bytes"
	"encoding/json"
	"fmt"
	"roomres/utils"
	"strconv"
	"strings"
	"time"
)

const (
	BookingStatusPending int = 3

	BookingStatusConfirmedAndPending              int = 99
	BookingStatusConfirmedAndCancelledWithCharges     = 9900001

	BookingStatusHeld              int = 104
	BookingStatusDeferredConfirmed int = 109

	profileIdForUTC int = 1
)

var (
	BookingStatusConfirmedAndPending_ActualStatuses              = []int{BookingStatusPending, BookingStatusConfirmed}
	BookingStatusConfirmedAndCancelledWithCharges_ActualStatuses = []int{BookingStatusConfirmed, BookingStatusCancelledWithCharges}
)

const (
	SalesReportType_ByBookingDate string = "ByBookingDate"
	SalesReportType_ByCheckInDate string = "ByCheckInDate"
)

var SQL_STR_FOR_COUNT string = `select count(*) as counter`
var SQL_STR_FOR_PROVIDER string = `select providers.name, bookings.*`
var SQL_STR_FOR_AGENCY string = `select agencies.name, bookings.*`

var SQL_GET_SALES_REPORT_BY_PROVIDER string = `
from
(SELECT 
 coalesce(COUNT(bookings.id), 0) as num_bookings, 
 (coalesce(ROUND(SUM(bookings.total), 2), 0)::numeric)::text as booking_total_revenue, 
 (coalesce(ROUND(AVG(bookings.total), 2), 0)::numeric)::text as booking_avg_revenue, 
 ((coalesce(SUM(DATE_PART('day', bookings.check_out-bookings.check_in) * 
			  coalesce(jsonb_array_length((bookings.details->>'rooms')::jsonb), 1)), 0))::numeric)::text as booking_total_nights,
 (coalesce(ROUND(SUM(bookings.provider_total), 2), 0)::numeric)::text as booking_total_cost,
 (coalesce(ROUND(SUM(bookings.commission), 2), 0)::numeric)::text as booking_total_commission,
 (coalesce(ROUND(SUM(bookings.commission_payout), 2), 0)::numeric)::text as booking_total_commission_payout,
 (coalesce(ROUND(SUM(bookings.commission_rr), 2), 0)::numeric)::text as booking_total_commission_payout_rr,
 (coalesce(ROUND(SUM(bookings.commission_rr-bookings.points_earned*0.01), 2), 0)::numeric)::text as booking_total_commission_rr,
 (coalesce(ROUND(SUM(bookings.points_earned*0.01), 2), 0)::numeric)::text as booking_points_earned,
 provider_id

FROM bookings
where
`
var SQL_GET_SALES_REPORT_BY_AGENCY string = `
from
(SELECT 
 coalesce(COUNT(bookings.id), 0) as num_bookings, 
 (coalesce(ROUND(SUM(bookings.total), 2), 0)::numeric)::text as booking_total_revenue, 
 (coalesce(ROUND(AVG(bookings.total), 2), 0)::numeric)::text as booking_avg_revenue, 
 ((coalesce(SUM(DATE_PART('day', bookings.check_out-bookings.check_in) * 
			  coalesce(jsonb_array_length((bookings.details->>'rooms')::jsonb), 1)), 0))::numeric)::text as booking_total_nights,
 (coalesce(ROUND(SUM(bookings.provider_total), 2), 0)::numeric)::text as booking_total_cost,
 (coalesce(ROUND(SUM(bookings.commission), 2), 0)::numeric)::text as booking_total_commission,
 (coalesce(ROUND(SUM(bookings.commission_payout), 2), 0)::numeric)::text as booking_total_commission_payout,
 (coalesce(ROUND(SUM(bookings.commission_rr), 2), 0)::numeric)::text as booking_total_commission_payout_rr,
 (coalesce(ROUND(SUM(bookings.commission_rr-bookings.points_earned*0.01), 2), 0)::numeric)::text as booking_total_commission_rr,
 (coalesce(ROUND(SUM(bookings.points_earned*0.01), 2), 0)::numeric)::text as booking_points_earned,
 agency_id

FROM bookings
where
`
var SQL_GROUPBY_FOR_PROVIDER string = `
group by bookings.provider_id) bookings, providers
where bookings.provider_id = providers.id
`
var SQL_GROUPBY_FOR_AGENCY string = `
group by bookings.agency_id) bookings, agencies
where bookings.agency_id = agencies.id
`
var SQL_GET_BOOK_REPORT string = `
select bookings.id, itinerary.code as itinerary_code, agencies.name as agencyname, providers.name as providername, activepropertylist."Name" as hotelname,  
bookings.check_in, bookings.check_out, bookings.booking_ref, bookings.room_type, users.username as username, bookings.status, (bookings.total::numeric)::text

from bookings
left join users on users.id = bookings.user_id left join activepropertylist on activepropertylist."EANHotelID" = bookings.hotel_id
left join itinerary on itinerary.id = bookings.itinerary_id
left join agencies on agencies.id = bookings.agency_id left join providers on providers.id = bookings.provider_id
where
`

var SQL_GET_PAYMENT_REPORT string = `
select bookings.id, bookings.customer_name, activepropertylist."Name" as hotelname, (bookings.total::numeric)::text, bookings.details

from bookings
left join activepropertylist on activepropertylist."EANHotelID" = bookings.hotel_id
where
`

var SQL_GET_SUPPLIER_MATCH_REPORT string = `
select supplierbookings.booking_id, providers.name as providername, supplierbookings.ref, supplierbookings.booking_date as booking_date, 
bookings.check_in as mycheckin, bookings.check_out as mycheckout, supplierbookings.status_raw, supplierbookings.total, 
bookings.provider_total as myprovidertotal, supplierbookings.refunded
from supplierbookings
left join providers on providers.id = supplierbookings.provider_id left join bookings on bookings.id = supplierbookings.booking_id
where supplierbookings.booking_id > 0
`
var SQL_STR_ROOMRES_ONLY_REPORT string = `select bookings.id, providers.name as providername, bookings.booking_ref, 
bookings.created_at, bookings.check_in, bookings.check_out, bookings.status, (bookings.total::numeric)::text
from bookings, providers
where bookings.provider_id = providers.id
and bookings.id not in (select booking_id from supplierbookings)
`

var SQL_GET_NULL_PAIDDATE_REPORT string = `
SELECT bookings.id, itinerary.code as itinerary_code, bookings.payment_ref, 
agencies.name as agencyname, providers.name as providername,  activepropertylist."Name" as hotelname, bookings.check_in, 
bookings.check_out, bookings.booking_ref, bookings.room_type, bookings.customer_name, bookings.status, (bookings.total::numeric)::text
FROM bookings 
left join users on users.id = bookings.user_id left join activepropertylist on activepropertylist."EANHotelID" = bookings.hotel_id
left join itinerary on itinerary.id = bookings.itinerary_id
left join agencies on agencies.id = bookings.agency_id left join providers on providers.id = bookings.provider_id
WHERE bookings.paid_at is null and bookings.status in (5,14)
`
var SQL_GET_SEGMENTATION_AGENTS_LISTS string = `
	SELECT
	u.id,
	u.username,
	a."name" AS agency_name,
	u.created_at AS signup_date,
	ltl.display_name   
	FROM users u
	INNER JOIN agencies a ON u.agency_id = a.id AND a.profile_id = ?
	LEFT outer  JOIN users_stats u_s ON u.id = u_s.user_id
	LEFT OUTER JOIN loyalty_tier_level ltl ON ltl.id = u.loyalty_tier_level_id 
	WHERE u.status = ?   -- agent status
	AND u.loyalty_tier_level_id = ?
	AND COALESCE(u_s.last30days_searches, 0) %s
`
var SQL_GET_USER_REPORT string = `
select users.id, users.username, users.firstname, users.lastname, agencies.name as agencyname, users.email, users.status, users.phone, users.role

from users
left join agencies on agencies.id = users.agency_id
where
`

var SQL_GET_ORDER_BY_DESC string = `
order by bookings.id desc
`

var SQL_GET_AGENCY_REPORT string = `
select id, name, email, phone, address1, address2, state, postcode, country, status from agencies where
`

var SQL_GET_AGENCY_REPORT_ORDER_BY string = `
order by id desc
`

var SQL_GET_USER_REPORT_ORDER_BY string = `
order by users.id desc
`

var SQL_GET_SUPPLIER_MATCH_REPORT_ORDER_BY string = `
order by supplierbookings.check_in desc
`

var SQL_STR_ROOMRES_ONLY_REPORT_ORDER_BY string = `
order by check_in desc
`

type SalesReportRequest struct {
	ProductTypeId      int       `json:"productTypeId" gorm:"column:product_type_id"`
	AgencyId           int       `json:"agencyId"`
	ProviderId         int       `json:"providerId"`
	ProfileId          int       `json:"profileId"`
	AffiliateProfileId int       `json:"affiliateProfileId"`
	PaymentType        int       `json:"paymentType"`
	Status             int       `json:"status"`
	DateFrom           time.Time `json:"dateFrom"`
	DateTo             time.Time `json:"dateTo"`
	StayedOnly         bool      `json:"stayedOnly"`
	GroupBy            string    `json:"groupBy"`
	ReportType         string    `json:"reportType"`
}

type BookingReportRequest struct {
	ProductTypeId      int       `json:"productTypeId" gorm:"column:product_type_id"`
	AgencyId           int       `json:"agencyId"`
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
	Views              string    `json:"views"`
}

type BookingForPayment struct {
	Id           int                       `json:"id"`
	CustomerName string                    `json:"customerName" gorm:"column:customer_name"`
	Total        float32                   `json:"total" gorm:"column:total"`
	HotelName    string                    `json:"hotelName" gorm:"column:hotelname"`
	Details      json.RawMessage           `json:"details" sql:"type:json"`
	DetailInfo   *BookingDetailsForPayment `json:"detailInfo"`
}

type SupplierBookingReport struct {
	BookingId  int    `json:"booking_id"`
	ProviderId int    `json:"provider_id"`
	ProfileId  int    `json:"profile_id"`
	Ref        string `json:"ref"`

	CheckIn     *time.Time `json:"check_in" gorm:"column:check_in"`
	CheckOut    *time.Time `json:"check_out" gorm:"column:check_out"`
	BookingDate *time.Time `json:"booking_date" gorm:"column:booking_date"`

	StatusRaw string `json:"status_raw"`

	Total    float32 `json:"total" gorm:"column:total"`
	Refunded float32 `json:"refunded" gorm:"column:refunded"`

	IsError                int `json:"is_error"`
	IsMismatchAmount       int `json:"is_mismatch_amount"`
	IsMismatchCancellation int `json:"is_mismatch_cancellation"`

	ProviderName    string    `json:"providerName" gorm:"column:providername"`
	MyCheckIn       time.Time `json:"my_check_in" gorm:"column:mycheckin"`
	MyCheckOut      time.Time `json:"my_check_out" gorm:"column:mycheckout"`
	MyProviderTotal float32   `json:"my_provider_total" gorm:"column:myprovidertotal"`
}

type BookingDetailsForPayment struct {
	PaymentSource *PaymentSource `json:"paymentSource"`
}

type PaymentSource struct {
	Brand string `json:"brand"`
	Last4 string `json:"last4"`
}

type AgencyReportRequest struct {
	ProfileId           int    `json:"profileId"`
	AffiliateProfileId  int    `json:"affiliateProfileId"`
	Status              int    `json:"status"`
	AcquisitionSourceId int    `json:"acquisitionSourceId"`
	CountryState        string `json:"countryState"`
}

type AgencyByAgencyIdReportRequest struct {
	AgencyId int `json:"agencyId"`
}

type UserReportRequest struct {
	AgencyId int `json:"agencyId"`
	Status   int `json:"status"`
}

type SupplierMatchReportRequest struct {
	ForMatch               string    `json:"forMatch"`
	ProfileId              int       `json:"profileId"`
	ProviderId             int       `json:"providerId"`
	DateFrom               time.Time `json:"dateFrom"`
	DateTo                 time.Time `json:"dateTo"`
	IsError                int       `json:"isError"`
	IsPriceMismatch        int       `json:"isPriceMismatch"`
	IsCancelpolicyMismatch int       `json:"isCancelpolicyMismatch"`
	DifferType             string    `json:"differType"`
	DifferValue            float32   `json:"differValue"`
}

type RoomresOnlyReportRequest struct {
	ProfileId  int       `json:"profileId"`
	ProviderId int       `json:"providerId"`
	DateFrom   time.Time `json:"dateFrom"`
	DateTo     time.Time `json:"dateTo"`
}

type NPaidDateReportRequest struct {
	SearchText string `json:"searchText"`
}
type SegmentationAgentsLists struct {
	ProfileId   int    `json:"profileId"`
	AgentStatus int    `json:"agentStatus"`
	RowNum      int    `json:"rowNum"`
	ColNum      int    `json:"colNum"`
	AgentType   string `json:"agentType"`
}
type IExcelReportRepository interface {
	Execute(query string) ([][]string, error)
	ExecuteSalesReport(searchItem *SalesReportRequest) ([][]string, error)
	ExecuteBookingReport(searchItem *BookingReportRequest) ([][]string, error)
	ExecutePaymentReport(searchItem *BookingReportRequest) ([]*BookingForPayment, error)
	ExecuteAgencyReport(searchItem *AgencyReportRequest) ([][]string, error)
	ExecuteAgencyByAgencyIdReport(searchItem *AgencyByAgencyIdReportRequest) ([][]string, error)
	ExecuteUserReport(searchItem *UserReportRequest) ([][]string, error)
	ExecuteLoyaltyReport(profileId, agencyId, agentId int) ([][]string, error)
	ExecuteSupplierMatchReport(searchItem *SupplierMatchReportRequest) ([]*SupplierBookingReport, error)
	ExecuteRoomresOnlyReport(searchItem *RoomresOnlyReportRequest) ([][]string, error)
	ExecuteNullPaidDateReport(searchItem *NPaidDateReportRequest) ([][]string, error)
	ExecuteSegmentationAgentsListsReport(profileId int, agentStatus int, rowNum int, colNum int, agentType string) ([][]string, error)
}

type ExcelReportRepository struct {
	BaseRepository
}

func NewExcelReportRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *ExcelReportRepository {
	rep := &ExcelReportRepository{}
	rep.RepositoryConnectionSettings = repositoryConnectionSettings
	return rep
}

func (m *ExcelReportRepository) Execute(query string) (results [][]string, err error) {
	db := m.GetConnection()

	rows, err := db.Raw(query).Rows()
	if err != nil {
		fmt.Println("Failed to run query", err)
		return
	}

	cols, err := rows.Columns()
	if err != nil {
		fmt.Println("Failed to get columns", err)
		return
	}

	for rows.Next() {
		// Create a slice of interface{}'s to represent each column,
		// and a second slice to contain pointers to each item in the columns slice.
		columns := make([]interface{}, len(cols))
		columnPointers := make([]interface{}, len(cols))
		for i, _ := range columns {
			columnPointers[i] = &columns[i]
		}

		// Scan the result into the column pointers...
		if err := rows.Scan(columnPointers...); err != nil {
			return nil, err
		}

		// Create our map, and retrieve the value for each column from the pointers slice,
		// storing it in the map with the name of the column as the key.
		m := []string{}
		for i, _ := range cols {
			val := columnPointers[i].(*interface{})
			m = append(m, convertString(*val))
		}

		// Outputs: map[columnName:value columnName2:value2 columnName3:value3 ...]
		results = append(results, m)
	}

	return results, nil
}

func (m *ExcelReportRepository) ExecuteSalesReport(searchItem *SalesReportRequest) (results [][]string, err error) {
	db := m.GetConnection()
	paymentTypeStr := ""
	var query bytes.Buffer
	var args []interface{}
	var queryText string

	productTypeId := searchItem.ProductTypeId
	agencyId := searchItem.AgencyId
	providerId := searchItem.ProviderId
	profileId := searchItem.ProfileId
	affiliateProfileId := searchItem.AffiliateProfileId
	status := searchItem.Status
	paymentType := searchItem.PaymentType
	reportType := searchItem.ReportType

	if reportType == "" {
		reportType = SalesReportType_ByBookingDate
	}

	stayedOnly := searchItem.StayedOnly
	groupBy := searchItem.GroupBy

	if reportType == SalesReportType_ByBookingDate {

		dateFrom := utils.ConvertLocalToUTC(profileIdForUTC, searchItem.DateFrom)
		dateTo := utils.ConvertLocalToUTC(profileIdForUTC, searchItem.DateTo)

		if status == 109 {
			query.WriteString("(bookings.created_at is not null and (bookings.created_at < ? and bookings.created_at >= ?))")
		} else {
			query.WriteString("(bookings.paid_at is not null and (bookings.paid_at < ? and bookings.paid_at >= ?))")
		}

		args = append(args, dateTo)
		args = append(args, dateFrom)

	} else if reportType == SalesReportType_ByCheckInDate {

		dateFrom := searchItem.DateFrom
		dateTo := searchItem.DateTo

		query.WriteString("(bookings.check_in >= ? and bookings.check_in < ?)")

		args = append(args, dateFrom)
		args = append(args, dateTo)

	} else {

		return [][]string{{}}, nil
	}

	if productTypeId > 0 {
		query.WriteString(" and ")
		query.WriteString("bookings.product_type_id = ?")
		args = append(args, productTypeId)
	}

	if groupBy == "agency" && agencyId > 0 {
		query.WriteString(" and ")
		query.WriteString("bookings.agency_id = ?")
		args = append(args, agencyId)
	}
	if groupBy == "supplier" && providerId > 0 {
		query.WriteString(" and ")
		query.WriteString("bookings.provider_id = ?")
		args = append(args, providerId)
	}

	if profileId > 0 {
		query.WriteString(" and ")
		query.WriteString("bookings.profile_id = ?")
		args = append(args, profileId)
	}
	if affiliateProfileId > 0 {
		query.WriteString(" and ")
		query.WriteString("bookings.affiliate_profile_id = ?")
		args = append(args, affiliateProfileId)
	}
	if status > 0 {
		if status == BookingStatusConfirmedAndPending {
			query.WriteString(" and ")
			//query.WriteString("bookings.status = ? or bookings.status = 5")
			query.WriteString("bookings.status in (?)")
			args = append(args, BookingStatusConfirmedAndPending_ActualStatuses)
		} else if status == BookingStatusConfirmedAndCancelledWithCharges {
			query.WriteString(" and ")
			//query.WriteString("bookings.status = ? or bookings.status = 5")
			query.WriteString("bookings.status in (?)")
			args = append(args, BookingStatusConfirmedAndCancelledWithCharges_ActualStatuses)
		} else {
			query.WriteString(" and ")
			query.WriteString("bookings.status = ?")
			args = append(args, status)
		}
	} else {
		query.WriteString(" and ")
		query.WriteString("bookings.status = 5")
	}

	if paymentType > 0 {
		if paymentType == 1 {
			paymentTypeStr = "cc"
		} else if paymentType == 2 {
			paymentTypeStr = "enett"
		} else if paymentType == 3 {
			paymentTypeStr = "poa"
		} else if paymentType == 4 {
			paymentTypeStr = "pah"
		} else if paymentType == 5 {
			paymentTypeStr = "loyalty"
		} else if paymentType == 6 {
			paymentTypeStr = "cc"
		}

		query.WriteString(" and ")
		if paymentType == 6 {
			query.WriteString("bookings.payment_type = ? and bookings.payment_ref = 'credit'")
		} else {
			query.WriteString("bookings.payment_type = ?")
		}
		args = append(args, paymentTypeStr)
	}

	if stayedOnly {
		query.WriteString(" and ")
		query.WriteString("bookings.check_in < now()")
	}

	if groupBy == "supplier" {
		queryText = fmt.Sprintf("%s %s %s %s", SQL_STR_FOR_PROVIDER, SQL_GET_SALES_REPORT_BY_PROVIDER, query.String(), SQL_GROUPBY_FOR_PROVIDER)
	} else {
		queryText = fmt.Sprintf("%s %s %s %s", SQL_STR_FOR_AGENCY, SQL_GET_SALES_REPORT_BY_AGENCY, query.String(), SQL_GROUPBY_FOR_AGENCY)
	}

	rows, err := db.Order("bookings.booking_total_revenue desc").Raw(queryText, args...).Rows()
	if err != nil {
		fmt.Println("Failed to run query", err)
		return
	}

	cols, err := rows.Columns()
	if err != nil {
		fmt.Println("Failed to get columns", err)
		return
	}

	for rows.Next() {
		// Create a slice of interface{}'s to represent each column,
		// and a second slice to contain pointers to each item in the columns slice.
		columns := make([]interface{}, len(cols))
		columnPointers := make([]interface{}, len(cols))
		for i, _ := range columns {
			columnPointers[i] = &columns[i]
		}

		// Scan the result into the column pointers...
		if err := rows.Scan(columnPointers...); err != nil {
			return nil, err
		}

		// Create our map, and retrieve the value for each column from the pointers slice,
		// storing it in the map with the name of the column as the key.
		m := []string{}
		for i, _ := range cols {
			val := columnPointers[i].(*interface{})
			m = append(m, convertString(*val))
		}

		// Outputs: map[columnName:value columnName2:value2 columnName3:value3 ...]
		results = append(results, m)
	}

	return results, nil
}

func (m *ExcelReportRepository) ExecuteBookingReport(searchItem *BookingReportRequest) (results [][]string, err error) {
	db := m.GetConnection()
	paymentTypeStr := ""
	var query bytes.Buffer
	var args []interface{}
	var queryText string

	productTypeId := searchItem.ProductTypeId
	agencyId := searchItem.AgencyId
	providerId := searchItem.ProviderId
	profileId := searchItem.ProfileId
	affiliateProfileId := searchItem.AffiliateProfileId
	status := searchItem.Status
	paymentType := searchItem.PaymentType

	dateFrom := utils.GetLocalProfileTime(profileIdForUTC, searchItem.DateFrom)
	dateTo := utils.GetLocalProfileTime(profileIdForUTC, searchItem.DateTo)

	stayedOnly := searchItem.StayedOnly
	whichDate := searchItem.WhichDate

	if whichDate == "createdate" {
		query.WriteString("(bookings.created_at is not null and (bookings.created_at < ? and bookings.created_at >= ?))")
		args = append(args, dateTo)
		args = append(args, dateFrom)
	} else if whichDate == "checkin" {
		query.WriteString("(bookings.check_in is not null and (bookings.check_in < ? and bookings.check_in >= ?))")
		args = append(args, dateTo)
		args = append(args, dateFrom)
	} else if whichDate == "paiddate" {
		query.WriteString("(bookings.paid_at is not null and (bookings.paid_at < ? and bookings.paid_at >= ?))")
		args = append(args, dateTo)
		args = append(args, dateFrom)
	} else {
		query.WriteString("1=1")
	}

	if productTypeId > 0 {
		query.WriteString(" and ")
		query.WriteString("bookings.product_type_id = ?")
		args = append(args, productTypeId)
	}

	if agencyId > 0 {
		query.WriteString(" and ")
		query.WriteString("bookings.agency_id = ?")
		args = append(args, agencyId)
	}
	if providerId > 0 {
		query.WriteString(" and ")
		query.WriteString("bookings.provider_id = ?")
		args = append(args, providerId)
	}

	if profileId > 0 {
		query.WriteString(" and ")
		query.WriteString("bookings.profile_id = ?")
		args = append(args, profileId)
	}
	if affiliateProfileId > 0 {
		query.WriteString(" and ")
		query.WriteString("bookings.affiliate_profile_id = ?")
		args = append(args, affiliateProfileId)
	}
	if status > 0 {
		if status == BookingStatusConfirmedAndPending {
			query.WriteString(" and ")
			//query.WriteString("bookings.status = ? or bookings.status = 5")
			query.WriteString("bookings.status in (?)")
			args = append(args, BookingStatusConfirmedAndPending_ActualStatuses)
		} else if status == BookingStatusConfirmedAndCancelledWithCharges {
			query.WriteString(" and ")
			//query.WriteString("bookings.status = ? or bookings.status = 5")
			query.WriteString("bookings.status in (?)")
			args = append(args, BookingStatusConfirmedAndCancelledWithCharges_ActualStatuses)
		} else {
			query.WriteString(" and ")
			query.WriteString("bookings.status = ?")
			args = append(args, status)
		}
	} else {
		query.WriteString(" and ")
		query.WriteString("bookings.status = ?")
		args = append(args, BookingStatusConfirmed)
	}
	if paymentType > 0 {
		if paymentType == 1 {
			paymentTypeStr = "cc"
		} else if paymentType == 2 {
			paymentTypeStr = "enett"
		} else if paymentType == 3 {
			paymentTypeStr = "poa"
		} else if paymentType == 4 {
			paymentTypeStr = "pah"
		} else if paymentType == 5 {
			paymentTypeStr = "loyalty"
		} else if paymentType == 6 {
			paymentTypeStr = "cc"
		}
		query.WriteString(" and ")
		if paymentType == 6 {
			query.WriteString("bookings.payment_type = ? and bookings.payment_ref = 'credit'")
		} else {
			query.WriteString("bookings.payment_type = ?")
		}
		args = append(args, paymentTypeStr)
	}

	if stayedOnly {
		query.WriteString(" and ")
		query.WriteString("bookings.check_in < now()")
	}

	queryText = fmt.Sprintf("%s %s %s", SQL_GET_BOOK_REPORT, query.String(), SQL_GET_ORDER_BY_DESC)

	rows, err := db.Raw(queryText, args...).Rows()

	if err != nil {
		fmt.Println("Failed to run query", err)
		return
	}

	cols, err := rows.Columns()
	if err != nil {
		fmt.Println("Failed to get columns", err)
		return
	}

	for rows.Next() {
		// Create a slice of interface{}'s to represent each column,
		// and a second slice to contain pointers to each item in the columns slice.
		columns := make([]interface{}, len(cols))
		columnPointers := make([]interface{}, len(cols))
		for i, _ := range columns {
			columnPointers[i] = &columns[i]
		}
		// Scan the result into the column pointers...
		if err := rows.Scan(columnPointers...); err != nil {
			return nil, err
		}

		// Create our map, and retrieve the value for each column from the pointers slice,
		// storing it in the map with the name of the column as the key.
		m := []string{}
		for i, _ := range cols {
			val := columnPointers[i].(*interface{})
			m = append(m, convertString(*val))
		}

		// Outputs: map[columnName:value columnName2:value2 columnName3:value3 ...]
		results = append(results, m)
	}

	return results, nil
}

func (m *ExcelReportRepository) ExecutePaymentReport(searchItem *BookingReportRequest) (bookings []*BookingForPayment, err error) {
	db := m.GetConnection()
	newBookings := []*BookingForPayment{}
	paymentTypeStr := ""
	var query bytes.Buffer
	var args []interface{}
	var queryText string

	productTypeId := searchItem.ProductTypeId
	agencyId := searchItem.AgencyId
	providerId := searchItem.ProviderId
	profileId := searchItem.ProfileId
	affiliateProfileId := searchItem.AffiliateProfileId
	status := searchItem.Status
	paymentType := searchItem.PaymentType

	dateFrom := utils.GetLocalProfileTime(profileIdForUTC, searchItem.DateFrom)
	dateTo := utils.GetLocalProfileTime(profileIdForUTC, searchItem.DateTo)

	stayedOnly := searchItem.StayedOnly
	whichDate := searchItem.WhichDate

	if whichDate == "createdate" {
		query.WriteString("(bookings.created_at is not null and (bookings.created_at < ? and bookings.created_at >= ?))")
		args = append(args, dateTo)
		args = append(args, dateFrom)
	} else if whichDate == "checkin" {
		query.WriteString("(bookings.check_in is not null and (bookings.check_in < ? and bookings.check_in >= ?))")
		args = append(args, dateTo)
		args = append(args, dateFrom)
	} else if whichDate == "paiddate" {
		query.WriteString("(bookings.paid_at is not null and (bookings.paid_at < ? and bookings.paid_at >= ?))")
		args = append(args, dateTo)
		args = append(args, dateFrom)
	} else {
		query.WriteString("1=1")
	}

	if productTypeId > 0 {
		query.WriteString(" and ")
		query.WriteString("bookings.product_type_id = ?")
		args = append(args, productTypeId)
	}

	if agencyId > 0 {
		query.WriteString(" and ")
		query.WriteString("bookings.agency_id = ?")
		args = append(args, agencyId)
	}
	if providerId > 0 {
		query.WriteString(" and ")
		query.WriteString("bookings.provider_id = ?")
		args = append(args, providerId)
	}

	if profileId > 0 {
		query.WriteString(" and ")
		query.WriteString("bookings.profile_id = ?")
		args = append(args, profileId)
	}
	if affiliateProfileId > 0 {
		query.WriteString(" and ")
		query.WriteString("bookings.affiliate_profile_id = ?")
		args = append(args, affiliateProfileId)
	}
	if status > 0 {
		if status == BookingStatusConfirmedAndPending {
			query.WriteString(" and ")
			//query.WriteString("bookings.status = ? or bookings.status = 5")
			query.WriteString("bookings.status in (?)")
			args = append(args, BookingStatusConfirmedAndPending_ActualStatuses)
		} else if status == BookingStatusConfirmedAndCancelledWithCharges {
			query.WriteString(" and ")
			//query.WriteString("bookings.status = ? or bookings.status = 5")
			query.WriteString("bookings.status in (?)")
			args = append(args, BookingStatusConfirmedAndCancelledWithCharges_ActualStatuses)
		} else {
			query.WriteString(" and ")
			query.WriteString("bookings.status = ?")
			args = append(args, status)
		}
	} else {
		query.WriteString(" and ")
		query.WriteString("bookings.status = ?")
		args = append(args, BookingStatusConfirmed)
	}
	if paymentType > 0 {
		if paymentType == 1 {
			paymentTypeStr = "cc"
		} else if paymentType == 2 {
			paymentTypeStr = "enett"
		}
		query.WriteString(" and ")
		query.WriteString("bookings.payment_type = ?")
		args = append(args, paymentTypeStr)
	}

	if stayedOnly {
		query.WriteString(" and ")
		query.WriteString("bookings.check_in < now()")
	}

	queryText = fmt.Sprintf("%s %s %s", SQL_GET_PAYMENT_REPORT, query.String(), SQL_GET_ORDER_BY_DESC)

	err = db.Raw(queryText, args...).Find(&bookings).Error

	for _, booking := range bookings {
		json.Unmarshal(booking.Details, &booking.DetailInfo)
		booking.Details = nil
		newBookings = append(newBookings, booking)
	}

	return newBookings, err
}

func (m *ExcelReportRepository) ExecuteAgencyReport(searchItem *AgencyReportRequest) (results [][]string, err error) {
	db := m.GetConnection()

	var query bytes.Buffer
	var args []interface{}
	var queryText string

	profileId := searchItem.ProfileId
	affiliateProfileId := searchItem.AffiliateProfileId
	status := searchItem.Status
	acquisitionSourceId := searchItem.AcquisitionSourceId
	countryState := searchItem.CountryState

	if profileId > 0 {
		query.WriteString("profile_id = ?")
		args = append(args, profileId)
	} else {
		query.WriteString("1=1")
	}
	if affiliateProfileId > 0 {
		query.WriteString(" and ")
		query.WriteString("affiliate_profile_id = ?")
		args = append(args, affiliateProfileId)
	}
	if status > 0 {
		query.WriteString(" and ")
		query.WriteString("status = ?")
		args = append(args, status)
	}
	if acquisitionSourceId > 0 {
		query.WriteString(" and ")
		query.WriteString("acquisition_source_id = ?")
		args = append(args, acquisitionSourceId)
	}
	if countryState != "" {
		query.WriteString(" and ")
		query.WriteString("state = ?")
		args = append(args, countryState)
	}

	queryText = fmt.Sprintf("%s %s %s", SQL_GET_AGENCY_REPORT, query.String(), SQL_GET_AGENCY_REPORT_ORDER_BY)

	rows, err := db.Raw(queryText, args...).Rows()

	if err != nil {
		fmt.Println("Failed to run query", err)
		return
	}

	cols, err := rows.Columns()
	if err != nil {
		fmt.Println("Failed to get columns", err)
		return
	}

	for rows.Next() {
		// Create a slice of interface{}'s to represent each column,
		// and a second slice to contain pointers to each item in the columns slice.
		columns := make([]interface{}, len(cols))
		columnPointers := make([]interface{}, len(cols))
		for i, _ := range columns {
			columnPointers[i] = &columns[i]
		}
		// Scan the result into the column pointers...
		if err := rows.Scan(columnPointers...); err != nil {
			return nil, err
		}

		// Create our map, and retrieve the value for each column from the pointers slice,
		// storing it in the map with the name of the column as the key.
		m := []string{}
		for i, _ := range cols {
			val := columnPointers[i].(*interface{})
			m = append(m, convertString(*val))
		}

		// Outputs: map[columnName:value columnName2:value2 columnName3:value3 ...]
		results = append(results, m)
	}

	return results, nil
}

func (m *ExcelReportRepository) ExecuteAgencyByAgencyIdReport(searchItem *AgencyByAgencyIdReportRequest) (results [][]string, err error) {
	db := m.GetConnection()

	var query bytes.Buffer
	var args []interface{}
	var queryText string

	agencyId := searchItem.AgencyId

	if agencyId > 0 {
		query.WriteString("id = ?")
		args = append(args, agencyId)
	} else {
		query.WriteString("1=1")
	}

	queryText = fmt.Sprintf("%s %s", SQL_GET_AGENCY_REPORT, query.String())

	rows, err := db.Raw(queryText, args...).Rows()

	if err != nil {
		fmt.Println("Failed to run query", err)
		return
	}

	cols, err := rows.Columns()
	if err != nil {
		fmt.Println("Failed to get columns", err)
		return
	}

	for rows.Next() {
		// Create a slice of interface{}'s to represent each column,
		// and a second slice to contain pointers to each item in the columns slice.
		columns := make([]interface{}, len(cols))
		columnPointers := make([]interface{}, len(cols))
		for i, _ := range columns {
			columnPointers[i] = &columns[i]
		}
		// Scan the result into the column pointers...
		if err := rows.Scan(columnPointers...); err != nil {
			return nil, err
		}

		// Create our map, and retrieve the value for each column from the pointers slice,
		// storing it in the map with the name of the column as the key.
		m := []string{}
		for i, _ := range cols {
			val := columnPointers[i].(*interface{})
			m = append(m, convertString(*val))
		}

		// Outputs: map[columnName:value columnName2:value2 columnName3:value3 ...]
		results = append(results, m)
	}

	return results, nil
}

func (m *ExcelReportRepository) ExecuteUserReport(searchItem *UserReportRequest) (results [][]string, err error) {
	db := m.GetConnection()

	var query bytes.Buffer
	var args []interface{}
	var queryText string

	agencyId := searchItem.AgencyId
	status := searchItem.Status

	if agencyId > 0 {
		query.WriteString("users.agency_id = ?")
		args = append(args, agencyId)
	} else {
		query.WriteString("1=1")
	}

	query.WriteString(" and ")
	query.WriteString("users.status = ?")
	args = append(args, status)

	queryText = fmt.Sprintf("%s %s %s", SQL_GET_USER_REPORT, query.String(), SQL_GET_USER_REPORT_ORDER_BY)

	rows, err := db.Raw(queryText, args...).Rows()

	if err != nil {
		fmt.Println("Failed to run query", err)
		return
	}

	cols, err := rows.Columns()
	if err != nil {
		fmt.Println("Failed to get columns", err)
		return
	}

	for rows.Next() {
		// Create a slice of interface{}'s to represent each column,
		// and a second slice to contain pointers to each item in the columns slice.
		columns := make([]interface{}, len(cols))
		columnPointers := make([]interface{}, len(cols))
		for i, _ := range columns {
			columnPointers[i] = &columns[i]
		}
		// Scan the result into the column pointers...
		if err := rows.Scan(columnPointers...); err != nil {
			return nil, err
		}

		// Create our map, and retrieve the value for each column from the pointers slice,
		// storing it in the map with the name of the column as the key.
		m := []string{}
		for i, _ := range cols {
			val := columnPointers[i].(*interface{})
			m = append(m, convertString(*val))
		}

		// Outputs: map[columnName:value columnName2:value2 columnName3:value3 ...]
		results = append(results, m)
	}

	return results, nil
}

/*
func (m *ExcelReportRepository) ExecuteLoyaltyReport(profileId, agencyId, agentId int) (results [][]string, err error) {
	db := m.GetConnection()

	var query bytes.Buffer
	var args []interface{}
	var queryText string

	if profileId > 0 {
		query.WriteString(" and ")
		query.WriteString("t1.profile_id = ?")
		args = append(args, profileId)
	}

	if agencyId > 0 {
		query.WriteString(" and ")
		query.WriteString("t1.agency_id = ?")
		args = append(args, agencyId)
	}

	if agentId > 0 {
		query.WriteString(" and ")
		query.WriteString("t1.agent_id = ?")
		args = append(args, agentId)
	}

	queryText = fmt.Sprintf("%s %s %s", SQL_LOYALTY_REPORT_BEFORE, query.String(), SQL_LOYALTY_REPORT_AFTER)

	rows, err := db.Raw(queryText, args...).Rows()

	if err != nil {
		fmt.Println("Failed to run query", err)
		return
	}

	cols, err := rows.Columns()
	if err != nil {
		fmt.Println("Failed to get columns", err)
		return
	}

	for rows.Next() {
		// Create a slice of interface{}'s to represent each column,
		// and a second slice to contain pointers to each item in the columns slice.
		columns := make([]interface{}, len(cols))
		columnPointers := make([]interface{}, len(cols))
		for i, _ := range columns {
			columnPointers[i] = &columns[i]
		}
		// Scan the result into the column pointers...
		if err := rows.Scan(columnPointers...); err != nil {
			return nil, err
		}

		// Create our map, and retrieve the value for each column from the pointers slice,
		// storing it in the map with the name of the column as the key.
		m := []string{}
		for i, _ := range cols {
			val := columnPointers[i].(*interface{})
			m = append(m, convertString(*val))
		}

		// Outputs: map[columnName:value columnName2:value2 columnName3:value3 ...]
		results = append(results, m)
	}

	return results, nil
}

*/

func (m *ExcelReportRepository) ExecuteLoyaltyReport(profileId, agencyId, agentId int) (results [][]string, err error) {
	db := m.GetConnection()

	var args []interface{}

	args = append(args, profileId)
	args = append(args, profileId)

	args = append(args, agencyId)
	args = append(args, agencyId)

	rows, err := db.Raw(SQL_LOYALTY_REPORT_V2_DATA, args...).Rows()

	if err != nil {
		fmt.Println("Failed to run query", err)
		return
	}

	cols, err := rows.Columns()
	if err != nil {
		fmt.Println("Failed to get columns", err)
		return
	}

	for rows.Next() {
		// Create a slice of interface{}'s to represent each column,
		// and a second slice to contain pointers to each item in the columns slice.
		columns := make([]interface{}, len(cols))
		columnPointers := make([]interface{}, len(cols))
		for i, _ := range columns {
			columnPointers[i] = &columns[i]
		}
		// Scan the result into the column pointers...
		if err := rows.Scan(columnPointers...); err != nil {
			return nil, err
		}

		// Create our map, and retrieve the value for each column from the pointers slice,
		// storing it in the map with the name of the column as the key.
		m := []string{}
		for i, _ := range cols {
			val := columnPointers[i].(*interface{})
			m = append(m, convertString(*val))
		}

		// Outputs: map[columnName:value columnName2:value2 columnName3:value3 ...]
		results = append(results, m)
	}

	return results, nil
}

func (m *ExcelReportRepository) ExecuteRoomresOnlyReport(searchItem *RoomresOnlyReportRequest) (results [][]string, err error) {
	db := m.GetConnection()

	var query bytes.Buffer
	var args []interface{}
	var queryText string

	profileId := searchItem.ProfileId
	providerId := searchItem.ProviderId
	dateFrom := utils.GetLocalProfileTime(profileIdForUTC, searchItem.DateFrom)
	dateTo := utils.GetLocalProfileTime(profileIdForUTC, searchItem.DateTo)

	query.WriteString("and (bookings.created_at is not null and (bookings.created_at < ? and bookings.created_at >= ?))")
	args = append(args, dateTo)
	args = append(args, dateFrom)

	if providerId > 0 {
		query.WriteString(" and ")
		query.WriteString("bookings.provider_id = ?")
		args = append(args, providerId)
	}

	if profileId > 0 {
		query.WriteString(" and ")
		query.WriteString("bookings.profile_id = ?")
		args = append(args, profileId)
	}

	queryText = fmt.Sprintf("%s %s %s", SQL_STR_ROOMRES_ONLY_REPORT, query.String(), SQL_STR_ROOMRES_ONLY_REPORT_ORDER_BY)

	rows, err := db.Raw(queryText, args...).Rows()

	if err != nil {
		fmt.Println("Failed to run query", err)
		return
	}

	cols, err := rows.Columns()
	if err != nil {
		fmt.Println("Failed to get columns", err)
		return
	}

	for rows.Next() {
		// Create a slice of interface{}'s to represent each column,
		// and a second slice to contain pointers to each item in the columns slice.
		columns := make([]interface{}, len(cols))
		columnPointers := make([]interface{}, len(cols))
		for i, _ := range columns {
			columnPointers[i] = &columns[i]
		}
		// Scan the result into the column pointers...
		if err := rows.Scan(columnPointers...); err != nil {
			return nil, err
		}

		// Create our map, and retrieve the value for each column from the pointers slice,
		// storing it in the map with the name of the column as the key.
		m := []string{}
		for i, _ := range cols {
			val := columnPointers[i].(*interface{})
			m = append(m, convertString(*val))
		}

		// Outputs: map[columnName:value columnName2:value2 columnName3:value3 ...]
		results = append(results, m)
	}

	return results, nil
}

func (m *ExcelReportRepository) ExecuteSupplierMatchReport(searchItem *SupplierMatchReportRequest) (supplierBookings []*SupplierBookingReport, err error) {
	db := m.GetConnection()

	var args []interface{}

	forMatch := searchItem.ForMatch
	profileId := searchItem.ProfileId
	providerId := searchItem.ProviderId

	dateFrom := utils.GetLocalProfileTime(profileIdForUTC, searchItem.DateFrom)
	dateTo := utils.GetLocalProfileTime(profileIdForUTC, searchItem.DateTo)

	isError := searchItem.IsError
	isPriceMismatch := searchItem.IsPriceMismatch
	isCancelpolicyMismatch := searchItem.IsCancelpolicyMismatch

	differType := searchItem.DifferType
	differValue := searchItem.DifferValue

	whereStr := ""

	res := db.Table("supplierbookings").Select(`supplierbookings.booking_id, providers.name as providername, supplierbookings.ref, supplierbookings.booking_date, ` +
		`supplierbookings.check_in, supplierbookings.check_out, supplierbookings.status_raw, supplierbookings.total, bookings.provider_total as myprovidertotal, supplierbookings.refunded, ` +
		`supplierbookings.is_error, supplierbookings.is_mismatch_amount, supplierbookings.is_mismatch_cancellation`).
		Joins(`left join providers on providers.id = supplierbookings.provider_id left join bookings on bookings.id = supplierbookings.booking_id`)

	if providerId > 0 {
		if forMatch == "both" { // both match
			if profileId > 0 {
				if differType == "dollar" {
					whereStr = (`supplierbookings.booking_id > 0 and supplierbookings.provider_id = ? and supplierbookings.profile_id = ? and ` +
						`(supplierbookings.booking_date is not null and (supplierbookings.booking_date < ? and supplierbookings.booking_date >= ?)) and ` +
						`abs(bookings.provider_total - supplierbookings.total) > ?`)
					args = append(args, providerId)
					args = append(args, profileId)
					args = append(args, dateTo)
					args = append(args, dateFrom)
					args = append(args, differValue)
				} else if differType == "percent" {
					whereStr = (`supplierbookings.booking_id > 0 and supplierbookings.provider_id = ? and supplierbookings.profile_id = ? and ` +
						`(supplierbookings.booking_date is not null and (supplierbookings.booking_date < ? and supplierbookings.booking_date >= ?)) and ` +
						`abs((bookings.provider_total - supplierbookings.total) / bookings.provider_total) * 100 >= ?`)
					args = append(args, providerId)
					args = append(args, profileId)
					args = append(args, dateTo)
					args = append(args, dateFrom)
					args = append(args, differValue)
				} else {
					whereStr = (`supplierbookings.booking_id > 0 and supplierbookings.provider_id = ? and supplierbookings.profile_id = ? and ` +
						`(supplierbookings.booking_date is not null and (supplierbookings.booking_date < ? and supplierbookings.booking_date >= ?))`)
					args = append(args, providerId)
					args = append(args, profileId)
					args = append(args, dateTo)
					args = append(args, dateFrom)
				}

			} else {
				if differType == "dollar" {
					whereStr = (`supplierbookings.booking_id > 0 and supplierbookings.provider_id = ? and ` +
						`(supplierbookings.booking_date is not null and (supplierbookings.booking_date < ? and supplierbookings.booking_date >= ?)) and ` +
						`abs(bookings.provider_total - supplierbookings.total) > ?`)
					args = append(args, providerId)
					args = append(args, dateTo)
					args = append(args, dateFrom)
					args = append(args, differValue)
				} else if differType == "percent" {
					whereStr = (`supplierbookings.booking_id > 0 and supplierbookings.provider_id = ? and ` +
						`(supplierbookings.booking_date is not null and (supplierbookings.booking_date < ? and supplierbookings.booking_date >= ?)) and ` +
						`abs((bookings.provider_total - supplierbookings.total) / bookings.provider_total) * 100 >= ?`)
					args = append(args, providerId)
					args = append(args, dateTo)
					args = append(args, dateFrom)
					args = append(args, differValue)
				} else {
					whereStr = (`supplierbookings.booking_id > 0 and supplierbookings.provider_id = ? and ` +
						`(supplierbookings.booking_date is not null and (supplierbookings.booking_date < ? and supplierbookings.booking_date >= ?))`)
					args = append(args, providerId)
					args = append(args, dateTo)
					args = append(args, dateFrom)
				}

			}
			errorConditions := []string{}
			if isError == 1 {
				errorConditions = append(errorConditions, "supplierbookings.is_error = 1")
			}
			if isPriceMismatch == 1 {
				errorConditions = append(errorConditions, "supplierbookings.is_mismatch_amount = 1")
			}
			if isCancelpolicyMismatch == 1 {
				errorConditions = append(errorConditions, "supplierbookings.is_mismatch_cancellation = 1")
			}
			if len(errorConditions) > 0 {
				whereStr += " and (" + strings.Join(errorConditions, " or ") + ")"
			}
		} else { // supplier only
			if profileId > 0 {
				whereStr = (`supplierbookings.booking_id = 0 and supplierbookings.provider_id = ? and supplierbookings.profile_id = ? and ` +
					`(supplierbookings.booking_date is not null and (supplierbookings.booking_date < ? and supplierbookings.booking_date >= ?))`)
				args = append(args, providerId)
				args = append(args, profileId)
				args = append(args, dateTo)
				args = append(args, dateFrom)
			} else {
				whereStr = (`supplierbookings.booking_id = 0 and supplierbookings.provider_id = ? and ` +
					`(supplierbookings.booking_date is not null and (supplierbookings.booking_date < ? and supplierbookings.booking_date >= ?))`)
				args = append(args, providerId)
				args = append(args, dateTo)
				args = append(args, dateFrom)
			}
		}

	} else {
		if forMatch == "both" { // both match
			if profileId > 0 {
				whereStr = (`supplierbookings.booking_id > 0 and supplierbookings.profile_id = ? and ` +
					`supplierbookings.booking_date is not null and (supplierbookings.booking_date < ? and supplierbookings.booking_date >= ?)`)
				args = append(args, profileId)
				args = append(args, dateTo)
				args = append(args, dateFrom)
			} else {
				whereStr = (`supplierbookings.booking_id > 0 and ` +
					`supplierbookings.booking_date is not null and (supplierbookings.booking_date < ? and supplierbookings.booking_date >= ?)`)
				args = append(args, dateTo)
				args = append(args, dateFrom)
			}

			errorConditions := []string{}
			if isError == 1 {
				errorConditions = append(errorConditions, "supplierbookings.is_error = 1")
			}
			if isPriceMismatch == 1 {
				errorConditions = append(errorConditions, "supplierbookings.is_mismatch_amount = 1")
			}
			if isCancelpolicyMismatch == 1 {
				errorConditions = append(errorConditions, "supplierbookings.is_mismatch_cancellation = 1")
			}
			if len(errorConditions) > 0 {
				whereStr += " and (" + strings.Join(errorConditions, " or ") + ")"
			}
		} else { // supplier only
			if profileId > 0 {
				whereStr = (`supplierbookings.booking_id = 0 and supplierbookings.profile_id = ? and ` +
					`supplierbookings.booking_date is not null and (supplierbookings.booking_date < ? and supplierbookings.booking_date >= ?)`)
				args = append(args, profileId)
				args = append(args, dateTo)
				args = append(args, dateFrom)
			} else {
				whereStr = (`supplierbookings.booking_id = 0 and ` +
					`supplierbookings.booking_date is not null and (supplierbookings.booking_date < ? and supplierbookings.booking_date >= ?)`)

				args = append(args, dateTo)
				args = append(args, dateFrom)
			}
		}

	}

	err = res.Order("supplierbookings.check_in DESC").Where(whereStr, args...).Find(&supplierBookings).Error

	return supplierBookings, err
}
func (m *ExcelReportRepository) ExecuteNullPaidDateReport(searchItem *NPaidDateReportRequest) (results [][]string, err error) {
	db := m.GetConnection()

	var args []interface{}
	var queryText string
	queryStr := searchItem.SearchText

	whereStr := ""

	queryInt, err := strconv.ParseInt(queryStr, 10, 64)
	if err == nil {
		whereStr = SQL_GET_NULL_PAIDDATE_REPORT + " and (bookings.id = ? or bookings.booking_ref = ? or bookings.booking_group_code = ?)"
		args = append(args, queryInt)
		args = append(args, queryStr)
		args = append(args, queryStr)
	} else {
		if queryStr != "" {
			whereStr = SQL_GET_NULL_PAIDDATE_REPORT + " and (bookings.booking_ref = ? or bookings.booking_group_code = ?)"
			args = append(args, queryStr)
			args = append(args, queryStr)
		} else {
			whereStr = SQL_GET_NULL_PAIDDATE_REPORT
		}
	}

	queryText = fmt.Sprintf("%s %s", whereStr, SQL_GET_ORDER_BY_DESC)

	rows, err := db.Raw(queryText, args...).Rows()

	if err != nil {
		fmt.Println("Failed to run query", err)
		return
	}

	cols, err := rows.Columns()
	if err != nil {
		fmt.Println("Failed to get columns", err)
		return
	}

	for rows.Next() {
		// Create a slice of interface{}'s to represent each column,
		// and a second slice to contain pointers to each item in the columns slice.
		columns := make([]interface{}, len(cols))
		columnPointers := make([]interface{}, len(cols))
		for i, _ := range columns {
			columnPointers[i] = &columns[i]
		}
		// Scan the result into the column pointers...
		if err := rows.Scan(columnPointers...); err != nil {
			return nil, err
		}

		// Create our map, and retrieve the value for each column from the pointers slice,
		// storing it in the map with the name of the column as the key.
		m := []string{}
		for i, _ := range cols {
			val := columnPointers[i].(*interface{})
			m = append(m, convertString(*val))
		}

		// Outputs: map[columnName:value columnName2:value2 columnName3:value3 ...]
		results = append(results, m)
	}

	return results, nil
}

func (m *ExcelReportRepository) ExecuteSegmentationAgentsListsReport(profileId int, agentStatus int, rowNum int, colNum int, agentType string) (results [][]string, err error) {
	ormDb := m.GetConnection()
	params := []interface{}{}
	paramslast30days := []interface{}{colNum, rowNum}
	var segmentHistory []*SegmentHistoryLast30Days
	var segmentItems []*SegmentationListsItem
	params = append(params, profileId)
	params = append(params, agentStatus)
	params = append(params, colNum)
	params = append(params, rowNum)

	err = ormDb.Raw(QUERY_SEGMENT_AGENTS_HISTORY_LAST30DAYS, paramslast30days...).Find(&segmentHistory).Error
	if err != nil {
		fmt.Println("Failed to run history query", err)
		return
	}

	footerQuery := fmt.Sprintf(QUERY_SEGMENT_AGENTS_LIST_FOOTER, agentType)
	query := fmt.Sprintf("%s %s %s order by u.id", QUERY_SEGMENT_AGENTS_LIST_HEADER, QUERY_SEGMENT_AGENTS_LIST_BODY, footerQuery)
	err = ormDb.Raw(query, params...).Find(&segmentItems).Error
	if err != nil {
		fmt.Println("Failed to run segment items query", err)
		return
	}

	historyMap := make(map[int]bool)
	for _, history := range segmentHistory {
		historyMap[history.UserId] = true
	}

	for _, item := range segmentItems {
		item.Status = historyMap[item.AgentId]
	}

	rows, err := ormDb.Raw(query, params...).Rows()
	if err != nil {
		fmt.Println("Failed to run query", err)
		return
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		fmt.Println("Failed to get columns", err)
		return
	}

	cols = append(cols, "newRecord")

	statusMap := make(map[int]string)
	for _, item := range segmentItems {
		statusMap[item.AgentId] = strings.ToUpper(strconv.FormatBool(item.Status))
	}

	for rows.Next() {
		// Create a slice of interface{}'s to represent each column,
		// and a second slice to contain pointers to each item in the columns slice.
		columns := make([]interface{}, len(cols)-1) // Exclude the new column for now
		columnPointers := make([]interface{}, len(cols)-1)
		for i := range columns {
			columnPointers[i] = &columns[i]
		}
		// Scan the result into the column pointers...
		if err := rows.Scan(columnPointers...); err != nil {
			return nil, err
		}

		// Create our map, and retrieve the value for each column from the pointers slice,
		// storing it in the map with the name of the column as the key.
		m := []string{}
		var agentId int
		for i := range cols {
			if i < len(cols)-1 {
				val := columnPointers[i].(*interface{})
				m = append(m, convertString(*val))
				if i == 0 { // Assuming the first column is the agent ID
					agentId, err = strconv.Atoi(convertString(*val))
				}
			} else {
				// Append the value of segmentItems.Status for the new column
				status, ok := statusMap[agentId]
				if !ok {
					fmt.Println("No status found for agentId:", agentId)
					status = "UNKNOWN" // or some default value
				}
				m = append(m, status)
			}
		}

		// Outputs: map[columnName:value columnName2:value2 columnName3:value3 ...]
		results = append(results, m)
	}

	return results, nil
}

func convertString(data interface{}) string {

	switch data.(type) {
	case nil:
		return "null" // here v has type interface{}
	case int:
		return fmt.Sprintf("%d", data.(int))
	case int8:
		return fmt.Sprintf("%d", data.(int8))
	case int16:
		return fmt.Sprintf("%d", data.(int16))
	case int32:
		return fmt.Sprintf("%d", data.(int32))
	case int64:
		return fmt.Sprintf("%d", data.(int64))
	case uint:
		return fmt.Sprintf("%d", data.(uint))
	case uint8:
		return fmt.Sprintf("%d", data.(uint8))
	case uint16:
		return fmt.Sprintf("%d", data.(uint16))
	case uint32:
		return fmt.Sprintf("%d", data.(uint32))
	case uint64:
		return fmt.Sprintf("%d", data.(uint64))
	case float32:
		return fmt.Sprintf("%f", data.(float32))
	case float64:
		return fmt.Sprintf("%f", data.(float64))
	case bool:
		return fmt.Sprintf("%b", data.(bool))
	case string:
		return data.(string)
	case []byte:
		return fmt.Sprintf("%s", string(data.([]byte)))
	default:
		return fmt.Sprintf("%v", data)
	}
}
