package controller

import (
	"net/http"
	rrcontroller "roomres/controller"
	rrmodel "roomres/model"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type DashboardreportController struct {
	Context    echo.Context
	Controller *rrcontroller.DashboardreportController
}

func NewDashboardreportController(context echo.Context, rrContext *rrcontext.Context) *DashboardreportController {
	return &DashboardreportController{
		Context:    context,
		Controller: rrcontroller.NewDashboardreportController(rrContext),
	}
}

func (m *DashboardreportController) GetByType() error {
	request := &rrmodel.DashboardreportGetTypeRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetByType(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *DashboardreportController) ListAll() error {

	response := m.Controller.ListAll()

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}


func (m *DashboardreportController) GetDashboardBookingStatusesReport() error {

	request := &rrmodel.DashboardStatusesReportRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetDashboardBookingStatusesReport(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
