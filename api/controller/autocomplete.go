package controller

import (
	"net/http"
	"roomres/autocomplete"

	rrcontroller "roomres/controller"

	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type AutocompleteController struct {
	Context    echo.Context
	Controller *rrcontroller.AutocompleteController
}

func NewAutocompleteController(context echo.Context, rrContext *rrcontext.Context) *AutocompleteController {
	return &AutocompleteController{
		Context:    context,
		Controller: rrcontroller.NewAutocompleteController(rrContext),
	}
}

func (m *AutocompleteController) GetDestinationAutosuggestions() error {

	request := &autocomplete.AutocompleteRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetDestinationAutosuggestions(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AutocompleteController) GetHotelAutosuggestions() error {

	request := &autocomplete.AutocompleteHotelsRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetHotelAutosuggestions(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AutocompleteController) GetIdByHotelId() error {

	request := &autocomplete.AutocompleteIdByHotelIdRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetIdByHotelId(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
