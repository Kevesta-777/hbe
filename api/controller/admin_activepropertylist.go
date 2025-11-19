package controller

import (
	"fmt"
	"roomres/rrcontext"

	"net/http"
	"strconv"

	"roomres/api/action"
	. "roomres/api/model"

	"github.com/labstack/echo"
)

type AdminActivepropertylistController struct {
	Context                  echo.Context
	ActivepropertylistAction *action.ActivepropertylistAction
}

func NewActivepropertylistController(context echo.Context, rrContext *rrcontext.Context) *AdminActivepropertylistController {
	return &AdminActivepropertylistController{
		Context:                  context,
		ActivepropertylistAction: action.NewActivepropertylistAction(context, rrContext),
	}
}

func (m *AdminActivepropertylistController) GetActivepropertylists() error {
	name := m.Context.QueryParam("name")
	offsetStr := m.Context.QueryParam("offset")
	offset := 0
	if offsetStr != "" {
		offset, _ = strconv.Atoi(offsetStr)
	}
	limit := 10

	activepropertylists, totalCount, err := m.ActivepropertylistAction.GetActivepropertylists(name, limit, offset)

	if err != nil {
		fmt.Printf("err=%+v\n", err)
		return echo.NewHTTPError(http.StatusNotFound, "Activepropertylists do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &ActivepropertylistPage{
		Total:               totalCount,
		Offset:              offset,
		PageSize:            limit,
		Activepropertylists: activepropertylists,
	})

}

func (m *AdminActivepropertylistController) GetActivepropertylist() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Activepropertylist Id must be int")
	}

	activepropertylist, err := m.ActivepropertylistAction.GetActivepropertylist(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Activepropertylist does not exist.")
	}

	return m.Context.JSON(http.StatusOK, activepropertylist)
}

func (m *AdminActivepropertylistController) CreateActivepropertylist() error {
	activepropertylist := &Activepropertylist{}
	if err := m.Context.Bind(activepropertylist); err != nil {
		return err
	}

	if err := m.ActivepropertylistAction.CreateActivepropertylist(activepropertylist); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Activepropertylist can not Create.")
	}

	return m.Context.JSON(http.StatusOK, activepropertylist)
}

func (m *AdminActivepropertylistController) UpdateActivepropertylist() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Activepropertylist Id must be int")
		return err
	}

	activepropertylist := &Activepropertylist{EANHotelId: id}

	if err := m.Context.Bind(activepropertylist); err != nil {
		return err
	}

	if err := m.ActivepropertylistAction.UpdateActivepropertylist(activepropertylist); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Activepropertylist can not update.")
	}

	return m.Context.JSON(http.StatusOK, activepropertylist)
}

func (m *AdminActivepropertylistController) DeleteActivepropertylist() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Activepropertylist Id must be int")
	}

	if err := m.ActivepropertylistAction.DeleteActivepropertylist(id); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Activepropertylist can not delete.")
	}

	return m.Context.JSON(http.StatusOK, nil)
}
