package repository

import (
	"time"
)

type BookingError struct {
	BookingId       int       `json:"bookingId" gorm:"column:booking_id"`
	ResponseMessage string    `json:"responseMessage" gorm:"column:response_message"`
	CreatedAt       time.Time `json:"createdAt" gorm:"column:created_at"`
}

func (m *BookingError) TableName() string {
	return "bookingerror"
}

type IBookingErrorRepository interface {
	Create(bookingError *BookingError) error
	Update(bookingError *BookingError) error
	Find(bookingId int) []*BookingError
}

type BookingErrorRepository struct {
	BaseRepository
}

func NewBookingErrorRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *BookingErrorRepository {

	rep := &BookingErrorRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *BookingErrorRepository) Create(data *BookingError) error {

	ormDb := m.GetConnection()

	return ormDb.Save(data).Error
}

func (m *BookingErrorRepository) Update(data *BookingError) error {

	ormDb := m.GetConnection()

	return ormDb.Save(data).Error
}

func (m *BookingErrorRepository) Find(bookingId int) []*BookingError {
	ormDb := m.GetConnection()

	var result []*BookingError

	ormDb.Where(`booking_id=?`, bookingId).Find(&result)

	return result
}
