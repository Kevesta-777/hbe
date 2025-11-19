package controller

import (
	"roomres/action"
	"roomres/hbemodels/models"
	"roomres/rrcontext"
)

type HbeNotificationController struct {
	Context *rrcontext.Context

	HbeNotificationAction *action.HbeNotificationAction
}

func NewHbeNotificationController(context *rrcontext.Context) *HbeNotificationController {
	return &HbeNotificationController{
		Context:               context,
		HbeNotificationAction: action.NewHbeNotificationAction(context),
	}
}

func (m *HbeNotificationController) Receive(authorizationToken string, request *models.Event) *JsonResponse {

	if !m.HbeNotificationAction.CheckAuthorizationToken(authorizationToken, request) {

		return &JsonResponse{
			Body:  nil,
			Error: &JsonResponseError{Message: "400"},
		}
	}

	m.HbeNotificationAction.Receive(request)

	return &JsonResponse{
		Body:  nil,
		Error: nil,
	}
}
