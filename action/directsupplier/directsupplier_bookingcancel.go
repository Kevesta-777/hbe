package directsupplier

import (
	"roomres/model/directsupplier"
	"strconv"
)

func (m *DirectSupplierAction) Cancel(request *directsupplier.BookingCancelRequest) *directsupplier.BookingCancelResponse {

	bookingId, _ := strconv.Atoi(request.BookingConfirmationNumber)

	err := m.DsAvailabilityUsedRepository.ReleaseAvailability(request.PartnerId, bookingId)

	if err == nil {
		return &directsupplier.BookingCancelResponse{
			Request:                   request,
			BookingStatus:             directsupplier.BookingCancelStatusSuccess,
			BookingCancellationNumber: request.BookingConfirmationNumber,
		}
	}

	return &directsupplier.BookingCancelResponse{
		Request:                   request,
		BookingStatus:             directsupplier.BookingCancelFailedSuccess,
		BookingCancellationNumber: "",
	}
}
