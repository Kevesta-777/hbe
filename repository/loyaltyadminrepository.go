package repository

import (
	"bytes"
	"fmt"
	"roomres/utils"
)

/*
var SQL_LOYALTY_REPORT_COUNT string = `
select count(*) as counter
from (select
	ag.profile_id,
	ag.id as agency_id,
	ag.name,
	u.id as agent_id,
	u.firstname,u.lastname,u.email,
	sum(
		case
			when le.status = 1 then le.points
			else 0.0
		end
	) as active_points,
	sum(
		case
			when le.status = 2 then le.points
			else 0.0
		end
	) as pending_points,
	sum(
		case
			when b.id is null then le.points
			else 0.0
		end
	) as marketing_points,
	sum(le.points) as total_points
from loyalty_earning le
	join agencies ag on le.agency_id = ag.id
	join users u on le.user_id = u.id
	left outer join bookings b on le.object_id = b.id
where le.status in (1,2) and (b.id is null or b.status = 5)
group by ag.profile_id, ag.id, ag.name, u.id,u.firstname,u.lastname,u.email) t1,
(select
	ag.profile_id,
	ag.id as agency_id,
	ag.name,
	u.id as agent_id,
	u.firstname,u.lastname,u.email,
	sum(
		case
			when b.check_out < now() then ut.amount
			else 0.0
		end
	) as stayed,
	sum(ut.amount) as total
from user_transaction ut
	join agencies ag on ut.agency_id = ag.id
	join users u on ut.user_id = u.id
	join bookings b on ut.object_id = b.id
where ut.transaction_type = 3 and ut.status = 1
group by ag.profile_id, ag.id, ag.name, u.id,u.firstname,u.lastname,u.email) t2

where t1.agent_id = t2.agent_id
`

*/

/*

var SQL_LOYALTY_REPORT_BEFORE string = `
select t1.*, t2.stayed, t2.total
from (select
	ag.profile_id,
	ag.id as agency_id,
	ag.name,
	u.id as agent_id,
	u.status as status,
	u.firstname,u.lastname,u.email,
	sum(
		case
			when le.status = 1 then le.points
			else 0.0
		end
	) as active_points,
	sum(
		case
			when le.status = 2 then le.points
			else 0.0
		end
	) as pending_points,
	sum(
		case
			when b.id is null then le.points
			else 0.0
		end
	) as marketing_points,
	sum(le.points) as total_points
from loyalty_earning le
	join agencies ag on le.agency_id = ag.id
	join users u on le.user_id = u.id
	left outer join bookings b on le.object_id = b.id
where le.status in (1,2) and (b.id is null or b.status = 5)
group by ag.profile_id, ag.id, ag.name, u.id,u.firstname,u.lastname,u.email) t1,
(select
	ag.profile_id,
	ag.id as agency_id,
	ag.name,
	u.id as agent_id,
	u.firstname,u.lastname,u.email,
	sum(
		case
			when b.check_out < now() then ut.amount
			else 0.0
		end
	) as stayed,
	sum(ut.amount) as total
from user_transaction ut
	join agencies ag on ut.agency_id = ag.id
	join users u on ut.user_id = u.id
	join bookings b on ut.object_id = b.id
where ut.transaction_type = 3 and ut.status = 1
group by ag.profile_id, ag.id, ag.name, u.id,u.firstname,u.lastname,u.email) t2

where t1.agent_id = t2.agent_id
`

*/

/*
var SQL_LOYALTY_REPORT_AFTER string = `
order by t1.total_points desc
`

*/

