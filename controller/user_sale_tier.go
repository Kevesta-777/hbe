package controller

import (
	"roomres/model"
)

func (m *AgentController) ListUserSaleTier() []*model.UserSaleTier {

	return m.AgentAction.ListUserSaleTier()
}

func (m *AgentController) UpdateUserSaleTier(request *model.UserSaleTierRequest) bool {

	return m.AgentAction.UpdateUserSaleTier(request)
}
