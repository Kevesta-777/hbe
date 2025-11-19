package bookingnotification

import (
	"encoding/json"
	"roomres/repository"
)

type BookingNotificationDb struct {
	BookingNotification *repository.BookingNotification

	Details *BookingNotificationDetails
}

func NewBookingNotificationDbFromBookingNotification(bookingNotification *repository.BookingNotification) (*BookingNotificationDb, error) {

	if bookingNotification.EventDetails == "" {
		return &BookingNotificationDb{
			BookingNotification: bookingNotification,
		}, nil
	}

	details, err := NewBookingNotificationDbFromJson(bookingNotification.EventDetails)

	return &BookingNotificationDb{
		BookingNotification: bookingNotification,
		Details:             details,
	}, err
}

func NewBookingNotificationDbFromJson(data string) (*BookingNotificationDetails, error) {

	var bookingNotificationDetails *BookingNotificationDetails

	err := json.Unmarshal([]byte(data), &bookingNotificationDetails)

	return bookingNotificationDetails, err
}

func (m *BookingNotificationDb) UpdateBookingNotificationData() error {

	data, err := json.Marshal(m.Details)

	if err != nil {
		return err
	}

	m.BookingNotification.EventDetails = string(data)

	return nil
}
