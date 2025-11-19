package repository

import (
	"bytes"
	"fmt"
	"roomres/repository"
	"roomres/utils"
	"strings"

	. "roomres/api/model"

	"github.com/jinzhu/gorm"
)

const (
	BookingStatusPending   int = 3
	BookingStatusConfirmed int = 5

	BookingStatusConfirmedAndPending              int = 99
	BookingStatusConfirmedAndCancelledWithCharges     = 9900001

	BookingStatusHeld              int = 104
	BookingStatusDeferredConfirmed int = 109

	profileIdForUTC int = 1
)

var (
	BookingStatusConfirmedAndPending_ActualStatuses              = []int{BookingStatusPending, BookingStatusConfirmed}
	BookingStatusConfirmedAndCancelledWithCharges_ActualStatuses = []int{BookingStatusConfirmed, repository.BookingStatusCancelledWithCharges}
)

const (
	SalesReportType_ByBookingDate string = "ByBookingDate"
	SalesReportType_ByCheckInDate string = "ByCheckInDate"
)

var SQL_STR_FOR_COUNT string = `select count(*) as counter`
var SQL_STR_FOR_PROVIDER string = `select bookings.*, providers.name`
var SQL_STR_FOR_AGENCY string = `select bookings.*, agencies.name`

var SQL_GET_SALES_REPORT_BY_PROVIDER string = `
from
(SELECT provider_id,
 coalesce(COUNT(bookings.id), 0) as num_bookings, 
 coalesce(ROUND(SUM(bookings.total), 2), 0) as booking_total_revenue, 
 coalesce(ROUND(AVG(bookings.total), 2), 0) as booking_avg_revenue, 
 coalesce(SUM(DATE_PART('day', bookings.check_out-bookings.check_in) * 
			  coalesce(jsonb_array_length((bookings.details->>'rooms')::jsonb), 1)), 0) as booking_total_nights,
 coalesce(ROUND(SUM(bookings.provider_total), 2), 0) as booking_total_cost,
 coalesce(ROUND(SUM(bookings.commission), 2), 0) as booking_total_commission,
 coalesce(ROUND(SUM(bookings.commission_payout), 2), 0) as booking_total_commission_payout,
 coalesce(ROUND(SUM(bookings.commission_rr), 2), 0) as booking_total_commission_payout_rr,
 coalesce(ROUND(SUM(bookings.commission_rr-bookings.points_earned*0.01), 2), 0) as booking_total_commission_rr,
 coalesce(ROUND(SUM(bookings.points_earned*0.01), 2), 0) as booking_points_earned

FROM bookings
where
`
var SQL_GET_SALES_REPORT_BY_AGENCY string = `
from
(SELECT agency_id,  
 coalesce(COUNT(bookings.id), 0) as num_bookings, 
 coalesce(ROUND(SUM(bookings.total), 2), 0) as booking_total_revenue, 
 coalesce(ROUND(AVG(bookings.total), 2), 0) as booking_avg_revenue, 
 coalesce(SUM(DATE_PART('day', bookings.check_out-bookings.check_in) * 
			  coalesce(jsonb_array_length((bookings.details->>'rooms')::jsonb), 1)), 0) as booking_total_nights,
 coalesce(ROUND(SUM(bookings.provider_total), 2), 0) as booking_total_cost,
 coalesce(ROUND(SUM(bookings.commission), 2), 0) as booking_total_commission,
 coalesce(ROUND(SUM(bookings.commission_payout), 2), 0) as booking_total_commission_payout,
 coalesce(ROUND(SUM(bookings.commission_rr), 2), 0) as booking_total_commission_payout_rr,
 coalesce(ROUND(SUM(bookings.commission_rr-bookings.points_earned*0.01), 2), 0) as booking_total_commission_rr,
 coalesce(ROUND(SUM(bookings.points_earned*0.01), 2), 0) as booking_points_earned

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

var SQL_STR_FOR_HOTEL_PERIOD_COUNT_BEFORE1_COUNT string = `select count(*) as counter`
var SQL_STR_FOR_HOTEL_PERIOD_COUNT_BEFORE1 string = `select hotel_id, activepropertylist."Name" as hotelname, period, counts`
var SQL_STR_FOR_HOTEL_PERIOD_COUNT_BEFORE2_MONTH1 string = `
from 
(select hotel_id, period, count(*) counts
from (select hotel_id, TO_CHAR(paid_at, 'yyyymm') period
	from bookings, activepropertylist
	where activepropertylist."EANHotelID" = bookings.hotel_id 
`

var SQL_STR_FOR_HOTEL_PERIOD_COUNT_BEFORE2_MONTH2 string = `
from 
(select hotel_id, period, count(*) counts
from (select hotel_id, TO_CHAR(check_in, 'yyyymm') period
	from bookings, activepropertylist
	where activepropertylist."EANHotelID" = bookings.hotel_id
`

var SQL_STR_FOR_HOTEL_PERIOD_COUNT_BEFORE2_DAY1 string = `
from 
(select hotel_id, period, count(*) counts
from (select hotel_id, TO_CHAR(paid_at, 'yyyymmdd') period
	from bookings, activepropertylist
	where activepropertylist."EANHotelID" = bookings.hotel_id
`

var SQL_STR_FOR_HOTEL_PERIOD_COUNT_BEFORE2_DAY2 string = `
from 
(select hotel_id, period, count(*) counts
from (select hotel_id, TO_CHAR(check_in, 'yyyymmdd') period
	from bookings, activepropertylist
	where activepropertylist."EANHotelID" = bookings.hotel_id
`

var SQL_STR_FOR_HOTEL_PERIOD_COUNT_AFTER1 string = `) bookings
group by hotel_id, period
having count(*) > 0) booking, activepropertylist
where activepropertylist."EANHotelID" = booking.hotel_id`

var SQL_STR_FOR_HOTEL_PERIOD_COUNT_AFTER2 string = `
order by hotel_id, period`

var SQL_STR_FOR_GET_MIN_MAX_MONTH1 string = `select max(TO_CHAR(paid_at, 'yyyymm')), min(TO_CHAR(paid_at, 'yyyymm'))
from bookings, activepropertylist
where activepropertylist."EANHotelID" = bookings.hotel_id
`
var SQL_STR_FOR_GET_MIN_MAX_MONTH2 string = `select max(TO_CHAR(check_in, 'yyyymm')), min(TO_CHAR(check_in, 'yyyymm'))
from bookings, activepropertylist
where activepropertylist."EANHotelID" = bookings.hotel_id
`
var SQL_STR_FOR_GET_MIN_MAX_DAY1 string = `select max(TO_CHAR(paid_at, 'yyyymmdd')), min(TO_CHAR(paid_at, 'yyyymmdd'))
from bookings, activepropertylist
where activepropertylist."EANHotelID" = bookings.hotel_id
`
var SQL_STR_FOR_GET_MIN_MAX_DAY2 string = `select max(TO_CHAR(check_in, 'yyyymmdd')), min(TO_CHAR(check_in, 'yyyymmdd'))
from bookings, activepropertylist
where activepropertylist."EANHotelID" = bookings.hotel_id
`
var SQL_STR_FOR_BOOKINGS_HOTEL_LIST_BEFORE string = `
select booking.hotel_id, activepropertylist."Name" as hotelname, booking.bookingcount 
from (select hotel_id, count(*) bookingcount
from (select bookings.hotel_id
	from bookings, activepropertylist
	where activepropertylist."EANHotelID" = bookings.hotel_id
`

var SQL_STR_FOR_BOOKINGS_HOTEL_LIST_AFTER string = `) bookings
group by bookings.hotel_id) booking, activepropertylist
where activepropertylist."EANHotelID" = booking.hotel_id
order by booking.bookingcount desc
`

var SQL_CONFIRM_AU_MONTH_BOOKINGS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 1 and bookings.product_type_id = 1
`
var SQL_DEFERRED_AU_MONTH_BOOKINGS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 1 and bookings.product_type_id = 1
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_AU_MONTH_BOOKINGS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 1 and bookings.product_type_id = 1
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_US_MONTH_BOOKINGS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 2 and bookings.product_type_id = 1
`
var SQL_DEFERRED_US_MONTH_BOOKINGS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 2 and bookings.product_type_id = 1
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_US_MONTH_BOOKINGS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 2 and bookings.product_type_id = 1
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_NZ_MONTH_BOOKINGS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 3 and bookings.product_type_id = 1
`
var SQL_DEFERRED_NZ_MONTH_BOOKINGS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 3 and bookings.product_type_id = 1
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_NZ_MONTH_BOOKINGS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 3 and bookings.product_type_id = 1
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_AU_MONTH_TRANSFERS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 1 and bookings.product_type_id = 2
`
var SQL_DEFERRED_AU_MONTH_TRANSFERS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 1 and bookings.product_type_id = 2
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_AU_MONTH_TRANSFERS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 1 and bookings.product_type_id = 2
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_US_MONTH_TRANSFERS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 2 and bookings.product_type_id = 2
`
var SQL_DEFERRED_US_MONTH_TRANSFERS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 2 and bookings.product_type_id = 2
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_US_MONTH_TRANSFERS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 2 and bookings.product_type_id = 2
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_NZ_MONTH_TRANSFERS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 3 and bookings.product_type_id = 2
`
var SQL_DEFERRED_NZ_MONTH_TRANSFERS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 3 and bookings.product_type_id = 2
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_NZ_MONTH_TRANSFERS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 3 and bookings.product_type_id = 2
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_AU_MONTH_ATTRACTIONS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 1 and bookings.product_type_id = 3
`
var SQL_DEFERRED_AU_MONTH_ATTRACTIONS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 1 and bookings.product_type_id = 3
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_AU_MONTH_ATTRACTIONS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 1 and bookings.product_type_id = 3
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_US_MONTH_ATTRACTIONS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 2 and bookings.product_type_id = 3
`
var SQL_DEFERRED_US_MONTH_ATTRACTIONS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 2 and bookings.product_type_id = 3
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_US_MONTH_ATTRACTIONS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 2 and bookings.product_type_id = 3
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_NZ_MONTH_ATTRACTIONS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 3 and bookings.product_type_id = 3
`
var SQL_DEFERRED_NZ_MONTH_ATTRACTIONS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 3 and bookings.product_type_id = 3
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_NZ_MONTH_ATTRACTIONS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 3 and bookings.product_type_id = 3
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_AU_MONTH_CARRENTALS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 1 and bookings.product_type_id = 4
`
var SQL_DEFERRED_AU_MONTH_CARRENTALS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 1 and bookings.product_type_id = 4
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_AU_MONTH_CARRENTALS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 1 and bookings.product_type_id = 4
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_US_MONTH_CARRENTALS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 2 and bookings.product_type_id = 4
`
var SQL_DEFERRED_US_MONTH_CARRENTALS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 2 and bookings.product_type_id = 4
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_US_MONTH_CARRENTALS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 2 and bookings.product_type_id = 4
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_NZ_MONTH_CARRENTALS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 3 and bookings.product_type_id = 4
`
var SQL_DEFERRED_NZ_MONTH_CARRENTALS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 3 and bookings.product_type_id = 4
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_NZ_MONTH_CARRENTALS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 3 and bookings.product_type_id = 4
	and bookings.itinerary_id = itinerary.id
`

// monly multitour
var SQL_CONFIRM_AU_MONTH_MULTITOUR string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 1 and bookings.product_type_id = 5
`
var SQL_DEFERRED_AU_MONTH_MULTITOUR string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 1 and bookings.product_type_id = 5
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_AU_MONTH_MULTITOUR string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 1 and bookings.product_type_id = 5
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_US_MONTH_MULTITOUR string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 2 and bookings.product_type_id = 5
`
var SQL_DEFERRED_US_MONTH_MULTITOUR string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 2 and bookings.product_type_id = 5
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_US_MONTH_MULTITOUR string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 2 and bookings.product_type_id = 5
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_NZ_MONTH_MULTITOUR string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 3 and bookings.product_type_id = 5
`
var SQL_DEFERRED_NZ_MONTH_MULTITOUR string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 3 and bookings.product_type_id = 5
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_NZ_MONTH_MULTITOUR string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('month', now() at time zone 'Australia/Sydney')) at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('month', now() at time zone 'Australia/Sydney' + interval '1 month')) at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 3 and bookings.product_type_id = 5
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_AU_TODAY_BOOKINGS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 1 and bookings.product_type_id = 1
`

var SQL_DEFERRED_AU_TODAY_BOOKINGS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 1 and bookings.product_type_id = 1
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_AU_TODAY_BOOKINGS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 1 and bookings.product_type_id = 1
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_US_TODAY_BOOKINGS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 2 and bookings.product_type_id = 1
`

var SQL_DEFERRED_US_TODAY_BOOKINGS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 2 and bookings.product_type_id = 1
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_US_TODAY_BOOKINGS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 2 and bookings.product_type_id = 1
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_NZ_TODAY_BOOKINGS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 3 and bookings.product_type_id = 1
`

var SQL_DEFERRED_NZ_TODAY_BOOKINGS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 3 and bookings.product_type_id = 1
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_NZ_TODAY_BOOKINGS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 3 and bookings.product_type_id = 1
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_AU_TODAY_TRANSFERS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 1 and bookings.product_type_id = 2
`

var SQL_DEFERRED_AU_TODAY_TRANSFERS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 1 and bookings.product_type_id = 2
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_AU_TODAY_TRANSFERS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 1 and bookings.product_type_id = 2
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_US_TODAY_TRANSFERS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 2 and bookings.product_type_id = 2
`

var SQL_DEFERRED_US_TODAY_TRANSFERS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 2 and bookings.product_type_id = 2
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_US_TODAY_TRANSFERS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 2 and bookings.product_type_id = 2
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_NZ_TODAY_TRANSFERS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 3 and bookings.product_type_id = 2
`

var SQL_DEFERRED_NZ_TODAY_TRANSFERS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 3 and bookings.product_type_id = 2
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_NZ_TODAY_TRANSFERS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 3 and bookings.product_type_id = 2
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_AU_TODAY_ATTRACTIONS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 1 and bookings.product_type_id = 3
`

var SQL_DEFERRED_AU_TODAY_ATTRACTIONS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 1 and bookings.product_type_id = 3
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_AU_TODAY_ATTRACTIONS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 1 and bookings.product_type_id = 3
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_US_TODAY_ATTRACTIONS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 2 and bookings.product_type_id = 3
`

var SQL_DEFERRED_US_TODAY_ATTRACTIONS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 2 and bookings.product_type_id = 3
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_US_TODAY_ATTRACTIONS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 2 and bookings.product_type_id = 3
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_NZ_TODAY_ATTRACTIONS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 3 and bookings.product_type_id = 3
`

var SQL_DEFERRED_NZ_TODAY_ATTRACTIONS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 3 and bookings.product_type_id = 3
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_NZ_TODAY_ATTRACTIONS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 3 and bookings.product_type_id = 3
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_AU_TODAY_CARRENTALS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 1 and bookings.product_type_id = 4
`

var SQL_DEFERRED_AU_TODAY_CARRENTALS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 1 and bookings.product_type_id = 4
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_AU_TODAY_CARRENTALS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 1 and bookings.product_type_id = 4
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_US_TODAY_CARRENTALS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 2 and bookings.product_type_id = 4
`

var SQL_DEFERRED_US_TODAY_CARRENTALS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 2 and bookings.product_type_id = 4
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_US_TODAY_CARRENTALS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 2 and bookings.product_type_id = 4
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_NZ_TODAY_CARRENTALS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 3 and bookings.product_type_id = 4
`

var SQL_DEFERRED_NZ_TODAY_CARRENTALS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 3 and bookings.product_type_id = 4
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_NZ_TODAY_CARRENTALS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 3 and bookings.product_type_id = 4
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_AU_TODAY_MULTITOUR string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 1 and bookings.product_type_id = 5
`

var SQL_DEFERRED_AU_TODAY_MULTIOUR string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 1 and bookings.product_type_id = 5
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_AU_TODAY_MULTITOUR string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 1 and bookings.product_type_id = 5
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_US_TODAY_MULTITOUR string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 2 and bookings.product_type_id = 5
`

var SQL_DEFERRED_US_TODAY_MULTITOUR string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 2 and bookings.product_type_id = 5
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_US_TODAY_MULTITOUR string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 2 and bookings.product_type_id = 5
	and bookings.itinerary_id = itinerary.id
`

var SQL_CONFIRM_NZ_TODAY_MULTITOUR string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and bookings.paid_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 5 and bookings.profile_id = 3 and bookings.product_type_id = 5
`

var SQL_DEFERRED_NZ_TODAY_MULTITOUR string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 109 and bookings.profile_id = 3 and bookings.product_type_id = 5
	and bookings.itinerary_id = itinerary.id
`

var SQL_HELD_NZ_TODAY_MULTITOUR string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = 104 and bookings.profile_id = 3 and bookings.product_type_id = 5
	and bookings.itinerary_id = itinerary.id
`

const SQL_UNPAID_BOOKINGS_TODAY_BY_PRODUCT_PROFILE_STATUS = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings, itinerary
where (itinerary.hold_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney' 
	and itinerary.hold_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
	and bookings.status = ? and bookings.profile_id = ? and bookings.product_type_id = ?
	and bookings.itinerary_id = itinerary.id
`

const SQL_CONFIRM_BOOKINGS_TODAY_BY_PRODUCT_PROFILE_STATUS string = `
select coalesce(count(bookings.id), 0) as num_bookings from bookings
where (bookings.paid_at >= (date_trunc('day', now() at time zone 'Australia/Sydney') + time '00:00:00') at time zone 'Australia/Sydney'
and bookings.paid_at < (date_trunc('day', now() at time zone 'Australia/Sydney'+ interval '1 day') + time '00:00:00') at time zone 'Australia/Sydney')
and bookings.status = ? and bookings.profile_id = ? and bookings.product_type_id = ?
`

type SalesReportRepository struct {
	BaseRepository
}

func NewSalesReportRepository(db *gorm.DB) *SalesReportRepository {
	rep := &SalesReportRepository{}
	rep.Db = db
	return rep
}

func (m *SalesReportRepository) FindSalesReports(searchItem *SalesReportSearch) ([]*SalesReport, int, error) {
	db := m.GetConnection()
	paymentTypeStr := ""
	var salesReports []*SalesReport
	var err error
	var count SingleCounter
	var query bytes.Buffer
	var args []interface{}
	var queryText, countText string

	productTypeId := searchItem.QueryList.ProductTypeId
	agencyId := searchItem.QueryList.AgencyId
	providerId := searchItem.QueryList.ProviderId
	profileId := searchItem.QueryList.ProfileId
	affiliateProfileId := searchItem.QueryList.AffiliateProfileId
	status := searchItem.QueryList.Status
	paymentType := searchItem.QueryList.PaymentType
	reportType := searchItem.QueryList.ReportType

	if reportType == "" {
		reportType = SalesReportType_ByBookingDate
	}

	stayedOnly := searchItem.QueryList.StayedOnly
	groupBy := searchItem.QueryList.GroupBy

	if reportType == SalesReportType_ByBookingDate {

		dateFrom := utils.ConvertLocalToUTC(profileIdForUTC, searchItem.QueryList.DateFrom)
		dateTo := utils.ConvertLocalToUTC(profileIdForUTC, searchItem.QueryList.DateTo)

		if status == 109 {
			query.WriteString("(bookings.created_at is not null and (bookings.created_at < ? and bookings.created_at >= ?))")
		} else {
			query.WriteString("(bookings.paid_at is not null and (bookings.paid_at < ? and bookings.paid_at >= ?))")
		}

		args = append(args, dateTo)
		args = append(args, dateFrom)

	} else if reportType == SalesReportType_ByCheckInDate {

		dateFrom := searchItem.QueryList.DateFrom
		dateTo := searchItem.QueryList.DateTo

		query.WriteString("(bookings.check_in >= ? and bookings.check_in < ?)")

		args = append(args, dateFrom)
		args = append(args, dateTo)

	} else {

		return salesReports, 0, nil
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
		countText = fmt.Sprintf("%s %s %s %s", SQL_STR_FOR_COUNT, SQL_GET_SALES_REPORT_BY_PROVIDER, query.String(), SQL_GROUPBY_FOR_PROVIDER)
	} else {
		queryText = fmt.Sprintf("%s %s %s %s", SQL_STR_FOR_AGENCY, SQL_GET_SALES_REPORT_BY_AGENCY, query.String(), SQL_GROUPBY_FOR_AGENCY)
		countText = fmt.Sprintf("%s %s %s %s", SQL_STR_FOR_COUNT, SQL_GET_SALES_REPORT_BY_AGENCY, query.String(), SQL_GROUPBY_FOR_AGENCY)
	}

	db.Raw(countText, args...).Find(&count)

	db.Order("bookings.booking_total_revenue desc").Raw(queryText, args...).Find(&salesReports)

	return salesReports, count.Counter, err
}

func (m *SalesReportRepository) FindHotelPeriodCounts(searchItem *HotelSalesReportSearch) ([]*GetHotelList, error) {
	db := m.GetConnection()
	paymentTypeStr := ""
	salesReports := []*GetHotelList{}
	var err error

	var query bytes.Buffer
	var args []interface{}
	var queryText string

	productTypeId := searchItem.QueryList.ProductTypeId
	agencyId := searchItem.QueryList.AgencyId
	providerId := searchItem.QueryList.ProviderId
	profileId := searchItem.QueryList.ProfileId
	affiliateProfileId := searchItem.QueryList.AffiliateProfileId
	//status := searchItem.QueryList.Status
	paymentType := searchItem.QueryList.PaymentType

	dateRateType := searchItem.QueryList.DateRateType

	dateFrom := utils.ConvertLocalToUTC(profileIdForUTC, searchItem.QueryList.DateFrom)
	dateTo := utils.ConvertLocalToUTC(profileIdForUTC, searchItem.QueryList.DateTo)

	stayedOnly := searchItem.QueryList.StayedOnly

	reportType := searchItem.QueryList.ReportType
	query.WriteString(" and bookings.status = 5")
	if reportType != 2 {
		query.WriteString(" and (bookings.paid_at is not null and (bookings.paid_at < ? and bookings.paid_at >= ?))")
	} else {
		query.WriteString(" and (bookings.check_in is not null and (bookings.check_in < ? and bookings.check_in >= ?))")
	}

	args = append(args, dateTo)
	args = append(args, dateFrom)

	hotelNameFilter := searchItem.QueryList.HotelNameFilter
	if hotelNameFilter != "" {
		query.WriteString(` and upper(activepropertylist."Name") like ?`)
		args = append(args, "%"+strings.ToUpper(hotelNameFilter)+"%")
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
	// if status > 0 {
	// 	if status == BookingStatusConfirmedAndPending {
	// 		query.WriteString(" and ")
	// 		query.WriteString("bookings.status = ? or bookings.status = 5")
	// 		args = append(args, BookingStatusPending)
	// 	} else {
	// 		query.WriteString(" and ")
	// 		query.WriteString("bookings.status = ?")
	// 		args = append(args, status)
	// 	}
	// } else {
	// 	query.WriteString(" and ")
	// 	query.WriteString("bookings.status = 5")
	// }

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

	var before2Query string

	if dateRateType == 1 {
		before2Query = SQL_STR_FOR_HOTEL_PERIOD_COUNT_BEFORE2_MONTH1
	} else if dateRateType == 2 {
		before2Query = SQL_STR_FOR_HOTEL_PERIOD_COUNT_BEFORE2_DAY1
	}
	if reportType == 2 {
		if dateRateType == 1 {
			before2Query = SQL_STR_FOR_HOTEL_PERIOD_COUNT_BEFORE2_MONTH2
		} else if dateRateType == 2 {
			before2Query = SQL_STR_FOR_HOTEL_PERIOD_COUNT_BEFORE2_DAY2
		}
	}
	queryText = fmt.Sprintf("%s %s %s %s %s", SQL_STR_FOR_HOTEL_PERIOD_COUNT_BEFORE1, before2Query, query.String(), SQL_STR_FOR_HOTEL_PERIOD_COUNT_AFTER1, SQL_STR_FOR_HOTEL_PERIOD_COUNT_AFTER2)

	db.Raw(queryText, args...).Find(&salesReports)

	return salesReports, err
}

func (m *SalesReportRepository) GetMinMaxDate(searchItem *HotelSalesReportSearch) (*MinMaxDate, error) {
	db := m.GetConnection()
	paymentTypeStr := ""
	minmax := &MinMaxDate{}
	var err error
	var query bytes.Buffer
	var args []interface{}
	var queryText string

	productTypeId := searchItem.QueryList.ProductTypeId
	agencyId := searchItem.QueryList.AgencyId
	providerId := searchItem.QueryList.ProviderId
	profileId := searchItem.QueryList.ProfileId
	affiliateProfileId := searchItem.QueryList.AffiliateProfileId
	//status := searchItem.QueryList.Status
	paymentType := searchItem.QueryList.PaymentType

	dateRateType := searchItem.QueryList.DateRateType

	dateFrom := utils.ConvertLocalToUTC(profileIdForUTC, searchItem.QueryList.DateFrom)
	dateTo := utils.ConvertLocalToUTC(profileIdForUTC, searchItem.QueryList.DateTo)

	stayedOnly := searchItem.QueryList.StayedOnly

	reportType := searchItem.QueryList.ReportType
	query.WriteString(" and bookings.status = 5")
	if reportType != 2 {
		query.WriteString(" and (bookings.paid_at is not null and (bookings.paid_at < ? and bookings.paid_at >= ?))")
	} else {
		query.WriteString(" and (bookings.check_in is not null and (bookings.check_in < ? and bookings.check_in >= ?))")
	}

	args = append(args, dateTo)
	args = append(args, dateFrom)
	hotelNameFilter := searchItem.QueryList.HotelNameFilter
	if hotelNameFilter != "" {
		query.WriteString(` and upper(activepropertylist."Name") like ?`)
		args = append(args, "%"+strings.ToUpper(hotelNameFilter)+"%")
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
	// if status > 0 {
	// 	if status == BookingStatusConfirmedAndPending {
	// 		query.WriteString(" and ")
	// 		query.WriteString("bookings.status = ? or bookings.status = 5")
	// 		args = append(args, BookingStatusPending)
	// 	} else {
	// 		query.WriteString(" and ")
	// 		query.WriteString("bookings.status = ?")
	// 		args = append(args, status)
	// 	}
	// } else {
	// 	query.WriteString(" and ")
	// 	query.WriteString("bookings.status = 5")
	// }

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

	var maxDateQuery string
	if dateRateType == 1 {
		maxDateQuery = SQL_STR_FOR_GET_MIN_MAX_MONTH1
	} else if dateRateType == 2 {
		maxDateQuery = SQL_STR_FOR_GET_MIN_MAX_DAY1
	}

	if reportType == 2 {
		if dateRateType == 1 {
			maxDateQuery = SQL_STR_FOR_GET_MIN_MAX_MONTH2
		} else if dateRateType == 2 {
			maxDateQuery = SQL_STR_FOR_GET_MIN_MAX_DAY2
		}
	}
	queryText = fmt.Sprintf("%s %s", maxDateQuery, query.String())

	db.Raw(queryText, args...).First(&minmax)

	return minmax, err
}

func (m *SalesReportRepository) GetBookingsPerHotelList(searchItem *HotelSalesReportSearch) ([]*BookingsPerHotel, error) {
	db := m.GetConnection()
	paymentTypeStr := ""
	var salesReports []*BookingsPerHotel
	var err error
	var query bytes.Buffer
	var args []interface{}
	var queryText string

	productTypeId := searchItem.QueryList.ProductTypeId
	agencyId := searchItem.QueryList.AgencyId
	providerId := searchItem.QueryList.ProviderId
	profileId := searchItem.QueryList.ProfileId
	affiliateProfileId := searchItem.QueryList.AffiliateProfileId
	//status := searchItem.QueryList.Status
	paymentType := searchItem.QueryList.PaymentType
	dateRateType := searchItem.QueryList.DateRateType
	fmt.Println("dateRateType:", dateRateType)
	dateFrom := utils.ConvertLocalToUTC(profileIdForUTC, searchItem.QueryList.DateFrom)
	dateTo := utils.ConvertLocalToUTC(profileIdForUTC, searchItem.QueryList.DateTo)

	stayedOnly := searchItem.QueryList.StayedOnly
	reportType := searchItem.QueryList.ReportType
	query.WriteString(" and bookings.status = 5")
	if reportType != 2 {
		query.WriteString(" and (bookings.paid_at is not null and (bookings.paid_at < ? and bookings.paid_at >= ?))")
	} else {
		query.WriteString(" and (bookings.check_in is not null and (bookings.check_in < ? and bookings.check_in >= ?))")
	}

	args = append(args, dateTo)
	args = append(args, dateFrom)

	if productTypeId > 0 {
		query.WriteString(" and ")
		query.WriteString("bookings.product_type_id = ?")
		args = append(args, productTypeId)
	}

	hotelNameFilter := searchItem.QueryList.HotelNameFilter
	if hotelNameFilter != "" {
		query.WriteString(` and upper(activepropertylist."Name") like ?`)
		args = append(args, "%"+strings.ToUpper(hotelNameFilter)+"%")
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
	// if status > 0 {
	// 	if status == BookingStatusConfirmedAndPending {
	// 		query.WriteString(" and ")
	// 		query.WriteString("bookings.status = ? or bookings.status = 5")
	// 		args = append(args, BookingStatusPending)
	// 	} else {
	// 		query.WriteString(" and ")
	// 		query.WriteString("bookings.status = ?")
	// 		args = append(args, status)
	// 	}
	// } else {
	// 	query.WriteString(" and ")
	// 	query.WriteString("bookings.status = 5")
	// }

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

	queryText = fmt.Sprintf("%s %s %s", SQL_STR_FOR_BOOKINGS_HOTEL_LIST_BEFORE, query.String(), SQL_STR_FOR_BOOKINGS_HOTEL_LIST_AFTER)

	db.Raw(queryText, args...).Find(&salesReports)

	return salesReports, err
}

// month bookings
func (m *SalesReportRepository) GetConfirmAUMonthBookings() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_AU_MONTH_BOOKINGS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredAUMonthBookings() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_AU_MONTH_BOOKINGS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldAUMonthBookings() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_AU_MONTH_BOOKINGS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetConfirmUSMonthBookings() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_US_MONTH_BOOKINGS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredUSMonthBookings() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_US_MONTH_BOOKINGS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldUSMonthBookings() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_US_MONTH_BOOKINGS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetConfirmNZMonthBookings() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_NZ_MONTH_BOOKINGS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredNZMonthBookings() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_NZ_MONTH_BOOKINGS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldNZMonthBookings() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_NZ_MONTH_BOOKINGS).Count(&count)
	return count
}

// month transfers
func (m *SalesReportRepository) GetConfirmAUMonthTransfers() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_AU_MONTH_TRANSFERS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredAUMonthTransfers() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_AU_MONTH_TRANSFERS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldAUMonthTransfers() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_AU_MONTH_TRANSFERS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetConfirmUSMonthTransfers() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_US_MONTH_TRANSFERS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredUSMonthTransfers() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_US_MONTH_TRANSFERS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldUSMonthTransfers() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_US_MONTH_TRANSFERS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetConfirmNZMonthTransfers() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_NZ_MONTH_TRANSFERS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredNZMonthTransfers() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_NZ_MONTH_TRANSFERS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldNZMonthTransfers() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_NZ_MONTH_TRANSFERS).Count(&count)
	return count
}

// month attractions
func (m *SalesReportRepository) GetConfirmAUMonthAttractions() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_AU_MONTH_ATTRACTIONS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredAUMonthAttractions() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_AU_MONTH_ATTRACTIONS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldAUMonthAttractions() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_AU_MONTH_ATTRACTIONS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetConfirmUSMonthAttractions() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_US_MONTH_ATTRACTIONS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredUSMonthAttractions() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_US_MONTH_ATTRACTIONS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldUSMonthAttractions() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_US_MONTH_ATTRACTIONS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetConfirmNZMonthAttractions() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_NZ_MONTH_ATTRACTIONS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredNZMonthAttractions() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_NZ_MONTH_ATTRACTIONS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldNZMonthAttractions() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_NZ_MONTH_ATTRACTIONS).Count(&count)
	return count
}

// month carrentals
func (m *SalesReportRepository) GetConfirmAUMonthCarRentals() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_AU_MONTH_CARRENTALS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredAUMonthCarRentals() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_AU_MONTH_CARRENTALS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldAUMonthCarRentals() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_AU_MONTH_CARRENTALS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetConfirmUSMonthCarRentals() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_US_MONTH_CARRENTALS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredUSMonthCarRentals() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_US_MONTH_CARRENTALS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldUSMonthCarRentals() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_US_MONTH_CARRENTALS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetConfirmNZMonthCarRentals() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_NZ_MONTH_CARRENTALS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredNZMonthCarRentals() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_NZ_MONTH_CARRENTALS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldNZMonthCarRentals() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_NZ_MONTH_CARRENTALS).Count(&count)
	return count
}

// month multitour
func (m *SalesReportRepository) GetConfirmAUMonthMultiTour() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_AU_MONTH_MULTITOUR).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredAUMonthMultiTour() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_AU_MONTH_MULTITOUR).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldAUMonthMultiTour() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_AU_MONTH_MULTITOUR).Count(&count)
	return count
}

