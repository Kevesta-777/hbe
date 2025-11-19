package action

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
)

func (m *ItineraryAction) ItineraryCreateAndConfirm(itineraryRequest *model.ItineraryCreateAndConfirmRequest) (*model.ItineraryConfirmation, error) {

	//create itinerary
	itineraryCreateRequest := &repository.ItineraryCreationRequest{
		AgencyId: itineraryRequest.AgencyId,
		UserId:   itineraryRequest.AgencyId,

		ExpiredBookingId:     itineraryRequest.ExpiredBookingId,
		Itinerary:            itineraryRequest.Itinerary,
		BookingRequest:       itineraryRequest.BookingRequest,
		TopRoomCategoryIndex: itineraryRequest.TopRoomCategoryIndex,

		ActionId: itineraryRequest.ActionId,
	}
	itinerary, err := m.CreateItinerary(itineraryCreateRequest)
	if err != nil {
		fmt.Println("Error on create itinerary", err)
		return nil, err
	}

	if itineraryRequest.BookingRequest.ProviderId == 23 {
		//confirm itinerary
		itineraryConfirmRequest := &repository.ItineraryRequest{
			AgencyId: itineraryRequest.BookingRequest.AgencyId,
			UserId:   itineraryRequest.BookingRequest.UserId,

			ItineraryId: itinerary.Id,

			PaymentMethodId: itineraryRequest.BookingRequest.CCId, //itineraryRequest.PaymentMethodId,
			Token:           itineraryRequest.Token,
			PaymentIntentId: itineraryRequest.PaymentIntentId,

			PaymentType: itineraryRequest.PaymentType,
			AcceptEnett: itineraryRequest.AcceptEnett,

			Hold: false,

			PointsToUse: itineraryRequest.PointsToUse,

			DoNotChargeFirstNonRefundable: true,
		}

		return m.ConfirmItineraryWithPayment(itineraryConfirmRequest, itineraryRequest.BookingRequest), nil
	} else {
		//confirm itinerary
		itineraryConfirmRequest := &repository.ItineraryRequest{
			AgencyId: itineraryRequest.BookingRequest.AgencyId,
			UserId:   itineraryRequest.BookingRequest.UserId,

			ItineraryId: itinerary.Id,

			PaymentMethodId: itineraryRequest.BookingRequest.CCId, //itineraryRequest.PaymentMethodId,
			Token:           itineraryRequest.Token,
			PaymentIntentId: itineraryRequest.PaymentIntentId,

			PaymentType: itineraryRequest.PaymentType,
			AcceptEnett: itineraryRequest.AcceptEnett,

			Hold: false,

			PointsToUse: itineraryRequest.PointsToUse,

			DoNotChargeFirstNonRefundable: true,

			CheckUserExpectation:             true,
			UserExpectedTotal:                itineraryRequest.BookingRequest.Total,
			UserExpectedCancellationDeadline: itineraryRequest.BookingRequest.CancellationDeadline,
		}

		return m.ConfirmItinerary(itineraryConfirmRequest), nil
	}
}
