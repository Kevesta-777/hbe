package repository

import (
	"bytes"
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"roomres/repository"
	"roomres/utils"
	"strconv"
	"strings"

	. "roomres/api/model"

	"github.com/jinzhu/gorm"
)

var SQL_STR_FOR_BOOKING_NULLPAIDDATE string = "(bookings.paid_at is null and bookings.status in(5,14))"
var SQL_STR_FOR_BOOKING_DEFERRED_CONFIRMED string = "(bookings.status = 109)"
var SQL_STR_FOR_BOOKING_DEFERRED_HELD string = "(bookings.status = 109 or bookings.status = 104)"
var SQL_STR_FOR_HELD_BOOKING string = "(bookings.status = 104 and itinerary.status = 5)"
var SQL_STR_FOR_FAILED_TO_CANCLE string = "(bookings.status = 104 and itinerary.status <> 5)"
var SQL_STR_FOR_MATCH_SUPPLIER_BOOKING string = `select bookings.*, providers.name as providername
from bookings, providers
where bookings.provider_id = providers.id
and bookings.id not in (select booking_id from supplierbookings)
`
var SQL_STR_FOR_MATCH_SUPPLIER_COUNTER string = `select count(*) as counter
from bookings, providers
where bookings.provider_id = providers.id
and bookings.id not in (select booking_id from supplierbookings)
`

const (
	SQL_STR_FOR_BOOKING_LIST_FRAUD_SCORE1 = `
case 
	when extract(day from (COALESCE(bookings.paid_at, bookings.created_at) -  COALESCE(users.activated, users.created_at))) <= 10 then 3
	else 0
end`

	SQL_STR_FOR_BOOKING_LIST_FRAUD_SCORE2 = `
case 
	when extract(day from (bookings.check_in - bookings.created_at)) <= 10 then 2
	else 0
end`

	SQL_STR_FOR_BOOKING_LIST_FRAUD_SCORE3 = `
case 
	when activepropertylist."Country" != profile.name then 1
	else 0
end`

	SQL_STR_FOR_BOOKING_LIST_FRAUD_SCORE4 = `
case 
	when bookings.total >= 900 then 1
	else 0
end`
)

const SQL_STR_FOR_BOOKING_LIST_DRAFT string = `
select bookings.*, users.username as username, users.firstname as user_firstname, users.lastname as user_lastname, COALESCE(users.activated, users.created_at) as agent_activation_date, users.total_number_of_bookings as users_total_number_of_bookings,
	<<FRAUD_SCORE1>> as score1,
	<<FRAUD_SCORE2>> as score2,
	<<FRAUD_SCORE3>> as score3,
	<<FRAUD_SCORE4>> as score4,
	activepropertylist."Name" as hotelname, activepropertylist."Address1" as address1,activepropertylist."Address2" as address2,activepropertylist."City" as city,activepropertylist."Country" as country, itinerary.hold_at as hold_at, itinerary.code as itinerary_code, 
	itinerary.status as itinerary_status, itinerary.cancellation_deadline as itinerary_cancellation_deadline, profile.name as profilename, agencies.name as agencyname, providers.name as providername ,affiliate_profile.name as affilateprofile,
	case when (bookings.details::json->'rooms')::text = 'null' then ''
		when json_array_length(bookings.details::json->'rooms') = 0 then ''
	else (select trim((value::json->'boardType')::text, '"') from json_array_elements(bookings.details::json->'rooms') JsonString limit 1 ) 
	end as board_type
from bookings
	left join users on users.id = bookings.user_id 
	left join activepropertylist on activepropertylist."EANHotelID" = bookings.hotel_id
	left join itinerary on itinerary.id = bookings.itinerary_id
	left join profile on profile.id = bookings.profile_id
	left join affiliate_profile on affiliate_profile.id = bookings.affiliate_profile_id
	left join agencies on agencies.id = bookings.agency_id left join providers on providers.id = bookings.provider_id
where 
`

var SQL_STR_FOR_BOOKING_LIST = utils.MultiReplaceAll(
	SQL_STR_FOR_BOOKING_LIST_DRAFT,
	[]string{"<<FRAUD_SCORE1>>", "<<FRAUD_SCORE2>>", "<<FRAUD_SCORE3>>", "<<FRAUD_SCORE4>>"},
	[]string{SQL_STR_FOR_BOOKING_LIST_FRAUD_SCORE1, SQL_STR_FOR_BOOKING_LIST_FRAUD_SCORE2, SQL_STR_FOR_BOOKING_LIST_FRAUD_SCORE3, SQL_STR_FOR_BOOKING_LIST_FRAUD_SCORE4},
)

var SQL_STR_FOR_BOOKING_LIST_COUNT string = `
select count(*) as counter
from bookings
	left join users on users.id = bookings.user_id 
	left join activepropertylist on activepropertylist."EANHotelID" = bookings.hotel_id
	left join itinerary on itinerary.id = bookings.itinerary_id
	left join profile on profile.id = bookings.profile_id
	left join affiliate_profile on affiliate_profile.id = bookings.affiliate_profile_id
	left join agencies on agencies.id = bookings.agency_id left join providers on providers.id = bookings.provider_id
where 
`

type BookingRepository struct {
	BaseRepository
}

func NewBookingRepository(db *gorm.DB) *BookingRepository {
	rep := &BookingRepository{}
	rep.Db = db
	return rep
}

