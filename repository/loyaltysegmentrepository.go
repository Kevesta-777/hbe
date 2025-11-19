package repository

import (
	"fmt"
	"time"
)

type SegmentItem struct {
	ColNum                int     `gorm:"column:col_num"`
	RowNum                int     `gorm:"column:row_num"`
	NumAgents             int     `gorm:"column:num_agents"`
	NumBookings           int     `gorm:"column:num_bookings"`
	NumAgentsBooked       int     `gorm:"column:num_agents_booked_p30d"`
	NumAgentsDidNotBooked int     `gorm:"column:num_agents_did_not_book_p30d"`
	TotalTtvP30d          float64 `gorm:"column:total_p30d_ttv"`
	TotalProfitP30d       float64 `gorm:"column:total_p30d_profit"`
}
type SegmentationListsItem struct {
	AgentId          int       `gorm:"column:id"`
	Name             string    `gorm:"column:username"`
	AgencyName       string    `gorm:"column:agency_name"`
	SignUpDate       time.Time `gorm:"column:signup_date"`
	LoyaltyTierLevel string    `gorm:"column:display_name"`
	Status           bool      `json:status`
}
type SegmentHistoryLast30Days struct {
	UserId int `gorm:"column:user_id"`
}
type SegmentationHistoryItem struct {
	Id        int       `gorm:"column:id"`
	UserID    int       `gorm:"column:user_id"`
	RowNum    int       `gorm:"column:row_num"`
	ColNum    int       `gorm:"column:col_num"`
	CreatedAt time.Time `gorm:"column:created_at"`
}
type SegmentationHistoryTableItem struct {
	Id        int       `gorm:"column:nexval"`
	UserID    int       `gorm:"column:id"`
	RowNum    int       `gorm:"column:row_num"`
	ColNum    int       `gorm:"column:col_num"`
	CreatedAt time.Time `gorm:"column:coalece"`
}