var SQL_LOYALTY_REPORT_V2_BASE string = `
select
	<<report_field>>
from users u
    join agencies a on u.agency_id = a.id
    left outer join (
        select
            u.id,
            sum(cast(ut.amount * 100.0 as int)) as stayed
        from users u
            join user_transaction ut on u.id = ut.user_id and u.agency_id = ut.agency_id
            join bookings b on ut.object_id = b.id
        where b.status in (5,14) and ut.transaction_type = 3 and ut.status = 1 and b.check_out < now()
        group by u.id
    ) points_stayed on u.id = points_stayed.id
    left outer join (
        select
            u.id,
            sum(cast(ut.amount * 100.0 as int)) as future
        from users u
            join user_transaction ut on u.id = ut.user_id and u.agency_id = ut.agency_id
            join bookings b on ut.object_id = b.id
        where b.status in (5,14,109) and ut.transaction_type = 3 and ut.status = 1 and b.check_in > now()
        group by u.id
    ) points_future on u.id = points_future.id
    left outer join (
        select
            u.id,
            cast(sum(le.points) as int) as total
        from users u
            join loyalty_earning le on u.id = le.user_id and u.agency_id = le.agency_id
            left outer join bookings b on le.object_id = b.id
        where le.status in (1,2) and (b.id is null or (not b.id is null and b.status in (109,5,14)))
        group by u.id
    ) points_total on u.id = points_total.id
<<where_statement>>
<<groupby_statement>>
<<orderby_statement>>
`

var SQL_LOYALTY_REPORT_V2_COUNTER string = utils.MultiReplaceAll(
	SQL_LOYALTY_REPORT_V2_BASE,
	[]string{"<<report_field>>", "<<where_statement>>", "<<orderby_statement>>", "<<groupby_statement>>"},
	[]string{"count(u.id) as counter", "where (? = 0 or a.profile_id = ?) and (? = 0 or a.id = ?)", "", ""},
)

var SQL_LOYALTY_REPORT_V2_DATA string = utils.MultiReplaceAll(
	SQL_LOYALTY_REPORT_V2_BASE,
	[]string{"<<report_field>>", "<<where_statement>>", "<<orderby_statement>>", "<<groupby_statement>>"},
	[]string{`
		a.profile_id,
		a.id as agency_id,
		a.name,
		u.id as agent_id,
		u.status as status,
		u.firstname,
		u.lastname,
		u.email,
		cast(u.loyalty_amount_active * 100.0 as int) as active_points,
		cast(u.loyalty_amount_pending * 100.0 as int) as pending_points,
		cast(u.loyalty_amount_bonus_active * 100.0 as int) as marketing_points,
		u.loyalty_points_expire_in_30_days as points_expire_in_30_days,
		coalesce(points_stayed.stayed, 0) as stayed,
		coalesce(points_future.future, 0) as future,
		coalesce(points_total.total, 0) as total
	`,
		"where (? = 0 or a.profile_id = ?) and (? = 0 or a.id = ?)",
		"order by u.loyalty_amount_active desc",
		""},
)

var SQL_LOYALTY_REPORT_V2_TOTAL string = utils.MultiReplaceAll(
	SQL_LOYALTY_REPORT_V2_BASE,
	[]string{"<<report_field>>", "<<where_statement>>", "<<orderby_statement>>", "<<groupby_statement>>"},
	[]string{`
		-1 as profile_id,
		-1 as agency_id,
		'' as name,
		-1 as agent_id,
		'' as firstname,
		'' as lastname,
		'' as email,
		case when u.status = 1 then 1 else -1 end as status,
		sum(cast(u.loyalty_amount_active * 100.0 as int)) as active_points,
		sum(cast(u.loyalty_amount_pending * 100.0 as int)) as pending_points,
		sum(cast(u.loyalty_amount_bonus_active * 100.0 as int)) as marketing_points,
		sum(u.loyalty_points_expire_in_30_days) as points_expire_in_30_days,
		sum(coalesce(points_stayed.stayed, 0)) as stayed,
		sum(coalesce(points_future.future, 0)) as future,
		sum(coalesce(points_total.total, 0)) as total
	`,
		"where (? = 0 or a.profile_id = ?) and (? = 0 or a.id = ?)",
		"order by case when u.status = 1 then 1 else -1 end desc",
		"group by case when u.status = 1 then 1 else -1 end"},
)

var SQL_LOYALTY_REPORT_BOOKING_MARKETING_BEFORE1 string = `
select
       u.firstname || ' ' || u.lastname as "agent_name",
       p.name as "profile",
       u.id as "agent_id",
       a.name as "agency",
       ap.name as "affilaite_profile",
       u.status as "agent_status",
	   (
		select STRING_AGG(
				sg.name, 
				', ' 
				order by sg.name 
				) as current_test_group
		from strategygroup sg
		 join strategygroup_agency_user sg_a_u on sg.id = sg_a_u.strategygroup_id 
		where sg_a_u.status = 1 and sg_a_u.agency_id = 
`

