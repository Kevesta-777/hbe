package action

import (
	"encoding/json"
	"errors"
	"fmt"
	"roomres/action/margin"
	"roomres/bokun"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
)

func (m *ItineraryAction) CreateMultiTourItinerary(itineraryRequest *model.MultiTourItineraryRequest) (*repository.Itinerary, error) {

	state := repository.BookingStatusItineraryDraft
	if itineraryRequest.UseTemplate {
		state = repository.BookingStatusItineraryTemplateDraft
	}
	itinerary, _ := m.CreateItineraryFirstMultiTour(itineraryRequest, state)

	return itinerary, nil
}

func (m *ItineraryAction) GetMultiTourMainContactDetails(multitourSettings *model.MultiTourSettings) []*bokun.AnswerDto {
	mainContactDetails := []*bokun.AnswerDto{}
	mainContactDetails = append(mainContactDetails, &bokun.AnswerDto{
		QuestionId: "firstName",
		Values:     []string{multitourSettings.DefaultSettings.FirstName},
	})
	mainContactDetails = append(mainContactDetails, &bokun.AnswerDto{
		QuestionId: "lastName",
		Values:     []string{multitourSettings.DefaultSettings.LastName},
	})
	mainContactDetails = append(mainContactDetails, &bokun.AnswerDto{
		QuestionId: "gender",
		Values:     []string{multitourSettings.DefaultSettings.Gender},
	})
	mainContactDetails = append(mainContactDetails, &bokun.AnswerDto{
		QuestionId: "email",
		Values:     []string{multitourSettings.DefaultSettings.Email},
	})
	mainContactDetails = append(mainContactDetails, &bokun.AnswerDto{
		QuestionId: "nationality",
		Values:     []string{multitourSettings.DefaultSettings.Nationality},
	})
	mainContactDetails = append(mainContactDetails, &bokun.AnswerDto{
		QuestionId: "dateOfBirth",
		Values:     []string{multitourSettings.DefaultSettings.DateOfBirth},
	})
	mainContactDetails = append(mainContactDetails, &bokun.AnswerDto{
		QuestionId: "passportId",
		Values:     []string{multitourSettings.DefaultSettings.PassportId},
	})
	mainContactDetails = append(mainContactDetails, &bokun.AnswerDto{
		QuestionId: "passportExpiry",
		Values:     []string{multitourSettings.DefaultSettings.PassportExpiry},
	})
	mainContactDetails = append(mainContactDetails, &bokun.AnswerDto{
		QuestionId: "organization",
		Values:     []string{multitourSettings.DefaultSettings.Organization},
	})
	mainContactDetails = append(mainContactDetails, &bokun.AnswerDto{
		QuestionId: "language",
		Values:     []string{multitourSettings.DefaultSettings.Language},
	})

	return mainContactDetails
}

