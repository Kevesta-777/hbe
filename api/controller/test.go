package controller

import (
	"net/http"

	rrcontroller "roomres/controller"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type TestController struct {
	Context    echo.Context
	Controller *rrcontroller.TestController
}

func NewTestController(context echo.Context, rrContext *rrcontext.Context) *TestController {
	return &TestController{
		Context:    context,
		Controller: rrcontroller.NewTestController(rrContext),
	}
}

func (m *TestController) Test() error {

	m.Controller.Test()

	return m.Context.JSON(http.StatusOK, []byte{})
}

func (m *TestController) TestEmail() error {

	m.Controller.TestEmail()

	return m.Context.JSON(http.StatusOK, []byte{})
}

func (m *TestController) TestTransferEmail() error {

	m.Controller.TestTransferEmail()

	return m.Context.JSON(http.StatusOK, []byte{})
}
