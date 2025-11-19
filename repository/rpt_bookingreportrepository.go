package repository

import (
	"bytes"
	"fmt"
	"log"
	"time"
	//"github.com/jinzhu/gorm"
)

const (
	REPORT_CONFIRMED_BY_PAID_DATE    = 1
	REPORT_DEFERED_BY_PAID_DATE      = 2
	REPORT_CONFIRMED_BY_CHECKIN_DATE = 3
	REPORT_DEFERED_BY_CHECKIN_DATE   = 4
)

type RptBookingReport struct {
	Id              int       `gorm:"primary_key;column:id"`
	ReportTypeId    int       `gorm:"column:report_type_id"`
	ProfileId       int       `gorm:"column:profile_id"`
	DateFromId      int       `gorm:"column:date_from_id"`
	DateToId        int       `gorm:"column:date_to_id"`
	ProviderId      int       `gorm:"column:provider_id"`
	NumBookings     int       `gorm:"column:num_bookings"`
	NumRoomnights   int       `gorm:"column:num_roomnights"`
	NetCost         float64   `gorm:"column:net_cost"`
	RrRevenue       float64   `gorm:"column:rr_revenue"`
	OtaCommission   float64   `gorm:"column:ota_commission"`
	AgentCommission float64   `gorm:"column:agent_commission"`
	RrCommission    float64   `gorm:"column:rr_commission"`
	RrProfit        float64   `gorm:"column:rr_profit"`
	PointsEarned    float64   `gorm:"column:points_earned"`
	CreatedAt       time.Time `gorm:"column:created_at"`
}

type RptBookingReportFull struct {
	Id              int       `gorm:"primary_key;column:id"`
	ReportTypeId    int       `gorm:"column:report_type_id"`
	ReportType      string    `gorm:"column:report_type"`
	ProfileId       int       `gorm:"column:profile_id"`
	DateFromId      int       `gorm:"column:date_from_id"`
	Month           string    `gorm:"column:month"`
	DateToId        int       `gorm:"column:date_to_id"`
	ProviderId      int       `gorm:"column:provider_id"`
	Provider        string    `gorm:"column:provider"`
	NumBookings     int       `gorm:"column:num_bookings"`
	NumRoomnights   int       `gorm:"column:num_roomnights"`
	NetCost         float64   `gorm:"column:net_cost"`
	RrRevenue       float64   `gorm:"column:rr_revenue"`
	OtaCommission   float64   `gorm:"column:ota_commission"`
	AgentCommission float64   `gorm:"column:agent_commission"`
	RrCommission    float64   `gorm:"column:rr_commission"`
	RrProfit        float64   `gorm:"column:rr_profit"`
	PointsEarned    float64   `gorm:"column:points_earned"`
	CreatedAt       time.Time `gorm:"column:created_at"`
}

func (m *RptBookingReport) TableName() string {
	return "rpt_bookingreport"
}

type IRptBookingReportRepository interface {
	Get(id int) *RptBookingReport
	Save(RptBookingReport *RptBookingReport)
	GetBookingReportsBetweenDates(dateFrom, dateTo string, reportType int) []*RptBookingReport
	GetBookingReportsBeforeDate(dateTo string, reportType int, profile int) []*RptBookingReport
	GetReportsBeforeDate(dateTo string, reportType int, profile int) []*RptBookingReport
	GetByPeriod(fromId, toId, reportTypeId int, providerId int, profileId int) *RptBookingReport
	SearchMonthReport(reportType int, month int, profileId int) []*RptBookingReport
	SearchMonthReportFull(reportType int, month int, profileId int) []*RptBookingReportFull

	PopulateReportBookings(dateId int) error
}

type RptBookingReportRepository struct {
	BaseRepository
}

func NewRptBookingReportRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *RptBookingReportRepository {

	rep := &RptBookingReportRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *RptBookingReportRepository) Get(id int) *RptBookingReport {

	ormDb := m.GetConnection()

	var ret *RptBookingReport = &RptBookingReport{}

	notFound := ormDb.Where("Id=?", id).First(ret).RecordNotFound()

	//defer ormDb.Close()

	if notFound {
		return nil
	} else {
		return ret
	}
}

func (m *RptBookingReportRepository) GetByPeriod(fromId, toId, reportTypeId, providerId int, profileId int) *RptBookingReport {

	ormDb := m.GetConnection()

	var ret *RptBookingReport = &RptBookingReport{}

	notFound := ormDb.Where("report_type_id=? and date_from_id=? and date_to_id=? and profile_id=? and provider_id=?", reportTypeId, fromId, toId, profileId, providerId).First(ret).RecordNotFound()

	//defer ormDb.Close()

	if notFound {
		return nil
	} else {
		return ret
	}
}

func (m *RptBookingReportRepository) SearchMonthReport(reportType int, month int, profileId int) []*RptBookingReport {

	ormDb := m.GetConnection()

	var results []*RptBookingReport
	var params []interface{}
	whereText := ""
	if reportType != 0 {
		params = append(params, reportType)
		whereText += " and report_type_id=?"
	}
	if month != 0 {
		params = append(params, month)
		whereText += " and date_from_id=?"
	}
	if profileId != 0 {
		params = append(params, profileId)
		whereText += " and profile_id=?"
	}
	ormDb.Raw(
		`select * from rpt_bookingreport
		where 1=1`+whereText+`
		order by date_from_id`, params...).Find(&results)

	return results
}

