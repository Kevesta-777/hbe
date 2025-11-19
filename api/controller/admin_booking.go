package controller

import (
	"fmt"
	"net/http"

	roomres_action "roomres/action"
	rrcontroller "roomres/controller"
	"roomres/model"
	roomres_repository "roomres/repository"
	"roomres/rrcontext"
	"strconv"

	"roomres/api/action"
	. "roomres/api/model"

	"github.com/labstack/echo"
)

type AdminBookingController struct {
	Context           echo.Context
	Controller        *rrcontroller.BookingController
	BookingAction     *action.BookingAction
	ReportAction      *action.ReportAction
	ExcelReportAction *roomres_action.ExcelReportAction
}

func NewAdminBookingController(context echo.Context, rrContext *rrcontext.Context) *AdminBookingController {
	return &AdminBookingController{
		Context:           context,
		Controller:        rrcontroller.NewBookingController(rrContext),
		BookingAction:     action.NewBookingAction(context, rrContext),
		ReportAction:      action.NewReportAction(context),
		ExcelReportAction: roomres_action.NewExcelReportAction(rrContext),
	}
}

func (m *AdminBookingController) GetBookings() error {
	bookings := []*Booking{}
	searchItem := &BookingSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 10

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	bookings, totalCount, err := m.BookingAction.GetBookings(searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Bookings do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &BookingPage{
		Total:       totalCount,
		Offset:      searchItem.Offset,
		PageSize:    searchItem.Limit,
		BookingList: bookings,
	})
}

func (m *AdminBookingController) GetBooking() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Booking Id must be int")
	}

	booking, err := m.BookingAction.GetBooking(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Booking does not exist.")
	}

	return m.Context.JSON(http.StatusOK, booking)
}

func (m *AdminBookingController) GetSpecialRequests() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Booking Id must be int")
	}

	booking, err := m.BookingAction.GetSpecialRequests(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Booking does not exist.")
	}

	return m.Context.JSON(http.StatusOK, booking)
}

func (m *AdminBookingController) GetBookingComment() error {

	request := &BookingCommentRequest{}

	if err := m.Context.Bind(request); err != nil {
		return err
	}

	comment := m.BookingAction.GetBookingComment(request)

	return m.Context.JSON(http.StatusOK, comment)
}

func (m *AdminBookingController) GetBookingsAll() error {
	bookings := []*Booking{}
	searchItem := &BookingAllSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 50

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	bookings, totalCount, err := m.BookingAction.GetBookingsAll(searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Bookings do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &BookingPage{
		Total:       totalCount,
		Offset:      searchItem.Offset,
		PageSize:    searchItem.Limit,
		BookingList: bookings,
	})
}

func (m *AdminBookingController) DownloadBookingReport() error {
	name := m.Context.Param("name")

	var err error
	var content []byte

	searchItem := &roomres_repository.BookingReportRequest{}
	if err := m.Context.Bind(searchItem); err != nil {
		fmt.Println("Error", err)
		return err
	}

	if searchItem.Views == "full" {
		err, content = m.ExcelReportAction.CreateBookingReport(name, searchItem)
	} else {
		err, content = m.ExcelReportAction.CreatePaymentReport(name, searchItem)
	}

	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Report can not create.")
	}

	return m.Context.JSONBlob(http.StatusOK, content)
}

func (m *AdminBookingController) DownloadRoomresOnlyReport() error {
	name := m.Context.Param("name")

	searchItem := &roomres_repository.RoomresOnlyReportRequest{}
	if err := m.Context.Bind(searchItem); err != nil {
		fmt.Println("Error", err)
		return err
	}

	err, content := m.ExcelReportAction.CreateRoomresOnlyReport(name, searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Report can not create.")
	}

	return m.Context.JSONBlob(http.StatusOK, content)
}

func (m *AdminBookingController) GetHeldBookings() error {
	bookings := []*Booking{}

	searchItem := &BookingAllSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 10

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	bookings, totalCount, err := m.BookingAction.GetHeldBookings(searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Bookings do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &BookingPage{
		Total:       totalCount,
		Offset:      searchItem.Offset,
		PageSize:    searchItem.Limit,
		BookingList: bookings,
	})
}

func (m *AdminBookingController) DownloadHeldbookingsReport() error {
	name := m.Context.Param("name")
	fCheck := m.Context.Param("fCheck")

	err, content := m.ReportAction.CreateHeldbookingsReport(name, fCheck)

	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Report can not create.")
	}

	return m.Context.JSONBlob(http.StatusOK, content)
}

