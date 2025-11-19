package controller

import (
	"net/http"

	rrcontroller "roomres/controller"
	rrmodel "roomres/model"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type AdminProviderlogController struct {
	Context    echo.Context
	Controller *rrcontroller.ProviderlogController
}

func NewProviderlogController(context echo.Context, rrContext *rrcontext.Context) *AdminProviderlogController {
	return &AdminProviderlogController{
		Context:    context,
		Controller: rrcontroller.NewProviderlogController(rrContext),
	}
}

func (m *AdminProviderlogController) GetProviderlogs() error {
	searchItem := &rrmodel.ProviderlogSearch{}

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	response := m.Controller.GetProviderlogs(searchItem)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AdminProviderlogController) GetProviderActionLog() error {

	searchItem := &rrmodel.ProviderActionLogSearch{}
	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}
	response := m.Controller.GetProviderActionLog(searchItem)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
