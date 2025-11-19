package action

import (
	"roomres/action/auth"
	"roomres/model"
	"roomres/rrcontext"
	"roomres/utils"

	"roomres/repository"
)

type AgentExtendProfileAction struct {
	Context *rrcontext.Context

	UserProfileExtendRepository repository.IUserProfileExtendRepository
	AuthAction                  *auth.AuthAction
}

func NewAgentExtendProfileAction(context *rrcontext.Context) *AgentExtendProfileAction {

	return &AgentExtendProfileAction{
		Context: context,

		UserProfileExtendRepository: context.RepositoryFactory.CreateUserProfileExtendRepository(),
		AuthAction:                  auth.NewAuthAction(context),
	}
}

func (m *AgentExtendProfileAction) AddAgentExtendProfile(request *model.UserProfileExtend) *model.UserProfileExtend {

	agent := &repository.UserProfileExtend{
		Id:                request.Id,
		AgencyId:          request.AgencyId,
		UserId:            request.UserId,
		TravelType:        request.TravelType,
		DestinationBook:   request.DestinationBook,
		DestinationTravel: request.DestinationTravel,
		NumberOfBookings:  request.NumberOfBookings,
		Birthday:          utils.ConvertStringToTimeWithFormat(request.Birthday, utils.LayoutYYYYMMDD),
		Country:           request.Country,
		State:             request.State,
		Residence:         request.Residence,
		StageOfCompletion: request.StageOfCompletion,
	}

	result := m.UserProfileExtendRepository.Save(agent)

	request.Id = result.Id
	request.AgencyId = result.AgencyId
	request.UserId = result.UserId
	request.TravelType = result.TravelType
	request.DestinationBook = result.DestinationBook
	request.DestinationTravel = result.DestinationTravel
	request.NumberOfBookings = result.NumberOfBookings
	request.Birthday = result.Birthday.String()
	request.Country = result.Country
	request.State = result.State
	request.Residence = result.Residence
	request.StageOfCompletion = result.StageOfCompletion

	return request
}

func (m *AgentExtendProfileAction) GetAgentExtendProfile(request *model.UserProfileExtendRequest) *model.UserProfileExtend {

	result := m.UserProfileExtendRepository.Get(request.UserId, request.AgencyId)
	if result == nil {
		return nil
	}
	response := &model.UserProfileExtend{}
	response.Id = result.Id
	response.AgencyId = result.AgencyId
	response.UserId = result.UserId
	response.TravelType = result.TravelType
	response.DestinationBook = result.DestinationBook
	response.DestinationTravel = result.DestinationTravel
	response.NumberOfBookings = result.NumberOfBookings
	response.Birthday = result.Birthday.String()
	response.Country = result.Country
	response.State = result.State
	response.Residence = result.Residence
	response.StageOfCompletion = result.StageOfCompletion

	return response
}

func (m *AgentExtendProfileAction) ListState(request *model.StateRequest) []*model.State {

	states := []*model.State{}

	items := m.UserProfileExtendRepository.ListState(request.CountryCode)

	for _, item := range items {
		state := &model.State{
			Id:          item.Id,
			CountryCode: item.CountryCode,
			State:       item.State,
		}
		states = append(states, state)
	}

	return states
}
