package controller

import (
	"fmt"
	"net/http"
	"strconv"

	"roomres/api/action"
	. "roomres/api/model"

	"github.com/labstack/echo"
)

type AdminHotelController struct {
	Context     echo.Context
	HotelAction *action.HotelAction
}

func NewHotelController(context echo.Context) *AdminHotelController {

	return &AdminHotelController{
		Context:     context,
		HotelAction: action.NewHotelAction(context),
	}
}

func (m *AdminHotelController) GetHotels() error {
	providerId := m.Context.QueryParam("providerId")
	query := m.Context.QueryParam("query")
	starRating := m.Context.QueryParam("starRating")
	if starRating == "" {
		starRating = "0"
	}

	offsetStr := m.Context.QueryParam("offset")
	limitStr := m.Context.QueryParam("limit")
	offset := 0
	limit := 10
	if offsetStr != "" {
		offset, _ = strconv.Atoi(offsetStr)
	}
	if limitStr != "" {
		limit, _ = strconv.Atoi(limitStr)
	}

	hotels, totalCount, err := m.HotelAction.GetHotels(providerId, query, starRating, offset, limit)

	if err != nil {
		fmt.Printf("err=%+v\n", err)
		return echo.NewHTTPError(http.StatusNotFound, "Hotels do not exist.")
	}

	if err != nil {
		fmt.Printf("err=%+v\n", err)
		return echo.NewHTTPError(http.StatusNotFound, "Hotels do not exist.")
	}
	return m.Context.JSON(http.StatusOK, &HotelPage{
		Total:    totalCount,
		Offset:   offset,
		PageSize: limit,
		Hotels:   hotels,
	})
}

func (m *AdminHotelController) GetHotelGeneral() error {
	providerId := m.Context.Param("providerId")
	hotelId := m.Context.Param("hotelId")

	hotel, err := m.HotelAction.GetHotelGeneral(providerId, hotelId)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Hotel does not exist.")
	}

	return m.Context.JSON(http.StatusOK, hotel)
}

func (m *AdminHotelController) GetHotelDescriptions() error {
	providerId := m.Context.Param("providerId")
	hotelId := m.Context.Param("hotelId")

	hotel, err := m.HotelAction.GetHotelDescriptions(providerId, hotelId)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Hotel does not exist.")
	}

	return m.Context.JSON(http.StatusOK, hotel)
}

func (m *AdminHotelController) GetHotelImages() error {
	providerId := m.Context.Param("providerId")
	hotelId := m.Context.Param("hotelId")

	hotel, err := m.HotelAction.GetHotelImages(providerId, hotelId)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Hotel does not exist.")
	}

	return m.Context.JSON(http.StatusOK, hotel)
}

func (m *AdminHotelController) GetHotelRooms() error {
	providerId := m.Context.Param("providerId")
	hotelId := m.Context.Param("hotelId")

	hotel, err := m.HotelAction.GetHotelRooms(providerId, hotelId)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Hotel does not exist.")
	}

	return m.Context.JSON(http.StatusOK, hotel)
}

func (m *AdminHotelController) GetHotelFacilities() error {
	providerId := m.Context.Param("providerId")
	hotelId := m.Context.Param("hotelId")

	hotel, err := m.HotelAction.GetHotelFacilities(providerId, hotelId)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Hotel does not exist.")
	}

	return m.Context.JSON(http.StatusOK, hotel)
}

func (m *AdminHotelController) GetHotelDestinations() error {
	providerId := m.Context.Param("providerId")
	hotelId := m.Context.Param("hotelId")

	hotel, err := m.HotelAction.GetHotelDestinations(providerId, hotelId)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Hotel does not exist.")
	}

	return m.Context.JSON(http.StatusOK, hotel)
}

func (m *AdminHotelController) GetHotelAll() error {
	providerId := m.Context.Param("providerId")
	hotelId := m.Context.Param("hotelId")

	hotel, err := m.HotelAction.GetHotelAll(providerId, hotelId)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Hotel does not exist.")
	}

	return m.Context.JSON(http.StatusOK, hotel)
}

func (m *AdminHotelController) GetProviderPrices() error {
	id, err := strconv.Atoi(m.Context.Param("hotelId"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Hotel Id must be int")
	}

	providerPrices, err := m.HotelAction.GetProviderPrices(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return m.Context.JSON(http.StatusOK, providerPrices)
}
