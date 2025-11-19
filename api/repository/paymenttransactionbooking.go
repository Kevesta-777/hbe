package repository

import (
	"fmt"
	"time"

	"github.com/jinzhu/gorm"
	. "roomres/api/model"
)

type PaymentTransactionBooking struct {
	Id                  int       `gorm:"id"`
	TransactionId       string    `gorm:"transaction_id"`
	PaymentRef          string    `gorm:"payment_ref"`
	MetaBookingId       string    `gorm:"meta_booking_id"`
	ItineraryId         int       `gorm:"itinerary_id"`
	BookingIds          string    `gorm:"booking_ids"`
	CreatedAt           time.Time `gorm:"created_at"`
	AvailableAt         time.Time `gorm:"available_at"`
	Amount              float32   `gorm:"amount"`
	Fee                 float32   `gorm:"fee"`
	NetAmount           float32   `gorm:"net_amount"`
	RefundAmount        float32   `gorm:"refund_amount"`
	ExchangeRate        float32   `gorm:"exchange_rate"`
	Currency            string    `gorm:"currency"`
	Description         string    `gorm:"description"`
	Customer            string    `gorm:"customer"`
	TransactionStatus   string    `gorm:"transaction_status"`
	PaymentStatus       string    `gorm:"payment_status"`
	Type                string    `gorm:"transaction_type"`
	FailureCode         string    `gorm:"failure_code"`
	FailureMessage      string    `gorm:"failure_message"`
	Paid                bool      `gorm:"paid"`
	Refunded            bool      `gorm:"refunded"`
	ReceiptUrl          string    `gorm:"receipt_url"`
	StatementDescriptor string    `gorm:"statement_descriptor"`
	Detail              string    `gorm:"detail"`
	UpdatedAt           time.Time `gorm:"updated_at"`

	IsError          int `json:"is_error"`
	IsMismatchAmount int `json:"is_mismatch_amount"`
}

func (m *PaymentTransactionBooking) TableName() string {
	return "paymenttransaction_booking"
}

type IPaymentTransactionBookingRepository interface {
	Get(id int) *PaymentTransactionBooking
	GetByReference(paymentRef string) *PaymentTransactionBooking
	Create(data *PaymentTransactionBooking) *PaymentTransactionBooking
	Update(data *PaymentTransactionBooking) *PaymentTransactionBooking
	Save(data *PaymentTransactionBooking) *PaymentTransactionBooking
	BookingMatch() error
	GetMatches()
}

type PaymentTransactionBookingRepository struct {
	BaseRepository
}

func NewPaymentTransactionBookingRepository(db *gorm.DB) *PaymentTransactionBookingRepository {

	rep := &PaymentTransactionBookingRepository{}

	rep.Db = db

	return rep
}

func (m *PaymentTransactionBookingRepository) Get(id int) *PaymentTransactionBooking {

	ormDb := m.GetConnection()

	var booking *PaymentTransactionBooking = &PaymentTransactionBooking{}

	notFound := ormDb.Where(id).First(booking).RecordNotFound()

	if notFound {
		return nil
	} else {
		return booking
	}
}

func (m *PaymentTransactionBookingRepository) GetByReference(paymentRef string) *PaymentTransactionBooking {

	ormDb := m.GetConnection()

	var booking *PaymentTransactionBooking = &PaymentTransactionBooking{}

	notFound := ormDb.Where("payment_ref = ?", paymentRef).First(booking).RecordNotFound()

	if notFound {
		return nil
	} else {
		return booking
	}
}

func (m *PaymentTransactionBookingRepository) Save(item *PaymentTransactionBooking) *PaymentTransactionBooking {

	ormDb := m.GetConnection()
	item.UpdatedAt = time.Now()
	old := m.GetByReference(item.PaymentRef)

	if old == nil {
		item.UpdatedAt = time.Now()
		ormDb.Create(item)
	} else {
		item.Id = old.Id
		item.ItineraryId = old.ItineraryId
		item.BookingIds = old.BookingIds
		item.UpdatedAt = time.Now()

		ormDb.Save(item)
	}

	return item
}

func (m *PaymentTransactionBookingRepository) Create(item *PaymentTransactionBooking) *PaymentTransactionBooking {

	ormDb := m.GetConnection()

	item.UpdatedAt = time.Now()
	ormDb.Create(item)

	return item
}

func (m *PaymentTransactionBookingRepository) Update(item *PaymentTransactionBooking) *PaymentTransactionBooking {

	ormDb := m.GetConnection()

	item.UpdatedAt = time.Now()
	ormDb.Save(item)

	return item
}

func (m *PaymentTransactionBookingRepository) BookingMatch() error {
	ormDb := m.GetConnection()

	sql := `update paymenttransaction_booking
			set itinerary_id = itinerary.id
			from itinerary	
			where paymenttransaction_booking.payment_ref = itinerary.payment_ref  
			and (paymenttransaction_booking.itinerary_id is null or paymenttransaction_booking.itinerary_id = 0)`

	err := ormDb.Exec(sql)
	return err.Error
}