func (m *SalesReportRepository) GetConfirmUSMonthMultiTour() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_US_MONTH_MULTITOUR).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredUSMonthMutliTour() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_US_MONTH_MULTITOUR).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldUSMonthMultiTour() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_US_MONTH_MULTITOUR).Count(&count)
	return count
}

func (m *SalesReportRepository) GetConfirmNZMonthMultiTour() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_NZ_MONTH_MULTITOUR).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredNZMonthMultiTour() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_NZ_MONTH_MULTITOUR).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldNZMonthMultiTour() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_NZ_MONTH_MULTITOUR).Count(&count)
	return count
}

// today bookings
func (m *SalesReportRepository) GetCountUnpaidBookingsByProductProfileStatusTodayAEST(status int, profile int, productType int) int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_UNPAID_BOOKINGS_TODAY_BY_PRODUCT_PROFILE_STATUS, status, profile, productType).Count(&count)
	return count
}

func (m *SalesReportRepository) GetCountConfirmedBookingsByProductProfileStatusTodayAEST(status int, profile int, productType int) int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_BOOKINGS_TODAY_BY_PRODUCT_PROFILE_STATUS, status, profile, productType).Count(&count)
	return count
}

func (m *SalesReportRepository) GetConfirmAUTodayBookings() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_AU_TODAY_BOOKINGS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredAUTodayBookings() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_AU_TODAY_BOOKINGS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldAUTodayBookings() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_AU_TODAY_BOOKINGS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetConfirmUSTodayBookings() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_US_TODAY_BOOKINGS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredUSTodayBookings() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_US_TODAY_BOOKINGS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldUSTodayBookings() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_US_TODAY_BOOKINGS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetConfirmNZTodayBookings() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_NZ_TODAY_BOOKINGS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredNZTodayBookings() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_NZ_TODAY_BOOKINGS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldNZTodayBookings() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_NZ_TODAY_BOOKINGS).Count(&count)
	return count
}

