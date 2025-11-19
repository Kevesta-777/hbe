package controller

import (
	"fmt"
	"net/http"
	rrcontroller "roomres/controller"
	"roomres/holidaytaxis"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"strconv"
	"sync"

	"roomres/api/action"
	. "roomres/api/model"

	"github.com/labstack/echo"
)

type AdminTransferController struct {
	Context            echo.Context
	RrContext          *rrcontext.Context
	TransferAction     *action.TransferAction
	BookingAction      *action.BookingAction
	Controller         *rrcontroller.BookingController
	TransferController *rrcontroller.TransferController
	HolidayTaxClient   *holidaytaxis.HolidayTaxClient
}

func NewAdminTransferController(context echo.Context, rrContext *rrcontext.Context) *AdminTransferController {
	htProfile := rrContext.Profile.GetVariableValueOrEmpty(repository.HolidayTaxisSettingsEnum)
	return &AdminTransferController{
		Context:            context,
		RrContext:          rrContext,
		TransferAction:     action.NewTransferAction(context, rrContext),
		TransferController: rrcontroller.NewTransferController(rrContext),
		Controller:         rrcontroller.NewBookingController(rrContext),
		BookingAction:      action.NewBookingAction(context, rrContext),
		HolidayTaxClient:   holidaytaxis.NewTransferBookingProviderByDbProfile(htProfile, rrContext.Log),
	}
}

func (m *AdminTransferController) GetTransfers() error {
	transfers := []*Transfer{}
	searchItem := &BookingAllSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 10

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	transfers, totalCount, err := m.TransferAction.GetTransfers(searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Transfers do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &TransferPage{
		Total:        totalCount,
		Offset:       searchItem.Offset,
		PageSize:     searchItem.Limit,
		TransferList: transfers,
	})
}

func (m *AdminTransferController) GetTransfer() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Transfer Id must be int")
	}

	transfer, err := m.TransferAction.GetTransfer(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Transfer does not exist.")
	}
	return m.Context.JSON(http.StatusOK, transfer)
}

func (m *AdminTransferController) GetSupplierDiff() error {
	wgBooking := sync.WaitGroup{}
	wgBooking.Add(1)
	wgAll := sync.WaitGroup{}
	wgAll.Add(2)

	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		return m.Context.JSON(http.StatusBadRequest, "Transfer Id must be int:")
	}

	var booking *Booking
	go func() {
		defer wgBooking.Done()
		if err != nil {
			return
		}
		booking, err = m.BookingAction.GetBooking(id)
	}()
	var holidayTaxiBooking *model.TransferBookingResponse
	go func() {
		wgBooking.Wait()
		defer wgAll.Done()
		if err != nil {
			return
		}
		holidayTaxiBooking, err = m.HolidayTaxClient.GetBooking(booking.BookingRef)
	}()
	var transferDetails *model.TransferDetails
	go func() {
		defer wgAll.Done()
		if err != nil {
			return
		}
		transferDetails, err = m.TransferAction.GetTransferDetailsJSON(id)
	}()

	wgAll.Wait()
	if err != nil {
		return m.Context.JSON(http.StatusNotFound, err.Error())
	}
	var detailDiff []*model.TransferSupplierDiff
	detailDiff, err = action.PureGetSupplierDiffFromTransferDetail(transferDetails, holidayTaxiBooking.GetBooking().GetTransfer())
	if err != nil {
		return m.Context.JSON(http.StatusConflict, err.Error())
	}

	return m.Context.JSON(http.StatusOK, detailDiff)
}

func (m *AdminTransferController) UpdateTransfer() error {

	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Transfer Id must be int")
	}

	transfer := &Transfer{Id: id}
	if err := m.Context.Bind(transfer); err != nil {
		return err
	}

	if err := m.TransferAction.UpdateTransfer(transfer); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Transfer can not update.")
	}

	return m.Context.JSON(http.StatusOK, transfer)
}

func (m *AdminTransferController) UpdateTransferV2() error {

	transferUpdateRequest := &BookingTransferUpdateRequest{}

	if err := m.Context.Bind(transferUpdateRequest); err != nil {

		fmt.Printf("UpdateTransferV2 Bind Error %s \n", err)

		return err
	}

	if err := m.TransferAction.UpdateTransfer(transferUpdateRequest.TransferSpecificUpdateRequest); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Transfer can not update.")
	}

	fmt.Printf("transfer booking update 1->> %v \n", *transferUpdateRequest.BookingUpdateRequest)

	response := m.Controller.UpdateTransferBooking(transferUpdateRequest.BookingUpdateRequest)

	if response == nil {
		return echo.NewHTTPError(http.StatusNotFound, "Bookings do not match with SupplierBooking.")
	}

	var errBooking error

	response.Body.(*model.BookingTransferUpdateResponse).Booking, errBooking = m.BookingAction.GetBooking(transferUpdateRequest.BookingUpdateRequest.BookingId)

	if errBooking != nil {
		return echo.NewHTTPError(http.StatusNotFound, "could not load booking by id.")
	}

	response.Body.(*model.BookingTransferUpdateResponse).Transfer = transferUpdateRequest.TransferSpecificUpdateRequest

	return m.Context.JSON(http.StatusOK, response.Body)
}

func (m *AdminTransferController) ApplyTransferDiff() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		return m.Context.JSON(http.StatusBadRequest, "Update transfer details Id must be int")
	}
	transferDetails := &[]model.TransferSupplierDiff{}
	if err := m.Context.Bind(transferDetails); err != nil {
		fmt.Printf("ApplyTransferDiff Bind Error %s \n", err)
		return m.Context.JSON(http.StatusFailedDependency, err.Error())
	}
	if err := m.TransferAction.ApplyTransferDiff(id, transferDetails); err != nil {
		return m.Context.JSON(http.StatusInternalServerError, "Transfer:detail can not update.")
	}

	return m.Context.JSON(http.StatusOK, &rrcontroller.JsonResponse{
		Body: &model.BookingTransferUpdateResponse{
			ReturnCode: 200,
			Booking:    id,
			Transfer:   id,
		},
	})
}