const (
	QUERY_SEGMENT_REPORT = `
    select
        c.col_num,
        r.row_num,
        sum(
            case
                when u.last30days_searches between r.P30D_from and r.P30D_to
                    and (
                            (c.loyalty_tier_level_id = -1 and  u.total_bookings = 0) or
                            (c.loyalty_tier_level_id = u.loyalty_tier_level_id and u.total_bookings > 0)
                        )
                then 1
                else 0
            end
        ) num_agents,
        sum(
            case
                when u.last30days_searches between r.P30D_from and r.P30D_to
                    and (
                            (c.loyalty_tier_level_id = -1 and u.last30days_bookings = 0) or
                            (c.loyalty_tier_level_id = u.loyalty_tier_level_id and u.last30days_bookings > 0)
                        )
                then u.last30days_bookings
                else 0
            end
        ) num_bookings,
                sum(
            case
                when u.last30days_searches between r.P30D_from and r.P30D_to
                    and (
                            (c.loyalty_tier_level_id = -1 and  u.total_bookings = 0 and u.last30days_bookings > 0) or
                            (c.loyalty_tier_level_id = u.loyalty_tier_level_id and u.total_bookings > 0 and u.last30days_bookings > 0)
                        )
                then 1
                else 0
            end
        ) num_agents_booked_p30d,
        sum(
            case
                when u.last30days_searches between r.P30D_from and r.P30D_to
                    and (
                            (c.loyalty_tier_level_id = -1 and  u.total_bookings = 0 and u.last30days_bookings = 0) or
                            (c.loyalty_tier_level_id = u.loyalty_tier_level_id and u.total_bookings > 0 and u.last30days_bookings = 0)
                        )
                then 1
                else 0
            end
        ) num_agents_did_not_book_p30d,
        sum(
            case
                when u.last30days_searches between r.P30D_from and r.P30D_to
                    and (
                            (c.loyalty_tier_level_id = -1 and u.total_bookings = 0) or
                            (c.loyalty_tier_level_id = u.loyalty_tier_level_id and u.total_bookings > 0)
                        )
                then u.last30days_ttv
                else 0
            end
        ) total_p30d_ttv,
        sum(
            case
                when u.last30days_searches between r.P30D_from and r.P30D_to
                    and (
                            (c.loyalty_tier_level_id = -1 and u.total_bookings = 0) or
                            (c.loyalty_tier_level_id = u.loyalty_tier_level_id and u.total_bookings > 0)
                        )
                then u.last30days_profit
                else 0
            end
        ) total_p30d_profit
    from (
            select
                u.id,
                u.loyalty_tier_level_id,
                coalesce(u_s.last30days_searches, 0) as last30days_searches,
                (coalesce(u_s.last30days_hotelbookings, 0) +
                coalesce(u_s.last30days_transferbookings, 0) +
                coalesce(u_s.last30days_attractionbookings, 0) +
                coalesce(u_s.last30days_mdtbookings, 0) +
                coalesce(u_s.last30days_carrentalbookings, 0)) as last30days_bookings,
                (coalesce(u_s.last30days_hotel_ttv, 0) +
                coalesce(u_s.last30days_transfer_ttv, 0) +
                coalesce(u_s.last30days_mdt_ttv, 0) +
                coalesce(u_s.last30days_attraction_ttv, 0) +
                coalesce(u_s.last30days_carhire_ttv, 0)) as last30days_ttv,
                (coalesce(u_s.last30days_hotel_profit, 0) +
                coalesce(u_s.last30days_transfer_profit, 0) +
                coalesce(u_s.last30days_mdt_profit, 0) +
                coalesce(u_s.last30days_attraction_profit, 0) +
                coalesce(u_s.last30days_carhire_profit, 0)) as last30days_profit,
                (coalesce(u_s.total_hotel_bookings, 0) +
                coalesce(u_s.total_transfer_bookings, 0) +
                coalesce(u_s.total_attraction_bookings, 0) +
                coalesce(u_s.total_carhire_bookings, 0) +
                coalesce(u_s.total_mdt_bookings, 0)) as total_bookings
            from users u
                inner join agencies a on u.agency_id=a.id and a.profile_id= ?
                left outer join users_stats u_s on u.id = u_s.user_id
                where u.status = ?
        ) u
        cross join(
            select 1 as col_num, -1 as loyalty_tier_level_id
            union
            select 2 as col_num, 1 as loyalty_tier_level_id
            union
            select 3 as col_num, 2 as loyalty_tier_level_id
            union
            select 4 as col_num, 3 as loyalty_tier_level_id
        ) c
        cross join (
            select 1 as row_num,  -1 as P30D_from , 0 as P30D_to
            union
            select 2 as row_num, 1 as P30D_from , 10 as P30D_to
            union
            select 3 as row_num, 11 as P30D_from , 10000000000 as P30D_to
        ) r
    group by c.col_num, r.row_num
    order by c.col_num, r.row_num
    `
	FETCH_LATEST_USER_HISTORY = `
    SELECT * 
    FROM user_segmentation_history ush
    WHERE (user_id, id) IN (
        SELECT user_id, max(id)
        FROM user_segmentation_history
        GROUP BY user_id
    )`
	QUERY_SEGMENT_AGENTS_HISTORY_HEADER = `
        select
        ush.id,
        u.id as user_id,
        cell_users.col_num,
        cell_users.row_num,
        u.created_at AS signup_date
    FROM users u
    JOIN agencies a ON u.agency_id = a.id
    LEFT OUTER JOIN loyalty_tier_level ltl ON ltl.id = u.loyalty_tier_level_id 
    left outer join user_segmentation_history ush on ush.user_id = u.id 
    JOIN
    (`
	QUERY_SEGMENT_AGENTS_LIST_HEADER = `
    SELECT
        u.id,
        u.username,
        a."name" AS agency_name,
        u.created_at AS signup_date,
        ltl.display_name   
    FROM users u
    JOIN agencies a ON u.agency_id = a.id
    LEFT OUTER JOIN loyalty_tier_level ltl ON ltl.id = u.loyalty_tier_level_id 
    JOIN
    (`
	QUERY_SEGMENT_AGENTS_LIST_BODY = `
    select
        c.col_num,
        r.row_num,
        case
            when u.last30days_searches between r.P30D_from and r.P30D_to
                and (
                        (c.loyalty_tier_level_id = -1 and  u.total_bookings = 0) or
                        (c.loyalty_tier_level_id = u.loyalty_tier_level_id and u.total_bookings > 0)
                    )
            then u.id
            else 0
        end as agents_agent_id,
        case
            when u.last30days_searches between r.P30D_from and r.P30D_to
                and (
                        (c.loyalty_tier_level_id = -1 and  u.total_bookings = 0 and u.last30days_bookings > 0) or
                        (c.loyalty_tier_level_id = u.loyalty_tier_level_id and u.total_bookings > 0 and u.last30days_bookings > 0)
                    )
            then u.id
            else 0
        end as agent_booked_p30d_agent_id,
        case
            when u.last30days_searches between r.P30D_from and r.P30D_to
                and (
                        (c.loyalty_tier_level_id = -1 and  u.total_bookings = 0 and u.last30days_bookings = 0) or
                        (c.loyalty_tier_level_id = u.loyalty_tier_level_id and u.total_bookings > 0 and u.last30days_bookings = 0)
                    )
            then u.id
            else 0
        end as agents_did_not_book_p30d_agent_id
    from (
            select
                u.id,
                u.loyalty_tier_level_id,
                coalesce(u_s.last30days_searches, 0) as last30days_searches,
                (coalesce(u_s.last30days_hotelbookings, 0) +
                coalesce(u_s.last30days_transferbookings, 0) +
                coalesce(u_s.last30days_attractionbookings, 0) +
                coalesce(u_s.last30days_carrentalbookings, 0)) as last30days_bookings,
                (coalesce(u_s.total_hotel_bookings, 0) +
                coalesce(u_s.total_transfer_bookings, 0) +
                coalesce(u_s.total_attraction_bookings, 0) +
                coalesce(u_s.total_carhire_bookings, 0) +
                coalesce(u_s.total_mdt_bookings, 0)) as total_bookings
            from users u
                inner join agencies a on u.agency_id=a.id and a.profile_id= ?
                left outer join users_stats u_s on u.id = u_s.user_id
                where u.status = ?
        ) u
        cross join(
            select 1 as col_num, -1 as loyalty_tier_level_id
            union
            select 2 as col_num, 1 as loyalty_tier_level_id
            union
            select 3 as col_num, 2 as loyalty_tier_level_id
            union
            select 4 as col_num, 3 as loyalty_tier_level_id
        ) c
        cross join (
            select 1 as row_num,  -1 as P30D_from , 0 as P30D_to
            union
            select 2 as row_num, 1 as P30D_from , 10 as P30D_to
            union
            select 3 as row_num, 11 as P30D_from , 10000000000 as P30D_to
        ) r
    `

	QUERY_SEGMENT_AGENTS_LIST_FOOTER = `
    ) cell_users on u.id = cell_users.%s
    where cell_users.col_num = ? and cell_users.row_num = ?
    `
	QUERY_SEGMENT_AGENTS_HISTORY_FOOTER = `
    ) cell_users ON u.id = cell_users.agents_agent_id
    where cell_users.col_num = ? and cell_users.row_num = ?
    `
	INSERT_NEW_RECORD = `
    INSERT INTO user_segmentation_history (id, user_id, row_num, col_num, created_at)
    VALUES (nextval('user_segmentation_history_id_seq'::regclass),?, ?, ?, now())
    
    `
	QUERY_SEGMENT_AGENTS_HISTORY_LAST30DAYS = `
    SELECT DISTINCT ush.user_id
    FROM user_segmentation_history ush
    WHERE created_at > now() - INTERVAL '30 days'
    AND col_num = ?
    AND row_num = ?
    `
)

