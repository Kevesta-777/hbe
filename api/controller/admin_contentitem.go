package controller

import (
	"fmt"
	"net/http"
	"strconv"

	"roomres/api/action"
	. "roomres/api/model"

	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type AdminContentitemController struct {
	Context           echo.Context
	ContentitemAction *action.ContentitemAction
}

func NewContentitemController(context echo.Context, rrContext *rrcontext.Context) *AdminContentitemController {
	return &AdminContentitemController{
		Context:           context,
		ContentitemAction: action.NewContentitemAction(context),
	}
}

func (m *AdminContentitemController) GetContentitems() error {
	searchItem := &ContentitemSearch{}

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	contentitems, totalCount, err := m.ContentitemAction.GetContentitems(searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Contentitems do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &ContentitemPage{
		Total:        totalCount,
		Contentitems: contentitems,
	})
}

func (m *AdminContentitemController) GetContentitem() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Contentitem Id must be int")
	}

	contentitem, err := m.ContentitemAction.GetContentitem(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Contentitem does not exist.")
	}

	return m.Context.JSON(http.StatusOK, contentitem)
}

func (m *AdminContentitemController) ContentitemJsonExport() error {

	searchItem := &ContentitemReportRequest{}
	if err := m.Context.Bind(searchItem); err != nil {
		fmt.Println("Error", err)
		return err
	}

	jsonData, err := m.ContentitemAction.ContentitemJsonExport(searchItem)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Contentitem does not exist.")
	}

	return m.Context.String(http.StatusOK, string(jsonData))
}

func (m *AdminContentitemController) CreateContentitem() error {
	contentitem := &ContentitemForWrite{}
	if err := m.Context.Bind(contentitem); err != nil {
		return err
	}

	if err := m.ContentitemAction.CreateContentitem(contentitem); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Contentitem can not Create.")
	}

	return m.Context.JSON(http.StatusOK, contentitem)
}

func (m *AdminContentitemController) UpdateContentitem() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Contentitem Id must be int")
	}

	contentitem := &Contentitem{Id: id}
	if err := m.Context.Bind(contentitem); err != nil {
		return err
	}

	if err := m.ContentitemAction.UpdateContentitem(contentitem); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Contentitem can not update.")
	}

	return m.Context.JSON(http.StatusOK, contentitem)
}

func (m *AdminContentitemController) DeleteContentitem() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Contentitem Id must be int")
	}

	if err := m.ContentitemAction.DeleteContentitem(id); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Contentitem can not delete.")
	}

	return m.Context.JSON(http.StatusOK, nil)
}
