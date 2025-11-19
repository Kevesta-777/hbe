package controller

import (
	"net/http"

	rrcontroller "roomres/controller"
	"roomres/model"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type DashboardController struct {
	Context    echo.Context
	Controller *rrcontroller.DashboardController
}

func NewDashboardController(context echo.Context, rrContext *rrcontext.Context) *DashboardController {
	return &DashboardController{
		Context:    context,
		Controller: rrcontroller.NewDashboardController(rrContext),
	}
}

func (m *DashboardController) GetDashboardInfo() error {

	request := &model.DashboardRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetDashboardInfo(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
