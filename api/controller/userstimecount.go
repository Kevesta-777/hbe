package controller

import (
	"net/http"
	rrcontroller "roomres/controller"

	rrmodel "roomres/model"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type UsersTimecountController struct {
	Context    echo.Context
	Controller *rrcontroller.UsersTimecountController
}

func NewUsersTimecountController(context echo.Context, rrContext *rrcontext.Context) *UsersTimecountController {
	return &UsersTimecountController{
		Context:    context,
		Controller: rrcontroller.NewUsersTimecountController(rrContext),
	}
}

func (m *UsersTimecountController) ListAll() error {

	request := &rrmodel.UsersTimecountSearchRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.ListAll(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
