package controller

import (
	"fmt"
	"net/http"
	rrcontroller "roomres/controller"
	"roomres/hbemodels/models"

	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type HbeNotificationController struct {
	Context    echo.Context
	Controller *rrcontroller.HbeNotificationController
}

func NewHbeNotificationController(context echo.Context, rrContext *rrcontext.Context) *HbeNotificationController {
	return &HbeNotificationController{
		Context:    context,
		Controller: rrcontroller.NewHbeNotificationController(rrContext),
	}
}

func (m *HbeNotificationController) Receive() error {

	request := &models.Event{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	fmt.Println("Authorization>", m.Context.Request().Header.Get("Authorization"), "<")

	result := m.Controller.Receive(m.Context.Request().Header.Get("Authorization"), request)

	if result.Error == nil {
		return m.Context.JSON(http.StatusOK, nil)
	} else if result.Error.Message == "400" {
		return m.Context.JSON(http.StatusBadRequest, nil)
	}

	return m.Context.JSON(http.StatusInternalServerError, nil)
}