func (m *BookingRepository) FindBookings(searchItem *BookingSearch) (bookings []*Booking, count int, err error) {
	db := m.GetConnection()
	newBooking := []*Booking{}

	query := searchItem.Query
	offset := searchItem.Offset
	limit := searchItem.Limit

	res := db.Model(&Booking{})
	res = res.Select(`bookings.*, users.username as username, activepropertylist."Name" as hotelname, itinerary.hold_at as hold_at, itinerary.code as itinerary_code, ` +
		`itinerary.status as itinerary_status, itinerary.cancellation_deadline as itinerary_cancellation_deadline, agencies.name as agencyname, providers.name as providername`).
		Joins(`left join users on users.id = bookings.user_id left join activepropertylist on activepropertylist."EANHotelID" = bookings.hotel_id ` +
			`left join itinerary on itinerary.id = bookings.itinerary_id ` +
			`left join agencies on agencies.id = bookings.agency_id left join providers on providers.id = bookings.provider_id`)

	whereStr := ""
	var args []interface{}

	queryInt, err := strconv.ParseInt(query, 10, 34)
	if err == nil {
		whereStr = ("bookings.product_type_id = 1 and (bookings.id = ? or bookings.booking_ref = ? or bookings.booking_group_code = ?)")
		args = append(args, queryInt)
		args = append(args, query)
		args = append(args, query)
	} else {
		if query != "" {
			whereStr = ("bookings.product_type_id = 1 and (bookings.booking_ref = ? or bookings.booking_group_code = ?)")
			args = append(args, query)
			args = append(args, query)
		} else {
			whereStr = ("bookings.product_type_id = 1")
		}
	}

	err = res.Where(whereStr, args...).Count(&count).Error
	if err == nil {
		if count > 0 {
			err = res.Order("bookings.id DESC").Limit(limit).Offset(offset).Where(whereStr, args...).Find(&bookings).Error
		} else {
			args = []interface{}{}
			whereStr = ("bookings.product_type_id = 1 and (bookings.customer_name = ? or bookings.email = ?)")
			args = append(args, query)
			args = append(args, query)
			err = res.Where(whereStr, args...).Count(&count).Error
			if err == nil {
				if count > 0 {
					err = res.Order("bookings.id DESC").Limit(limit).Offset(offset).Where(whereStr, args...).Find(&bookings).Error
				} else {
					args = []interface{}{}
					whereStr = ("bookings.product_type_id = 1 and to_tsvector('english', bookings.id || ' ' ||  bookings.booking_group_code || ' ' || bookings.booking_ref || ' ' || bookings.customer_name || ' ' || bookings.email) @@ to_tsquery('english', ?)")
					err = res.Where(whereStr, query).Count(&count).Error
					if count > 0 && err == nil {
						err = res.Order("bookings.id DESC").Limit(limit).Offset(offset).Where(whereStr, query).Find(&bookings).Error
					}
				}
			}
		}
	}

	for _, booking := range bookings {
		booking.HoldAt = utils.GetLocalCompanyTime(booking.HoldAt)
		booking.PaidAt = utils.GetLocalCompanyTime(booking.PaidAt)
		booking.CancelledAt = utils.GetLocalCompanyTime(booking.CancelledAt)
		booking.CancelRequestedAt = utils.GetLocalCompanyTime(booking.CancelRequestedAt)
		booking.CreatedAt = utils.GetLocalCompanyTime(booking.CreatedAt)
		booking.UpdatedAt = utils.GetLocalCompanyTime(booking.UpdatedAt)
		booking.CheckInText = booking.CheckIn.Format("2006-01-02")
		booking.CheckOutText = booking.CheckOut.Format("2006-01-02")
		json.Unmarshal(booking.Details, &booking.DetailInfo)
		booking.Details = nil
		newBooking = append(newBooking, booking)
	}
	return newBooking, count, err
}

func (m *BookingRepository) Find(id int) (booking *Booking, err error) {
	db := m.GetConnection()
	res := db.Model(&Booking{})
	res = res.Select(`bookings.*, users.username as username, activepropertylist."Name" as hotelname, itinerary.hold_at as hold_at, itinerary.requested_payment_method as requested_payment_method, itinerary.pay_by_date as itinerary_pay_by_date, itinerary.code as itinerary_code, af.name as affilateprofile, ` +
		`itinerary.status as itinerary_status, itinerary.cancellation_deadline as itinerary_cancellation_deadline, agencies.name as agencyname, providers.name as providername, p.name as profile, ` +
		`supplierbookings.check_in as supplier_checkin, supplierbookings.check_out as supplier_checkout, supplierbookings.total as supplier_total, ` +
		`supplierbookings.free_cancellation as supplier_freeCancellation, supplierbookings.cancel_policies as supplier_cancelPolicies, ` +
		`(select SUM(supplierstatementbooking.amount_paid) from supplierstatementbooking where supplierstatementbooking.booking_id = bookings.id) as aggregated_statement_total, ` +
		`case when (bookings.details::json->'rooms')::text = 'null' then ''
			when json_array_length(bookings.details::json->'rooms') = 0 then ''
		else (select trim((value::json->'boardType')::text, '"') from json_array_elements(bookings.details::json->'rooms') JsonString limit 1 ) 
		end as board_type, ` +
		`(select COUNT(supplierstatementbooking.id) from supplierstatementbooking where supplierstatementbooking.booking_id = bookings.id) as aggregated_statement_count`).
		Joins(`left join users on users.id = bookings.user_id left join activepropertylist on activepropertylist."EANHotelID" = bookings.hotel_id ` +
			`left join itinerary on itinerary.id = bookings.itinerary_id left join agencies on agencies.id = bookings.agency_id ` +
			`left join profile p on p.id = bookings.profile_id ` +
			`left join affiliate_profile af on af.id = bookings.affiliate_profile_id ` +
			`left join providers on providers.id = bookings.provider_id left join supplierbookings on supplierbookings.booking_id = bookings.id`)

	b := &Booking{}
	err = res.First(b, id).Error
	b.HoldAt = utils.GetLocalCompanyTime(b.HoldAt)
	b.HcnSentAt = utils.GetLocalCompanyTime(b.HcnSentAt)
	b.PaidAt = utils.GetLocalCompanyTime(b.PaidAt)
	b.CancelledAt = utils.GetLocalCompanyTime(b.CancelledAt)
	b.CancelRequestedAt = utils.GetLocalCompanyTime(b.CancelRequestedAt)
	b.CreatedAt = utils.GetLocalCompanyTime(b.CreatedAt)
	b.UpdatedAt = utils.GetLocalCompanyTime(b.UpdatedAt)
	b.CheckInText = b.CheckIn.Format("2006-01-02")
	b.CheckOutText = b.CheckOut.Format("2006-01-02")
	if len(b.RequestedPaymentMethod) > 0 && b.PayByDate.Valid {
		b.PayByDateText = b.PayByDate.Time.Format(utils.LayoutDD_Month_YYYY)
	}

	json.Unmarshal(b.Details, &b.DetailInfo)
	b.Details = nil
	return b, err
}

