package action

import (
	"errors"
	"fmt"
	"roomres/action/margin"
	"roomres/events"
	"roomres/model"
	"roomres/model/carrental"
	"roomres/repository"
	"roomres/utils"
	"sort"
	"strings"
	"time"
)

func (m *ItineraryAction) CreateCarRentalItinerary(itineraryRequest *model.CarRentalItineraryRequest) (*repository.Itinerary, error) {

	state := repository.BookingStatusItineraryDraft
	if itineraryRequest.UseTemplate {
		state = repository.BookingStatusItineraryTemplateDraft
	}
	itinerary, _ := m.CreateItineraryFirstCarRental(itineraryRequest, state)

	return itinerary, nil
}

func (m *ItineraryAction) CreateItineraryFirstCarRental(request *model.CarRentalItineraryRequest, status int) (*repository.Itinerary, error) {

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
								FirstName: request.BookingRequest.Firstname,
								LastName:  request.BookingRequest.Lastname,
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

	m.CarRentalAction.CreateCarRental(request.BookingRequest, status)

	m.RefreshItineraryByItineraryId(itineraryRequest.Itinerary.Id)

	itinerary := m.GetItinerary(itineraryRequest.Itinerary.Id)

	itinerary = m.RecalculateItinerary(itinerary)

	m.SaveItinerary(itinerary)

	return itinerary, nil
}