func (m *PaymentTransactionBookingRepository) GetMatches(searchItem *StripeReportSearch) (bookings []*StripeReport, totalCount int, err error) {
	db := m.GetConnection()

	var mismatchClause string = ""

	fmt.Println("searchItem.MismatchPrice", searchItem.MismatchPrice)
	if searchItem.MismatchPrice {
		mismatchClause = " and it.total_charge * 100 != ptb.amount "
	}

	sqlForList := `select ptb.*, it.code, it.name as itinerary_name, it.status as itinerary_status,
				it.paid_at, it.total_charge, it.first_check_in, it.last_check_in, it.hotel_names, it.hold_at, 
				profile.name as profile_name, agencies.name as agency_name, 
				users.username, users.firstname||' '||users.lastname as fullname
			from paymenttransaction_booking ptb, itinerary it, profile, agencies, users
			where ptb.itinerary_id = it.id
			and   it.agency_id = agencies.id
			and   it.user_id = users.id
			and   it.profile_id = profile.id
			and   ptb.created_at >= '` + searchItem.DateFrom + ` 00:00:00 '
			and   ptb.created_at <= '` + searchItem.DateTo + ` 23:59:59 '
			` + mismatchClause + `
			order by itinerary_id desc`
	sqlForCount := `select count(*)
			from paymenttransaction_booking ptb, itinerary it, profile, agencies, users
			where ptb.itinerary_id = it.id
			and   it.agency_id = agencies.id
			and   it.user_id = users.id
			and   it.profile_id = profile.id
			and   ptb.created_at >= '` + searchItem.DateFrom + ` 00:00:00 '
			and   ptb.created_at <= '` + searchItem.DateTo + ` 23:59:59 '
			` + mismatchClause + `
			`
	db.Raw(sqlForCount).Count(&totalCount)

	err = db.Raw(sqlForList).Limit(searchItem.Limit).Offset(searchItem.Offset).Scan(&bookings).Error
	return
}

func (m *PaymentTransactionBookingRepository) GetRROnly(searchItem *StripeReportSearch) (bookings []*StripeReport, totalCount int, err error) {
	db := m.GetConnection()

	sqlForList := `select it.id as itinerary_id, it.code as meta_booking_id, it.name as itinerary_name,
				   it.status as itinerary_status, it.paid_at, it.total_charge, it.first_check_in, it.payment_ref,
				   it.last_check_in, it.hotel_names, it.hold_at, 
				   profile.name as profile_name, agencies.name as agency_name, 
				   users.username, users.firstname||' '||users.lastname as fullname
			from  itinerary it, profile, agencies, users
			where it.agency_id = agencies.id
			and   it.user_id = users.id
			and   it.profile_id = profile.id
			and   it.created_at >= '` + searchItem.DateFrom + ` 00:00:00'
			and   it.created_at <= '` + searchItem.DateTo + ` 00:00:00'
			and   (it.payment_ref != '' and it.payment_ref is not null)
			and   it.payment_ref not in (select payment_ref from paymenttransaction_booking)
			order by itinerary_id desc`
	sqlForCount := `select count(*)
			from  itinerary it, profile, agencies, users
			where it.agency_id = agencies.id
			and   it.user_id = users.id
			and   it.profile_id = profile.id
			and   it.created_at >= '` + searchItem.DateFrom + ` 00:00:00'
			and   it.created_at <= '` + searchItem.DateTo + ` 00:00:00'
			and   (it.payment_ref != '' and it.payment_ref is not null)
			and   it.payment_ref not in (select payment_ref from paymenttransaction_booking)
			`
	db.Raw(sqlForCount).Count(&totalCount)
	err = db.Raw(sqlForList).Limit(searchItem.Limit).Offset(searchItem.Offset).Scan(&bookings).Error
	return
}

func (m *PaymentTransactionBookingRepository) GetStripeOnly(searchItem *StripeReportSearch) (bookings []*StripeReport, totalCount int, err error) {
	db := m.GetConnection()

	sqlForList := `select ptb.*
			from paymenttransaction_booking ptb
			where ptb.itinerary_id = 0
			and   ptb.created_at >= '` + searchItem.DateFrom + ` 00:00:00 '
			and   ptb.created_at <= '` + searchItem.DateTo + ` 23:59:59 '
			order by created_at desc`

	sqlForCount := `select count(*)
			from paymenttransaction_booking ptb
			where ptb.itinerary_id = 0
			and   ptb.created_at >= '` + searchItem.DateFrom + ` 00:00:00 '
			and   ptb.created_at <= '` + searchItem.DateTo + ` 23:59:59 '
			`

	db.Raw(sqlForCount).Count(&totalCount)
	err = db.Raw(sqlForList).Limit(searchItem.Limit).Offset(searchItem.Offset).Scan(&bookings).Error
	return
}
