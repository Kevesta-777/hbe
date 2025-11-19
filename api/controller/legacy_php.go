package controller

import (
	"net/http"
	"roomres/model/php"

	rrcontroller "roomres/controller"

	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type LegacyPhpController struct {
	Context    echo.Context
	Controller *rrcontroller.LegacyPhpController
}

func NewLegacyPhpController(context echo.Context, rrContext *rrcontext.Context) *LegacyPhpController {
	return &LegacyPhpController{
		Context:    context,
		Controller: rrcontroller.NewLegacyPhpController(rrContext),
	}
}


func (m *LegacyPhpController) SendBookingConfirmation() error {

	request := &php.BookingConfirmationRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SendBookingConfirmation(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}


func (m *LegacyPhpController) SendAgencyRegistration() error {

	request := &php.AgencyRegistrationEmailRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SendAgencyRegistration(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *LegacyPhpController) SendAgentInvite() error {

	request := &php.AgentInviteEmailRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SendAgentInvite(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *LegacyPhpController) SendPasswordReset() error {

	request := &php.AgentPasswordResetEmailRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SendPasswordReset(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}