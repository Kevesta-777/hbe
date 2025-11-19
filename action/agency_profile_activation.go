package action

func (m *AgencyAction) SendProfileActivation(agencyId int) error {

	m.EmailAction.SendProfileActivation(agencyId)

	return nil
}
