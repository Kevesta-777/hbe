package restel

import (
	"roomres/hbemodels/models"
)

func mapping_precancelresponse_to_hbe(
	preCancelResponse *ConfirmBookResponse,
	bookingCancelResponse *models.BookingCancelResponse) {

	if preCancelResponse.ConfirmBookResponseParam.Status == "00" {
		bookingCancelResponse.Status = "200"

		bookingCancelResponse.Ref = preCancelResponse.ConfirmBookResponseParam.BookingNumber
	} else {
		bookingCancelResponse.Status = "Failed"
		if preCancelResponse.ConfirmBookResponseParam.Error != nil {
			bookingCancelResponse.ErrorMessages = []*models.ErrorMessage{
				&models.ErrorMessage{
					Message: preCancelResponse.ConfirmBookResponseParam.Error.Description,
				}}
		}
	}
}

func mapping_cancelresponse_to_hbe(
	cancelResponse *CancelConfirmedBookResponse,
	hbeBookingCancelResponse *models.BookingCancelResponse) {

	if cancelResponse.CancelConfirmedBookResponseParam.Status == "00" {
		hbeBookingCancelResponse.Status = "200"
	} else {
		hbeBookingCancelResponse.Status = "Failed"
		hbeBookingCancelResponse.ErrorMessages = []*models.ErrorMessage{
			&models.ErrorMessage{Message: cancelResponse.CancelConfirmedBookResponseParam.Comment}}
	}
}

func mapping_cancelfeedetail_to_hbe(
	response *CancelFeeDetailResponse,
	hbeResponse *models.RoomCxlResponse,
	arrivalDate string) {
	hbeResponse.Description, _ = GetFreeCancelDate(response.CancelFeeDetailResponseParam.CancelPolicies, arrivalDate)
}
