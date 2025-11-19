package repository

import (
	"bytes"
	"fmt"
	"roomres/utils"
	"strings"
)

type FutureReport struct {
	ProfileId                    int     `gorm:"column:profile_id"`
	ProviderId                   int     `gorm:"column:provider_id"`
	Provider                     string  `gorm:"column:provider"`
	NumBookings                  int     `gorm:"column:num_bookings"`
	BookingTotalRevenue          float64 `gorm:"column:booking_total_revenue"`
	BookingTotalCost             float64 `gorm:"column:booking_total_cost"`
	BookingTotalCommission       float64 `gorm:"column:booking_total_commission"`
	BookingTotalCommissionPayout float64 `gorm:"column:booking_total_commission_payout"`
	Profit                       float64 `gorm:"column:profit"`
}

type ReportTotalByCheckin struct {
	Id                           int     `gorm:"column:id"`
	DateId                       int     `gorm:"column:date_id"`
	ProfileId                    int     `gorm:"column:profile_id"`
	ProviderId                   int     `gorm:"column:provider_id"`
	NumBookings                  int     `gorm:"column:num_bookings"`
	BookingTotalRevenue          float64 `gorm:"column:booking_total_revenue"`
	BookingTotalCost             float64 `gorm:"column:booking_total_cost"`
	BookingTotalCommission       float64 `gorm:"column:booking_total_commission"`
	BookingTotalCommissionPayout float64 `gorm:"column:booking_total_commission_payout"`
}

func (m *ReportTotalByCheckin) TableName() string {
	return "rpt_report_total_by_checkin"
}

type IFutureReportRepository interface {
	SearchReport(profileId int, dateId int) ([]*FutureReport, error)
	SearchExpediaCheckInReport(month int) ([]*FutureReport, error)
}

type FutureReportRepository struct {
	BaseRepository
}

func NewFutureReportRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *FutureReportRepository {

	rep := &FutureReportRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *FutureReportRepository) SearchReport(profileId int, dateId int) ([]*FutureReport, error) {
	db := m.GetConnection()

	var results []*FutureReport

	dbError := db.Raw(`
		select
			p.name as provider,
			coalesce(b.num_bookings, 0) as num_bookings,
			coalesce(b.total, 0.0) as booking_total_revenue,
			coalesce(b.provider_total, 0.0) as booking_total_cost,
			coalesce(b.commission, 0.0) as booking_total_commission,
			coalesce(b.commission_payout, 0.0) as booking_total_commission_payout,
			coalesce(b.profit, 0.0) as profit
		from providers p
			join
			 (
				 select b.provider_id,
						count(b.id)                                          as num_bookings,
						round(sum(b.total),2)                                  as total,
						round(sum(b.provider_total),2)                         as provider_total,
						round(sum(b.commission),2)                             as commission,
						round(sum(b.commission_payout),2)                      as commission_payout,
						round(sum(b.commission_rr),2) as profit
				 from rpt_booking b
				 where b.date_id = ?
				   and b.profile_id = ?
				   and b.check_in >= (select min(date_value) from rpt_date where period_type_id = 1 and date_value > (select date_value from rpt_date where id = ?))
				   and b.status in (5, 12, 14)
				 group by b.provider_id
			 ) b on p.id = b.provider_id
	`, dateId, profileId, dateId).Find(&results)

	return results, dbError.Error
}

func (m *FutureReportRepository) SearchReport_old(profileId int) ([]*FutureReport, error) {
	db := m.GetConnection()
	var results []*FutureReport
	var err error
	var query bytes.Buffer
	var args []interface{}

	if profileId > 0 {
		query.WriteString(" and ")
		query.WriteString("profile_id = ?")
		args = append(args, profileId)
		query.WriteString(" and ")
		query.WriteString("status in (?)")
		args = append(args, []int{BookingStatusConfirmed, BookingStatusAgentRequestCancellation, BookingStatusCancelledWithCharges})
	}
	tx := db.Begin()
	//get current date id
	var reportDate RptDate
	if !tx.Raw(`select * from rpt_date where to_char(date_value, 'YYYY-MM') = to_char(current_timestamp, 'YYYY-MM')`).First(&reportDate).RecordNotFound() {
		dateId := reportDate.Id
		fmt.Println("DateId=", dateId)

		tx.Raw(`
		select t1.*, t2.name as provider
		from
		(SELECT provider_id,profile_id,
		coalesce(COUNT(bookings.id), 0) as num_bookings, 
		coalesce(ROUND(SUM(bookings.total), 2), 0) as booking_total_revenue, 
		coalesce(ROUND(SUM(bookings.provider_total), 2), 0) as booking_total_cost,
		coalesce(ROUND(SUM(bookings.commission), 2), 0) as booking_total_commission,
		coalesce(ROUND(SUM(bookings.commission_payout), 2), 0) as booking_total_commission_payout
		FROM bookings
		where check_in > '`+utils.GetCurrentLocalCompanyTime().Format("2006-01-02") /*reportDate.DateValue.Format("2006-01-02")*/ +`'
		`+query.String()+`
		group by provider_id, profile_id) t1, providers t2
		where t1.provider_id = t2.id
		`, args...).Find(&results)

		//delete
		tx.Exec(`delete from rpt_report_total_by_checkin where date_id=? and profile_id=?`, dateId, profileId)

		//batch insert
		valueStrings := []string{}
		valueArgs := []interface{}{}

		for _, item := range results {
			valueStrings = append(valueStrings, "(1, ?, ?, ?, ?, ?, ?, ?, ?)")
			valueArgs = append(valueArgs, dateId)
			valueArgs = append(valueArgs, item.ProfileId)
			valueArgs = append(valueArgs, item.ProviderId)
			valueArgs = append(valueArgs, item.NumBookings)
			valueArgs = append(valueArgs, item.BookingTotalRevenue)
			valueArgs = append(valueArgs, item.BookingTotalCost)
			valueArgs = append(valueArgs, item.BookingTotalCommission)
			valueArgs = append(valueArgs, item.BookingTotalCommissionPayout)
		}
		smt := `INSERT INTO rpt_report_total_by_checkin(report_type_id, date_id, profile_id, provider_id, num_bookings, 
			booking_total_revenue, booking_total_cost, booking_total_commission, booking_total_commission_payout) VALUES %s`

		smt = fmt.Sprintf(smt, strings.Join(valueStrings, ","))
		if err := tx.Exec(smt, valueArgs...).Error; err != nil {
			tx.Rollback()
			return results, err
		}
	}
	tx.Commit()

	return results, err
}

