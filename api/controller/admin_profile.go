package controller

import (
	"net/http"
	rrcontroller "roomres/controller"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type AdminProfileController struct {
	Context    echo.Context
	RRContext  *rrcontext.Context
	Controller *rrcontroller.ProfileController
}

func NewProfileController(context echo.Context, rrContext *rrcontext.Context) *AdminProfileController {
	return &AdminProfileController{
		Context:    context,
		RRContext:  rrContext,
		Controller: rrcontroller.NewProfileController(rrContext),
	}
}

func (m *AdminProfileController) GetAllProfiles() error {

	response := m.Controller.GetAllProfiles()

	return m.Context.JSON(http.StatusOK, response)
}
