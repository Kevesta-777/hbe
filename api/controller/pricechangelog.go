package controller

import (
	"net/http"
	rrcontroller "roomres/controller"
	"roomres/model"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type PriceChangeLogController struct {
	Context    echo.Context
	Controller *rrcontroller.PriceChangeLogController
}

func NewPriceChangeLogController(context echo.Context, rrContext *rrcontext.Context) *PriceChangeLogController {
	return &PriceChangeLogController{
		Context:    context,
		Controller: rrcontroller.NewPriceChangeLogController(rrContext),
	}
}

func (m *PriceChangeLogController) LogPriceChange() error {

	request := &model.PriceLogRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	// priceLogRequest *model.PriceLogRequest
	response := m.Controller.LogPriceChange(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
