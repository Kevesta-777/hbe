package repository

import "roomres/utils"

const (
	SearchInfoStatsQueryTemplate_Booking string = `
select
	b.profile_id,
	b.hotel_id,
	count(*) as num_times_booked,
	sum(b.total) as revenue,
	count(distinct b.user_id) as num_agents_booked,
	sum(
		case
			when oh.booking_id is null then 0
			else 1
		end
	) as num_times_draft
from bookings b
	left outer join
	(
		select distinct object_id as booking_id
		from objecthistory oh
		where oh.object_type_id = 1 and oh.field_id = 1 and oh.value = '100'	
	) oh on oh.booking_id = b.id
where <<statues>> b.created_at > '2019-08-31'
group by b.profile_id, b.hotel_id
`
)

var (
	SearchInfoStatsQuery_BookingConfirmed string = utils.MultiReplace(
		SearchInfoStatsQueryTemplate_Booking, "<<statues>>", "b.status in (5,10) and")

	SearchInfoStatsQuery_BookingAll string = utils.MultiReplace(
		SearchInfoStatsQueryTemplate_Booking, "<<statues>>", "")

)

type SearchInfoStats struct {
	ProfileId int `gorm:"column:profile_id"`
	HotelId   int `gorm:"column:hotel_id"`

	NumTimesBooked  int     `gorm:"column:num_times_booked"`
	Revenue         float64 `gorm:"column:revenue"`
	NumAgentsBooked int     `gorm:"column:num_agents_booked"`
	NumTimesDraft   int     `gorm:"column:num_times_draft"`
}

func (m *HotelCollectionRepository) ListSearchInfoStatsBookingConfirmed() []*SearchInfoStats {

	ormDb := m.GetConnection()

	var items []*SearchInfoStats

	ormDb.Raw(SearchInfoStatsQuery_BookingConfirmed).Find(&items)

	return items
}

func (m *HotelCollectionRepository) ListSearchInfoStatsBookingAll() []*SearchInfoStats {

	ormDb := m.GetConnection()

	var items []*SearchInfoStats

	ormDb.Raw(SearchInfoStatsQuery_BookingAll).Find(&items)

	return items
}

