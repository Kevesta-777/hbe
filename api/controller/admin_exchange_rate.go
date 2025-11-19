package controller

import (
	"net/http"
	"strconv"

	rrcontroller "roomres/controller"
	rrmodel "roomres/model"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type ExchangeRateController struct {
	Context    echo.Context
	Controller *rrcontroller.ExchangeRateController
}

func NewExchangeRateController(context echo.Context, rrContext *rrcontext.Context) *ExchangeRateController {
	return &ExchangeRateController{
		Context:    context,
		Controller: rrcontroller.NewExchangeRateController(rrContext),
	}
}

func (m *ExchangeRateController) GetExchangeRates() error {
	response := m.Controller.GetExchangeRates()
	return m.Context.JSON(http.StatusOK, response.Body)
}

func (m *ExchangeRateController) GetExchangeRate() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		return err
	}

	response := m.Controller.GetExchangeRate(id)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ExchangeRateController) CreateExchangeRate() error {
	request := &rrmodel.ExchangeRate{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CreateExchangeRate(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ExchangeRateController) UpdateExchangeRate() error {
	request := &rrmodel.ExchangeRate{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.UpdateExchangeRate(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ExchangeRateController) DeleteExchangeRate() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "ExchangeRate Id must be int")
	}

	if err := m.Controller.DeleteExchangeRate(id); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "This ExchangeRate can not delete.")
	}

	return m.Context.JSON(http.StatusOK, nil)
}
