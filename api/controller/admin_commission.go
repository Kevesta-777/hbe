package controller

import (
	"net/http"

	rrcontroller "roomres/controller"
	rrmodel "roomres/model"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type CommissionController struct {
	Context    echo.Context
	Controller *rrcontroller.CommissionController
}

func NewCommissionController(context echo.Context, rrContext *rrcontext.Context) *CommissionController {
	return &CommissionController{
		Context:    context,
		Controller: rrcontroller.NewCommissionController(rrContext),
	}
}

func (m *CommissionController) GetCommissions() error {
	searchItem := &rrmodel.CommissionSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 10

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	response := m.Controller.GetCommissions(searchItem)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *CommissionController) GetCommission() error {
	request := &rrmodel.Commission{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetCommission(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *CommissionController) CreateCommission() error {
	request := &rrmodel.Commission{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CreateCommission(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *CommissionController) UpdateCommission() error {
	request := &rrmodel.Commission{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.UpdateCommission(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
