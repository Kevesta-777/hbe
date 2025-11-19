package action

import (
	"encoding/json"
	"errors"
	"fmt"
	"roomres/action/margin"
	"roomres/events"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"time"
)

func (m *ItineraryAction) CreateAttractionItinerary(itineraryRequest *model.AttractionItineraryRequest) (*repository.Itinerary, error) {

	state := repository.BookingStatusItineraryDraft
	if itineraryRequest.UseTemplate {
		state = repository.BookingStatusItineraryTemplateDraft
	}
	itinerary, _ := m.CreateItineraryFirstAttraction(itineraryRequest, state)

	return itinerary, nil
}

func (m *ItineraryAction) CreateItineraryFirstAttraction(request *model.AttractionItineraryRequest, status int) (*repository.Itinerary, error) {

	itineraryRequest := &repository.ItineraryCreationRequest{
		AgencyId: request.AgencyId,
		UserId:   request.UserId,

		BookingRequest: &repository.BookingRequest{BookingGroupCode: ""},
		UseTemplate:    request.UseTemplate,
		Itinerary: &repository.Itinerary{

			UserId:   request.UserId,
			AgencyId: request.AgencyId,

			ItineraryDetails: &repository.ItineraryDetails{

				Rooms: []*repository.ItineraryRoom{
					{
						Guests: []*repository.ItineraryRoomGuest{
							{
								FirstName: request.BookingRequest.Paxes[0].Firstname,
								LastName:  request.BookingRequest.Paxes[0].Lastname,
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
	request.BookingRequest.BookingGroupCode = itineraryRequest.Itinerary.Code

	m.AttractionAction.CreateAttraction(request.BookingRequest, status)

	m.RefreshItineraryByItineraryId(itineraryRequest.Itinerary.Id)

	itinerary := m.GetItinerary(itineraryRequest.Itinerary.Id)

	itinerary = m.RecalculateItinerary(itinerary)

	m.SaveItinerary(itinerary)

	return itinerary, nil
}

func (m *ItineraryAction) CreateAttractionHold(request *model.AttractionHoldRequest) *model.ItineraryConfirmation {

	itinerary, _ := m.CreateItineraryFirstAttraction(&model.AttractionItineraryRequest{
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

func (m *ItineraryAction) AddAttractionBookingToItinerary(itineraryRequest *model.AttractionItineraryRequest) (*repository.Itinerary, error) {

	fmt.Printf("itinerary request   %v\n", *itineraryRequest)

	itineraryRecord := m.BookingItineraryRepository.Get(itineraryRequest.BookingRequest.ItineraryId)

	if itineraryRecord.Status != repository.ItineraryStatusCreated && itineraryRecord.Status != repository.ItineraryStatusTemplateDraft {
		return nil, errors.New("Unable to add booking to a Processed Itinerary")
	}

	itineraryRequest.BookingRequest.ItineraryId = itineraryRecord.Id
	itineraryRequest.BookingRequest.ItineraryCode = itineraryRecord.Code
	itineraryRequest.BookingRequest.BookingGroupCode = itineraryRecord.Code

	status := repository.BookingStatusItineraryDraft
	if itineraryRequest.UseTemplate {
		status = repository.BookingStatusItineraryTemplateDraft
	}
	booking := m.AttractionAction.CreateAttractionBooking(itineraryRequest.BookingRequest, status)
	m.BookingRepository.Save(booking)
	m.BookingAction.PreserveBookingLoyaltyScopeRequest(&model.BookingScopeRequest{BookingIds: []int{booking.BookingId}})

	err := m.RefreshAttractionBooking(booking)

	if !err {

		// set booking in deleted ( or failed ) status

		return nil, nil
	}

	m.RefreshItineraryByItineraryId(itineraryRequest.BookingRequest.ItineraryId)

	itinerary := m.GetItinerary(itineraryRequest.BookingRequest.ItineraryId)

	itinerary = m.RecalculateItinerary(itinerary)

	//itinerary.TotalChargeAmount = itinerary.Total
	m.SaveItinerary(itinerary)

	//itinerary = m.RecalculateItinerary(itinerary)

	return itinerary, nil
}

func (m *ItineraryAction) BookAttractions(itinerary *repository.Itinerary, status int) (attractionConfirmations []*model.AttractionBookingConfirmation, allConfirmed bool) {

	allConfirmed = true

	for _, attractionBooking := range itinerary.AttractionBookings {

		attractionBookingDb, err := model.NewAttractionBookingDbFromBooking(attractionBooking)

		if err != nil {
			// do something
			continue
		}

		attractionConfirmations = append(attractionConfirmations, &model.AttractionBookingConfirmation{Booking: attractionBookingDb})
	}

	for _, attractionConfirmation := range attractionConfirmations {

		attractionConfirmation.Booking.Booking.AgentBookingFee = m.CalculateChargeBookingAmount(itinerary.AgentBookingFee, attractionConfirmation.Booking.Booking.Total, itinerary.TotalChargeAmount)
		attractionConfirmation.Booking.Booking.Total += m.CalculateChargeBookingAmount(itinerary.AgentBookingFee, attractionConfirmation.Booking.Booking.Total, itinerary.TotalChargeAmount)

		attractionConfirmation.Booking = m.AttractionAction.ConfirmAttraction(attractionConfirmation.Booking)

		if !attractionConfirmation.Booking.Details.IsConfirmed() {

			allConfirmed = false

			//failed attraction booking

			attractionConfirmation.Failed = true

			break
		} else {

			attractionConfirmation.Confirmed = true

			attractionConfirmation.Booking.Booking.Status = status

			m.BookingRepository.Save(attractionConfirmation.Booking.Booking)
		}
	}

	return
}

func (m *ItineraryAction) RefreshAttractionBooking(booking *repository.Booking) bool {

	attractionBookingDb, err := model.NewAttractionBookingDbFromBooking(booking)

	if err != nil || attractionBookingDb.Details.BookingRequest == nil {
		return false
	}

	bookingRequest := attractionBookingDb.Details.BookingRequest

	fromTime, _ := time.Parse("2006-01-02", bookingRequest.From)
	toTime, _ := time.Parse("2006-01-02", bookingRequest.To)

	if bookingRequest.From == bookingRequest.To {
		toTime = fromTime.AddDate(0, 0, 1)
	}

	attractionDetailRequest := &model.AttractionDetailRequest{
		From: fromTime.Format("2006-01-02"),
		To:   toTime.Format("2006-01-02"),

		ActivityCode: bookingRequest.ActivityCode,
		ModalityCode: bookingRequest.ModalityCode,
		Paxes:        bookingRequest.Paxes,
	}

	detailResponse := m.AttractionAction.GetDetailActivity(attractionDetailRequest)

	if detailResponse == nil || detailResponse.Error != nil || detailResponse.Result == nil || len(detailResponse.Result.Modalities) == 0 {

		booking.Status = repository.BookingStatusItineraryDraftUnavailable
		m.BookingRepository.Save(booking)

		return false
	}

	if len(detailResponse.Result.Modalities) > 0 {

		attractionBookingDb.Details.CancellationPolicyText =
			m.AttractionAction.GenerateCancellationPolicyText(
				m.ProfileAction.GetProfileCurrencyCode(booking.ProfileId),
				detailResponse.Result.Modalities[0].Rates[0].RateDetails[0].OperationDates[0].CancellationPolicies)
	}

	attractionBookingDb.Details.ActivityDetail = detailResponse.Result
	attractionBookingDb.Details.Errors = detailResponse.Error

	modality := detailResponse.Result.Modalities[0]

	totalAmount := modality.Rates[0].RateDetails[0].TotalProviderAmount

	if attractionBookingDb.Details.BookingRequest != nil {
		attractionBookingDb.Details.BookingRequest.ModalityCode = modality.Code

		for _, rate := range modality.Rates {
			for _, rateDetail := range rate.RateDetails {
				sessions, _ := json.Marshal(rateDetail.Sessions)
				if string(sessions) == attractionBookingDb.Details.BookingRequest.Sessions {
					attractionBookingDb.Details.BookingRequest.RateKey = rateDetail.RateKey
					break
				}
			}

		}
	}

	//check if there exists update
	//if totalAmount.Amount != booking.TotalPrice {

	//update prices

	marginOutput := m.MarginAction.CalculateMargins(&margin.MarginInput{
		ProfileId:          booking.ProfileId,
		ProviderId:         booking.ProviderId,
		AffiliateProfileId: booking.AffiliateProfileId,
		AgencyId:           booking.AgencyId,
		UserId:             booking.UserId,
		StrategyGroupId:    booking.StrategyGroupId,
		ProviderCost:       totalAmount.Amount,
		GrossProfitOnline:  0.0,
	})

	booking.ProviderTotal = totalAmount.Amount
	booking.Total = marginOutput.SellRate
	booking.Commission = marginOutput.Commission
	booking.CommissionPayout = marginOutput.CommissionPayout
	booking.CommissionRr = marginOutput.CommissionCompany

	attractionBookingDb.UpdateAttractionDetailsBookingData()

	m.BookingRepository.Save(attractionBookingDb.Booking)

	return true
}

func (m *ItineraryAction) DeleteAttraction(request *repository.ItineraryBookingRequest) *repository.Itinerary {

	attractionBooking := m.AttractionBookingRepository.Get(request.BookingId)

	//update record
	attractionBooking.ItineraryId = 0
	attractionBooking.Status = repository.AttractionBookingStatusItineraryDeleted
	m.AttractionBookingRepository.Save(attractionBooking)

	m.RefreshItineraryByItineraryId(request.ItineraryId)

	itinerary := m.GetItinerary(request.ItineraryId)

	itinerary = m.RecalculateItinerary(itinerary)

	m.SaveItinerary(itinerary)

	itinerary = m.GetItinerary(request.ItineraryId)

	return itinerary
}

func (m *ItineraryAction) CancelAttraction(request *repository.ItineraryBookingRequest) *repository.Itinerary {

	attractionBooking := m.AttractionBookingRepository.Get(request.BookingId)

	//update record
	attractionBooking.Status = repository.AttractionBookingStatusRequestCancellation
	attractionBooking.CancelledAt = utils.GetCurrentLocalCompanyTime()

	m.AttractionBookingRepository.Save(attractionBooking)

	m.RefreshItineraryByItineraryId(request.ItineraryId)

	itinerary := m.GetItinerary(request.ItineraryId)

	itinerary = m.RecalculateItinerary(itinerary)

	m.EventAction.RaiseEvent(&events.AttractionBookingCancellationEvent{
		AttractionBookingId: attractionBooking.Id,
	})

	return itinerary
}

func (m *ItineraryAction) DeleteItineraryAttraction(itineraryAttractionRequest *repository.ItineraryBookingRequest) (*repository.Itinerary, error) {

	attraction := m.AttractionBookingRepository.Get(itineraryAttractionRequest.BookingId)

	attraction.ItineraryId = 0
	attraction.Status = repository.BookingStatusItineraryDeleted

	m.AttractionBookingRepository.Save(attraction)

	m.RefreshItineraryByItineraryId(itineraryAttractionRequest.ItineraryId)

	itinerary := m.GetItinerary(itineraryAttractionRequest.ItineraryId)

	itinerary = m.RecalculateItinerary(itinerary)

	return itinerary, nil
}
