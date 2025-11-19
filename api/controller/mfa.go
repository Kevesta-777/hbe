package controller

import (
	"net/http"
	rrcontroller "roomres/controller"
	"roomres/model"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type MfaController struct {
	Context    echo.Context
	Controller *rrcontroller.MfaController
}

func NewMfaController(context echo.Context, rrContext *rrcontext.Context) *MfaController {
	return &MfaController{
		Context:    context,
		Controller: rrcontroller.NewMfaController(rrContext),
	}
}

func (m *MfaController) SendCode() error {

	response := m.Controller.SendCode()

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *MfaController) SubmitCode() error {

	request := &model.SubmitCodeRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SubmitCode(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
