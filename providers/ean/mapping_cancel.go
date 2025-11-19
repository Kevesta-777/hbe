package ean

import (
	"roomres/hbemodels/models"
)

func mapping_hbe_to_cancellationrequest(hbeBookingCancelRequest *models.BookingCancelRequest, cancellationRequest *CancellationRequest) {

	if len(hbeBookingCancelRequest.RoomConfirmationRefs) == 0 {
		return
	}

	cancellationRequest.MinorRev = "30"
	cancellationRequest.ApiExperience = "PARTNER_AFFILIATE"
	cancellationRequest.Email = hbeBookingCancelRequest.Email

	cancellationRequest.ItineraryId = hbeBookingCancelRequest.Ref
	cancellationRequest.ConfirmationNumber = hbeBookingCancelRequest.RoomConfirmationRefs[0]

}