// today transfers
func (m *SalesReportRepository) GetConfirmAUTodayTransfers() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_AU_TODAY_TRANSFERS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredAUTodayTransfers() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_AU_TODAY_TRANSFERS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldAUTodayTransfers() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_AU_TODAY_TRANSFERS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetConfirmUSTodayTransfers() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_US_TODAY_TRANSFERS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredUSTodayTransfers() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_US_TODAY_TRANSFERS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldUSTodayTransfers() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_US_TODAY_TRANSFERS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetConfirmNZTodayTransfers() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_NZ_TODAY_TRANSFERS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredNZTodayTransfers() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_NZ_TODAY_TRANSFERS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldNZTodayTransfers() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_NZ_TODAY_TRANSFERS).Count(&count)
	return count
}

// today attractions
func (m *SalesReportRepository) GetConfirmAUTodayAttractions() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_AU_TODAY_ATTRACTIONS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredAUTodayAttractions() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_AU_TODAY_ATTRACTIONS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldAUTodayAttractions() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_AU_TODAY_ATTRACTIONS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetConfirmUSTodayAttractions() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_US_TODAY_ATTRACTIONS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredUSTodayAttractions() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_US_TODAY_ATTRACTIONS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldUSTodayAttractions() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_US_TODAY_ATTRACTIONS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetConfirmNZTodayAttractions() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_NZ_TODAY_ATTRACTIONS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredNZTodayAttractions() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_NZ_TODAY_ATTRACTIONS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldNZTodayAttractions() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_NZ_TODAY_ATTRACTIONS).Count(&count)
	return count
}

