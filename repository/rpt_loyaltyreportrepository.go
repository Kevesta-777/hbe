package repository

import (
	"fmt"
	"strings"
)

type LoyaltySummaryReport struct {
	DateId                         int     `gorm:"column:date_id"`
	ProfileId                      int     `gorm:"column:profile_id"`
	PointsPending                  float64 `gorm:"column:points_pending"`
	PointsEarnedCurrent            float64 `gorm:"column:points_earned_current"`
	PointsEarnedCurrentAll         float64 `gorm:"column:points_earned_current_all"`
	PointLiveCurrent               float64 `gorm:"column:point_live_current"`
	PointUsedFutureCheckin         float64 `gorm:"column:point_used_future_checkin"`
	PointCurrentUsedCurrentCheckin float64 `gorm:"column:point_current_used_current_checkin"`
	PointUsedCurrentCheckin        float64 `gorm:"column:point_used_current_checkin"`
	PointTotalBalanceLive          float64 `gorm:"column:point_total_balance_live"`
	PointTotalBalancePending       float64 `gorm:"column:point_total_balance_pending"`
	PointTotalBalanceAll           float64 `gorm:"column:point_total_balance_all"`
	PointTotalMarketing            float64 `gorm:"column:point_total_marketing"`
	PointTotalUsedFuture           float64 `gorm:"column:point_total_used_future"`
	PointTotalUsedPast             float64 `gorm:"column:point_total_used_past"`
}

func (m *LoyaltySummaryReport) TableName() string {
	return "rpt_loyalty"
}

type ILoyaltySummaryReportRepository interface {
	SearchReport(profileId int) ([]*LoyaltySummaryReport, error)
	GenerateReport(month int) ([]*LoyaltySummaryReport, error)
}

type LoyaltySummaryReportRepository struct {
	BaseRepository
}

func NewLoyaltySummaryReportRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *LoyaltySummaryReportRepository {

	rep := &LoyaltySummaryReportRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *LoyaltySummaryReportRepository) SearchReport(month int) ([]*LoyaltySummaryReport, error) {

	db := m.GetConnection()
	var results []*LoyaltySummaryReport

	dbError := db.Raw(`
		select
			profile.id as profile_id,
			coalesce(points_pending, 0) as points_pending,
			coalesce(points_earned_current, 0) as points_earned_current,
			coalesce(points_earned_current_all, 0) as points_earned_current_all,
			coalesce(point_live_current, 0) as point_live_current,
			coalesce(point_used_future_checkin, 0) as point_used_future_checkin,
			coalesce(point_current_used_current_checkin, 0) as point_current_used_current_checkin,
			coalesce(point_used_current_checkin, 0) as point_used_current_checkin,
			coalesce(point_total_balance_live, 0) as point_total_balance_live,
			coalesce(point_total_balance_pending, 0) as point_total_balance_pending,
			coalesce(point_total_balance_all, 0) as point_total_balance_all,
			coalesce(point_total_marketing, 0) as point_total_marketing,
			coalesce(point_total_used_future, 0) as point_total_used_future,
			coalesce(point_total_used_past, 0) as point_total_used_past
	    from profile
	        left outer join rpt_loyalty on profile.id = rpt_loyalty.profile_id and rpt_loyalty.date_id = ?
		order by profile_id
	`, month).Find(&results)

	return results, dbError.Error
}

