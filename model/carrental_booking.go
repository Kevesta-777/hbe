package model

import (
	"database/sql"
	"encoding/json"
	"roomres/repository"
)

type CarRentalBookingDb struct {
	Booking *repository.Booking

	Details *CarRentalDetails
}

func NewCarRentalBookingDbFromBooking(booking *repository.Booking) (*CarRentalBookingDb, error) {

	if !booking.ActivityDetails.Valid {
		return &CarRentalBookingDb{
			Booking: booking,
		}, nil
	}

	details, err := NewCarRentalDetailsFromJson(booking.ActivityDetails.String)

	return &CarRentalBookingDb{
		Booking: booking,
		Details: details,
	}, err
}

func NewCarRentalDetailsFromJson(data string) (*CarRentalDetails, error) {

	var carrentalDetails *CarRentalDetails

	err := json.Unmarshal([]byte(data), &carrentalDetails)

	return carrentalDetails, err
}

func (m *CarRentalBookingDb) UpdateCarRentalDetailsBookingData() error {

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
