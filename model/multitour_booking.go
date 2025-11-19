package model

import (
	"database/sql"
	"encoding/json"
	"roomres/repository"
)

type MultiTourBookingDb struct {
	Booking *repository.Booking

	Details *MultiTourDetails
}

type MultiTourBookingDb2 struct {
	Booking *repository.Booking

	Details *MultiTourDetailsForAdmin
}

func NewMultiTourBookingDbFromBooking(booking *repository.Booking) (*MultiTourBookingDb, error) {

	if !booking.ActivityDetails.Valid {
		return &MultiTourBookingDb{
			Booking: booking,
		}, nil
	}

	details, err := NewMultiTourDetailsFromJson(booking.ActivityDetails.String)

	return &MultiTourBookingDb{
		Booking: booking,
		Details: details,
	}, err
}

func NewMultiTourBookingDbFromBooking2(booking *repository.Booking) (*MultiTourBookingDb2, error) {

	if !booking.ActivityDetails.Valid {
		return &MultiTourBookingDb2{
			Booking: booking,
		}, nil
	}

	details, err := NewMultiTourDetailsFromJson2(booking.ActivityDetails.String)

	return &MultiTourBookingDb2{
		Booking: booking,
		Details: details,
	}, err
}

func NewMultiTourDetailsFromJson(data string) (*MultiTourDetails, error) {

	var multitourDetails *MultiTourDetails

	err := json.Unmarshal([]byte(data), &multitourDetails)

	return multitourDetails, err
}

func (m *MultiTourBookingDb) UpdateMultiTourDetailsBookingData() error {

	data, err := json.Marshal(m.Details)

	if err != nil {
		return err
	}

	m.Booking.ActivityDetails = sql.NullString{
		String: string(data),
		Valid:  true,
	}

	return nil
}

func NewMultiTourDetailsFromJson2(data string) (*MultiTourDetailsForAdmin, error) {

	var multitourDetails *MultiTourDetailsForAdmin

	err := json.Unmarshal([]byte(data), &multitourDetails)

	return multitourDetails, err
}
