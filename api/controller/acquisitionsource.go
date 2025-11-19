package controller

import (
	"net/http"

	rrcontroller "roomres/controller"

	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type AcquisitionSourceController struct {
	Context    echo.Context
	Controller *rrcontroller.AcquisitionSourceController
}

func NewAcquisitionSourceController(context echo.Context, rrContext *rrcontext.Context) *AcquisitionSourceController {
	return &AcquisitionSourceController{
		Context:    context,
		Controller: rrcontroller.NewAcquisitionSourceController(rrContext),
	}
}

func (m *AcquisitionSourceController) List() error {

	response := m.Controller.List()

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
