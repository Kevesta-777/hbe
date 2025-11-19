package controller

import (
	"roomres/action"
	"roomres/rrcontext"
)

type CountryStateController struct {
	Context *rrcontext.Context

	CountryStateAction *action.CountryStateAction
}

func NewCountryStateController(context *rrcontext.Context) *CountryStateController {
	return &CountryStateController{
		Context: context,

		CountryStateAction: action.NewCountryStateAction(context),
	}
}

func (m *CountryStateController) ListStatesByCountryCode(country_code string) *JsonResponse {

	countrystates := m.CountryStateAction.ListStatesByCountryCode(country_code)

	return &JsonResponse{
		Body: countrystates,
	}
}
