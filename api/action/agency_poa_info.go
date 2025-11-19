package action

import (
	. "roomres/api/model"
	//rrcontext "roomres/rrcontext"
)

func (m *AgencyAction) GetAgencyPoaData(id int) (*AgencyPoaData, error) {

	agencyPoaData := &AgencyPoaData{}

	agencyResult, err := m.AgencyRepository.Find(id)

	agencyPoaData.Id = agencyResult.Id
	agencyPoaData.FinanceContact = agencyResult.FinanceContact
	agencyPoaData.FinanceEmail = agencyResult.FinanceEmail

	return agencyPoaData, err
}

func (m *AgencyAction) SaveAgencyPoaData(agency *AgencyPoaData) error {

	agencyOld, err := m.AgencyRepository.Find(agency.Id)
	if err != nil {
		return err
	}
	agencyPoaData := &AgencyPoaData{}
	agencyPoaData.Id = agencyOld.Id
	agencyPoaData.FinanceContact = agency.FinanceContact
	agencyPoaData.FinanceEmail = agency.FinanceEmail

	return m.AgencyRepository.UpdatePoaData(agencyPoaData)
}
