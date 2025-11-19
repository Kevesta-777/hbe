package controller

import (
	"net/http"
	"strconv"

	"roomres/api/action"
	. "roomres/api/model"

	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type AdminBookingerrorController struct {
	Context            echo.Context
	BookingerrorAction *action.BookingerrorAction
}

func NewBookingerrorController(context echo.Context, rrContext *rrcontext.Context) *AdminBookingerrorController {
	return &AdminBookingerrorController{
		Context:            context,
		BookingerrorAction: action.NewBookingerrorAction(context),
	}
}

func (m *AdminBookingerrorController) GetBookingerrors() error {
	searchItem := &BookingerrorSearch{}
	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}
	bookingerrors, totalCount, err := m.BookingerrorAction.GetBookingerrors(searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Bookingerrors do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &BookingerrorPage{
		Total:         totalCount,
		Bookingerrors: bookingerrors,
	})
}

func (m *AdminBookingerrorController) GetBookingerror() error {
	getItem := &BookingerrorGet{}
	if err := m.Context.Bind(getItem); err != nil {
		return err
	}
	bookingerror, err := m.BookingerrorAction.GetBookingerror(getItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Bookingerror does not exist.")
	}

	return m.Context.JSON(http.StatusOK, bookingerror)
}

func (m *AdminBookingerrorController) CreateBookingerror() error {
	bookingerror := &Bookingerror{}
	if err := m.Context.Bind(bookingerror); err != nil {
		return err
	}

	if err := m.BookingerrorAction.CreateBookingerror(bookingerror); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Bookingerror can not Create.")
	}

	return m.Context.JSON(http.StatusOK, bookingerror)
}

func (m *AdminBookingerrorController) DeleteBookingerror() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Bookingerror Id must be int")
	}

	if err := m.BookingerrorAction.DeleteBookingerror(id); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Bookingerror can not delete.")
	}

	return m.Context.JSON(http.StatusOK, nil)
}