func (m *FutureReportRepository) SearchExpediaCheckInReport(month int) ([]*FutureReport, error) {
	db := m.GetConnection()
	var results []*FutureReport

	dbError := db.Raw(`
		select
			p.name as provider,
			b.provider_id,
			b.profile_id,
			coalesce(b.num_bookings, 0) as num_bookings,
			coalesce(b.total, 0.0) as booking_total_revenue,
			coalesce(b.provider_total, 0.0) as booking_total_cost,
			coalesce(b.commission, 0.0) as booking_total_commission,
			coalesce(b.commission_payout, 0.0) as booking_total_commission_payout,
			coalesce(b.profit, 0.0) as profit
		from providers p
			join
			 (
				 select b.provider_id, b.profile_id,
						count(b.id)                                          as num_bookings,
						round(sum(b.total),2)                                  as total,
						round(sum(b.provider_total),2)                         as provider_total,
						round(sum(b.commission),2)                             as commission,
						round(sum(b.commission_payout),2)                      as commission_payout,
						round(sum(b.commission_rr),2) as profit
				 from rpt_booking b
				 where b.date_id = (select max(date_id) from rpt_booking)
				   and b.check_in >= (select date_value from rpt_date where id = ?)
				   and b.check_in < (select min(date_value) from rpt_date where period_type_id = 1 and date_value > (select date_value from rpt_date where id = ?))
				   and b.status in (5, 12, 14)
				   and b.provider_id in (18,19,5,1)
				 group by b.provider_id, b.profile_id
			 ) b on p.id = b.provider_id
	`, month, month).Find(&results)

	return results, dbError.Error
}

func (m *FutureReportRepository) SearchExpediaCheckInReport_old(month int) ([]*FutureReport, error) {
	db := m.GetConnection()
	var results []*FutureReport
	var err error
	var query bytes.Buffer
	var args []interface{}

	tx := db.Begin()
	//get current date id
	var reportDate RptDate
	if !tx.Raw(`select * from rpt_date where id = ?`, month).First(&reportDate).RecordNotFound() {
		dateId := reportDate.Id

		if month > 0 {
			query.WriteString(" and check_in >= ? and check_in < ? ")
			args = append(args, reportDate.DateValue.Format("2006-01-02"))
			args = append(args, reportDate.DateValue.AddDate(0, 0, 1).Format("2006-01-02"))
		}

		tx.Raw(`
		select t1.*, t2.name as provider
		from
		(SELECT provider_id,profile_id,
		coalesce(COUNT(bookings.id), 0) as num_bookings, 
		coalesce(ROUND(SUM(bookings.total), 2), 0) as booking_total_revenue, 
		coalesce(ROUND(SUM(bookings.provider_total), 2), 0) as booking_total_cost,
		coalesce(ROUND(SUM(bookings.commission), 2), 0) as booking_total_commission,
		coalesce(ROUND(SUM(bookings.commission_payout), 2), 0) as booking_total_commission_payout
		FROM bookings
		where 1=1
		`+query.String()+`
		group by provider_id, profile_id) t1, providers t2
		where t1.provider_id = t2.id
		`, args...).Find(&results)

		if len(results) > 0 {
			//delete
			tx.Exec(`delete from rpt_report_total_by_checkin where report_type_id=2 and date_id=?`, dateId)

			//batch insert
			valueStrings := []string{}
			valueArgs := []interface{}{}

			for _, item := range results {
				valueStrings = append(valueStrings, "(2, ?, ?, ?, ?, ?, ?, ?, ?)")
				valueArgs = append(valueArgs, dateId)
				valueArgs = append(valueArgs, item.ProfileId)
				valueArgs = append(valueArgs, item.ProviderId)
				valueArgs = append(valueArgs, item.NumBookings)
				valueArgs = append(valueArgs, item.BookingTotalRevenue)
				valueArgs = append(valueArgs, item.BookingTotalCost)
				valueArgs = append(valueArgs, item.BookingTotalCommission)
				valueArgs = append(valueArgs, item.BookingTotalCommissionPayout)
			}
			smt := `INSERT INTO rpt_report_total_by_checkin(report_type_id, date_id, profile_id, provider_id, num_bookings, 
				booking_total_revenue, booking_total_cost, booking_total_commission, booking_total_commission_payout) VALUES %s`

			smt = fmt.Sprintf(smt, strings.Join(valueStrings, ","))
			if err := tx.Exec(smt, valueArgs...).Error; err != nil {
				tx.Rollback()
				return results, err
			}
		}
	}
	tx.Commit()

	return results, err
}
