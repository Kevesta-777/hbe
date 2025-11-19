package controller

import (
	"roomres/action"
	"roomres/rrcontext"
)

type AcquisitionSourceController struct {
	Context *rrcontext.Context

	AcquisitionSourceAction *action.AcquisitionSourceAction
}

func NewAcquisitionSourceController(context *rrcontext.Context) *AcquisitionSourceController {
	return &AcquisitionSourceController{
		Context: context,

		AcquisitionSourceAction: action.NewAcquisitionSourceAction(context),
	}
}

func (m *AcquisitionSourceController) List() *JsonResponse {

	acquisitionsources := m.AcquisitionSourceAction.List()

	return &JsonResponse{
		Body: acquisitionsources,
	}
}
