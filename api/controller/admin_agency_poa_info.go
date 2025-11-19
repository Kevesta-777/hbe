package controller

import (
	"net/http"
	"strconv"

	. "roomres/api/model"

	"github.com/labstack/echo"
)

func (m *AdminAgencyController) GetAgencyPoaData() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Agency Id must be int")
	}

	agency, err := m.AgencyAction.GetAgencyPoaData(id)
	if err != nil {

		return echo.NewHTTPError(http.StatusNotFound, "Agency does not exist.")
	}

	return m.Context.JSON(http.StatusOK, agency)
}

func (m *AdminAgencyController) SaveAgencyPoaData() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Agency Id must be int")
	}

	agency := &AgencyPoaData{Id: id}
	if err := m.Context.Bind(agency); err != nil {
		return err
	}

	if err = m.AgencyAction.SaveAgencyPoaData(agency); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Agency poa info can not save.")
	}

	return m.Context.JSON(http.StatusOK, agency)
}
