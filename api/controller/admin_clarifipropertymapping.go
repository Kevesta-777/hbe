package controller

import (
	"fmt"
	"net/http"
	"strconv"

	"roomres/api/action"
	. "roomres/api/model"

	"github.com/labstack/echo"
)

type AdminClarifiPropertyMappingController struct {
	Context                      echo.Context
	ClarifiPropertyMappingAction *action.ClarifiPropertyMappingAction
}

func NewClarifiPropertyMappingController(context echo.Context) *AdminClarifiPropertyMappingController {
	return &AdminClarifiPropertyMappingController{
		Context:                      context,
		ClarifiPropertyMappingAction: action.NewClarifiPropertyMappingAction(context),
	}
}

func (m *AdminClarifiPropertyMappingController) GetClarifiPropertyMappings() error {
	clarifiId, err := strconv.Atoi(m.Context.Param("clarifiId"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "clarifiId must be int")
	}

	clarifiPropertyMappings, err := m.ClarifiPropertyMappingAction.GetMappings(clarifiId)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "ClarifiPropertyMappings do not exist.")
	}
	return m.Context.JSON(http.StatusOK, clarifiPropertyMappings)
}

func (m *AdminClarifiPropertyMappingController) GetClarifiPropertyMapping() error {
	supplierId := m.Context.Param("supplierId")
	if supplierId == "" {
		echo.NewHTTPError(http.StatusBadRequest, "supplierId must be int")
	}
	providerId, err := strconv.Atoi(m.Context.Param("providerId"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "providerId must be int")
	}

	clarifiPropertyMapping, err := m.ClarifiPropertyMappingAction.GetMapping(providerId, supplierId)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "ClarifiPropertyMapping does not exist.")
	}

	return m.Context.JSON(http.StatusOK, clarifiPropertyMapping)
}

func (m *AdminClarifiPropertyMappingController) CreateClarifiPropertyMapping() error {

	fmt.Println("CreateClarifiPropertyMapping controller")
	clarifiPropertyMapping := &ClarifiPropertyMapping{}
	if err := m.Context.Bind(clarifiPropertyMapping); err != nil {
		return err
	}

	if err := m.ClarifiPropertyMappingAction.CreateClarifiPropertyMapping(clarifiPropertyMapping); err != nil {
		return m.Context.JSON(http.StatusBadRequest, err)
	}

	return m.Context.JSON(http.StatusOK, clarifiPropertyMapping)
}

func (m *AdminClarifiPropertyMappingController) DeleteClarifiPropertyMapping() error {
	clarifiId, err := strconv.Atoi(m.Context.Param("clarifiId"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "clarifiId must be int")
	}
	providerId, err := strconv.Atoi(m.Context.Param("providerId"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "providerId must be int")
	}

	if err := m.ClarifiPropertyMappingAction.DeleteClarifiPropertyMapping(clarifiId, providerId); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "ClarifiPropertyMapping can not delete.")
	}

	return m.Context.JSON(http.StatusOK, nil)
}

func (m *AdminClarifiPropertyMappingController) DeleteClarifiPropertyMappingBySupplier() error {
	clarifiId, err := strconv.Atoi(m.Context.Param("clarifiId"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "clarifiId must be int")
	}
	providerId, err := strconv.Atoi(m.Context.Param("providerId"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "providerId must be int")
	}

	supplierId := m.Context.Param("supplierId")
	if supplierId == "" {
		echo.NewHTTPError(http.StatusBadRequest, "supplierId must be defined")
	}

	if err := m.ClarifiPropertyMappingAction.DeleteClarifiPropertyMappingBySupplier(clarifiId, providerId, supplierId); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "ClarifiPropertyMappingBySupplierId can not delete.")
	}

	return m.Context.JSON(http.StatusOK, nil)
}
