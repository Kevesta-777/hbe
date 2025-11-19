package action

import model "roomres/model/externalapi"

func (m *ExternalAPIAction) Rebook(request *model.RebookRequest) *model.RebookResponse {

	// get original booking

	// create a new booking record in the original booking itinerary
	// using request token data & original booking names & other data from the original booking

	// try to confirm a new booking

	// confirmation is successful

	// move booking details ( update ) from new to original booking ,  update provider rate from the new booking
	// move booking reference from new booking to original,
	// the same details from original booking to be moved to the new one
	// set new booking to status 999 - tmp cxl queue for bookings like this

	return nil
}
