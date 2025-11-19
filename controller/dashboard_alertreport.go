package controller

import (
	"roomres/action"
	"roomres/rrcontext"
)

type AlertReportController struct {
	Context           *rrcontext.Context
	AlertReportAction *action.AlertReportAction
}

func NewAlertReportController(context *rrcontext.Context) *AlertReportController {
	return &AlertReportController{
		Context:           context,
		AlertReportAction: action.NewAlertReportAction(context),
	}
}

func (m *AlertReportController) GetAlertReport() *JsonResponse {

	return &JsonResponse{
		Body:  m.AlertReportAction.GetAlertReport(),
		Error: nil,
	}
}
