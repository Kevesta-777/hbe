package repository

import (
	"database/sql"
	"time"
)

type BookingSupplierInfo struct {
	BookingId      int             `gorm:"primary_key;column:booking_id"`
	SupplierTotal  sql.NullFloat64 `gorm:"column:supplier_total"`
	SupplierStatus sql.NullString  `gorm:"column:supplier_status"`
	UpdatedAt      time.Time       `gorm:"column:updated_at"`
}

func (m *BookingSupplierInfo) TableName() string {
	return "bookingsupplierinfo"
}


type IBookingSupplierInfoRepository interface {
	IBaseRepository

	Get(bookingId int) *BookingSupplierInfo
	Update(booking *BookingSupplierInfo) *BookingSupplierInfo
	Create(booking *BookingSupplierInfo) *BookingSupplierInfo
	Delete(bookingId int) (err error)
}

type BookingSupplierInfoRepository struct {
	BaseRepository
}

func NewBookingSupplierInfoRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *BookingSupplierInfoRepository {

	rep := &BookingSupplierInfoRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *BookingSupplierInfoRepository) Get(bookingId int) *BookingSupplierInfo {

	ormDb := m.GetConnection()

	var booking  = &BookingSupplierInfo{}

	notFound := ormDb.Where(bookingId).First(booking).RecordNotFound()

	if notFound {
		return nil
	} else {
		return booking
	}
}

func (m *BookingSupplierInfoRepository) Update(booking *BookingSupplierInfo) *BookingSupplierInfo {

	ormDb := m.GetConnection()

	ormDb.Save(booking)

	return booking
}

func (m *BookingSupplierInfoRepository) Create(booking *BookingSupplierInfo) *BookingSupplierInfo {

	ormDb := m.GetConnection()

	ormDb.Create(booking)

	return booking

}

func (m *BookingSupplierInfoRepository) Delete(bookingId int) (err error) {

	ormDb := m.GetConnection()

	err = ormDb.Where(bookingId).Delete(&BookingSupplierInfo{}).Error

	return
}