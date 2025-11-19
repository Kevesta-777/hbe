package controller

import (
	"net/http"
	"roomres/model"

	rrcontroller "roomres/controller"

	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type SearchController struct {
	Context    echo.Context
	Controller *rrcontroller.SearchController
}

func NewSearchController(context echo.Context, rrContext *rrcontext.Context) *SearchController {
	return &SearchController{
		Context:    context,
		Controller: rrcontroller.NewSearchController(rrContext),
	}
}

func (m *SearchController) Search() error {

	request := &model.SearchRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	//response := m.Controller.Search(request)

	return m.Context.JSON(http.StatusOK, m.Controller.Search(request))

	/*
		if response.Error == nil {
			return m.Context.JSON(http.StatusOK, response.Body)
		} else {
			return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
		}*/
}
