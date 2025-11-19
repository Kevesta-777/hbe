package action

import (
	"encoding/json"
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"strconv"
	"time"
)

func (m *TransferAction) GenerateCancellationPolicyText(tripTime time.Time) string {

	cxlDeadline := tripTime.AddDate(0, 0, -4)

	return fmt.Sprintf("FREE Cancellation till %s", cxlDeadline.Format(utils.LayoutDD_Month_YYYY_HH_MM))
}

func (m *TransferAction) GenerateCancelDeadline(tripTime time.Time) time.Time {

	return tripTime.AddDate(0, 0, -4)
}

func (m *TransferAction) CancelBooking(request *model.TransferBookingCancelRequest) *model.TransferBookingResponse {
	transferBooking := m.TransferBookingRepository.GetByBookingReference(request.BookingReference)
	if transferBooking == nil {
		return &model.TransferBookingResponse{
			Error: "Wrong booking reference",
		}
	}

	bookingResponse, error := m.HolidayTaxClient.CancelBooking(request.BookingReference, request.TransferId)
	if error != nil {
		return &model.TransferBookingResponse{
			Error: "Failed to cancel booking",
		}
	}

	if bookingResponse.Error != nil {
		return bookingResponse
	}

	//update record
	transferBooking.Status = repository.BookingStatusAgentRequestCancellation
	transferBooking.CancelledAt = utils.GetCurrentLocalCompanyTime()
	//transfersStr, _ := json.Marshal(bookingResponse.Booking.Transfers)
	//transferBooking.TransfersStr = string(transfersStr)

	m.TransferBookingRepository.Save(transferBooking)

	return bookingResponse
}

func (m *TransferAction) CancelBookingInternal(request *model.TransferBookingCancelRequestInternal) *model.TransferBookingResponse {

	booking := m.TransferBookingRepository.Get(request.BookingId)

	var details *model.TransferDetails

	json.Unmarshal([]byte(booking.DetailsJson), &details)

	response := m.CancelBooking(&model.TransferBookingCancelRequest{
		BookingReference: booking.BookingReference,
		TransferId:       strconv.Itoa(details.BookingRequest.Response.Transfers[0].TransferId),
	})

	return response
}
