package controller

import (
	"fmt"
	"net/http"
	roomres_action "roomres/action"
	rrcontroller "roomres/controller"
	rrmodel "roomres/model"
	"roomres/repository"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type SegmentationController struct {
	Context           echo.Context
	Controller        *rrcontroller.SegmentationController
	ExcelReportAction *roomres_action.ExcelReportAction
}

func NewSegmentationController(context echo.Context, rrContext *rrcontext.Context) *SegmentationController {
	return &SegmentationController{
		Context:           context,
		Controller:        rrcontroller.NewSegmentationController(rrContext),
		ExcelReportAction: roomres_action.NewExcelReportAction(rrContext),
	}
}
func (m *SegmentationController) GetMatrix() error {

	req := &rrmodel.SegmentationMatrixRequest{}
	if err := m.Context.Bind(req); err != nil {
		return err
	}
	response := m.Controller.GetMatrix(req)
	return m.Context.JSON(http.StatusOK, response)
}

func (m *SegmentationController) DownloadAgentsLists() error {
	name := m.Context.Param("name")

	searchItem := &repository.SegmentationAgentsLists{}
	if err := m.Context.Bind(searchItem); err != nil {
		fmt.Println("Error", err)
		return err
	}
	err, content := m.ExcelReportAction.CreateAgentsListsReport(name, searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Report can not create.")
	}

	return m.Context.JSONBlob(http.StatusOK, content)
}

func (m *SegmentationController) GetAgentsList() error {

	request := &rrmodel.AgentsListsSearch{}

	request.Offset = 0
	request.Limit = 20
	if err := m.Context.Bind(request); err != nil {

		return err
	}
	response := m.Controller.GetAgentsListReport(request)
	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