var SQL_LOYALTY_REPORT_BOOKING_MARKETING_BEFORE2 string = `
	and sg_a_u.user_id = 
`

var SQL_LOYALTY_REPORT_BOOKING_MARKETING_BEFORE3 string = `
		 ) as "current_test_group",
       (
           select coalesce(sum(le.points), 0.0)
           from loyalty_earning le
            join bookings b on le.object_id = b.id and b.status in (5,109)
           where u.id = le.user_id and le.agency_id = a.id and le.status in (1,2) and le.object_id != 0
           ) as "total_points_earned_from_all_bookings",
       (
           select coalesce(sum(le.points), 0.0)
           from loyalty_earning le
           where u.id = le.user_id and le.agency_id = a.id and le.status = 1 and le.object_id = 0
           ) as "points_ever_earned_from_marketing_bonus",
       (
           select coalesce(sum(ut.amount) * 100.0, 0.0)
           from user_transaction ut
		   join bookings b on ut.object_id = b.id
           where ut.user_id = u.id and ut.agency_id = a.id and ut.status = 1 and ut.transaction_type = 3 and b.check_in < '
`

var SQL_LOYALTY_REPORT_BOOKING_MARKETING_AFTER1 string = `
		') as "points_ever_spent_before",
		(
			select coalesce(sum(ut.amount) * 100.0, 0.0)
			from user_transaction ut
			join bookings b on ut.object_id = b.id
			where ut.user_id = u.id and ut.agency_id = a.id and ut.status = 1 and ut.transaction_type = 3 and b.check_in >= '
`

var SQL_LOYALTY_REPORT_BOOKING_MARKETING_AFTER2 string = `
		') as "points_ever_spent_after",
			(u.loyalty_amount_active + u.loyalty_amount_pending)*100.0 as "total_points",
			(u.loyalty_amount_bonus_active + u.loyalty_amount_relocation_active)*100.0 as "marketing_points"
		from users u
			join agencies a on u.agency_id = a.id
			join profile p on a.profile_id = p.id
			join affiliate_profile ap on a.affiliate_profile_id = ap.id
		where
`

type LoyaltyReport struct {
	ProfileId            int     `gorm:"column:profile_id"`
	AgencyId             int     `gorm:"column:agency_id"`
	AgentId              int     `gorm:"column:agent_id"`
	Status               int     `gorm:"column:status"`
	Name                 string  `gorm:"column:name"`
	FirstName            string  `gorm:"column:firstname"`
	LastName             string  `gorm:"column:lastname"`
	Email                string  `gorm:"column:email"`
	ActivePoints         float32 `gorm:"column:active_points"`
	PendingPoints        float32 `gorm:"column:pending_points"`
	MarketingPoints      float32 `gorm:"column:marketing_points"`
	PointsExpireIn30Days float32 `gorm:"column:points_expire_in_30_days"`
	TotalPoints          float32 `gorm:"column:total_points"`
	Stayed               float32 `gorm:"column:stayed"`
	Future               float32 `gorm:"column:future"`
	Total                float32 `gorm:"column:total"`
}

type LoyaltyReportBookingMarket struct {
	AgentName                          string  `gorm:"column:agent_name"`
	Profile                            string  `gorm:"column:profile"`
	AgentId                            int     `gorm:"column:agent_id"`
	Agency                             string  `gorm:"column:agency"`
	AffilaiteProfile                   string  `gorm:"column:affilaite_profile"`
	AgentStatus                        int     `gorm:"column:agent_status"`
	TotalPointsEarnedFromAllBookings   float32 `gorm:"column:total_points_earned_from_all_bookings"`
	PointsEverEarnedFromMarketingBonus float32 `gorm:"column:points_ever_earned_from_marketing_bonus"`
	PointsEverSpentBefore              float32 `gorm:"column:points_ever_spent_before"`
	PointsEverSpentAfter               float32 `gorm:"column:points_ever_spent_after"`
	MarketingPoints                    float32 `gorm:"column:marketing_points"`
	TotalPoints                        float32 `gorm:"column:total_points"`
	CurrentTestGroup                   string  `gorm:"column:current_test_group"`
}

