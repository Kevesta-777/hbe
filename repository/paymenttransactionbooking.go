package repository

import "time"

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
}

type PaymentTransactionBookingRepository struct {
	BaseRepository
}

func NewPaymentTransactionBookingRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *PaymentTransactionBookingRepository {

	rep := &PaymentTransactionBookingRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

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
