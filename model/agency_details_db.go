package model

import (
	"database/sql"
	"encoding/json"
	"roomres/repository"
)

type AgencyDb struct {
	Agency *repository.Agency

	Details *AgencyDetails
}

func NewAgencyDbFromAgency(agency *repository.Agency) (*AgencyDb, error) {

	if !agency.AgencyDetails.Valid {
		return &AgencyDb{
			Agency: agency,
		}, nil
	}

	details, err := NewAgencyDetailsFromJson(agency.AgencyDetails.String)

	return &AgencyDb{
		Agency:  agency,
		Details: details,
	}, err
}

func NewAgencyDetailsFromJson(data string) (*AgencyDetails, error) {

	var AgencyDetails *AgencyDetails

	err := json.Unmarshal([]byte(data), &AgencyDetails)

	return AgencyDetails, err
}

func (m *AgencyDb) UpdateAgencyDetailsAgencyData() error {

	data, err := json.Marshal(m.Details)

	if err != nil {
		return err
	}

	m.Agency.AgencyDetails = sql.NullString{
		String: string(data),
		Valid:  true,
	}

	return nil
}
