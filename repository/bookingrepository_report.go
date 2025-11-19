package repository

import (
	"bytes"
	"database/sql"
	"fmt"
	"roomres/utils"
	"strconv"
	"time"
)

var SQL_STR_FOR_HELD_BOOKING string = "(bookings.status = 104 and itinerary.status = 5)"
var SQL_STR_FOR_FAILED_TO_CANCLE string = "(bookings.status = 104 and itinerary.status <> 5)"

type BookingReport struct {
	Id               int             `gorm:"column:id"`
	BookingGroupCode string          `gorm:"column:booking_group_code"`
	BookingRef       string          `gorm:"column:booking_ref"`
	CreatedAt        time.Time       `gorm:"column:created_at"`
	DetailsJson      string          `gorm:"column:details"`
	BookingDetails   *BookingDetails `gorm:"-"`

	PaymentRef  sql.NullString `gorm:"column:payment_ref"`
	PaymentType sql.NullString `gorm:"column:payment_type"`

	CheckIn  time.Time `gorm:"column:check_in"`
	CheckOut time.Time `gorm:"column:check_out"`

	PaidAt               utils.NullTime `gorm:"column:paid_at"`
	CancellationDeadline utils.NullTime `gorm:"column:cancellation_deadline"`

	RoomName string `gorm:"column:room_type"`

	Total            float32 `gorm:"column:total"`
	CommissionPayout float32 `gorm:"column:commission_payout"`
	ProviderId       int     `gorm:"column:provider_id"`

	CustomerFullName string `gorm:"column:customer_name"`

	SpecialRequest string `gorm:"column:special_request"`

	AgentFirstName string `gorm:"column:firstname"`
	AgentLastName  string `gorm:"column:lastname"`

	HotelName       string `gorm:"column:hotel_name"`
	HotelAddress    string `gorm:"column:hotel_address"`
	HotelCity       string `gorm:"column:hotel_city"`
	Status          int    `gorm:"column:status"`
	ItineraryStatus int    `gorm:"column:it_status"`

	ProductTypeId int `gorm:"column:product_type_id"`
	ItineraryId   int `gorm:"column:itinerary_id"`

	TransferInfo string `json:"transfer_info" gorm:"column:transfer_details"`
	ActivityInfo string `gorm:"column:activity_details"`

	PayByDate              utils.NullTime `gorm:"column:pay_by_date"`
	RequestedPaymentMethod string         `gorm:"column:requested_payment_method"`
	ProfileId              int            `gorm:"column:profile_id"`
}

type BookingReportShort struct {
	Id               int       `gorm:"column:id"`
	BookingGroupCode string    `gorm:"column:booking_group_code"`
	CreatedAt        time.Time `gorm:"column:created_at"`

	SortingField1 int `gorm:"-"`
	SortingField2 int `gorm:"-"`
}

type BookingHeldSearch struct {
	Query  string `json:"query"`
	Limit  int    `json:"limit"`
	Offset int    `json:"offset"`
	Field  string `json:"field"`
}

type BookingHeld struct {
	Id            int
	BookingRef    string    `gorm:"column:booking_ref"`
	PaymentRef    string    `gorm:"column:payment_ref"`
	Status        int       `gorm:"column:status"`
	RoomType      string    `gorm:"column:room_type"`
	CheckIn       time.Time `gorm:"column:check_in"`
	CheckOut      time.Time `gorm:"column:check_out"`
	CustomerName  string    `gorm:"column:customer_name"`
	Total         float32   `gorm:"column:total"`
	ProductTypeId int       `gorm:"column:product_type_id"`

	ItineraryCode                  string    `gorm:"column:itinerary_code"`
	UserName                       string    `gorm:"column:username"`
	HotelName                      string    `gorm:"column:hotelname"`
	HoldAt                         time.Time `gorm:"column:hold_at"`
	AgencyName                     string    `gorm:"column:agencyname"`
	ProviderName                   string    `gorm:"column:providername"`
	ItineraryCancellactionDeadline time.Time `gorm:"column:itinerary_cancellation_deadline"`
}

