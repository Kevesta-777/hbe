package action

import (
	"fmt"
	"roomres/action/auth"
	"roomres/action/email"
	"roomres/action/margin"
	"roomres/model"
	"roomres/rrcontext"

	"roomres/repository"
)

type AgentAction struct {
	Context *rrcontext.Context

	UserRepository         repository.IUserRepository
	AgencyRepository       repository.IAgencyRepository
	UserSaleTierRepository repository.IUserSaleTierRepository
	AuthAction             *auth.AuthAction
	EmailAction            *email.EmailAction
	MarginAction           *margin.MarginAction
	EventAction            *EventAction
	MfaAction              *MfaAction
}

func NewAgentAction(context *rrcontext.Context) *AgentAction {

	return &AgentAction{
		Context: context,

		UserRepository:         context.RepositoryFactory.CreateUserRepository(),
		AgencyRepository:       context.RepositoryFactory.CreateAgencyRepository(),
		UserSaleTierRepository: context.RepositoryFactory.CreateUserSaleTierRepository(),
		AuthAction:             auth.NewAuthAction(context),
		EmailAction:            email.NewEmailAction(context),
		MarginAction:           margin.NewMarginAction(context),
		EventAction:            NewEventAction(context),
		MfaAction:              NewMfaAction(context),
	}
}

func (m *AgentAction) GetAgent(request *model.AgentSearchRequest) *model.UserDetail {

	id := request.Id
	res := m.UserRepository.Get(id)
	agency := m.AgencyRepository.Get(res.AgencyId)

	agent := m.CreateUserDetail(res, agency)

	return agent
}

func (m *AgentAction) UpdateAgent(request *model.PermissionRequest) *model.UserDetail {

	res := m.UserRepository.Get(request.UserId)
	res.PermissionObject.Permissions = request.Permissions
	user := m.UserRepository.UpdatePermission(res)

	agency := m.AgencyRepository.Get(user.AgencyId)

	agent := m.CreateUserDetail(user, agency)

	return agent
}

func (m *AgentAction) CreateUserDetail(user *repository.User, agency *repository.Agency) *model.UserDetail {

	return &model.UserDetail{
		Id:                   user.Id,
		FirstName:            user.FirstName,
		LastName:             user.LastName,
		Email:                user.Email,
		Phone:                user.Phone,
		AllowUserPermissions: agency.AllowUserPermissions,
		Permissions:          user.PermissionObject.Permissions,
		AllPermissions:       m.GetPermissions(),
	}
}

func (m *AgentAction) GetPermissions() []*model.Permission {

	permissions := []*model.Permission{
		{
			Id:   1,
			Name: "Allow to use eNett",
		},
	}

	return permissions
}

func (m *AgentAction) GetMatrix(request *model.UserMatrixRequest) *model.UserMatrixResponse {

	profileId := request.ProfileId
	status := request.Status

	agentMatrix := &model.UserMatrixResponse{
		Cell1: &model.CellObject{
			NumAgents: m.UserRepository.GetSilverLargeSearches(profileId, status),
		},
		Cell2: &model.CellObject{
			NumAgents: m.UserRepository.GetGoldLargeSearches(profileId, status),
		},
		Cell3: &model.CellObject{
			NumAgents: m.UserRepository.GetPlatinumLargeSearches(profileId, status),
		},
		Cell4: &model.CellObject{
			NumAgents: m.UserRepository.GetSilverMediumSearches(profileId, status),
		},
		Cell5: &model.CellObject{
			NumAgents: m.UserRepository.GetGoldMediumSearches(profileId, status),
		},
		Cell6: &model.CellObject{
			NumAgents: m.UserRepository.GetPlatinumMediumSearches(profileId, status),
		},
		Cell7: &model.CellObject{
			NumAgents: m.UserRepository.GetSilverSmallSearches(profileId, status),
		},
		Cell8: &model.CellObject{
			NumAgents: m.UserRepository.GetGoldSmallSearches(profileId, status),
		},
		Cell9: &model.CellObject{
			NumAgents: m.UserRepository.GetPlatinumSmallSearches(profileId, status),
		},
	}
	return agentMatrix
}

func (m *AgentAction) GetAgencyUsers(request *model.UserSearchRequest) *model.UserSearchResponse {

	response := &model.UserSearchResponse{}

	users := m.UserRepository.ListByAgencyId(request.AgencyId)

	for _, user := range users {
		response.Users = append(response.Users, &model.User{
			Id:       user.Id,
			AgencyId: user.AgencyId,
			FullName: fmt.Sprintf("%s %s (%s)", user.FirstName, user.LastName, user.Email),
		})
	}

	return response
}

func (m *AgentAction) GetAgencyUsersWithAdmin() *model.UserSearchResponse {

	response := &model.UserSearchResponse{}

	users := m.UserRepository.ListByAgencyIdWithAdmin(m.Context.Agency.Id)

	for _, user := range users {
		response.Users = append(response.Users, &model.User{
			Id:       user.Id,
			AgencyId: user.AgencyId,
			FullName: fmt.Sprintf("%s %s (%s)", user.FirstName, user.LastName, user.Email),
		})
	}

	return response
}

func (m *AgentAction) UpdateUserQuoteCounters() {
	m.UserRepository.UpdateUserQuoteCounters()
}

func (m *AgentAction) UpdateUserBookingStatsAll() {

	m.UserRepository.UpdateUserLoyaltyPointsEarned()
	m.UserRepository.UpdateUserLoyaltyPointsSpent()
	m.UserRepository.UpdateUserBookingStats()
	m.UserRepository.UpdateUserBookingStats90Days()
	m.UserRepository.UpdateUserBookingStats7Days()
	m.UserRepository.UpdateUserSinceLastBooking()
}

func (m *AgentAction) MoveAgentToAnotherAgency(userId, agencyFromId, agencyToId int) error {
	return m.UserRepository.ChangeAgency(userId, agencyFromId, agencyToId)
}
