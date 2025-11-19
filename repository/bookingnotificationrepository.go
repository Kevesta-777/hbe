package repository

import (
	"database/sql"
	"time"
)

type BookingNotification struct {
	Id           int            `gorm:"primary_key;column:id"`
	BookingId    sql.NullInt64  `gorm:"column:booking_id"`
	BookingRef   sql.NullString `gorm:"column:booking_ref"`
	EventId      string         `gorm:"column:event_id"`
	EventDetails string         `gorm:"column:event_details"`
	CreatedAt    time.Time      `gorm:"column:created_at"`
}

func (m *BookingNotification) TableName() string {
	return "booking_notification"
}

type IBookingNotificationRepository interface {
	Save(bookingNotification *BookingNotification) error
}

type BookingNotificationRepository struct {
	BaseRepository
}

func NewBookingNotificationRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *BookingNotificationRepository {

	rep := &BookingNotificationRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *BookingNotificationRepository) Save(bookingNotification *BookingNotification) error {

	ormDb := m.GetConnection()

	return ormDb.Save(bookingNotification).Error
}