func (m *LoyaltyReport) TableName() string {
	return "loyalty_earning"
}

type ILoyaltyReportRepository interface {
	ListLoyaltyReport(profileId, agencyId, agentId, limit, offset int) ([]*LoyaltyReport, int, error)
	ListLoyaltyReportTotal(profileId, agencyId, agentId int) ([]*LoyaltyReport, int, error)
	GetLoyaltyReportBookingMarket(userId, agencyId int) *LoyaltyReportBookingMarket
}

type LoyaltyReportRepository struct {
	BaseRepository
}

func NewLoyaltyReportRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *LoyaltyReportRepository {

	rep := &LoyaltyReportRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

/*
func (m *LoyaltyReportRepository) ListLoyaltyReport(profileId, agencyId, agentId, limit, offset int) ([]*LoyaltyReport, int, error) {

	ormDb := m.GetConnection()

	var loyaltyReports []*LoyaltyReport
	var err error
	var count SingleCounter
	var query bytes.Buffer
	var args []interface{}
	var queryText, countText string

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
	countText = fmt.Sprintf("%s %s", SQL_LOYALTY_REPORT_COUNT, query.String())

	ormDb.Raw(countText, args...).Find(&count)

	err = ormDb.Limit(limit).Offset(offset).Raw(queryText, args...).Find(&loyaltyReports).Error

	return loyaltyReports, count.Counter, err
}

*/

func (m *LoyaltyReportRepository) ListLoyaltyReport(profileId, agencyId, agentId, limit, offset int) ([]*LoyaltyReport, int, error) {

	ormDb := m.GetConnection()

	var loyaltyReports []*LoyaltyReport
	var err error
	var count SingleCounter
	var args []interface{}

	args = append(args, profileId)
	args = append(args, profileId)

	args = append(args, agencyId)
	args = append(args, agencyId)

	ormDb.Raw(SQL_LOYALTY_REPORT_V2_COUNTER, args...).Find(&count)

	err = ormDb.Limit(limit).Offset(offset).Raw(SQL_LOYALTY_REPORT_V2_DATA, args...).Find(&loyaltyReports).Error

	return loyaltyReports, count.Counter, err
}

func (m *LoyaltyReportRepository) ListLoyaltyReportTotal(profileId, agencyId, agentId int) ([]*LoyaltyReport, int, error) {

	ormDb := m.GetConnection()

	var loyaltyReports []*LoyaltyReport
	var err error
	var args []interface{}

	args = append(args, profileId)
	args = append(args, profileId)

	args = append(args, agencyId)
	args = append(args, agencyId)

	err = ormDb.Raw(SQL_LOYALTY_REPORT_V2_TOTAL, args...).Find(&loyaltyReports).Error

	return loyaltyReports, 2, err
}

func (m *LoyaltyReportRepository) GetLoyaltyReportBookingMarket(userId, agencyId int) *LoyaltyReportBookingMarket {

	ormDb := m.GetConnection()

	loyaltyReport := &LoyaltyReportBookingMarket{}

	var query bytes.Buffer
	var args []interface{}
	var queryText string

	if userId > 0 {
		query.WriteString("u.id = ?")
		args = append(args, userId)
	} else {
		query.WriteString("1=1")
	}

	if agencyId > 0 {
		query.WriteString(" and ")
		query.WriteString("u.agency_id = ?")
		args = append(args, agencyId)
	}

	now := utils.GetCurrentLocalCompanyTime().Format(utils.LayoutYYYYMMDDHHMMSS)

	queryText = fmt.Sprintf("%s %+v %s %+v %s %s %s %s %s %s", SQL_LOYALTY_REPORT_BOOKING_MARKETING_BEFORE1, agencyId, SQL_LOYALTY_REPORT_BOOKING_MARKETING_BEFORE2, 0 /*userId*/, SQL_LOYALTY_REPORT_BOOKING_MARKETING_BEFORE3, now, SQL_LOYALTY_REPORT_BOOKING_MARKETING_AFTER1, now, SQL_LOYALTY_REPORT_BOOKING_MARKETING_AFTER2, query.String())

	ormDb.Raw(queryText, args...).Scan(&loyaltyReport)

	return loyaltyReport
}