/*
select
    c.col_num,
    r.row_num,
    sum(
        case
            when u.last30days_searches between r.P30D_from and r.P30D_to
                and (
                        (c.loyalty_tier_level_id = -1 and  u.last30days_bookings = 0) or
                        (c.loyalty_tier_level_id = u.loyalty_tier_level_id and u.last30days_bookings > 0)
                    )
            then 1
            else 0
        end
    ) num_agents,
    sum(
        case
            when u.last30days_searches between r.P30D_from and r.P30D_to
                and (
                        (c.loyalty_tier_level_id = -1 and  u.last30days_bookings = 0) or
                        (c.loyalty_tier_level_id = u.loyalty_tier_level_id and u.last30days_bookings > 0)
                    )
            then u.last30days_bookings
            else 0
        end
    ) num_bookings
from (
        select
            u.id,
            u.loyalty_tier_level_id,
            coalesce(u_s.last30days_searches, 0) as last30days_searches,
            (coalesce(u_s.last30days_hotelbookings, 0) +
            coalesce(u_s.last30days_transferbookings, 0) +
            coalesce(u_s.last30days_attractionbookings, 0) +
            coalesce(u_s.last30days_carrentalbookings, 0)) as last30days_bookings
        from users u
            left outer join users_stats u_s on u.id = u_s.user_id
     ) u
    cross join(
        select 1 as col_num, -1 as loyalty_tier_level_id
        union
        select 2 as col_num, 1 as loyalty_tier_level_id
        union
        select 3 as col_num, 2 as loyalty_tier_level_id
        union
        select 4 as col_num, 3 as loyalty_tier_level_id
    ) c
    cross join (
        select 1 as row_num,  -1 as P30D_from , 0 as P30D_to
        union
        select 2 as row_num, 1 as P30D_from , 10 as P30D_to
        union
        select 3 as row_num, 11 as P30D_from , 10000000000 as P30D_to
    ) r
group by c.col_num, r.row_num
order by c.col_num, r.row_num
*/

