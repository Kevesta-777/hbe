package controller

import (
	"fmt"
	"net/http"
	rrcontroller "roomres/controller"
	model "roomres/model/externalapi"
	"roomres/rrcontext"
	"strconv"

	"github.com/labstack/echo"
)

type ExternalAPIController struct {
	Context    echo.Context
	Controller *rrcontroller.ExternalAPIController
}

func NewExternalAPIController(context echo.Context, rrContext *rrcontext.Context) *ExternalAPIController {
	return &ExternalAPIController{
		Context:    context,
		Controller: rrcontroller.NewExternalAPIController(rrContext),
	}
}

func (m *ExternalAPIController) APILogin(authKey string) error {

	request := &model.ExternalAPIAuthRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.APILogin(request, authKey)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ExternalAPIController) PullBookingsIdsByModifiedPost() error {

	req := &model.BookingsSearch{}
	if err := m.Context.Bind(req); err != nil {
		return err
	}
	response := m.Controller.PullBookingsIdsByModified(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
func (m *ExternalAPIController) PullBookingsIdsByModifiedGet() error {
	req := &model.BookingsSearch{}
	fromCheckIn := m.Context.QueryParam("from")
	toCheckIn := m.Context.QueryParam("to")
	req.FromDate = fromCheckIn
	req.ToDate = toCheckIn

	response := m.Controller.PullBookingsIdsByModified(req)
	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ExternalAPIController) PullBookingsIdsByCheckInPost() error {

	req := &model.BookingsSearch{}
	if err := m.Context.Bind(req); err != nil {
		return err
	}
	response := m.Controller.PullBookingsIdsByCheckIn(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
func (m *ExternalAPIController) PullBookingsIdsByCheckInGet() error {
	req := &model.BookingsSearch{}
	fromCheckIn := m.Context.QueryParam("from")
	toCheckIn := m.Context.QueryParam("to")
	req.FromDate = fromCheckIn
	req.ToDate = toCheckIn
	fmt.Printf("FromCheckIn %s, toCheckIn %s\n", req.FromDate, req.ToDate)
	response := m.Controller.PullBookingsIdsByCheckIn(req)
	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
func (m *ExternalAPIController) PullBookingDetailsByIdPost() error {

	var req model.SearchBookingDetails
	if err := m.Context.Bind(&req); err != nil {
		return err
	}
	response := m.Controller.PullBookingDetailsById(req)
	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
func (m *ExternalAPIController) PullBookingDetailsByIdGet() error {

	bookingId := m.Context.QueryParam("id")
	var req model.SearchBookingDetails
	id, err := strconv.Atoi(string(bookingId))
	if err != nil {
		return err
	}
	req.BookingId = id
	response := m.Controller.PullBookingDetailsById(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
func (m *ExternalAPIController) SearchForAvailabilityHotel() error {

	req := &model.SearchSingleHotelRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.SearchForAvailabilityHotel(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
func (m *ExternalAPIController) PreBooking() error {

	req := &model.PrebookRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.PreBooking(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

/*func (m *APIAuthController) MakeReBooking() error {

	req := &models.BookingRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.MakeReBooking(req)

	if response.ErrorMessages == nil {
		return m.Context.JSON(http.StatusOK, response.ErrorMessages)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.ErrorMessages)
	}
}
*/