func (m *ItineraryAction) CreateItineraryFirstMultiTour(request *model.MultiTourItineraryRequest, status int) (*repository.Itinerary, error) {
	multitourSettingVariable := m.ProfileRepository.GetVariable(m.Context.Profile.Id, repository.MultitourSettingEnum)
	mainContactDetails := []*bokun.AnswerDto{}
	if multitourSettingVariable != nil && multitourSettingVariable.Value != "" {
		var multitourSettings *model.MultiTourSettings
		err := json.Unmarshal([]byte(multitourSettingVariable.Value), &multitourSettings)
		if err != nil {
			fmt.Println("error", err)
			return nil, err
		}

		if multitourSettings != nil && multitourSettings.DefaultSettings != nil {
			mainContactDetails = m.GetMultiTourMainContactDetails(multitourSettings)
		}

		request.BookingRequest.CheckoutRequest.ShoppingCart.BookingAnswers.MainContactDetails = mainContactDetails
	}

	activityBookings := request.BookingRequest.CheckoutRequest.ShoppingCart.BookingAnswers.ActivityBookings
	if activityBookings == nil || len(activityBookings) == 0 {
		return nil, fmt.Errorf("Wrong Booking Request")
	}
	passenger := activityBookings[0].Passengers[0]
	//get first name and last name
	firstName := ""
	lastName := ""
	for _, item := range passenger.PassengerDetails {
		if item.QuestionId == "firstName" {
			firstName = item.Values[0]
		} else if item.QuestionId == "lastName" {
			lastName = item.Values[0]
		}
	}

	itineraryRequest := &repository.ItineraryCreationRequest{
		AgencyId: request.AgencyId,
		UserId:   request.UserId,

		BookingRequest: &repository.BookingRequest{BookingGroupCode: ""},
		UseTemplate:    request.UseTemplate,
		Itinerary: &repository.Itinerary{

			UserId:   request.UserId,
			AgencyId: request.AgencyId,

			DepositRequired: false,

			ItineraryDetails: &repository.ItineraryDetails{

				Rooms: []*repository.ItineraryRoom{
					{
						Guests: []*repository.ItineraryRoomGuest{
							{
								FirstName: firstName,
								LastName:  lastName,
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

	m.MultiTourAction.CreateMultiTour(request.BookingRequest, status)

	m.RefreshItineraryByItineraryId(itineraryRequest.Itinerary.Id)

	itinerary := m.GetItinerary(itineraryRequest.Itinerary.Id)

	itinerary = m.RecalculateItinerary(itinerary)

	m.SaveItinerary(itinerary)

	return itinerary, nil
}

func (m *ItineraryAction) CreateMultiTourHold(request *model.MultiTourHoldRequest) *model.ItineraryConfirmation {

	itinerary, _ := m.CreateItineraryFirstMultiTour(&model.MultiTourItineraryRequest{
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

func (m *ItineraryAction) AddMultiTourBookingToItinerary(itineraryRequest *model.MultiTourItineraryRequest) (*repository.Itinerary, error) {

	fmt.Printf("itinerary request   %v\n", *itineraryRequest)

	itineraryRecord := m.BookingItineraryRepository.Get(itineraryRequest.BookingRequest.ItineraryId)

	if itineraryRecord.Status != repository.ItineraryStatusCreated && itineraryRecord.Status != repository.ItineraryStatusTemplateDraft {
		return nil, errors.New("Unable to add booking to a Processed Itinerary")
	}

	multitourSettingVariable := m.ProfileRepository.GetVariable(m.Context.Profile.Id, repository.MultitourSettingEnum)
	mainContactDetails := []*bokun.AnswerDto{}
	if multitourSettingVariable != nil && multitourSettingVariable.Value != "" {
		var multitourSettings *model.MultiTourSettings
		err := json.Unmarshal([]byte(multitourSettingVariable.Value), &multitourSettings)
		if err != nil {
			return nil, err
		}

		if multitourSettings != nil && multitourSettings.DefaultSettings != nil {
			mainContactDetails = m.GetMultiTourMainContactDetails(multitourSettings)
		}

		itineraryRequest.BookingRequest.CheckoutRequest.ShoppingCart.BookingAnswers.MainContactDetails = mainContactDetails
	}

	itineraryRequest.BookingRequest.ItineraryId = itineraryRecord.Id
	itineraryRequest.BookingRequest.ItineraryCode = itineraryRecord.Code
	itineraryRequest.BookingRequest.BookingGroupCode = itineraryRecord.Code

	status := repository.BookingStatusItineraryDraft
	if itineraryRequest.UseTemplate {
		status = repository.BookingStatusItineraryTemplateDraft
	}
	booking := m.MultiTourAction.CreateMultiTourBooking(itineraryRequest.BookingRequest, status)
	m.BookingRepository.Save(booking)
	m.BookingAction.PreserveBookingLoyaltyScopeRequest(&model.BookingScopeRequest{BookingIds: []int{booking.BookingId}})

	err := m.RefreshMultiTourBooking(booking)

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

func (m *ItineraryAction) BookMultiTours(itinerary *repository.Itinerary, status int) (multitourConfirmations []*model.MultiTourBookingConfirmation, allConfirmed bool) {

	allConfirmed = true

	for _, multitourBooking := range itinerary.MultiTourBookings {

		multitourBookingDb, err := model.NewMultiTourBookingDbFromBooking(multitourBooking)

		if err != nil {
			// do something
			continue
		}

		multitourConfirmations = append(multitourConfirmations, &model.MultiTourBookingConfirmation{Booking: multitourBookingDb})
	}

	for _, multitourConfirmation := range multitourConfirmations {
		multitourConfirmation.Booking.Booking.AgentBookingFee = m.CalculateChargeBookingAmount(itinerary.AgentBookingFee, multitourConfirmation.Booking.Booking.Total, itinerary.TotalChargeAmount)
		multitourConfirmation.Booking.Booking.Total += m.CalculateChargeBookingAmount(itinerary.AgentBookingFee, multitourConfirmation.Booking.Booking.Total, itinerary.TotalChargeAmount)

		multitourConfirmation.Booking = m.MultiTourAction.ConfirmMultiTour(multitourConfirmation.Booking)

		if !multitourConfirmation.Booking.Details.IsConfirmed() {

			allConfirmed = false

			//failed multitour booking

			multitourConfirmation.Failed = true

			break
		} else {

			multitourConfirmation.Confirmed = true

			multitourConfirmation.Booking.Booking.Status = status

			m.BookingRepository.Save(multitourConfirmation.Booking.Booking)
		}
	}

	return
}

func (m *ItineraryAction) RefreshMultiTourBooking(booking *repository.Booking) bool {

	multitourBookingDb, err := model.NewMultiTourBookingDbFromBooking(booking)

	if err != nil || multitourBookingDb.Details.BookingRequest == nil {
		return false
	}

	bookingRequest := multitourBookingDb.Details.BookingRequest

	// sessionId := fmt.Sprintf("temp%d", time.Now().UnixNano())

	sessionId := bookingRequest.CheckoutRequest.ShoppingCart.Uuid

	err, cartRes := m.MultiTourAction.BokunApiClient.GetCart(&bokun.GetCartQuery{
		SessionId: sessionId,
	})

	if err != nil {

		booking.Status = repository.BookingStatusItineraryDraftUnavailable
		m.BookingRepository.Save(booking)

		return false
	}

	originalTotalAmount := cartRes.TotalPrice
	totalAmount := cartRes.TotalPrice

	currencyFrom := m.MultiTourAction.BokunApiClient.Settings.Currency
	currencyTo := m.Context.Profile.CurrencyCode
	exchangeRate := m.ExchangeRateRepository.GetRate(currencyFrom, currencyTo)
	if exchangeRate != nil {
		totalAmount = originalTotalAmount * exchangeRate.ExchangeRate
	}

	marginOutput := m.MarginAction.CalculateMargins(&margin.MarginInput{
		ProfileId:          booking.ProfileId,
		ProviderId:         booking.ProviderId,
		AffiliateProfileId: booking.AffiliateProfileId,
		AgencyId:           booking.AgencyId,
		UserId:             booking.UserId,
		StrategyGroupId:    booking.StrategyGroupId,
		ProviderCost:       totalAmount,
		GrossProfitOnline:  0.0,
	})

	total := marginOutput.SellRate
	total = float32(utils.RoundWithValue(float64(total), model.MULTITOUR_ROUND_AMOUNT))

	booking.NativeProviderCurrency = currencyFrom
	booking.NativeProviderTotal = originalTotalAmount
	booking.ProviderTotal = totalAmount
	booking.Total = total
	// booking.DepositTotal = total * multitour.MultiTourDepositRate
	booking.Commission = marginOutput.Commission
	booking.CommissionPayout = marginOutput.CommissionPayout
	booking.CommissionRr = marginOutput.CommissionCompany

	multitourBookingDb.UpdateMultiTourDetailsBookingData()

	m.BookingRepository.Save(multitourBookingDb.Booking)

	return true
}
