package action

func (m *AgencyAction) UpdateDup(userId int, agentId int) error {

	error := m.UserRoomresRepository.UpdateDup(userId, agentId)
	return error

}