func (m *AdminBookingController) GetBookingsWithDeferredConfirmed() error {
	bookings := []*Booking{}
	searchItem := &BookingSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 10

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	bookings, totalCount, err := m.BookingAction.GetBookingsWithDeferredConfirmed(searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Bookings do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &BookingPage{
		Total:       totalCount,
		Offset:      searchItem.Offset,
		PageSize:    searchItem.Limit,
		BookingList: bookings,
	})
}

func (m *AdminBookingController) GetBookingsWithUpcomingPayment() error {

	searchItem := &model.BookingSearchForUpcomingPayment{}
	searchItem.Offset = 0
	searchItem.Limit = 10

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	response := m.Controller.GetBookingsWithUpcomingPayment(searchItem)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AdminBookingController) GetBookingsWithDeferredHeld() error {
	bookings := []*Booking{}
	searchItem := &HeldAndDefferedBookingSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 10

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	bookings, totalCount, err := m.BookingAction.GetBookingsWithDeferredHeld(searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Bookings do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &BookingPage{
		Total:       totalCount,
		Offset:      searchItem.Offset,
		PageSize:    searchItem.Limit,
		BookingList: bookings,
	})
}

func (m *AdminBookingController) GetBookingsByProvider() error {
	bookings := []*Booking{}
	searchItem := &BookingForSupplierSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 10

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	bookings, totalCount, err := m.BookingAction.GetBookingsByProvider(searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Bookings do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &BookingPage{
		Total:       totalCount,
		Offset:      searchItem.Offset,
		PageSize:    searchItem.Limit,
		BookingList: bookings,
	})
}

func (m *AdminBookingController) GetBookingsByProviderAndRef() error {

	searchItem := &ProviderAndRefSearchRequest{}

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	res, err := m.BookingAction.GetBookingsByProviderAndRef(searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Bookings do not exist.")
	}

	if res == nil {
		return m.Context.JSON(http.StatusOK, &ProviderAndRefSearchResponse{
			BookingId:  0,
			FoundCount: 0,
		})
	} else {
		return m.Context.JSON(http.StatusOK, &ProviderAndRefSearchResponse{
			BookingId:      res.BookingId,
			BookingDate:    res.BookingDate,
			FoundCount:     res.FoundCount,
			PartialMatches: res.PartialMatches,
		})
	}
}

func (m *AdminBookingController) GetMatchesWithSupplierBooking() error {
	bookings := []*Booking{}
	searchItem := &BookingForSupplierSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 10

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	bookings, totalCount, err := m.BookingAction.GetMatchesWithSupplierBooking(searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Bookings do not match with SupplierBooking.")
	}

	return m.Context.JSON(http.StatusOK, &BookingPage{
		Total:       totalCount,
		Offset:      searchItem.Offset,
		PageSize:    searchItem.Limit,
		BookingList: bookings,
	})
}

func (m *AdminBookingController) GetBookingsNullPaidDate() error {
	bookings := []*Booking{}
	searchItem := &BookingSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 10
	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	bookings, totalCount, err := m.BookingAction.GetBookingsNullPaidDate(searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Bookings do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &BookingPage{
		Total:       totalCount,
		Offset:      searchItem.Offset,
		PageSize:    searchItem.Limit,
		BookingList: bookings,
	})
}

func (m *AdminBookingController) DownloadNullPaidDateReport() error {
	name := m.Context.Param("name")

	var err error
	var content []byte

	searchItem := &roomres_repository.NPaidDateReportRequest{}
	if err := m.Context.Bind(searchItem); err != nil {
		fmt.Println("Error", err)
		return err
	}

	err, content = m.ExcelReportAction.CreateNullPaidDateReport(name, searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Report can not create.")
	}

	return m.Context.JSONBlob(http.StatusOK, content)
}

func (m *AdminBookingController) DownloadDeferredConfirmedReport() error {
	name := m.Context.Param("name")

	err, content := m.ReportAction.CreateDeferredConfirmedReport(name)

	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Report can not create.")
	}

	return m.Context.JSONBlob(http.StatusOK, content)
}

func (m *AdminBookingController) UpdateBooking() error {

	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Booking Id must be int")
	}

	booking := &Booking{Id: id}
	if err := m.Context.Bind(booking); err != nil {
		return err
	}

	if err := m.BookingAction.UpdateBooking(booking); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Booking can not update.")
	}

	return m.Context.JSON(http.StatusOK, booking)
}

func (m *AdminBookingController) UpdateBookingPaidDate() error {

	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Booking Id must be int")
	}

	booking := &Booking{Id: id}
	if err := m.Context.Bind(booking); err != nil {
		return err
	}

	if booking, err = m.BookingAction.UpdateBookingPaidDate(booking); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Booking can not update.")
	}

	return m.Context.JSON(http.StatusOK, booking)
}