func (m *BookingRepository) FindBookingsAll(searchItem *BookingAllSearch) (bookings []*Booking, cnt int, err error) {
	db := m.GetConnection()
	newBooking := []*Booking{}
	var queryText, countText string
	var count SingleCounter
	paymentTypeStr := ""
	query := &bytes.Buffer{}

	queryStr := searchItem.Query
	offset := searchItem.Offset
	limit := searchItem.Limit

	productTypeId := searchItem.FilterList.ProductTypeId
	agencyId := searchItem.FilterList.AgencyId
	providerId := searchItem.FilterList.ProviderId
	profileId := searchItem.FilterList.ProfileId
	affiliateProfileId := searchItem.FilterList.AffiliateProfileId
	status := searchItem.FilterList.Status
	paymentType := searchItem.FilterList.PaymentType
	hotelNameFilter := searchItem.FilterList.HotelNameFilter

	dateFrom := utils.ConvertLocalToUTC(profileIdForUTC, searchItem.FilterList.DateFrom)
	dateTo := utils.ConvertLocalToUTC(profileIdForUTC, searchItem.FilterList.DateTo)

	stayedOnly := searchItem.FilterList.StayedOnly
	// groupBy := searchItem.FilterList.GroupBy
	whichDate := searchItem.FilterList.WhichDate
	fmt.Println("booking----->", productTypeId, agencyId, providerId, affiliateProfileId, status, paymentType, dateFrom, dateTo, stayedOnly, whichDate)

	var args []interface{}

	var fraudScoreFilter = false

	queryInt, err := strconv.ParseInt(queryStr, 10, 32)
	if err == nil {
		query.WriteString("(bookings.id = ? or bookings.booking_ref = ? or bookings.booking_group_code = ?)")
		args = append(args, queryInt)
		args = append(args, queryStr)
		args = append(args, queryStr)
	} else {
		if queryStr != "" {
			query.WriteString("(bookings.booking_ref = ? or bookings.booking_group_code = ? or bookings.customer_name ilike ?)")
			args = append(args, queryStr)
			args = append(args, queryStr)
			args = append(args, "%"+strings.ReplaceAll(utils.ReplaceRepeat(queryStr, "  ", " "), " ", "%")+"%")
		} else { // query == ""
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
			} else if whichDate == "fraudscore" {
				query.WriteString("extract(day from(now() - COALESCE(bookings.paid_at, itinerary.hold_at, bookings.created_at))) <= 7")
				query.WriteString(
					utils.MultiReplaceAll(
						" and ((<<FRAUD_SCORE1>>)+(<<FRAUD_SCORE2>>)+(<<FRAUD_SCORE3>>)+(<<FRAUD_SCORE4>>)) > 0",
						[]string{"<<FRAUD_SCORE1>>", "<<FRAUD_SCORE2>>", "<<FRAUD_SCORE3>>", "<<FRAUD_SCORE4>>"},
						[]string{SQL_STR_FOR_BOOKING_LIST_FRAUD_SCORE1, SQL_STR_FOR_BOOKING_LIST_FRAUD_SCORE2, SQL_STR_FOR_BOOKING_LIST_FRAUD_SCORE3, SQL_STR_FOR_BOOKING_LIST_FRAUD_SCORE4},
					))
				fraudScoreFilter = true
			} else {
				query.WriteString("1=1")
			}

			if productTypeId > 0 {
				query.WriteString(" and ")
				query.WriteString("bookings.product_type_id = ?")
				args = append(args, productTypeId)
			}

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

			if status != -1 {

				if status == BookingStatusConfirmedAndPending {
					query.WriteString(" and ")
					query.WriteString("bookings.status in (?)")
					args = append(args, BookingStatusConfirmedAndPending_ActualStatuses)
				} else if status == BookingStatusConfirmedAndCancelledWithCharges {
					query.WriteString(" and ")
					query.WriteString("bookings.status in (?)")
					args = append(args, BookingStatusConfirmedAndCancelledWithCharges_ActualStatuses)
				} else {
					query.WriteString(" and ")
					query.WriteString("bookings.status = ?")
					args = append(args, status)
				}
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

		}
	}

	queryText = fmt.Sprintf("select * from (%s %s) as t", SQL_STR_FOR_BOOKING_LIST, query.String())
	countText = fmt.Sprintf("%s %s", SQL_STR_FOR_BOOKING_LIST_COUNT, query.String())

	//fmt.Println(queryText)

	err = db.Raw(countText, args...).Find(&count).Error

	if err == nil {
		if count.Counter > 0 {

			sortBy := "id DESC"

			if fraudScoreFilter {
				sortBy = "(score1+score2+score3+score4) DESC"
			}

			err = db.Order(sortBy).Limit(limit).Offset(offset).Raw(queryText, args...).Find(&bookings).Error
		} else {
			if queryStr != "" {
				query = &bytes.Buffer{}
				args = []interface{}{}
				query.WriteString("(bookings.customer_name = ? or bookings.email = ?)")
				args = append(args, queryStr)
				args = append(args, queryStr)
				queryText = fmt.Sprintf("%s", query.String())

				err = db.Raw(queryText, args...).Count(&count).Error
				if err == nil {
					if count.Counter > 0 {
						err = db.Order("id DESC").Limit(limit).Offset(offset).Raw(queryText, args...).Find(&bookings).Error
					} else {
						query = &bytes.Buffer{}
						args = []interface{}{}
						query.WriteString("to_tsvector('english', bookings.id || ' ' ||  bookings.booking_group_code || ' ' || bookings.booking_ref || ' ' || bookings.customer_name || ' ' || bookings.email) @@ to_tsquery('english', ?)")
						queryText = fmt.Sprintf("%s", query.String())

						err = db.Raw(queryText, args...).Count(&count).Error
						if count.Counter > 0 && err == nil {
							err = db.Order("id DESC").Limit(limit).Offset(offset).Raw(queryText, args...).Find(&bookings).Error
						}
					}
				}
			} else {
				return nil, 0, nil
			}
		}
	}

	for _, booking := range bookings {

		booking.HoldAt = utils.GetLocalCompanyTime(booking.HoldAt)
		booking.PaidAt = utils.GetLocalCompanyTime(booking.PaidAt)
		booking.CancelledAt = utils.GetLocalCompanyTime(booking.CancelledAt)
		booking.CancelRequestedAt = utils.GetLocalCompanyTime(booking.CancelRequestedAt)
		booking.CreatedAt = utils.GetLocalCompanyTime(booking.CreatedAt)
		booking.UpdatedAt = utils.GetLocalCompanyTime(booking.UpdatedAt)
		booking.CheckInText = booking.CheckIn.Format("2006-01-02")
		booking.CheckOutText = booking.CheckOut.Format("2006-01-02")
		json.Unmarshal(booking.Details, &booking.DetailInfo)

		booking.Details = nil
		newBooking = append(newBooking, booking)
	}
	return newBooking, count.Counter, err
}

