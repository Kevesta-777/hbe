package controller

import (
	"net/http"

	"roomres/api/action"
	. "roomres/api/model"

	"github.com/labstack/echo"
)

type AdminDuplicateReportController struct {
	Context               echo.Context
	DuplicateReportAction *action.DuplicateReportAction
	ReportAction          *action.ReportAction
}

func NewDuplicateReportController(context echo.Context) *AdminDuplicateReportController {
	return &AdminDuplicateReportController{
		Context:               context,
		DuplicateReportAction: action.NewDuplicateReportAction(context),
		ReportAction:          action.NewReportAction(context),
	}
}

func (m *AdminDuplicateReportController) GetDuplicateReports() error {
	duplicateReports := []*DuplicateReport{}
	searchItem := &DuplicateReportSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 100
	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	duplicateReports, totalCount, err := m.DuplicateReportAction.GetDuplicateReports(searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "DuplicateReports do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &DuplicateReportPage{
		Total:               totalCount,
		Offset:              searchItem.Offset,
		PageSize:            searchItem.Limit,
		DuplicateReportList: duplicateReports,
	})
}

func (m *AdminDuplicateReportController) DownloadReport() error {
	name := m.Context.Param("name")

	err, content := m.ReportAction.CreateDupReport(name)

	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Report can not create.")
	}

	return m.Context.JSONBlob(http.StatusOK, content)
}
