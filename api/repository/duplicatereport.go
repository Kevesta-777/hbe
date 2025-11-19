package repository

import (
	"fmt"

	. "roomres/api/model"

	"github.com/jinzhu/gorm"
)

var SQL_COUNT_STR string = `select count(*) as counter`
var SQL_LIST_STR string = `select bookings.*, dupbookings.order_id, agencies.name as agencyname, 
users.username as username, activepropertylist."Name" as hotelname, 
providers.name as providername`

var SQL_GET_DUPLICATE_REPORT string = `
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
var SQL_GET_DUPLICATE_REPORT_PAST string = `
from (select bookings.* from 
	(select agency_id, customer_name, room_type, check_in, check_out, min(created_at) created_at,
		count(agency_id) as num_duplicates, ROW_NUMBER () OVER (ORDER BY min(created_at)) as order_id
	from (select * from bookings where (status = 5 or status = 104 or status = 109) and product_type_id = 1) bookings
	group by agency_id, customer_name, room_type, check_in, check_out
	having (count(agency_id) > 1 and count(customer_name) > 1 and count(room_type) > 1 
			and count(check_in) > 1 and count(check_out) > 1) and check_in < now()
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

type DuplicateReportRepository struct {
	BaseRepository
}

func NewDuplicateReportRepository(db *gorm.DB) *DuplicateReportRepository {
	rep := &DuplicateReportRepository{}
	rep.Db = db
	return rep
}

func (m *DuplicateReportRepository) FindDuplicateReports(searchItem *DuplicateReportSearch) ([]*DuplicateReport, int, error) {
	db := m.GetConnection()

	var duplicateReports []*DuplicateReport
	var err error
	var count SingleCounter

	var queryText, countText string

	// offset := searchItem.Offset
	limit := searchItem.Limit
	field := searchItem.Field

	if field == "past" {
		countText = fmt.Sprintf("%s %s", SQL_COUNT_STR, SQL_GET_DUPLICATE_REPORT_PAST)
	} else {
		countText = fmt.Sprintf("%s %s", SQL_COUNT_STR, SQL_GET_DUPLICATE_REPORT)
	}

	if field == "past" {
		queryText = fmt.Sprintf("%s %s", SQL_LIST_STR, SQL_GET_DUPLICATE_REPORT_PAST)
	} else {
		queryText = fmt.Sprintf("%s %s", SQL_LIST_STR, SQL_GET_DUPLICATE_REPORT)
	}

	db.Raw(countText).Find(&count)

	db.Order("dupbookings.order_id, bookings.created_at").Limit(limit).Raw(queryText).Find(&duplicateReports)

	return duplicateReports, count.Counter, err
}