// today carrentals
func (m *SalesReportRepository) GetConfirmAUTodayCarRentals() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_AU_TODAY_CARRENTALS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredAUTodayCarRentals() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_AU_TODAY_CARRENTALS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldAUTodayCarRentals() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_AU_TODAY_CARRENTALS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetConfirmUSTodayCarRentals() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_US_TODAY_CARRENTALS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredUSTodayCarRentals() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_US_TODAY_CARRENTALS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldUSTodayCarRentals() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_US_TODAY_CARRENTALS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetConfirmNZTodayCarRentals() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_NZ_TODAY_CARRENTALS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredNZTodayCarRentals() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_NZ_TODAY_CARRENTALS).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldNZTodayCarRentals() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_NZ_TODAY_CARRENTALS).Count(&count)
	return count
}

// today multitour
func (m *SalesReportRepository) GetConfirmAUTodayMultiTour() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_AU_TODAY_MULTITOUR).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredAUTodayMultiTour() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_AU_TODAY_MULTIOUR).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldAUTodayMultiTour() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_AU_TODAY_MULTITOUR).Count(&count)
	return count
}

func (m *SalesReportRepository) GetConfirmUSTodayMultiTour() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_US_TODAY_MULTITOUR).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredUSTodayMultiTour() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_US_TODAY_MULTITOUR).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldUSTodayMultiTour() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_US_TODAY_MULTITOUR).Count(&count)
	return count
}