func (m *BookingRepository) FindHeldBookings(searchItem *BookingAllSearch) (bookings []*Booking, count int, err error) {
	db := m.GetConnection()
	newBooking := []*Booking{}

	query := searchItem.Query
	offset := searchItem.Offset
	limit := searchItem.Limit
	field := searchItem.Field

	res := db.Model(&Booking{})
	res = res.Select(`bookings.*, users.username as username, activepropertylist."Name" as hotelname, itinerary.hold_at as hold_at, itinerary.code as itinerary_code, ` +
		`itinerary.status as itinerary_status, itinerary.cancellation_deadline as itinerary_cancellation_deadline, agencies.name as agencyname, providers.name as providername`).
		Joins(`left join users on users.id = bookings.user_id left join activepropertylist on activepropertylist."EANHotelID" = bookings.hotel_id ` +
			`left join itinerary on itinerary.id = bookings.itinerary_id ` +
			`left join agencies on agencies.id = bookings.agency_id left join providers on providers.id = bookings.provider_id`)

	whereStr := ""
	var args []interface{}

	queryInt, err := strconv.ParseInt(query, 10, 32)
	if err == nil {
		if field == "failToCancel" {
			whereStr = SQL_STR_FOR_FAILED_TO_CANCLE + " and (bookings.id = ? or bookings.booking_ref = ? or bookings.booking_group_code = ?)"
		} else {
			whereStr = SQL_STR_FOR_HELD_BOOKING + " and (bookings.id = ? or bookings.booking_ref = ? or bookings.booking_group_code = ?)"
		}
		args = append(args, queryInt)
		args = append(args, query)
		args = append(args, query)
	} else {
		if query != "" {
			if field == "failToCancel" {
				whereStr = SQL_STR_FOR_FAILED_TO_CANCLE + " and (bookings.booking_ref = ? or bookings.booking_group_code = ?)"
			} else {
				whereStr = SQL_STR_FOR_HELD_BOOKING + " and (bookings.booking_ref = ? or bookings.booking_group_code = ?)"
			}
			args = append(args, query)
			args = append(args, query)
		} else {
			if field == "failToCancel" {
				whereStr = SQL_STR_FOR_FAILED_TO_CANCLE
			} else {
				whereStr = SQL_STR_FOR_HELD_BOOKING
			}
		}
	}

	err = res.Where(whereStr, args...).Count(&count).Error
	if err == nil {
		if count > 0 {
			err = res.Order("itinerary.hold_at DESC").Limit(limit).Offset(offset).Where(whereStr, args...).Find(&bookings).Error
		} else {
			args = []interface{}{}
			if field == "failToCancel" {
				whereStr = SQL_STR_FOR_FAILED_TO_CANCLE + " and (bookings.customer_name = ? or bookings.email = ?)"
			} else {
				whereStr = SQL_STR_FOR_HELD_BOOKING + " and (bookings.customer_name = ? or bookings.email = ?)"
			}
			args = append(args, query)
			args = append(args, query)
			err = res.Where(whereStr, args...).Count(&count).Error
			if err == nil {
				if count > 0 {
					err = res.Order("itinerary.hold_at DESC").Limit(limit).Offset(offset).Where(whereStr, args...).Find(&bookings).Error
				} else {
					args = []interface{}{}
					if field == "failToCancel" {
						whereStr = SQL_STR_FOR_FAILED_TO_CANCLE + " and to_tsvector('english', bookings.id || ' ' ||  bookings.booking_group_code || ' ' || bookings.booking_ref || ' ' || bookings.customer_name || ' ' || bookings.email) @@ to_tsquery('english', ?)"
					} else {
						whereStr = SQL_STR_FOR_HELD_BOOKING + " and to_tsvector('english', bookings.id || ' ' ||  bookings.booking_group_code || ' ' || bookings.booking_ref || ' ' || bookings.customer_name || ' ' || bookings.email) @@ to_tsquery('english', ?)"
					}
					err = res.Where(whereStr, query).Count(&count).Error
					if count > 0 && err == nil {
						err = res.Order("itinerary.hold_at DESC").Limit(limit).Offset(offset).Where(whereStr, query).Find(&bookings).Error
					}
				}
			}
		}
	}

	for _, booking := range bookings {
		booking.HoldAt = utils.GetLocalCompanyTime(booking.HoldAt)
		booking.PaidAt = utils.GetLocalCompanyTime(booking.PaidAt)
		booking.CancelledAt = utils.GetLocalCompanyTime(booking.CancelledAt)
		booking.CancelRequestedAt = utils.GetLocalCompanyTime(booking.CancelRequestedAt)
		booking.CreatedAt = utils.GetLocalCompanyTime(booking.CreatedAt)
		booking.UpdatedAt = utils.GetLocalCompanyTime(booking.UpdatedAt)
		booking.CheckInText = booking.CheckIn.Format("2006-01-02")
		booking.CheckOutText = booking.CheckOut.Format("2006-01-02")
		json.Unmarshal(booking.Details, &booking.DetailInfo)
		booking.Details = nil
		newBooking = append(newBooking, booking)
	}
	return newBooking, count, err
}

