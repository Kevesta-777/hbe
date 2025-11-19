package repository

import (
	"time"
)

type PayableInvoicePoa struct {
	Id int `json:"id" gorm:"primary_key;column:id"`
	// PaidAt      utils.NullTime `json:"paid_at" gorm:"column:paid_at"`
	DateValue time.Time `json:"date_value" gorm:"column:date_value"`
}

func (m *PayableInvoicePoa) TableName() string {
	return "poa_date"
}

type IPayableInvoicePoaRepository interface {
	// Get(id int) *PayableInvoicePoa
	List() []*PayableInvoicePoa
	GetByReportDate(reportDate time.Time) *PayableInvoicePoa
}

func (m *PayableInvoicePoaRepository) List() []*PayableInvoicePoa {

	ormDb := m.GetConnection()
	var payableInvoicePoas []*PayableInvoicePoa

	ormDb.Order("date_value ASC").Find(&payableInvoicePoas)

	return payableInvoicePoas
}

func (m *PayableInvoicePoaRepository) GetByReportDate(reportDate time.Time) *PayableInvoicePoa {

	ormDb := m.GetConnection()
	var payableInvoicePoas []*PayableInvoicePoa

	ormDb.Where("date_value <= ?", reportDate).Order("date_value DESC").Limit(1).Find(&payableInvoicePoas)

	if len(payableInvoicePoas) > 0 {
		return payableInvoicePoas[0]
	}

	return nil
}

type PayableInvoicePoaRepository struct {
	BaseRepository
}

func NewPayableInvoicePoaRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *PayableInvoicePoaRepository {

	rep := &PayableInvoicePoaRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}
