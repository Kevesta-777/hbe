package controller

import (
	"fmt"
	"net/http"

	roomres_action "roomres/action"
	rrcontroller "roomres/controller"

	rrmodel "roomres/model"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type SupplierPerformanceController struct {
	Context           echo.Context
	Controller        *rrcontroller.SupplierPerformanceController
	ExcelReportAction *roomres_action.ExcelReportAction
}

func NewSupplierPerformanceController(context echo.Context, rrContext *rrcontext.Context) *SupplierPerformanceController {
	return &SupplierPerformanceController{
		Context:           context,
		Controller:        rrcontroller.NewSupplierPerformanceController(rrContext),
		ExcelReportAction: roomres_action.NewExcelReportAction(rrContext),
	}
}

func (m *SupplierPerformanceController) ListAll() error {

	request := &rrmodel.SupplierPerformanceSearch{}
	request.Offset = 0
	request.Limit = 10

	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.ListAll(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *SupplierPerformanceController) DownloadSupplierPerformanceReport() error {
	name := m.Context.Param("name")

	var err error
	var content []byte

	request := &rrmodel.SupplierPerformanceRequest{}
	if err := m.Context.Bind(request); err != nil {
		fmt.Println("Error", err)
		return err
	}

	err, content = m.Controller.ExcelSupplierPerformanceReport(name, request)

	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Report can not create.")
	}

	return m.Context.JSONBlob(http.StatusOK, content)
}