func (m *BookingRepository) FindBookingsByProvider(searchItem *BookingForSupplierSearch) (bookings []*Booking, count int, err error) {
	db := m.GetConnection()
	newBooking := []*Booking{}

	offset := searchItem.Offset
	limit := searchItem.Limit
	providerId := searchItem.QueryList.ProviderId
	search := searchItem.QueryList.Search

	res := db.Model(&Booking{})
	res = res.Select(`bookings.*, users.username as username, activepropertylist."Name" as hotelname, itinerary.hold_at as hold_at, itinerary.code as itinerary_code, ` +
		`itinerary.status as itinerary_status, itinerary.cancellation_deadline as itinerary_cancellation_deadline, agencies.name as agencyname, providers.name as providername`).
		Joins(`left join users on users.id = bookings.user_id left join activepropertylist on activepropertylist."EANHotelID" = bookings.hotel_id ` +
			`left join itinerary on itinerary.id = bookings.itinerary_id ` +
			`left join agencies on agencies.id = bookings.agency_id left join providers on providers.id = bookings.provider_id`)

	var query bytes.Buffer
	var args []interface{}

	if providerId > 0 {
		query.WriteString("bookings.provider_id = ?")
		args = append(args, providerId)
	}

	if search != "" {
		searchInt, err := strconv.ParseInt(search, 10, 32)
		query.WriteString(" and ")

		if err == nil {
			search = "%" + search + "%"
			query.WriteString("(bookings.id = ? or bookings.booking_ref LIKE ?)")
			args = append(args, searchInt)
			args = append(args, search)
		} else {
			search = "%" + search + "%"
			query.WriteString("(bookings.booking_ref LIKE ?)")
			args = append(args, search)
		}
	}

	queryText := fmt.Sprintf("%s", query.String())
	fmt.Println("querytext--->", queryText)
	err = res.Where(queryText, args...).Count(&count).Error

	if err == nil {
		if count > 0 {
			err = res.Order("bookings.id DESC").Limit(limit).Offset(offset).Where(queryText, args...).Find(&bookings).Error
		}
	}

	for _, booking := range bookings {
		booking.HoldAt = utils.GetLocalCompanyTime(booking.HoldAt)
		booking.PaidAt = utils.GetLocalCompanyTime(booking.PaidAt)
		booking.CancelledAt = utils.GetLocalCompanyTime(booking.CancelledAt)
		booking.CancelRequestedAt = utils.GetLocalCompanyTime(booking.CancelRequestedAt)
		booking.CreatedAt = utils.GetLocalCompanyTime(booking.CreatedAt)
		booking.UpdatedAt = utils.GetLocalCompanyTime(booking.UpdatedAt)
		booking.CheckInText = booking.CheckIn.Format("2006-01-02")
		booking.CheckOutText = booking.CheckOut.Format("2006-01-02")
		json.Unmarshal(booking.Details, &booking.DetailInfo)
		booking.Details = nil
		newBooking = append(newBooking, booking)
	}
	return newBooking, count, err
}

