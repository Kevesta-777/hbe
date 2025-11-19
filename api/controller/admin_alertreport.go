package controller

import (
	"net/http"

	rrcontroller "roomres/controller"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type AdminAlertReportController struct {
	Context    echo.Context
	Controller *rrcontroller.AlertReportController
}

func NewAlertReportController(context echo.Context, rrContext *rrcontext.Context) *AdminAlertReportController {
	return &AdminAlertReportController{
		Context:    context,
		Controller: rrcontroller.NewAlertReportController(rrContext),
	}
}

func (m *AdminAlertReportController) GetAlertReport() error {

	response := m.Controller.GetAlertReport()

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
