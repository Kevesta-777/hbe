package controller

import (
	"net/http"

	rrcontroller "roomres/controller"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type IpResolutionController struct {
	Context    echo.Context
	Controller *rrcontroller.IpResolutionController
}

func NewIpResolutionController(context echo.Context, rrContext *rrcontext.Context) *IpResolutionController {
	return &IpResolutionController{
		Context:    context,
		Controller: rrcontroller.NewIpResolutionController(rrContext),
	}
}

func (m *IpResolutionController) ResolveCountryByCloudFrontHeader() error {

	//
	// defer RecoverControllerError()()

	/*defer func() {
		if err := recover(); err != nil {

			fmt.Printf("PANIC ! \n")

			return
			//fmt.Printf("%s", errors.Wrap(err, 2).ErrorStack())
		}
	}()*/


	/*
	k := 1

	_ = 1/(1-k)
	*/
	/*
	go func() {

		defer RecoverControllerError()()

		var qqq *IpResolutionController

		_=qqq.Context

	}()*/



	response := m.Controller.ResolveCountryByCloudFrontHeader()

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