func (m *BookingRepository) FindBookingsByProviderAndRef(searchItem *ProviderAndRefSearchRequest) (booking *ProviderAndRefSearchResponse, err error) {
	db := m.GetConnection()
	var bookings []*Booking

	EANProviders := map[int]bool{
		models.EAN:      true,
		models.EANPKG:   true,
		models.RapidOTA: true,
		models.RapidPKG: true,
	}

	providerIds := []int{searchItem.ProviderId}
	if EANProviders[searchItem.ProviderId] {
		providerIds = []int{models.EAN, models.EANPKG, models.RapidOTA, models.RapidPKG}
	}
	wildChar := utils.Ternary(searchItem.ProviderId == models.Agoda, "%", "")
	bookingRef := searchItem.BookingRef + wildChar

	if searchItem.ProviderId == models.Agoda {
		bookingRef = "%" + bookingRef
	} else if searchItem.ProviderId == models.Restel {
		bookingRef = "%" + bookingRef + "%"
	}

	query := `
		select 
		    id,
		    created_at,
		    status,
		    provider_total,
		    booking_ref 
		from bookings 
			where provider_id in (?)
			and booking_ref like ?
		order by created_at desc
		`

	err = db.Raw(query, providerIds, bookingRef).Limit(8).Find(&bookings).Error

	if err != nil {
		return nil, err
	}

	if len(bookings) > 0 {
		newBooking := &ProviderAndRefSearchResponse{
			BookingId:      bookings[0].Id,
			BookingDate:    utils.GetLocalCompanyTime(bookings[0].CreatedAt),
			FoundCount:     len(bookings),
			PartialMatches: bookings,
		}
		return newBooking, err
	} else {
		return nil, err
	}
}

func (m *BookingRepository) FindBookingsWithDeferredConfirmed(searchItem *BookingSearch) (bookings []*Booking, count int, err error) {
	db := m.GetConnection()

	newBooking := []*Booking{}

	query := searchItem.Query
	offset := searchItem.Offset
	limit := searchItem.Limit

	res := db.Model(&Booking{})
	res = res.Select(`
		bookings.*, users.username as username, activepropertylist."Name" as hotelname, itinerary.hold_at as hold_at, itinerary.code as itinerary_code, ` +
		`itinerary.status as itinerary_status, itinerary.cancellation_deadline as itinerary_cancellation_deadline, agencies.name as agencyname, providers.name as providername, 
		agencies.defer_days, (itinerary.cancellation_deadline  - agencies.defer_days * INTERVAL '1 day') as defer_payment_date`).
		Joins(`left join users on users.id = bookings.user_id left join activepropertylist on activepropertylist."EANHotelID" = bookings.hotel_id ` +
			`left join itinerary on itinerary.id = bookings.itinerary_id ` +
			`left join agencies on agencies.id = bookings.agency_id left join providers on providers.id = bookings.provider_id`)

	whereStr := ""
	var args []interface{}

	queryInt, err := strconv.ParseInt(query, 10, 32)
	if err == nil {
		whereStr = SQL_STR_FOR_BOOKING_DEFERRED_CONFIRMED + " and (bookings.id = ? or bookings.booking_ref = ? or bookings.booking_group_code = ?)"
		args = append(args, queryInt)
		args = append(args, query)
		args = append(args, query)
	} else {
		if query != "" {
			whereStr = SQL_STR_FOR_BOOKING_DEFERRED_CONFIRMED + " and (bookings.booking_ref = ? or bookings.booking_group_code = ?)"
			args = append(args, query)
			args = append(args, query)
		} else {
			whereStr = SQL_STR_FOR_BOOKING_DEFERRED_CONFIRMED
		}
	}

	err = res.Where(whereStr, args...).Count(&count).Error
	if err == nil {
		if count > 0 {
			err = res.Order("itinerary_cancellation_deadline DESC").Limit(limit).Offset(offset).Where(whereStr, args...).Find(&bookings).Error
		} else {
			args = []interface{}{}
			whereStr = SQL_STR_FOR_BOOKING_DEFERRED_CONFIRMED + " and (bookings.customer_name = ? or bookings.email = ?)"
			args = append(args, query)
			args = append(args, query)
			err = res.Where(whereStr, args...).Count(&count).Error
			if err == nil {
				if count > 0 {
					err = res.Order("itinerary_cancellation_deadline DESC").Limit(limit).Offset(offset).Where(whereStr, args...).Find(&bookings).Error
				} else {
					args = []interface{}{}
					whereStr = SQL_STR_FOR_BOOKING_DEFERRED_CONFIRMED + " and to_tsvector('english', bookings.id || ' ' ||  bookings.booking_group_code || ' ' || bookings.booking_ref || ' ' || bookings.customer_name || ' ' || bookings.email) @@ to_tsquery('english', ?)"
					err = res.Where(whereStr, query).Count(&count).Error
					if count > 0 && err == nil {
						err = res.Order("itinerary_cancellation_deadline DESC").Limit(limit).Offset(offset).Where(whereStr, query).Find(&bookings).Error
					}
				}
			}
		}
	}

	for _, booking := range bookings {
		booking.HoldAt = utils.GetLocalCompanyTime(booking.HoldAt)
		booking.PaidAt = utils.GetLocalCompanyTime(booking.PaidAt)
		booking.CancelledAt = utils.GetLocalCompanyTime(booking.CancelledAt)
		booking.CancelRequestedAt = utils.GetLocalCompanyTime(booking.CancelRequestedAt)
		booking.CreatedAt = utils.GetLocalCompanyTime(booking.CreatedAt)
		booking.UpdatedAt = utils.GetLocalCompanyTime(booking.UpdatedAt)
		booking.CheckInText = booking.CheckIn.Format("2006-01-02")
		booking.CheckOutText = booking.CheckOut.Format("2006-01-02")
		json.Unmarshal(booking.Details, &booking.DetailInfo)
		booking.Details = nil
		newBooking = append(newBooking, booking)
	}
	return newBooking, count, err
}