func (m *ItineraryAction) CreateCarRentalHold(request *model.CarRentalHoldRequest) *model.ItineraryConfirmation {
	itinerary, _ := m.CreateItineraryFirstCarRental(&model.CarRentalItineraryRequest{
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

func (m *ItineraryAction) AddCarRentalBookingToItinerary(itineraryRequest *model.CarRentalItineraryRequest) (*repository.Itinerary, error) {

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
	booking := m.CarRentalAction.CreateCarRentalBooking(itineraryRequest.BookingRequest, status)
	m.BookingRepository.Save(booking)
	m.BookingAction.PreserveBookingLoyaltyScopeRequest(&model.BookingScopeRequest{BookingIds: []int{booking.BookingId}})

	// err := m.RefreshCarRentalBooking(booking)

	// if !err {

	// 	// set booking in deleted ( or failed ) status

	// 	return nil, nil
	// }

	m.RefreshItineraryByItineraryId(itineraryRequest.BookingRequest.ItineraryId)

	itinerary := m.GetItinerary(itineraryRequest.BookingRequest.ItineraryId)

	itinerary = m.RecalculateItinerary(itinerary)

	//itinerary.TotalChargeAmount = itinerary.Total
	m.SaveItinerary(itinerary)

	//itinerary = m.RecalculateItinerary(itinerary)

	return itinerary, nil
}

func (m *ItineraryAction) BookCarRentals(itinerary *repository.Itinerary, status int) (carrentalConfirmations []*model.CarRentalBookingConfirmation, allConfirmed bool) {

	allConfirmed = true

	for _, carrentalBooking := range itinerary.CarRentalBookings {
		if m.RefreshCarRentalBooking(carrentalBooking) {
			carrentalBookingDb, err := model.NewCarRentalBookingDbFromBooking(carrentalBooking)
			if err != nil {
				// do something
				continue
			}

			carrentalConfirmations = append(carrentalConfirmations, &model.CarRentalBookingConfirmation{Booking: carrentalBookingDb})
		}
	}

	for _, carrentalConfirmation := range carrentalConfirmations {
		carrentalConfirmation.Booking.Booking.AgentBookingFee = m.CalculateChargeBookingAmount(itinerary.AgentBookingFee, carrentalConfirmation.Booking.Booking.Total, itinerary.TotalChargeAmount)
		carrentalConfirmation.Booking.Booking.Total += m.CalculateChargeBookingAmount(itinerary.AgentBookingFee, carrentalConfirmation.Booking.Booking.Total, itinerary.TotalChargeAmount)

		carrentalConfirmation.Booking = m.CarRentalAction.ConfirmCarRental(carrentalConfirmation.Booking)

		if !carrentalConfirmation.Booking.Details.IsConfirmed() {

			allConfirmed = false

			//failed carrental booking

			carrentalConfirmation.Failed = true

			break
		} else {

			carrentalConfirmation.Confirmed = true

			carrentalConfirmation.Booking.Booking.Status = status

			m.BookingRepository.Save(carrentalConfirmation.Booking.Booking)
		}
	}

	return
}

func (m *ItineraryAction) RefreshCarRentalBooking(booking *repository.Booking) bool {

	carrentalBookingDb, err := model.NewCarRentalBookingDbFromBooking(booking)

	if err != nil || carrentalBookingDb.Details.BookingRequest == nil {
		return false
	}

	bookingRequest := carrentalBookingDb.Details.BookingRequest

	rateDetail := carrentalBookingDb.Details.RateDetail

	var detailResponse *model.CarRentalRateRuleResponse
	var idContext string = bookingRequest.IdContext
	if rateDetail == nil {
		carrentalDetailRequest := &model.CarRentalRateRuleRequest{
			IdContext: bookingRequest.IdContext,
		}
		detailResponse = m.CarRentalAction.CarRentalClient.RateRuleFromContext(carrentalDetailRequest)
	} else {
		birthday, _ := time.Parse(utils.LayoutYYYYMMDD, bookingRequest.Birthdate)
		years := time.Now().Year() - birthday.Year()
		if time.Now().YearDay() < birthday.YearDay() {
			years--
		}

		carrentalDetailRequest := &model.CarRentalRateSearchRequest{
			StartDate:        bookingRequest.From,
			EndDate:          bookingRequest.To,
			FromLocationCode: rateDetail.LocationDetails[0].Code,
			ToLocationCode:   rateDetail.LocationDetails[1].Code,
			DriverAge:        years,
			DriverCountry:    bookingRequest.Country,
			VendorCarType:    rateDetail.Vehicle.VendorCarType,
			VendorRateID:     rateDetail.RentalRate.RateQualifier.VendorRateID,
			VendorPrefCode:   rateDetail.VehRentalCore.Code,
			VehicleClassSize: rateDetail.Vehicle.VehClass.Size,
			ExcessHash:       m.GetExcessHash(rateDetail.RentalRate.VehicleCharges.VehicleCharge, rateDetail.PricedCoverages),
		}

		fmt.Println("Excess Hash = ", carrentalDetailRequest.ExcessHash)

		detailResponse, idContext = m.CarRentalAction.SearchCarRentalRateRule(carrentalDetailRequest)
	}

	if detailResponse == nil || detailResponse.Error != nil || detailResponse.Result == nil {

		booking.Status = repository.BookingStatusItineraryDraftUnavailable
		m.BookingRepository.Save(booking)

		return false
	}

	if detailResponse.Result != nil {
		carrentalBookingDb.Details.CancellationPolicyText =
			m.CarRentalAction.GenerateCancellationPolicyText(
				m.ProfileAction.GetProfileCurrencyCode(booking.ProfileId),
				detailResponse.Result.Result.PricedCoverages)
	}

	carrentalBookingDb.Details.RateDetail = detailResponse.Result.Result
	carrentalBookingDb.Details.BookingRequest.IdContext = idContext
	carrentalBookingDb.Details.Errors = detailResponse.Error

	result := detailResponse.Result.Result
	totalAmount := result.TotalCharge.EstimatedTotalAmount

	// if carrentalBookingDb.Details.BookingRequest != nil {
	// 	carrentalBookingDb.Details.BookingRequest.IdContext = result.
	// 	carrentalBookingDb.Details.BookingRequest.ModalityCode = modality.Code
	// }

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
		ProviderCost:       totalAmount,
		GrossProfitOnline:  0.0,
	})

	booking.ProviderTotal = totalAmount
	booking.Total = marginOutput.SellRate
	booking.Commission = marginOutput.Commission
	booking.CommissionPayout = marginOutput.CommissionPayout
	booking.CommissionRr = marginOutput.CommissionCompany

	carrentalBookingDb.UpdateCarRentalDetailsBookingData()

	m.BookingRepository.Save(carrentalBookingDb.Booking)

	return true
}

func (m *ItineraryAction) GetExcessHash(vehicleCharges []*carrental.VehicleCharge, pricedCoverages []*carrental.PricedCoverage) string {
	descriptions := []string{}
	for _, item := range vehicleCharges {
		if strings.Contains(item.Description, "excess") {
			descriptions = append(descriptions, item.Description)
		}
	}
	for _, item := range pricedCoverages {
		if item.Charge != nil && strings.Contains(item.Charge.Description, "excess") {
			descriptions = append(descriptions, item.Charge.Description)
		}
	}
	//sort
	sort.Strings(descriptions)
	return utils.GetMD5Hash(strings.Join(descriptions, ","))
}

func (m *ItineraryAction) DeleteCarRental(request *repository.ItineraryBookingRequest) *repository.Itinerary {
	carrentalBooking := m.CarRentalBookingRepository.Get(request.BookingId)

	//update record
	carrentalBooking.ItineraryId = 0
	carrentalBooking.Status = repository.CarRentalBookingStatusItineraryDeleted
	m.CarRentalBookingRepository.Save(carrentalBooking)

	m.RefreshItineraryByItineraryId(request.ItineraryId)

	itinerary := m.GetItinerary(request.ItineraryId)

	itinerary = m.RecalculateItinerary(itinerary)

	m.SaveItinerary(itinerary)

	itinerary = m.GetItinerary(request.ItineraryId)

	return itinerary
}

func (m *ItineraryAction) CancelCarRental(request *repository.ItineraryBookingRequest) *repository.Itinerary {

	carrentalBooking := m.CarRentalBookingRepository.Get(request.BookingId)

	//update record
	carrentalBooking.Status = repository.CarRentalBookingStatusRequestCancellation
	carrentalBooking.CancelledAt = utils.GetCurrentLocalCompanyTime()

	m.CarRentalBookingRepository.Save(carrentalBooking)

	m.RefreshItineraryByItineraryId(request.ItineraryId)

	itinerary := m.GetItinerary(request.ItineraryId)

	itinerary = m.RecalculateItinerary(itinerary)

	m.EventAction.RaiseEvent(&events.CarRentalBookingCancellationEvent{
		CarRentalBookingId: carrentalBooking.Id,
	})

	return itinerary
}

func (m *ItineraryAction) DeleteItineraryCarRental(itineraryCarRentalRequest *repository.ItineraryBookingRequest) (*repository.Itinerary, error) {

	carrental := m.CarRentalBookingRepository.Get(itineraryCarRentalRequest.BookingId)

	carrental.ItineraryId = 0
	carrental.Status = repository.BookingStatusItineraryDeleted

	m.CarRentalBookingRepository.Save(carrental)

	m.RefreshItineraryByItineraryId(itineraryCarRentalRequest.ItineraryId)

	itinerary := m.GetItinerary(itineraryCarRentalRequest.ItineraryId)

	itinerary = m.RecalculateItinerary(itinerary)

	return itinerary, nil
}
