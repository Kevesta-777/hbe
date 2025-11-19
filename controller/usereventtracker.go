package controller

import (
	"roomres/action"
	"roomres/model"
	"roomres/rrcontext"
)

type UserEventTrackerController struct {
	Context                *rrcontext.Context
	UserEventTrackerAction *action.UserEventTrackerAction
}

func NewUserEventTrackerController(context *rrcontext.Context) *UserEventTrackerController {
	return &UserEventTrackerController{
		Context:                context,
		UserEventTrackerAction: action.NewUserEventTrackerAction(context),
	}
}

func (m *UserEventTrackerController) CreateUserEventTracker(request *model.UserEventTracker) *JsonResponse {

	if request.AgencyId != m.Context.Agency.Id || request.UserId != m.Context.User.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.UserEventTrackerAction.CreateUserEventTracker(request),
		Error: nil,
	}
}