func (m *BookingRepository) FindBookingsWithDeferredHeld(searchItem *HeldAndDefferedBookingSearch) (bookings []*Booking, count int, err error) {
	db := m.GetConnection()

	newBooking := []*Booking{}

	userId := searchItem.UserId
	offset := searchItem.Offset
	limit := searchItem.Limit

	res := db.Model(&Booking{})
	res = res.Select(`
		bookings.*, users.username as username, activepropertylist."Name" as hotelname, itinerary.hold_at as hold_at, itinerary.code as itinerary_code, ` +
		`itinerary.status as itinerary_status, itinerary.cancellation_deadline as itinerary_cancellation_deadline, agencies.name as agencyname, providers.name as providername, 
		agencies.defer_days, (itinerary.cancellation_deadline  - agencies.defer_days * INTERVAL '1 day') as defer_payment_date`).
		Joins(`left join users on users.id = bookings.user_id left join activepropertylist on activepropertylist."EANHotelID" = bookings.hotel_id ` +
			`left join itinerary on itinerary.id = bookings.itinerary_id ` +
			`left join agencies on agencies.id = bookings.agency_id left join providers on providers.id = bookings.provider_id`)

	whereStr := ""
	var args []interface{}

	if userId > 0 {
		whereStr = SQL_STR_FOR_BOOKING_DEFERRED_HELD + " and (bookings.user_id = ?)"
		args = append(args, userId)
	} else {
		whereStr = SQL_STR_FOR_BOOKING_DEFERRED_HELD
	}

	err = res.Where(whereStr, args...).Count(&count).Error
	err = res.Order("itinerary.hold_at ASC").Limit(limit).Offset(offset).Where(whereStr, args...).Find(&bookings).Error

	for _, booking := range bookings {
		booking.HoldAt = utils.GetLocalCompanyTime(booking.HoldAt)
		booking.PaidAt = utils.GetLocalCompanyTime(booking.PaidAt)
		booking.CancelledAt = utils.GetLocalCompanyTime(booking.CancelledAt)
		booking.CancelRequestedAt = utils.GetLocalCompanyTime(booking.CancelRequestedAt)
		booking.CreatedAt = utils.GetLocalCompanyTime(booking.CreatedAt)
		booking.UpdatedAt = utils.GetLocalCompanyTime(booking.UpdatedAt)
		json.Unmarshal(booking.Details, &booking.DetailInfo)
		booking.Details = nil
		newBooking = append(newBooking, booking)
	}
	return newBooking, count, err
}

func (m *BookingRepository) FindBookingsNullPaidDate(searchItem *BookingSearch) (bookings []*Booking, count int, err error) {
	db := m.GetConnection()
	newBooking := []*Booking{}

	query := searchItem.Query
	offset := searchItem.Offset
	limit := searchItem.Limit

	res := db.Model(&Booking{})
	res = res.Select(`bookings.*, users.username as username, activepropertylist."Name" as hotelname, itinerary.hold_at as hold_at, itinerary.code as itinerary_code, ` +
		`itinerary.status as itinerary_status, itinerary.cancellation_deadline as itinerary_cancellation_deadline, agencies.name as agencyname, providers.name as providername`).
		Joins(`left join users on users.id = bookings.user_id left join activepropertylist on activepropertylist."EANHotelID" = bookings.hotel_id ` +
			`left join itinerary on itinerary.id = bookings.itinerary_id ` +
			`left join agencies on agencies.id = bookings.agency_id left join providers on providers.id = bookings.provider_id`)

	whereStr := ""
	var args []interface{}

	queryInt, err := strconv.ParseInt(query, 10, 32)
	if err == nil {
		whereStr = SQL_STR_FOR_BOOKING_NULLPAIDDATE + " and (bookings.id = ? or bookings.booking_ref = ? or bookings.booking_group_code = ?)"
		args = append(args, queryInt)
		args = append(args, query)
		args = append(args, query)
	} else {
		if query != "" {
			whereStr = SQL_STR_FOR_BOOKING_NULLPAIDDATE + " and (bookings.booking_ref = ? or bookings.booking_group_code = ?)"
			args = append(args, query)
			args = append(args, query)
		} else {
			whereStr = SQL_STR_FOR_BOOKING_NULLPAIDDATE
		}
	}

	err = res.Where(whereStr, args...).Count(&count).Error
	if err == nil {
		if count > 0 {
			err = res.Order("id DESC").Limit(limit).Offset(offset).Where(whereStr, args...).Find(&bookings).Error
		} else {
			args = []interface{}{}
			whereStr = SQL_STR_FOR_BOOKING_NULLPAIDDATE + " and (bookings.customer_name = ? or bookings.email = ?)"
			args = append(args, query)
			args = append(args, query)
			err = res.Where(whereStr, args...).Count(&count).Error
			if err == nil {
				if count > 0 {
					err = res.Order("id DESC").Limit(limit).Offset(offset).Where(whereStr, args...).Find(&bookings).Error
				} else {
					args = []interface{}{}
					whereStr = SQL_STR_FOR_BOOKING_NULLPAIDDATE + " and to_tsvector('english', bookings.id || ' ' ||  bookings.booking_group_code || ' ' || bookings.booking_ref || ' ' || bookings.customer_name || ' ' || bookings.email) @@ to_tsquery('english', ?)"
					err = res.Where(whereStr, query).Count(&count).Error
					if count > 0 && err == nil {
						err = res.Order("id DESC").Limit(limit).Offset(offset).Where(whereStr, query).Find(&bookings).Error
					}
				}
			}
		}
	}

	for _, booking := range bookings {
		booking.HoldAt = utils.GetLocalCompanyTime(booking.HoldAt)
		booking.PaidAt = utils.GetLocalCompanyTime(booking.PaidAt)
		booking.CancelledAt = utils.GetLocalCompanyTime(booking.CancelledAt)
		booking.CancelRequestedAt = utils.GetLocalCompanyTime(booking.CancelRequestedAt)
		booking.CreatedAt = utils.GetLocalCompanyTime(booking.CreatedAt)
		booking.UpdatedAt = utils.GetLocalCompanyTime(booking.UpdatedAt)
		booking.CheckInText = booking.CheckIn.Format("2006-01-02")
		booking.CheckOutText = booking.CheckOut.Format("2006-01-02")
		json.Unmarshal(booking.Details, &booking.DetailInfo)
		booking.Details = nil
		newBooking = append(newBooking, booking)
	}
	return newBooking, count, err
}

