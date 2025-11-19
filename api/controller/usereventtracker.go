package controller

import (
	"net/http"

	rrcontroller "roomres/controller"
	"roomres/model"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type UserEventTrackerController struct {
	Context    echo.Context
	Controller *rrcontroller.UserEventTrackerController
}

func NewUserEventTrackerController(context echo.Context, rrContext *rrcontext.Context) *UserEventTrackerController {
	return &UserEventTrackerController{
		Context:    context,
		Controller: rrcontroller.NewUserEventTrackerController(rrContext),
	}
}

func (m *UserEventTrackerController) CreateUserEventTrack() error {

	request := &model.UserEventTracker{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CreateUserEventTracker(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