// second version of the base query
/*
select
    c.col_num,
    r.row_num,
    sum(
        case
            when u.last30days_searches between r.P30D_from and r.P30D_to
                and (
                        (c.loyalty_tier_level_id = -1 and  u.total_bookings = 0) or
                        (c.loyalty_tier_level_id = u.loyalty_tier_level_id and u.total_bookings > 0)
                    )
            then 1
            else 0
        end
    ) num_agents,
    sum(
        case
            when u.last30days_searches between r.P30D_from and r.P30D_to
                and (
                        (c.loyalty_tier_level_id = -1 and  u.last30days_bookings = 0) or
                        (c.loyalty_tier_level_id = u.loyalty_tier_level_id and u.last30days_bookings > 0)
                    )
            then u.last30days_bookings
            else 0
        end
    ) num_bookings,
    sum(
        case
            when u.last30days_searches between r.P30D_from and r.P30D_to
                and (
                        (c.loyalty_tier_level_id = -1 and  u.total_bookings = 0 and u.last30days_bookings > 0) or
                        (c.loyalty_tier_level_id = u.loyalty_tier_level_id and u.total_bookings > 0 and u.last30days_bookings > 0)
                    )
            then 1
            else 0
        end
    ) num_agents_booked_p30d,
    sum(
        case
            when u.last30days_searches between r.P30D_from and r.P30D_to
                and (
                        (c.loyalty_tier_level_id = -1 and  u.total_bookings = 0 and u.last30days_bookings = 0) or
                        (c.loyalty_tier_level_id = u.loyalty_tier_level_id and u.total_bookings > 0 and u.last30days_bookings = 0)
                    )
            then 1
            else 0
        end
    ) num_agents_did_not_book_p30d
from (
        select
            u.id,
            u.loyalty_tier_level_id,
            coalesce(u_s.last30days_searches, 0) as last30days_searches,
            (coalesce(u_s.last30days_hotelbookings, 0) +
            coalesce(u_s.last30days_transferbookings, 0) +
            coalesce(u_s.last30days_attractionbookings, 0) +
            coalesce(u_s.last30days_carrentalbookings, 0)) as last30days_bookings,
            (coalesce(u_s.total_hotel_bookings, 0) +
            coalesce(u_s.total_transfer_bookings, 0) +
            coalesce(u_s.total_attraction_bookings, 0) +
            coalesce(u_s.total_carhire_bookings, 0) +
            coalesce(u_s.total_mdt_bookings, 0)) as total_bookings
        from users u
            left outer join users_stats u_s on u.id = u_s.user_id
     ) u
    cross join(
        select 1 as col_num, -1 as loyalty_tier_level_id
        union
        select 2 as col_num, 1 as loyalty_tier_level_id
        union
        select 3 as col_num, 2 as loyalty_tier_level_id
        union
        select 4 as col_num, 3 as loyalty_tier_level_id
    ) c
    cross join (
        select 1 as row_num,  -1 as P30D_from , 0 as P30D_to
        union
        select 2 as row_num, 1 as P30D_from , 10 as P30D_to
        union
        select 3 as row_num, 11 as P30D_from , 10000000000 as P30D_to
    ) r
group by c.col_num, r.row_num
order by c.col_num, r.row_num
*/

