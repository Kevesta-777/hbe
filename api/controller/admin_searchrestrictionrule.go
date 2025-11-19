package controller

import (
	"net/http"
	rrcontroller "roomres/controller"
	"roomres/model"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type AdminSearchRulesController struct {
	Context    echo.Context
	Controller *rrcontroller.SearchRestrictionRuleController
}

func NewAdminSearchRulesController(context echo.Context, rrContext *rrcontext.Context) *AdminSearchRulesController {
	return &AdminSearchRulesController{
		Context:    context,
		Controller: rrcontroller.NewSearchRestrictionRuleController(rrContext),
	}
}

func (m *AdminSearchRulesController) GetList() error {

	response := m.Controller.GetList()

	return m.Context.JSON(http.StatusOK, response.Body)

}

func (m *AdminSearchRulesController) CreateRule() error {

	request := &model.CreateSearchRuleRequest{}
	if err := m.Context.Bind(request); err != nil {

		return err
	}

	response := m.Controller.CreateRule(request)

	return m.Context.JSON(http.StatusOK, response.Body)

}

func (m *AdminSearchRulesController) UpdateRule() error {

	request := &model.UpdateSearchRuleRequest{}
	if err := m.Context.Bind(request); err != nil {

		return err
	}

	response := m.Controller.UpdateRule(request)

	return m.Context.JSON(http.StatusOK, response.Body)

}

func (m *AdminSearchRulesController) GetCountries() error {

	response := m.Controller.GetCountries()

	return m.Context.JSON(http.StatusOK, response.Body)

}
