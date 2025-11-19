package repository

import (
	"roomres/utils"
	"time"
)

type PayableInvoice struct {
	Id        int            `json:"id" gorm:"primary_key;column:id"`
	BookingId int            `json:"bookingId" gorm:"column:booking_id"`
	Amount    float32        `json:"amount" gorm:"column:amount"`
	PaidAt    utils.NullTime `json:"paid_at" gorm:"column:paid_at"`
	CreatedAt time.Time      `json:"created_at" gorm:"column:created_at"`
}

type PayableInvoiceRepository struct {
	BaseRepository
}

func (m *PayableInvoice) TableName() string {
	return "payable_invoice"
}

func (m *PayableInvoiceRepository) GetByBookingId(bookingId int) []*PayableInvoice {

	ormDb := m.GetConnection()
	var payableInvoices []*PayableInvoice
	ormDb.Where("booking_id=?", bookingId).Find(&payableInvoices)
	return payableInvoices

}

type IPayableInvoiceRepository interface {
	Get(id int) *PayableInvoice
	Save(payableInvoice *PayableInvoice) *PayableInvoice
	GetByBookingId(bookingId int) []*PayableInvoice
}

func (m *PayableInvoiceRepository) Get(id int) *PayableInvoice {

	ormDb := m.GetConnection()

	var payableInvoice PayableInvoice

	if ormDb.First(&payableInvoice, id).RecordNotFound() {
		return nil
	} else {
		return &payableInvoice
	}
}

func (m *PayableInvoiceRepository) Save(payableInvoice *PayableInvoice) *PayableInvoice {

	ormDb := m.GetConnection()

	currentRecord := m.Get(payableInvoice.Id)

	if currentRecord == nil {
		ormDb.Create(payableInvoice)
	} else {
		ormDb.Save(payableInvoice)
	}

	return payableInvoice
}

func NewPayableInvoiceRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *PayableInvoiceRepository {

	rep := &PayableInvoiceRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}
