package controller

import (
	"roomres/action"
	auth2 "roomres/action/auth"
	"roomres/model"
	"roomres/model/agencyprofile"
	"roomres/rrcontext"
)

type AuthController struct {
	Context *rrcontext.Context

	AuthAction       *action.AuthAction
	AuthActionSystem *auth2.AuthAction
}

func NewAuthController(context *rrcontext.Context) *AuthController {
	return &AuthController{
		Context:          context,
		AuthAction:       action.NewAuthAction(context),
		AuthActionSystem: auth2.NewAuthAction(context),
	}
}

func (m *AuthController) Login(request *model.AuthRequest, authKey string) *JsonResponse {

	return &JsonResponse{
		Body:  m.AuthAction.Login(request, authKey),
		Error: nil,
	}
}

func (m *AuthController) ActivateUserAccount(request *agencyprofile.UserActiveAccountRequest, authKey string) *JsonResponse {

	var agencyBasic = m.AuthActionSystem.GetAgencyBasic(request.AgencyId)

	if agencyBasic == nil {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	response := m.AuthAction.ActivateUserAccount(request, authKey)

	if response.Error != "" {
		return &JsonResponse{
			Error: &JsonResponseError{Message: response.Error},
		}
	}

	return &JsonResponse{
		Body:  response,
		Error: nil,
	}
}

func (m *AuthController) ResetPasswordEmail(request *agencyprofile.ResetPasswordEmailRequest) *JsonResponse {

	response := m.AuthAction.ResetPasswordEmail(request)

	if response.Error != "" {
		return &JsonResponse{
			Error: &JsonResponseError{Message: response.Error},
		}
	}

	return &JsonResponse{
		Body:  response,
		Error: nil,
	}
}

func (m *AuthController) ResetPassword(request *agencyprofile.ResetPasswordRequest) *JsonResponse {

	response := m.AuthAction.ResetPassword(request)

	if response.Error != "" {
		return &JsonResponse{
			Error: &JsonResponseError{Message: response.Error},
		}
	}

	return &JsonResponse{
		Body:  response,
		Error: nil,
	}
}
