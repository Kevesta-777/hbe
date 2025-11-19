package controller

import (
	"net/http"
	rrcontroller "roomres/controller"
	"roomres/model"
	attractionModel "roomres/model/attraction"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type AttractionController struct {
	Context    echo.Context
	Controller *rrcontroller.AttractionController
}

func NewAttractionController(context echo.Context, rrContext *rrcontext.Context) *AttractionController {
	return &AttractionController{
		Context:    context,
		Controller: rrcontroller.NewAttractionController(rrContext),
	}
}

func (m *AttractionController) SearchAttraction() error {

	request := &model.AttractionSearchRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SearchAttraction(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AttractionController) GetDetail() error {

	request := &model.AttractionDetailRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetDetail(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

/*
func (m *AttractionController) MakeBooking() error {

	request := &model.AttractionBookingRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.MakeBooking(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

*/

func (m *AttractionController) SearchDestinations() error {

	request := &model.AttractionDestinationSearchRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SearchAttractionDestinations(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AttractionController) SearchNames() error {

	request := &attractionModel.AttractionSearchIndexRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SearchAttractionNames(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AttractionController) GetSegments() error {
	response := m.Controller.GetSegments()

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