func (m *BookingRepository) ListBookingsByIds(bookingIds []int) []*BookingReport {

	ormDb := m.GetConnection()

	var bookings []*BookingReport

	ormDb.Raw(`
    select
      bookings.id,
      bookings.booking_ref,
  	  bookings.payment_ref,
	  bookings.payment_type,
      bookings.booking_group_code,
      bookings.customer_name,
      bookings.created_at,
      bookings.check_in,
      bookings.check_out,
      bookings.paid_at,
	  itinerary.cancellation_deadline,
      itinerary.pay_by_date,
	  itinerary.status as it_status,
      COALESCE(itinerary.requested_payment_method, '') as requested_payment_method, 
      bookings.status,
      bookings.total,
      bookings.commission_payout,
      bookings.provider_id,
      bookings.special_request,
      bookings.room_type,
      bookings.details,
      bookings.product_type_id,
	  bookings.itinerary_id,
      bookings.profile_id,
      users.firstname,
      users.lastname,
      COALESCE(activepropertylist."Name", '') as hotel_name,
      COALESCE(activepropertylist."Address1", '') as hotel_address,
			COALESCE(activepropertylist."City", '') as hotel_city,
		transfer_bookings.details as transfer_details,
		bookings.activity_details
    from bookings
      join providers on bookings.provider_id = providers.id
      left outer join itinerary on bookings.itinerary_id = itinerary.id
      join users on bookings.user_id = users.id
			left outer join activepropertylist on bookings.hotel_id = activepropertylist."EANHotelID"
			left outer join transfer_bookings on  bookings.id = transfer_bookings.id
    where bookings.id in (?)
		`, bookingIds).Find(&bookings)

	return bookings
}

func (m *BookingRepository) ListByAgencyIdAndPaymentType(agencyId int, payment_type string) []*Booking {

	ormDb := m.GetConnection()
	var bookings []*Booking
	ormDb.Where("agency_id=? and payment_type=?", agencyId, payment_type).Find(&bookings)
	return bookings
}

func (m *BookingRepository) ListBookingsByItineraryCodes(agencyId int, itineraryCodes []string, statuses []int) []*BookingReportShort {

	ormDb := m.GetConnection()

	var bookings []*BookingReportShort

	ormDb.Raw(`
    select
      bookings.id,
      bookings.booking_group_code,
      bookings.created_at
    from bookings
    where agency_id = ? and bookings.booking_group_code in (?) and status in (?)
    `, agencyId, itineraryCodes, statuses).Find(&bookings)

	return bookings
}

func (m *BookingRepository) ListBookingsByAgencyId(agencyId int) []*BookingReportShort {

	ormDb := m.GetConnection()

	var bookings []*BookingReportShort

	ormDb.Raw(`
    select
      bookings.id,
      bookings.booking_group_code,
      bookings.created_at
    from bookings
    where agency_id = ?
    `, agencyId).Find(&bookings)

	return bookings
}

func (m *BookingRepository) ListBookingsReport(agencyId int, userId int, searchFirst string, searchSecond string, statuses []int, rateType string, filterBy string, dateFrom, dateTo string) []*BookingReportShort {

	ormDb := m.GetConnection()

	var query bytes.Buffer
	var args []interface{}

	var bookings []*BookingReportShort

	query.WriteString("bookings.agency_id = ?")
	args = append(args, agencyId)

	if userId > 0 {

		query.WriteString(" and ")
		query.WriteString("bookings.user_id = ?")
		args = append(args, userId)
	}

	if searchFirst != "" {

		searchInt, err := strconv.ParseInt(searchFirst, 10, 64)

		query.WriteString(" and ")

		if err == nil {

			query.WriteString("(bookings.id = ? or bookings.booking_ref = ? or bookings.booking_group_code = ?)")
			args = append(args, searchInt)
			args = append(args, searchFirst)
			args = append(args, searchFirst)
		} else {

			query.WriteString("(bookings.booking_ref = ? or bookings.booking_group_code = ?)")
			args = append(args, searchFirst)
			args = append(args, searchFirst)
		}
	}

	if searchSecond != "" {

		query.WriteString(" and ")
		query.WriteString("to_tsvector('english', bookings.id || ' ' ||  bookings.booking_group_code || ' ' || bookings.booking_ref || ' ' || bookings.customer_name || ' ' || bookings.email) @@ to_tsquery('english', ?)")
		args = append(args, searchSecond)

	}

	{
		if len(statuses) > 0 {
			query.WriteString(" and ")
			query.WriteString("bookings.status in (?)")
			args = append(args, statuses)
		}
	}

	{
		if rateType != "" {
			query.WriteString(" and ")
			query.WriteString("providers.type = ?")
			args = append(args, rateType)
		}
	}

	{
		if filterBy == "checkInDate" {

			if dateFrom != "" {
				query.WriteString(" and ")
				query.WriteString("bookings.check_in >= ?")
				args = append(args, dateFrom)
			}

			if dateTo != "" {
				query.WriteString(" and ")
				query.WriteString("bookings.check_in <= ?")
				args = append(args, dateTo)
			}

		} else if filterBy == "createDate" {

			if dateFrom != "" {
				query.WriteString(" and ")
				query.WriteString("bookings.created_at >= ?")
				args = append(args, dateFrom)
			}

			if dateTo != "" {
				query.WriteString(" and ")
				query.WriteString("bookings.created_at < ?")
				args = append(args, dateTo)
			}

		}
	}

	queryHeader := `
  select
    bookings.id,
    bookings.booking_group_code,
    bookings.created_at
  from bookings
    join providers on bookings.provider_id = providers.id
  where
  `

	queryText := fmt.Sprintf("%s %s", queryHeader, query.String())

	ormDb.Raw(queryText, args...).Find(&bookings)

	return bookings
}