func (m *LoyaltySummaryReportRepository) GenerateReport(month int) ([]*LoyaltySummaryReport, error) {
	db := m.GetConnection()
	var results []*LoyaltySummaryReport
	var err error

	tx := db.Begin()
	//get current date id
	var reportDate RptDate
	if !tx.Raw(`select * from rpt_date where id = ?`, month).First(&reportDate).RecordNotFound() {

		fromDate := reportDate.DateValue.Format("2006-01-02")
		toDate := reportDate.DateValue.AddDate(0, 1, 0).Format("2006-01-02")
		tx.Raw(`
		select 
			t0.id as profile_id, 
			t1.total as points_pending, 
			t2.total as points_earned_current, 
			t3.total as points_earned_current_all,
			t4.total as point_live_current,
			t5.total as point_used_future_checkin,
			t6.total as point_current_used_current_checkin,
			t7.total as point_used_current_checkin,
			t8.total as point_total_balance_live,
			t9.total as point_total_balance_pending,
			t10.total as point_total_balance_all,
			t11.total as point_total_marketing,
			t12.total as point_total_used_future,
			t13.total as point_total_used_past
		from profile t0
		left outer join (select t2.profile_id, coalesce(sum(t1.points), 0) as total
		from loyalty_earning t1, bookings t2
		where t1.status = 2 and t1.object_id = t2.id
		and t2.status in (5, 14)
		group by t2.profile_id) t1 on t0.id = t1.profile_id
		left outer join (select t2.profile_id, coalesce(sum(t1.points), 0) as total
		from loyalty_earning t1, bookings t2
		where t1.status = 1
		and t1.created_at >= ? and t1.created_at < ?
		and t1.object_id = t2.id
		group by t2.profile_id) t2 on t0.id = t2.profile_id
		left outer join (select t2.profile_id, coalesce(sum(t1.points), 0) as total
		from loyalty_earning t1, bookings t2
		where t1.object_id = t2.id
		and t2.status in (5, 14)
		and t1.created_at >= ? and t1.created_at < ?
		group by t2.profile_id) t3  on t0.id = t3.profile_id
		left outer join (select t2.profile_id, coalesce(sum(t1.points), 0) as total
		from loyalty_earning t1, bookings t2
		where t1.status = 1
		and t1.created_at < ?
		and t1.object_id = t2.id
		and t2.check_out >= ? and t2.check_out < ?
		group by t2.profile_id) t4  on t0.id = t4.profile_id
		left outer join (select t2.profile_id, coalesce(sum(t1.amount), 0) * 100 as total
		from user_transaction t1, bookings t2
		where t1.transaction_type = 3
		and   t1.object_id = t2.id
		and   t1.status = 1
		and   t2.check_in > ?
		group by t2.profile_id) t5  on t0.id = t5.profile_id
		left outer join (select t2.profile_id, coalesce(sum(t1.amount), 0) * 100 as total
		from user_transaction t1, bookings t2
		where t1.transaction_type = 3
		and   t1.object_id = t2.id
		and   t1.status = 1
		and   t2.check_in >= ? and t2.check_in < ?
		and   t2.created_at >= ? and t2.created_at < ?
		group by t2.profile_id) t6  on t0.id = t6.profile_id
		left outer join (select t2.profile_id, coalesce(sum(t1.amount), 0) * 100 as total
		from user_transaction t1, bookings t2
		where t1.transaction_type = 3
		and   t1.object_id = t2.id
		and   t1.status = 1
		and   t2.check_in >= ? and t2.check_in < ?
		group by t2.profile_id) t7 on t0.id = t7.profile_id
		left outer join (select t2.profile_id, sum(t1.loyalty_amount_active + t1.loyalty_amount_bonus_active) as total
		from users t1, agencies t2
		where t1.status = 1 
		and t1.agency_id = t2.id
		and t2.profile_id in (1,2)
		group by t2.profile_id) t8 on t0.id = t8.profile_id
		left outer join (select t2.profile_id, sum(t1.loyalty_amount_pending) as total
		from users t1, agencies t2
		where t1.status = 1 
		and t1.agency_id = t2.id
		and t2.profile_id in (1,2)
		group by t2.profile_id) t9 on t0.id = t9.profile_id
		left outer join (select t2.profile_id, sum(t1.loyalty_amount_active + t1.loyalty_amount_bonus_active + t1.loyalty_amount_pending) as total
		from users t1, agencies t2
		where t1.status = 1 
		and t1.agency_id = t2.id
		and t2.profile_id in (1,2)
		group by t2.profile_id) t10 on t0.id = t10.profile_id
		left outer join (select t2.profile_id, sum(t1.loyalty_amount_relocation_active) as total
		from users t1, agencies t2
		where t1.status = 1 
		and t1.agency_id = t2.id
		and t2.profile_id in (1,2)
		group by t2.profile_id) t11 on t0.id = t11.profile_id
		left outer join (select t2.profile_id, coalesce(sum(t1.amount), 0) * 100 as total
		from user_transaction t1, bookings t2
		where t1.transaction_type = 3
		and   t1.status = 1
		and   t1.object_id = t2.id
		and   t2.check_in > now()::timestamp
		group by t2.profile_id) t12 on t0.id = t12.profile_id
		left outer join (select t2.profile_id, coalesce(sum(t1.amount), 0) * 100 as total
		from user_transaction t1, bookings t2
		where t1.transaction_type = 3
		and   t1.status = 1
		and   t1.object_id = t2.id
		and   t2.check_in < now()::timestamp
		group by t2.profile_id) t13 on t0.id = t13.profile_id
		`, fromDate, toDate, fromDate, toDate, toDate, fromDate, toDate, fromDate, fromDate, toDate, fromDate, toDate, fromDate, toDate,
		).Find(&results)

		if len(results) > 0 {
			//delete
			tx.Exec(`delete from rpt_loyalty where date_id=?`, month)

			//batch insert
			valueStrings := []string{}
			valueArgs := []interface{}{}

			for _, item := range results {
				valueStrings = append(valueStrings, "(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)")
				valueArgs = append(valueArgs, month)
				valueArgs = append(valueArgs, item.ProfileId)
				valueArgs = append(valueArgs, item.PointsPending)
				valueArgs = append(valueArgs, item.PointsEarnedCurrent)
				valueArgs = append(valueArgs, item.PointsEarnedCurrentAll)
				valueArgs = append(valueArgs, item.PointLiveCurrent)
				valueArgs = append(valueArgs, item.PointUsedFutureCheckin)
				valueArgs = append(valueArgs, item.PointCurrentUsedCurrentCheckin)
				valueArgs = append(valueArgs, item.PointUsedCurrentCheckin)
				valueArgs = append(valueArgs, item.PointTotalBalanceLive)
				valueArgs = append(valueArgs, item.PointTotalBalancePending)
				valueArgs = append(valueArgs, item.PointTotalBalanceAll)
				valueArgs = append(valueArgs, item.PointTotalMarketing)
				valueArgs = append(valueArgs, item.PointTotalUsedFuture)
				valueArgs = append(valueArgs, item.PointTotalUsedPast)
			}
			smt := `INSERT INTO rpt_loyalty(date_id,profile_id,points_pending,points_earned_current,points_earned_current_all,
				point_live_current,point_used_future_checkin,point_current_used_current_checkin,point_used_current_checkin,
				point_total_balance_live,point_total_balance_pending,point_total_balance_all,point_total_marketing,
				point_total_used_future,point_total_used_past) VALUES %s`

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
