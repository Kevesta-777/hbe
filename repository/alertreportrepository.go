package repository

var SQL_BOOKINGS_IN_NEW_TODAY string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 0
`
var SQL_BOOKINGS_WITH_NO_PAIDDATE string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.created_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and bookings.created_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and (bookings.paid_at is null and bookings.status in (5,14) )
`
var SQL_HELD_BOOKINGS_FAILING_TO_CANCEL string = `
select coalesce(count(bookings.id), 0) as num_bookings
from bookings
	left join itinerary on itinerary.id = bookings.itinerary_id
where (bookings.status = 104 and itinerary.status <> 5)
`
var SQL_DEFERRED_BOOKINGS_PAST_PAYMENT_DATE string = `
select count(*) as num_bookings from
(select users.username as username, activepropertylist."Name" as hotelname, itinerary.hold_at as hold_at, itinerary.code as itinerary_code, 
	itinerary.status as itinerary_status, itinerary.cancellation_deadline as itinerary_cancellation_deadline, agencies.name as agencyname, providers.name as providername, 
	agencies.defer_days, (itinerary.cancellation_deadline  - agencies.defer_days * INTERVAL '1 day') as defer_payment_date
from bookings
left join users on users.id = bookings.user_id left join activepropertylist on activepropertylist."EANHotelID" = bookings.hotel_id
left join itinerary on itinerary.id = bookings.itinerary_id
left join agencies on agencies.id = bookings.agency_id left join providers on providers.id = bookings.provider_id
where (bookings.status = 109)) as deferred_bookings
where (deferred_bookings.defer_payment_date >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and deferred_bookings.defer_payment_date < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
`
var SQL_AGODA_MISMATCH_BOOKINGS_TODAY string = `
select coalesce(count(dashboardreport.id), 0) as num_bookings from dashboardreport
where dashboardreport.report_type_id = 1
`
var SQL_DUPLICATE_BOOKINGS_TO_CHECK string = `
select count(*) as num_bookings
from (select bookings.* from 
	(select agency_id, customer_name, room_type, check_in, check_out, min(created_at) created_at,
		count(agency_id) as num_duplicates, ROW_NUMBER () OVER (ORDER BY min(created_at)) as order_id
	from (select * from bookings where (status = 5 or status = 104 or status = 109) and product_type_id = 1) bookings
	group by agency_id, customer_name, room_type, check_in, check_out
	having (count(agency_id) > 1 and count(customer_name) > 1 and count(room_type) > 1 
			and count(check_in) > 1 and count(check_out) > 1) and check_in >= now()
	) bookings, agencies
	 where bookings.agency_id = agencies.id
	 order by check_in desc) dupbookings, bookings, agencies, users, activepropertylist, providers
	 where dupbookings.agency_id = bookings.agency_id and dupbookings.customer_name = bookings.customer_name
	 and dupbookings.room_type = bookings.room_type and dupbookings.check_in = bookings.check_in
	 and dupbookings.check_out = bookings.check_out and (bookings.status = 5 or bookings.status = 104 or bookings.status = 109)
	 and bookings.agency_id = agencies.id and bookings.user_id = users.id 
	and bookings.hotel_id = activepropertylist."EANHotelID"
	and bookings.provider_id = providers.id
`

type IAlertReportRepository interface {
	GetBookingsInNewToday() int
	GetBookingsWithNoPaidDate() int
	GetHeldBookingsFailingToCancel() int
	GetDeferredBookingsPastPaymentDate() int
	GetAgodaMismatchBookingsToday() int
	GetDuplicateBookingsToCheck() int
}

type AlertReportRepository struct {
	BaseRepository
}

func NewAlertReportRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *AlertReportRepository {

	rep := &AlertReportRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *AlertReportRepository) GetBookingsInNewToday() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_BOOKINGS_IN_NEW_TODAY).Count(&count)
	return count
}

func (m *AlertReportRepository) GetBookingsWithNoPaidDate() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_BOOKINGS_WITH_NO_PAIDDATE).Count(&count)
	return count
}

func (m *AlertReportRepository) GetHeldBookingsFailingToCancel() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_BOOKINGS_FAILING_TO_CANCEL).Count(&count)
	return count
}

func (m *AlertReportRepository) GetDeferredBookingsPastPaymentDate() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_BOOKINGS_PAST_PAYMENT_DATE).Count(&count)
	return count
}

func (m *AlertReportRepository) GetAgodaMismatchBookingsToday() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_AGODA_MISMATCH_BOOKINGS_TODAY).Count(&count)
	return count
}

func (m *AlertReportRepository) GetDuplicateBookingsToCheck() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DUPLICATE_BOOKINGS_TO_CHECK).Count(&count)
	return count
}