func (m *SalesReportRepository) GetConfirmNZTodayMultiTour() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_CONFIRM_NZ_TODAY_MULTITOUR).Count(&count)
	return count
}

func (m *SalesReportRepository) GetDeferredNZTodayMultiTour() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_DEFERRED_NZ_TODAY_MULTITOUR).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldNZTodayMultiTour() int {
	count := 0
	db := m.GetConnection()
	db.Raw(SQL_HELD_NZ_TODAY_MULTITOUR).Count(&count)
	return count
}

func (m *SalesReportRepository) GetHeldAUTodayMultiDayTour() int {
	return m.GetCountUnpaidBookingsByProductProfileStatusTodayAEST(BookingStatusHeld, repository.ProfileIdAU, repository.ProductTypeIdMultiTour)
}

func (m *SalesReportRepository) GetDeferredAUTodayMultiDayTour() int {
	return m.GetCountUnpaidBookingsByProductProfileStatusTodayAEST(BookingStatusDeferredConfirmed, repository.ProfileIdAU, repository.ProductTypeIdMultiTour)
}

func (m *SalesReportRepository) GetConfirmedAUTodayMultiDayTour() int {
	return m.GetCountConfirmedBookingsByProductProfileStatusTodayAEST(BookingStatusConfirmed, repository.ProfileIdAU, repository.ProductTypeIdMultiTour)
}

