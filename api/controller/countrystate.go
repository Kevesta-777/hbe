package controller

import (
	"net/http"

	rrcontroller "roomres/controller"

	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type CountryStateController struct {
	Context    echo.Context
	Controller *rrcontroller.CountryStateController
}

func NewCountryStateController(context echo.Context, rrContext *rrcontext.Context) *CountryStateController {
	return &CountryStateController{
		Context:    context,
		Controller: rrcontroller.NewCountryStateController(rrContext),
	}
}

func (m *CountryStateController) ListStatesByCountryCode() error {

	country_code := m.Context.Param("country_code")
	response := m.Controller.ListStatesByCountryCode(country_code)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
