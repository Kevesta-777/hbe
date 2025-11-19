package action

import (
	"roomres/model"
	"roomres/repository"
)

func (m *ItineraryAction) CreateItineraryFirstTransfer(request *model.TransferItineraryRequest, status int) (*repository.Itinerary, error) {

	itineraryRequest := &repository.ItineraryCreationRequest{
		AgencyId:       request.AgencyId,
		UserId:         request.UserId,
		UseTemplate:    request.UseTemplate,
		BookingRequest: &repository.BookingRequest{BookingGroupCode: ""},

		Itinerary: &repository.Itinerary{

			UserId:   request.UserId,
			AgencyId: request.AgencyId,

			ItineraryDetails: &repository.ItineraryDetails{

				Rooms: []*repository.ItineraryRoom{
					{
						Guests: []*repository.ItineraryRoomGuest{
							{
								FirstName: request.BookingRequest.Request.Contact.Firstname,
								LastName:  request.BookingRequest.Request.Contact.Lastname,
							},
						},
					},
				},
			},
		},
	}

	m.CreateItineraryRecord(itineraryRequest)

	request.BookingRequest.ItineraryId = itineraryRequest.Itinerary.Id
	request.BookingRequest.ItineraryCode = itineraryRequest.Itinerary.Code

	m.TransferAction.CreateTransfer(request.BookingRequest, status)

	m.RefreshItineraryByItineraryId(itineraryRequest.Itinerary.Id)

	itinerary := m.GetItinerary(itineraryRequest.Itinerary.Id)

	itinerary = m.RecalculateItinerary(itinerary)

	m.SaveItinerary(itinerary)

	return itinerary, nil
}

func (m *ItineraryAction) CreateTransferHold(request *model.TransferHoldRequest) *model.ItineraryConfirmation {

	itinerary, _ := m.CreateItineraryFirstTransfer(&model.TransferItineraryRequest{
		AgencyId:       request.AgencyId,
		UserId:         request.UserId,
		BookingRequest: request.BookingRequest,
	}, repository.BookingStatusItineraryDraft)

	confirmationRequest := &repository.ItineraryRequest{
		AgencyId:    request.AgencyId,
		UserId:      request.UserId,
		ItineraryId: itinerary.Id,
		CreateHold:  true,
	}

	itineraryConfirmation := m.HoldItinerary(confirmationRequest)

	return itineraryConfirmation
}

func (m *ItineraryAction) BookTransfers(itinerary *repository.Itinerary, status int) (transferConfirmations []*model.TransferBookingConfirmation, allConfirmed bool) {

	allConfirmed = true

	for _, transferBooking := range itinerary.TransferBookings {

		transferConfirmations = append(transferConfirmations, &model.TransferBookingConfirmation{Booking: transferBooking})
	}

	for _, transferConfirmation := range transferConfirmations {

		transferConfirmation.BookingResult = m.TransferAction.ConfirmTransfer(transferConfirmation.Booking)
		transferConfirmation.Booking.AgentBookingFee = m.CalculateChargeBookingAmount(itinerary.AgentBookingFee, transferConfirmation.Booking.TotalPrice, itinerary.TotalChargeAmount)
		transferConfirmation.Booking.TotalPrice += m.CalculateChargeBookingAmount(itinerary.AgentBookingFee, transferConfirmation.Booking.TotalPrice, itinerary.TotalChargeAmount)
		if transferConfirmation.BookingResult.Error != "" {

			allConfirmed = false

			//failed transfer booking

			transferConfirmation.Failed = true

			//break   - commented try to confirm them all
		} else {

			transferConfirmation.Confirmed = true

			transferConfirmation.Booking.Status = status
			m.TransferBookingRepository.Save(transferConfirmation.Booking)
		}

	}

	return
}