func (m *RptBookingReportRepository) SearchMonthReportFull(reportType int, month int, profileId int) []*RptBookingReportFull {

	ormDb := m.GetConnection()

	var results []*RptBookingReportFull
	var params []interface{}
	whereText := ""
	if reportType != 0 {
		params = append(params, reportType)
		whereText += " and t1.report_type_id=?"
	}
	if month != 0 {
		params = append(params, month)
		whereText += " and t1.date_from_id=?"
	}
	if profileId != 0 {
		params = append(params, profileId)
		whereText += " and t1.profile_id=?"
	}
	ormDb.Raw(
		`select t1.* , to_char(t2.date_value, 'Mon YYYY') as month, t3.name as provider
		from rpt_bookingreport t1, rpt_date t2, providers t3
		where t1.date_from_id=t2.id and t1.provider_id=t3.id `+whereText+`
		order by date_from_id`, params...).Find(&results)

	return results
}

func (m *RptBookingReportRepository) Save(rptDate *RptBookingReport) {

	ormDb := m.GetConnection()

	if rptDate.Id == 0 {
		ormDb.Create(rptDate)

		if ormDb.Error != nil {
			log.Print(ormDb.Error)
		}
	} else {
		ormDb.Save(rptDate)

		if ormDb.Error != nil {
			log.Print(ormDb.Error)
		}
	}
}

func (m *RptBookingReportRepository) GetBookingReportsBetweenDates(dateFrom, dateTo string, reportType int) []*RptBookingReport {
	db := m.GetConnection()
	var reports []*RptBookingReport
	var query bytes.Buffer
	var args []interface{}
	var queryText string

	if reportType == REPORT_CONFIRMED_BY_PAID_DATE || reportType == REPORT_DEFERED_BY_PAID_DATE {
		query.WriteString("(bookings.paid_at is not null and (bookings.paid_at < ? and bookings.paid_at >= ?))")
		args = append(args, dateTo)
		args = append(args, dateFrom)
	} else {
		query.WriteString("(bookings.check_in is not null and (bookings.check_in < ? and bookings.check_in >= ?))")
		args = append(args, dateTo)
		args = append(args, dateFrom)
	}

	if reportType == REPORT_CONFIRMED_BY_PAID_DATE || reportType == REPORT_CONFIRMED_BY_CHECKIN_DATE {
		query.WriteString(" and ")
		query.WriteString("bookings.status in (?)")
		args = append(args, []int{BookingStatusConfirmed})
	} else {
		query.WriteString(" and ")
		query.WriteString("bookings.status in (?)")
		args = append(args, []int{BookingStatusItineraryDeferred})
	}

	queryText = fmt.Sprintf(`
		SELECT 
			coalesce(COUNT(bookings.id), 0) as num_bookings, 
			(coalesce(ROUND(SUM(bookings.total), 2), 0)::numeric)::text as rr_revenue, 
			((coalesce(SUM(DATE_PART('day', bookings.check_out-bookings.check_in) * 
						coalesce(jsonb_array_length((bookings.details->>'rooms')::jsonb), 1)), 0))::numeric)::text as num_roomnights,
			(coalesce(ROUND(SUM(bookings.provider_total), 2), 0)::numeric)::text as net_cost,
			(coalesce(ROUND(SUM(bookings.commission), 2), 0)::numeric)::text as ota_commission,
			(coalesce(ROUND(SUM(bookings.commission_payout), 2), 0)::numeric)::text as agent_commission,
			(coalesce(ROUND(SUM(bookings.commission_rr), 2), 0)::numeric)::text as rr_commission,
			(coalesce(ROUND(SUM(bookings.commission_rr-bookings.points_earned*0.01), 2), 0)::numeric)::text as rr_profit,
			(coalesce(ROUND(SUM(bookings.points_earned*0.01), 2), 0)::numeric)::text as points_earned,
			provider_id
		FROM bookings
		where %s 
		group by bookings.provider_id`, query.String())

	// fmt.Println("queryText", queryText)
	db.Raw(queryText, args...).Find(&reports)

	return reports
}

