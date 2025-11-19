package controller

import (
	"net/http"
	rrcontroller "roomres/controller"
	"roomres/model"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type PendoController struct {
	Context    echo.Context
	Controller *rrcontroller.PendoController
}

func NewPendoController(context echo.Context, rrContext *rrcontext.Context) *PendoController {
	return &PendoController{
		Context:    context,
		Controller: rrcontroller.NewPendoController(rrContext),
	}
}

func (m *PendoController) CheckUserTracking() error {

	request := &model.CheckUserTrackingRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CheckUserTracking(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
