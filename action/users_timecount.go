package action

import (
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
)

type UsersTimecountAction struct {
	Context                  *rrcontext.Context
	UsersTimecountRepository repository.IUsersTimecountRepository
}

func NewUsersTimecountAction(context *rrcontext.Context) *UsersTimecountAction {

	return &UsersTimecountAction{
		Context:                  context,
		UsersTimecountRepository: context.RepositoryFactory.CreateUsersTimecountRepository(),
	}
}

func (m *UsersTimecountAction) ListAll(request *model.UsersTimecountSearchRequest) []*model.UsersTimecount {

	response := []*model.UsersTimecount{}

	dashboardreports := m.UsersTimecountRepository.ListAll(request.DateFrom, request.DateTo)

	for _, dashboardreport := range dashboardreports {
		response = append(response, &model.UsersTimecount{
			UserId:      dashboardreport.UserId,
			StatCounter: dashboardreport.StatCounter,
			FirstName:   dashboardreport.FirstName,
			LastName:    dashboardreport.LastName,
			Email:       dashboardreport.Email,
		})
	}

	return response
}
