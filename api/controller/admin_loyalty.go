package controller

import (
	"net/http"
	rrcontroller "roomres/controller"
	"roomres/model/loyalty"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type AdminLoyaltyController struct {
	Context    echo.Context
	Controller *rrcontroller.AdminLoyaltyController
}

func NewAdminLoyaltyController(context echo.Context, rrContext *rrcontext.Context) *AdminLoyaltyController {
	return &AdminLoyaltyController{
		Context:    context,
		Controller: rrcontroller.NewAdminLoyaltyController(rrContext),
	}
}

func (m *AdminLoyaltyController) GetLoyaltyReport() error {

	request := &loyalty.AdminLoyaltyRequest{}
	if err := m.Context.Bind(request); err != nil {

		return err
	}

	response := m.Controller.GetAdminLoyalty(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AdminLoyaltyController) ListLoyaltyReport() error {

	request := &loyalty.LoyaltyReportSearch{}

	request.Offset = 0
	request.Limit = 10

	if err := m.Context.Bind(request); err != nil {

		return err
	}

	response := m.Controller.ListLoyaltyReport(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
