package model

import (
	"database/sql"
	"encoding/json"
	"roomres/repository"
)

type ItineraryRangeDb struct {
	ItineraryRange *repository.ItineraryRange

	Avaialbility *ItineraryRangeAvailability
}

func NewItineraryRangeDb(itineraryRange *repository.ItineraryRange) (*ItineraryRangeDb, error) {

	if !itineraryRange.Availability.Valid {
		return &ItineraryRangeDb{
			ItineraryRange: itineraryRange,
		}, nil
	}

	details, err := NewAvailabilityFromJson(itineraryRange.Availability.String)

	return &ItineraryRangeDb{
		ItineraryRange: itineraryRange,
		Avaialbility:   details,
	}, err
}

func NewAvailabilityFromJson(data string) (*ItineraryRangeAvailability, error) {

	var detail *ItineraryRangeAvailability

	err := json.Unmarshal([]byte(data), &detail)

	return detail, err
}

func (m *ItineraryRangeDb) UpdateAvailabilityData() error {

	data, err := json.Marshal(m.Avaialbility)

	if err != nil {
		return err
	}

	m.ItineraryRange.Availability = sql.NullString{
		String: string(data),
		Valid:  true,
	}

	return nil
}
