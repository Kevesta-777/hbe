package action

import (
	"bytes"
	"errors"
	"fmt"
	"roomres/action/margin"
	"roomres/hbemodels/models"
	"roomres/repository"
	"roomres/utils"
	"strings"
)

func (m *ItineraryAction) RefreshBooking_PriceCheck(itineraryRequest *repository.ItineraryRequest, booking *repository.Booking, unavailableStatus int) (error, *repository.Booking, string) {
	logScope := m.Log.StartLogScope(utils.LogScopeRef{})

	request := m.GenerateHbeRequest(booking)

	if request == nil {
		logScope.LogEvent(utils.EventTypeError, "RefreshBooking_PriceCheck - GenerateHbeRequest", fmt.Sprintf("%s", "error"))
		return nil, booking, ""
	}
	logScope.LogEvent(utils.EventTypeInfo1, "RefreshBooking_PriceCheck - request", fmt.Sprintf("%v", *request))

	response := m.HbeClient.SearchRequest(request)

	if len(response.ErrorMessages) > 0 {
		for _, error := range response.ErrorMessages {
			logScope.LogEvent(utils.EventTypeError, "RefreshBooking_PriceCheck - SearchRequest error", fmt.Sprintf("%s %s", error.Code, error.Message))
		}
		booking.Status = unavailableStatus //repository.BookingStatusItineraryDraftUnavailable
		m.BookingRepository.Save(booking)

		return nil, booking, ""
	}
	logScope.LogEvent(utils.EventTypeInfo1, "RefreshBooking_PriceCheck - Search Response", fmt.Sprintf("%v", *response))

	return m.UpdateBooking_PriceCheck(itineraryRequest, booking.BookingId, response, unavailableStatus)
}