func (m *BookingRepository) GetHeldBookings(searchItem *BookingHeldSearch) (bookings []*BookingHeld, count int, err error) {
	db := m.GetConnection()
	bookingHeld := []*BookingHeld{}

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

	queryInt, err := strconv.ParseInt(query, 10, 64)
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
			err = res.Order("itinerary.hold_at DESC").Limit(limit).Offset(offset).Where(whereStr, args...).Scan(&bookingHeld).Error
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
					err = res.Order("itinerary.hold_at DESC").Limit(limit).Offset(offset).Where(whereStr, args...).Scan(&bookingHeld).Error
				} else {
					args = []interface{}{}
					if field == "failToCancel" {
						whereStr = SQL_STR_FOR_FAILED_TO_CANCLE + " and to_tsvector('english', bookings.id || ' ' ||  bookings.booking_group_code || ' ' || bookings.booking_ref || ' ' || bookings.customer_name || ' ' || bookings.email) @@ to_tsquery('english', ?)"
					} else {
						whereStr = SQL_STR_FOR_HELD_BOOKING + " and to_tsvector('english', bookings.id || ' ' ||  bookings.booking_group_code || ' ' || bookings.booking_ref || ' ' || bookings.customer_name || ' ' || bookings.email) @@ to_tsquery('english', ?)"
					}
					err = res.Where(whereStr, query).Count(&count).Error
					if count > 0 && err == nil {
						err = res.Order("itinerary.hold_at DESC").Limit(limit).Offset(offset).Where(whereStr, query).Scan(&bookingHeld).Error
					}
				}
			}
		}
	}

	// for _, booking := range bookings {
	// 	booking.HoldAt = utils.GetLocalCompanyTime(booking.HoldAt)
	// 	booking.PaidAt = utils.GetLocalCompanyTime(booking.PaidAt)
	// 	booking.CreatedAt = utils.GetLocalCompanyTime(booking.CreatedAt)
	// 	booking.UpdatedAt = utils.GetLocalCompanyTime(booking.UpdatedAt)
	// 	newBooking = append(newBooking, booking)
	// }
	return bookingHeld, count, err
}

/*

type BookingReportRequest struct {
	AgencyId int
	UserId   int

	SearchText string
	Status     int

	RateTypeId int

	FilterBy string

	DateFrom string
	DateTo   string
}

type BookingReportResponse struct {
	Id               int `json:"id"`
	BookingGroupCode int `json:"booking_group_code"`
	BookingRef       int `json:"booking_ref"`

	Customer *Customer `json:"customer"`
	Hotel    *Hotel    `json:"hotel"`
	Room     *Room     `json:"rooms"`

	CheckIn           string             `json:"check_in"`
	Nights            int                `json:"nights"`
	Total             float32            `json:"total"`
	CommissionPayout  float32            `json:"commission_payout"`
	ProviderId        int                `json:"provider_id"`
	BookingReportUser *BookingReportUser `json:"agent"`

	CreatedAt string `json:"created_at"`

	CancelPolicies string `json:"cancel_policies"`
	SpecialRequest string `json:"special_request"`

	StatusDisplay string `json:"status_display"`

	//id
	//booking_group_code
	//booking_ref
	//customer.fullname
	//.hotel.name
	//item.id, item.hotel.address, item.room.name, item.rooms, item.room.includes_breakfast
	//check_in
	//nights
	//total
	//commission_payout
	//provider_id
	//{item.agent.firstname} {item.agent.lastname}
	//created_at
	//cancel_policies
	//special_request
	//status_display
}

type BookingReportUser struct {
	FirstName string `json:"firstname"`
	LastName  string `json:"lastname"`
}

type Customer struct {
	FillName string `json:"fullname"`
}

type Hotel struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}

type Room struct {
	Name              string `json:"name"`
	IncludesBreakfast bool   `json:"includes_breakfast"`

	Guests []*Guest `json:"guests"`
}

type Guest struct {
}



*/
