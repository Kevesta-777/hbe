package controller

import (
	"roomres/action"
	rrmodel "roomres/model"
	"roomres/rrcontext"
)

type DashboardreportController struct {
	Context *rrcontext.Context

	DashboardreportAction *action.DashboardreportAction
}

func NewDashboardreportController(context *rrcontext.Context) *DashboardreportController {
	return &DashboardreportController{
		Context: context,

		DashboardreportAction: action.NewDashboardreportAction(context),
	}
}

func (m *DashboardreportController) ListAll() *JsonResponse {

	dashboardreports := m.DashboardreportAction.ListAll()

	return &JsonResponse{
		Body: dashboardreports,
	}
}

func (m *DashboardreportController) GetByType(request *rrmodel.DashboardreportGetTypeRequest) *JsonResponse {

	dashboardreport := m.DashboardreportAction.GetByType(request.ReportTypeId)

	if dashboardreport == nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body: dashboardreport,
	}
}

func (m *DashboardreportController) GetDashboardBookingStatusesReport(request *rrmodel.DashboardStatusesReportRequest) *JsonResponse {

	dashboardreports := m.DashboardreportAction.GetDashboardBookingStatusesReport(request)

	return &JsonResponse{
		Body: dashboardreports,
	}
}