func (m *BookingRepository) Update(booking *Booking) (err error) {
	db := m.GetConnection()
	booking.PaidAt = utils.GetLocalProfileTime(profileIdForUTC, booking.PaidAt)
	booking.CancelledAt = utils.GetLocalProfileTime(profileIdForUTC, booking.CancelledAt)
	booking.CancelRequestedAt = utils.GetLocalProfileTime(profileIdForUTC, booking.CancelRequestedAt)
	booking.CreatedAt = utils.GetLocalProfileTime(profileIdForUTC, booking.CreatedAt)
	booking.UpdatedAt = utils.GetLocalProfileTime(profileIdForUTC, booking.UpdatedAt)

	detailInfo := &repository.BookingDetails{}
	detailInfo.CancelPolicies = booking.DetailInfo.CancelPolicies
	detailInfo.FreeCancellation = booking.DetailInfo.FreeCancellation
	detailInfo.Notes = booking.DetailInfo.Notes
	detailsJson, _ := json.Marshal(detailInfo)

	booking.Details = detailsJson
	fmt.Printf("booking is being updated----! ")
	err = db.Model(&Booking{}).Where("id = ?", booking.Id).
		Updates(&Booking{PaidAt: booking.PaidAt, CancelledAt: booking.CancelledAt, CreatedAt: booking.CreatedAt,
			UpdatedAt: booking.UpdatedAt, CancelRequestedAt: booking.CancelRequestedAt, ProviderId: booking.ProviderId, BookingRef: booking.BookingRef,
			CheckIn: booking.CheckIn, CheckOut: booking.CheckOut, Status: booking.Status, ProviderTotal: booking.ProviderTotal, Details: booking.Details, CommissionPayout: booking.CommissionPayout}).Error

	return
}

func (m *BookingRepository) UpdatePaidDate(booking *Booking) (err error) {
	db := m.GetConnection()
	fmt.Println(booking.PaidAt, booking.PaymentRef)
	err = db.Model(&Booking{}).Where("id = ?", booking.Id).
		Updates(&Booking{PaidAt: booking.PaidAt, PaymentRef: booking.PaymentRef}).Error

	return
}

func (m *BookingRepository) FindMatchesWithSupplierBooking(searchItem *BookingForSupplierSearch) ([]*Booking, int, error) {
	db := m.GetConnection()

	newBooking := []*Booking{}
	var bookings []*Booking
	var err error

	var count SingleCounter
	var query bytes.Buffer
	var args []interface{}
	var queryText, countText string

	offset := searchItem.Offset
	limit := searchItem.Limit

	profileId := searchItem.QueryList.ProfileId
	providerId := searchItem.QueryList.ProviderId
	dateFrom := utils.GetLocalProfileTime(profileIdForUTC, searchItem.QueryList.DateFrom)
	dateTo := utils.GetLocalProfileTime(profileIdForUTC, searchItem.QueryList.DateTo)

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

	queryText = fmt.Sprintf("%s %s", SQL_STR_FOR_MATCH_SUPPLIER_BOOKING, query.String())
	countText = fmt.Sprintf("%s %s", SQL_STR_FOR_MATCH_SUPPLIER_COUNTER, query.String())

	db.Raw(countText, args...).Find(&count)

	db.Limit(limit).Offset(offset).Order("bookings.check_in desc").Raw(queryText, args...).Find(&bookings)

	for _, booking := range bookings {
		booking.CreatedAt = utils.GetLocalCompanyTime(booking.CreatedAt)
		newBooking = append(newBooking, booking)
	}

	return newBooking, count.Counter, err
}
