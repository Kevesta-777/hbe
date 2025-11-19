package controller

import (
	"net/http"
	rrcontroller "roomres/controller"
	"roomres/model"
	"roomres/model/agencyprofile"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type AuthController struct {
	Context    echo.Context
	Controller *rrcontroller.AuthController
}

func NewWebAuthController(context echo.Context, rrContext *rrcontext.Context) *AuthController {
	return &AuthController{
		Context:    context,
		Controller: rrcontroller.NewAuthController(rrContext),
	}
}

func (m *AuthController) Login(authKey string) error {

	request := &model.AuthRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.Login(request, authKey)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AuthController) ActivateUserAccount(authKey string) error {

	request := &agencyprofile.UserActiveAccountRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.ActivateUserAccount(request, authKey)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response)
	}
}

func (m *AuthController) ResetPasswordEmail() error {

	request := &agencyprofile.ResetPasswordEmailRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.ResetPasswordEmail(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response)
	}
}

func (m *AuthController) ResetPassword() error {

	request := &agencyprofile.ResetPasswordRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.ResetPassword(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response)
	}
}
