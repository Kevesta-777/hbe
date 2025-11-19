package model

import (
	"database/sql"
	"encoding/json"
	"roomres/repository"
)

type AttractionBookingDb struct {
	Booking *repository.Booking

	Details *AttractionDetails
}

func NewAttractionBookingDbFromBooking(booking *repository.Booking) (*AttractionBookingDb, error) {

	if !booking.ActivityDetails.Valid {
		return &AttractionBookingDb{
			Booking: booking,
		}, nil
	}

	details, err := NewAttractionDetailsFromJson(booking.ActivityDetails.String)

	return &AttractionBookingDb{
		Booking: booking,
		Details: details,
	}, err
}

func NewAttractionDetailsFromJson(data string) (*AttractionDetails, error) {

	var attractionDetails *AttractionDetails

	err := json.Unmarshal([]byte(data), &attractionDetails)

	return attractionDetails, err
}

func (m *AttractionBookingDb) UpdateAttractionDetailsBookingData() error {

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
