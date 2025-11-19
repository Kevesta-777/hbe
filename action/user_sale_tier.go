package action

import (
	"roomres/model"
)

func (m *AgentAction) ListUserSaleTier() []*model.UserSaleTier {

	userSaleTiers := []*model.UserSaleTier{}

	items := m.UserSaleTierRepository.List()

	for _, item := range items {
		userSaleTiers = append(userSaleTiers, &model.UserSaleTier{
			Id:   item.Id,
			Name: item.Name,
		})
	}

	return userSaleTiers

}

func (m *AgentAction) UpdateUserSaleTier(req *model.UserSaleTierRequest) bool {

	item := m.UserSaleTierRepository.Update(req.UserId, req.AgencyId, req.UserSaleTierId)

	return item

}