func (m *SalesReportRepository) GetHeldUSTodayMultiDayTour() int {
	return m.GetCountUnpaidBookingsByProductProfileStatusTodayAEST(BookingStatusHeld, repository.ProfileIdUS, repository.ProductTypeIdMultiTour)
}

func (m *SalesReportRepository) GetDeferredUSTodayMultiDayTour() int {
	return m.GetCountUnpaidBookingsByProductProfileStatusTodayAEST(BookingStatusDeferredConfirmed, repository.ProfileIdUS, repository.ProductTypeIdMultiTour)
}

func (m *SalesReportRepository) GetConfirmedUSTodayMultiDayTour() int {
	return m.GetCountConfirmedBookingsByProductProfileStatusTodayAEST(BookingStatusConfirmed, repository.ProfileIdUS, repository.ProductTypeIdMultiTour)
}

func (m *SalesReportRepository) GetHeldNZTodayMultiDayTour() int {
	return m.GetCountUnpaidBookingsByProductProfileStatusTodayAEST(BookingStatusHeld, repository.ProfileIdNZ, repository.ProductTypeIdMultiTour)
}

func (m *SalesReportRepository) GetDeferredNZTodayMultiDayTour() int {
	return m.GetCountUnpaidBookingsByProductProfileStatusTodayAEST(BookingStatusDeferredConfirmed, repository.ProfileIdNZ, repository.ProductTypeIdMultiTour)
}

func (m *SalesReportRepository) GetConfirmedNZTodayMultiDayTour() int {
	return m.GetCountConfirmedBookingsByProductProfileStatusTodayAEST(BookingStatusConfirmed, repository.ProfileIdNZ, repository.ProductTypeIdMultiTour)
}
