package controller

import (
	"net/http"
	"strconv"

	"roomres/api/action"
	. "roomres/api/model"

	"github.com/labstack/echo"
)

type AdminReportController struct {
	Context      echo.Context
	ReportAction *action.ReportAction
}

func NewReportController(context echo.Context) *AdminReportController {
	return &AdminReportController{
		Context:      context,
		ReportAction: action.NewReportAction(context),
	}
}

func (m *AdminReportController) GetReports() error {
	query := m.Context.QueryParam("query")
	reports, err := m.ReportAction.GetReports(query)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "There is not report")
	}
	return m.Context.JSON(http.StatusOK, reports)
}

func (m *AdminReportController) GetReport() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Report Id must be int")
	}

	report, err := m.ReportAction.GetReport(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Report does not exist.")
	}

	return m.Context.JSON(http.StatusOK, report)
}

func (m *AdminReportController) DownloadReport() error {
	name := m.Context.Param("name")
	report := &Report{}
	if err := m.Context.Bind(report); err != nil {
		return err
	}

	err, reportFile := m.ReportAction.CreateReport(name)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Report can not create.")
	}

	return m.Context.JSON(http.StatusOK, &Report{RelativePath: reportFile})
}

func (m *AdminReportController) UpdateReport() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Report Id must be int")
	}

	report := &Report{Id: id}
	if err := m.Context.Bind(report); err != nil {
		return err
	}

	if err := m.ReportAction.UpdateReport(report); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Report can not update.")
	}

	return m.Context.JSON(http.StatusOK, report)
}

func (m *AdminReportController) DeleteReport() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Report Id must be int")
	}

	if err := m.ReportAction.DeleteReport(id); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Report can not delete.")
	}

	return m.Context.JSON(http.StatusOK, nil)
}