/*
select u.id, u.email
from users u
    join
(
select
    c.col_num,
    r.row_num,
    case
        when u.last30days_searches between r.P30D_from and r.P30D_to
            and (
                    (c.loyalty_tier_level_id = -1 and  u.total_bookings = 0) or
                    (c.loyalty_tier_level_id = u.loyalty_tier_level_id and u.total_bookings > 0)
                )
        then u.id
        else 0
    end as agents_agent_id,
    case
        when u.last30days_searches between r.P30D_from and r.P30D_to
            and (
                    (c.loyalty_tier_level_id = -1 and  u.total_bookings = 0 and u.last30days_bookings > 0) or
                    (c.loyalty_tier_level_id = u.loyalty_tier_level_id and u.total_bookings > 0 and u.last30days_bookings > 0)
                )
        then u.id
        else 0
    end as agent_booked_p30d_agent_id,
    case
        when u.last30days_searches between r.P30D_from and r.P30D_to
            and (
                    (c.loyalty_tier_level_id = -1 and  u.total_bookings = 0 and u.last30days_bookings = 0) or
                    (c.loyalty_tier_level_id = u.loyalty_tier_level_id and u.total_bookings > 0 and u.last30days_bookings = 0)
                )
        then u.id
        else 0
    end as agents_did_not_book_p30d_agent_id
from (
        select
            u.id,
            u.loyalty_tier_level_id,
            coalesce(u_s.last30days_searches, 0) as last30days_searches,
            (coalesce(u_s.last30days_hotelbookings, 0) +
            coalesce(u_s.last30days_transferbookings, 0) +
            coalesce(u_s.last30days_attractionbookings, 0) +
            coalesce(u_s.last30days_carrentalbookings, 0)) as last30days_bookings,
            (coalesce(u_s.total_hotel_bookings, 0) +
            coalesce(u_s.total_transfer_bookings, 0) +
            coalesce(u_s.total_attraction_bookings, 0) +
            coalesce(u_s.total_carhire_bookings, 0) +
            coalesce(u_s.total_mdt_bookings, 0)) as total_bookings
        from users u
            left outer join users_stats u_s on u.id = u_s.user_id
     ) u
    cross join(
        select 1 as col_num, -1 as loyalty_tier_level_id
        union
        select 2 as col_num, 1 as loyalty_tier_level_id
        union
        select 3 as col_num, 2 as loyalty_tier_level_id
        union
        select 4 as col_num, 3 as loyalty_tier_level_id
    ) c
    cross join (
        select 1 as row_num,  -1 as P30D_from , 0 as P30D_to
        union
        select 2 as row_num, 1 as P30D_from , 10 as P30D_to
        union
        select 3 as row_num, 11 as P30D_from , 10000000000 as P30D_to
    ) r
) cell_users on u.id = cell_users.agents_agent_id
where cell_users.col_num = 1 and cell_users.row_num = 3

*/

type LoyaltyTotalAgents struct {
	TotalAgents int `gorm:"column:total_agents"`
}

type ILoyaltySegmentRepository interface {
	ListSegmentItems(profileId int, agentStatus int) []*SegmentItem
	UserSegmentationList() []*SegmentationHistoryItem
	GetSegmentAgentsList(profileId int, agentStatus int, rowNum int, colNum int) []*SegmentationHistoryItem
	Create(userID int, rowNum int, colNum int)
	AgentsListReportPage(profileId int, agentStatus int, rowNum int, colNum int, agentType string, limmit int, offset int) ([]*SegmentationListsItem, int, error)
	GetSegmentFromUser(userId int) []*SegmentationHistoryItem
}

type LoyaltySegmentRepository struct {
	BaseRepository
}

func NewLoyaltySegmentRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *LoyaltySegmentRepository {

	rep := &LoyaltySegmentRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

/*
 * profileId - 0 : all
 * agentStatus - -1: all
 */
func (m *LoyaltySegmentRepository) ListSegmentItems(profileId int, agentStatus int) []*SegmentItem {

	ormDb := m.GetConnection()

	var segmentItems []*SegmentItem
	params := []interface{}{}
	params = append(params, profileId)
	params = append(params, agentStatus)

	ormDb.Raw(QUERY_SEGMENT_REPORT, params...).Find(&segmentItems)
	return segmentItems
}

func (m *LoyaltySegmentRepository) GetSegmentAgentsList(profileId int, agentStatus int, rowNum int, colNum int) []*SegmentationHistoryItem {
	ormDb := m.GetConnection()

	var segmentItems []*SegmentationHistoryItem
	params := []interface{}{}

	params = append(params, profileId)
	params = append(params, agentStatus)
	params = append(params, colNum)
	params = append(params, rowNum)
	query := fmt.Sprintf("%s %s %s", QUERY_SEGMENT_AGENTS_HISTORY_HEADER, QUERY_SEGMENT_AGENTS_LIST_BODY, QUERY_SEGMENT_AGENTS_HISTORY_FOOTER)
	ormDb.Raw(query, params...).Find(&segmentItems)
	return segmentItems
}
func (m *LoyaltySegmentRepository) Create(userID int, rowNum int, colNum int) {
	ormDb := m.GetConnection()
	params := []interface{}{}
	params = append(params, userID)
	params = append(params, rowNum)
	params = append(params, colNum)
	ormDb.Exec(INSERT_NEW_RECORD, params...)

}
func (m *LoyaltySegmentRepository) UserSegmentationList() []*SegmentationHistoryItem {

	ormDb := m.GetConnection()
	var segmentItems []*SegmentationHistoryItem
	ormDb.Raw(FETCH_LATEST_USER_HISTORY).Find(&segmentItems)
	return segmentItems
}
func (m *LoyaltySegmentRepository) AgentsListReportPage(profileId, agentStatus, rowNum, colNum int, agentType string, limit, offset int) ([]*SegmentationListsItem, int, error) {
	ormDb := m.GetConnection()
	if ormDb == nil {
		return nil, 0, fmt.Errorf("database connection is nil")
	}

	var segmentItems []*SegmentationListsItem
	var segmentHistory []*SegmentHistoryLast30Days
	params := []interface{}{profileId, agentStatus, colNum, rowNum}
	paramslast30days := []interface{}{colNum, rowNum}
	footerQuery := fmt.Sprintf(QUERY_SEGMENT_AGENTS_LIST_FOOTER, agentType)

	query := fmt.Sprintf("%s %s %s order by u.id", QUERY_SEGMENT_AGENTS_LIST_HEADER, QUERY_SEGMENT_AGENTS_LIST_BODY, footerQuery)

	err := ormDb.Limit(limit).Offset(offset).Raw(query, params...).Find(&segmentItems).Error
	if err != nil {
		return nil, 0, fmt.Errorf("error fetching segment items: %w", err)
	}

	err = ormDb.Raw(QUERY_SEGMENT_AGENTS_HISTORY_LAST30DAYS, paramslast30days...).Find(&segmentHistory).Error
	if err != nil {
		return nil, 0, fmt.Errorf("error fetching segment history (last 30 days): %w", err)
	}

	historyMap := make(map[int]bool)
	for _, history := range segmentHistory {
		historyMap[history.UserId] = true
	}

	for _, item := range segmentItems {
		item.Status = historyMap[item.AgentId]
	}
	var totalCount LoyaltyTotalAgents
	queryCount := fmt.Sprintf(`SELECT count(*) AS total_agents from (%s) agents`, query)
	err = ormDb.Raw(queryCount, params...).Find(&totalCount).Error
	if err != nil {
		return nil, 0, fmt.Errorf("error fetching total count: %w", err)
	}

	return segmentItems, totalCount.TotalAgents, nil
}

func (m *LoyaltySegmentRepository) GetSegmentFromUser(userId int) []*SegmentationHistoryItem {

	ormDb := m.GetConnection()

	var segmentItems []*SegmentationHistoryItem

	ormDb.Raw(`
		select
			0 as id,
			id as user_id,
			loyalty_seg_row_num as row_num,
			loyalty_seg_col_num as col_num,
			current_date as created_at
		from users
		where id = ?
	`, userId).Find(&segmentItems)

	return segmentItems
}