func (m *ItineraryAction) UpdateBooking_PriceCheck(itineraryRequest *repository.ItineraryRequest, bookingId int, hbeResponse *models.HotelSearchResponse, unavailableStatus int) (error, *repository.Booking, string) {

	bookingRepository := m.Context.RepositoryFactory.CreateBookingRepository()

	booking := bookingRepository.Get(bookingId)

	if len(hbeResponse.Hotels) == 0 {
		fmt.Print("not hotels found ")

		booking.Status = unavailableStatus //repository.BookingStatusItineraryDraftUnavailable
		bookingRepository.Save(booking)

		return errors.New("Hotel not found."), booking, ""
	}

	if len(hbeResponse.Hotels) == 0 || len(hbeResponse.Hotels[0].RoomTypes) == 0 {

		booking.Status = unavailableStatus //unavailableStatusrepository.BookingStatusItineraryDraftUnavailable
		bookingRepository.Save(booking)

		return errors.New("The room you were trying to book has sold out. Please choose another."), booking, ""
	}

	hbeHotel := hbeResponse.Hotels[0]
	hbeRoomType := hbeHotel.RoomTypes[0]

	/*
		if booking.Status != repository.BookingStatusItineraryTemplateDraft &&
			booking.Status != repository.BookingStatusItineraryCustomerSelectedDates &&
			booking.Status != repository.BookingStatusItineraryCustomerSubmitedSelection {
			booking.Status = repository.BookingStatusItineraryDraft
		}
	*/

	netRate := hbeRoomType.Rate.Total + hbeRoomType.Rate.SurchargeTotal
	grossProfitOnline := hbeRoomType.Rate.GrossProfitOnline

	providerTotalBefore := booking.ProviderTotal

	infoText := ""

	if providerTotalBefore < netRate || utils.MoreStrictDeadline(hbeRoomType.CancellationDeadline, booking.BookingDetails.CancellationDeadline) {

		infoText = fmt.Sprintf(
			"Provider Rate,  expected: %.5f , actual: %.5f ; Cancellation Deadline, expected %s, actual %s",
			providerTotalBefore,
			netRate,
			booking.BookingDetails.CancellationDeadline,
			hbeRoomType.CancellationDeadline)

		var ok = false

		if (netRate - providerTotalBefore) <= (providerTotalBefore*1.0)/100.0 {

			booking.ProviderTotal = netRate
			bookingRepository.Save(booking)

			ok = true
		}

		if !ok {

			booking.Status = unavailableStatus //repository.BookingStatusItineraryDraftUnavailable
			bookingRepository.Save(booking)

			return errors.New(fmt.Sprintf("Rate has been changed,  please check a new rate and try again. %s", infoText)), booking, infoText
		}

		if (booking.ProviderId == models.DOTW || booking.ProviderId == models.DirectSupplier) &&
			!utils.CheckCancellationDeadlineFoHeld(booking.BookingDetails.CancellationDeadline,
				hbeRoomType.CancellationDeadline) {

			booking.Status = unavailableStatus //repository.BookingStatusItineraryDraftUnavailable
			booking.BookingDetails.CancellationDeadline = hbeRoomType.CancellationDeadline
			bookingRepository.Save(booking)

			return errors.New(fmt.Sprintf("Cancellation Policy has been changed,  please check a new rate and try again. %s", infoText)), booking, infoText
		}
	}

	booking.RoomType = hbeRoomType.Description

	booking.BookingDetails.Breakfast = hbeRoomType.Breakfast
	booking.BookingDetails.CancelPolicies = hbeRoomType.CancellationPolicy
	booking.BookingDetails.FreeCancellation = hbeRoomType.FreeCancellationPolicy
	booking.BookingDetails.DetailedCancellationPolicy = hbeRoomType.DetailedCancellationPolicy
	booking.BookingDetails.CancellationDeadline = hbeRoomType.CancellationDeadline
	booking.BookingDetails.HotelNotes = m.GenerateProviderNotes(hbeHotel)

	booking.BookingDetails.RoomId = hbeRoomType.ShortRef
	booking.BookingDetails.RoomRateCode = hbeRoomType.Ref
	booking.BookingDetails.RoomPromo = hbeRoomType.Promo

	if hbeRoomType.BedTypes != nil {

		booking.BookingDetails.AvailableBedTypes = []*repository.BedType{}
		for _, bedType := range hbeRoomType.BedTypes {

			booking.BookingDetails.AvailableBedTypes = append(booking.BookingDetails.AvailableBedTypes, &repository.BedType{
				Id:          bedType.Id,
				Description: bedType.Description,
			})
		}
	}

	booking.BookingDetails.RoomNRF = hbeRoomType.NonRefundable

	for _, room := range booking.BookingDetails.Rooms {
		room.BoardType = hbeRoomType.BoardTypeText

		if booking.BookingDetails.AvailableBedTypes != nil {
			for _, bedType := range booking.BookingDetails.AvailableBedTypes {

				if strings.ToLower(room.BedTypeId2Description) == strings.ToLower(bedType.Description) {
					room.BedTypeId2 = bedType.Id
					break
				}
			}

			if len(booking.BookingDetails.AvailableBedTypes) > 0 && room.BedTypeId2 == "" {
				room.BedTypeId2 = booking.BookingDetails.AvailableBedTypes[0].Id
				room.BedTypeId2Description = booking.BookingDetails.AvailableBedTypes[0].Description
			}
		}
	}

	marginOutput := m.MarginAction.CalculateMargins(&margin.MarginInput{
		ProfileId:          booking.ProfileId,
		ProviderId:         booking.ProviderId,
		AffiliateProfileId: booking.AffiliateProfileId,
		AgencyId:           booking.AgencyId,
		UserId:             booking.UserId,
		StrategyGroupId:    booking.StrategyGroupId,
		ProviderCost:       netRate,
		GrossProfitOnline:  grossProfitOnline,
	})

	booking.ProviderTotal = netRate
	booking.Commission = marginOutput.Commission
	booking.CommissionRr = marginOutput.CommissionCompany

	// do not update sell rate if new rate is greater
	if providerTotalBefore == netRate {
		booking.Total = marginOutput.SellRate
		booking.CommissionPayout = marginOutput.CommissionPayout
	}

	m.PopulateFeeAndTaxes(hbeRoomType, booking.BookingDetails)

	if itineraryRequest.CheckUserExpectation {

		var checkUserInfo bytes.Buffer

		updatedTotal := marginOutput.SellRate

		if itineraryRequest.UserExpectedTotal < updatedTotal {

			checkUserInfo.WriteString(fmt.Sprintf("%.5f => %.5f, ", itineraryRequest.UserExpectedTotal, updatedTotal))

		} else {

			checkUserInfo.WriteString(fmt.Sprintf("%.5f == %.5f, ", itineraryRequest.UserExpectedTotal, updatedTotal))
		}

		if utils.MoreStrictDeadline(hbeRoomType.CancellationDeadline, itineraryRequest.UserExpectedCancellationDeadline) {

			checkUserInfo.WriteString(fmt.Sprintf("%s => %s", itineraryRequest.UserExpectedCancellationDeadline, hbeRoomType.CancellationDeadline))
		} else {

			checkUserInfo.WriteString(fmt.Sprintf("%s == %s", itineraryRequest.UserExpectedCancellationDeadline, hbeRoomType.CancellationDeadline))
		}

		infoText = fmt.Sprintf("%s | %s", infoText, checkUserInfo.String())
	}

	bookingRepository.Save(booking)

	return nil, booking, infoText
}