func (m *RptBookingReportRepository) GetBookingReportsBeforeDate(dateTo string, reportType int, profile int) []*RptBookingReport {
	db := m.GetConnection()
	var reports []*RptBookingReport
	var query bytes.Buffer
	var args []interface{}
	var queryText string

	args = append(args, profile)
	if reportType == REPORT_CONFIRMED_BY_PAID_DATE || reportType == REPORT_DEFERED_BY_PAID_DATE {
		//query.WriteString(" and (bookings.paid_at is not null and (bookings.paid_at < ?))")
		query.WriteString(" and cast(cast(coalesce(bookings.paid_at, bookings.created_at) as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' < ?")
		args = append(args, dateTo)
	} else {
		query.WriteString(" and (bookings.check_in is not null and (bookings.check_in < ?))")
		args = append(args, dateTo)
	}

	if reportType == REPORT_CONFIRMED_BY_PAID_DATE || reportType == REPORT_CONFIRMED_BY_CHECKIN_DATE {
		query.WriteString(" and ")
		query.WriteString("bookings.status in (?)")
		args = append(args, []int{BookingStatusConfirmed, BookingStatusAgentRequestCancellation, BookingStatusCancelledWithCharges})
	} else {
		query.WriteString(" and ")
		query.WriteString("bookings.status in (?)")
		args = append(args, []int{BookingStatusItineraryDeferred})
	}

	queryText = fmt.Sprintf(`
		SELECT 
			coalesce(COUNT(bookings.id), 0) as num_bookings, 
			(coalesce(ROUND(SUM(bookings.total), 2), 0)::numeric)::text as rr_revenue, 
			((coalesce(SUM(DATE_PART('day', bookings.check_out-bookings.check_in) * 
						coalesce(jsonb_array_length((bookings.details->>'rooms')::jsonb), 1)), 0))::numeric)::text as num_roomnights,
			(coalesce(ROUND(SUM(bookings.provider_total), 2), 0)::numeric)::text as net_cost,
			(coalesce(ROUND(SUM(bookings.commission), 2), 0)::numeric)::text as ota_commission,
			(coalesce(ROUND(SUM(bookings.commission_payout), 2), 0)::numeric)::text as agent_commission,
			(coalesce(ROUND(SUM(bookings.commission_rr), 2), 0)::numeric)::text as rr_commission,
			(coalesce(ROUND(SUM(bookings.commission_rr-bookings.points_earned*0.01), 2), 0)::numeric)::text as rr_profit,
			(coalesce(ROUND(SUM(bookings.points_earned*0.01), 2), 0)::numeric)::text as points_earned,
			provider_id
		FROM bookings
		where profile_id=? %s 
		group by bookings.provider_id`, query.String())

	// fmt.Println("queryText", queryText)
	db.Raw(queryText, args...).Find(&reports)

	return reports
}

func (m *RptBookingReportRepository) GetReportsBeforeDate(dateTo string, reportType int, profile int) []*RptBookingReport {
	db := m.GetConnection()
	var reports []*RptBookingReport
	var queryText string

	queryText = fmt.Sprintf(`
	select t1.provider_id,
		   sum(t1.num_bookings) num_bookings,
		   sum(t1.num_roomnights) num_roomnights,
		   sum(t1.net_cost) net_cost,
		   sum(t1.rr_revenue) rr_revenue,
		   sum(t1.ota_commission) ota_commission,
		   sum(t1.agent_commission) agent_commission,
		   sum(t1.rr_commission) rr_commission,
		   sum(t1.rr_profit) rr_profit,
		   sum(t1.points_earned) points_earned
	from rpt_bookingreport t1, rpt_date t2
	where t1.date_to_id = t2.id and report_type_id=? and profile_id=?
	and t2.date_value < ?
	group by t1.provider_id`)

	// fmt.Println("queryText", queryText)
	db.Raw(queryText, reportType, profile, dateTo).Find(&reports)

	return reports
}

func (m *RptBookingReportRepository) PopulateReportBookings(dateId int) error {

	db := m.GetConnection()

	dbError := db.Exec(`
		insert into rpt_booking
		(date_id, booking_id, itinerary_id, profile_id, product_type_id, provider_id, status, booking_created_at, check_in, paid_at, hold_at, cancelled_at, booking_ref, provider_total, total, commission, commission_payout, commission_rr, points_earned, paid_to_supplier, created_at, requested_payment_method, itinerary_pay_by_date, booking_pay_by_date)
		select ?,
			   b.id         as booking_id,
					 b.itinerary_id,
					 p.id         as profile_id,
					 b.product_type_id,
					 b.provider_id,
					 b.status,
					 b.created_at as booking_created_at,
					 b.check_in,
					 b.paid_at,
					 i.hold_at,
					 b.cancelled_at,
					 b.booking_ref,
					 b.provider_total,
					 b.total,
					 b.commission,
					 b.commission_payout,
					 b.commission_rr,
					 b.points_earned,
					 ssb.paid_to_supplier,
					now(),
					i.requested_payment_method,
					i.pay_by_date,
					b.pay_by_date					
			  from bookings b
					   join agencies a on b.agency_id = a.id
					   join profile p on b.profile_id = p.id
					   join product_type pt on b.product_type_id = pt.id
					   join providers pr on b.provider_id = pr.id
					   join entity_status_name esn on b.status = esn.status_id and esn.entity_type_id = 1
					   left outer join itinerary i on b.itinerary_id = i.id
					   left outer join
				   (
					   select ssb.booking_id,
							  sum(amount_paid) as paid_to_supplier
					   from supplierstatementbooking ssb
					   group by ssb.booking_id
				   ) ssb on b.id = ssb.booking_id
			  where b.status in (5, 14, 104, 106, 10, 109, 12)
			  order by b.id
	`, dateId)

	return dbError.Error
}
