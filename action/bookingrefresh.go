package action

import (
	"errors"
	"fmt"
	"roomres/action/margin"
	utils2 "roomres/action/utils"
	"roomres/hbemodels/models"
	"roomres/repository"
	"roomres/utils"
	"strings"
)

func (m *ItineraryAction) RefreshBooking(booking *repository.Booking) error {
	logScope := m.Log.StartLogScope(utils.LogScopeRef{})

	request := m.GenerateHbeRequest(booking)

	if request == nil {
		logScope.LogEvent(utils.EventTypeError, "RefreshBooking - GenerateHbeRequest", fmt.Sprintf("%s", "error"))
		return nil
	}
	logScope.LogEvent(utils.EventTypeInfo1, "RefreshBooking - request", fmt.Sprintf("%v", *request))

	response := m.HbeClient.SearchRequest(request)

	if len(response.ErrorMessages) > 0 {
		for _, error := range response.ErrorMessages {
			logScope.LogEvent(utils.EventTypeError, "RefreshBooking - SearchRequest error", fmt.Sprintf("%s %s", error.Code, error.Message))
		}
		booking.Status = repository.BookingStatusItineraryDraftUnavailable
		m.BookingRepository.Save(booking)

		return nil
	}
	logScope.LogEvent(utils.EventTypeInfo1, "RefreshBooking - Search Response", fmt.Sprintf("%v", *response))

	return m.UpdateBooking(booking.BookingId, response)
}

func (m *ItineraryAction) UpdateBooking(bookingId int, hbeResponse *models.HotelSearchResponse) error {

	bookingRepository := m.Context.RepositoryFactory.CreateBookingRepository()

	booking := bookingRepository.Get(bookingId)

	if len(hbeResponse.Hotels) == 0 {
		fmt.Print("not hotels found ")

		booking.Status = repository.BookingStatusItineraryDraftUnavailable
		bookingRepository.Save(booking)

		return nil
	}

	if len(hbeResponse.Hotels) == 0 || len(hbeResponse.Hotels[0].RoomTypes) == 0 {

		booking.Status = repository.BookingStatusItineraryDraftUnavailable
		bookingRepository.Save(booking)

		return errors.New("The room you were trying to book has sold out. Please choose another.")
	}

	hbeHotel := hbeResponse.Hotels[0]
	hbeRoomType := hbeHotel.RoomTypes[0]

	if booking.Status != repository.BookingStatusItineraryTemplateDraft &&
		booking.Status != repository.BookingStatusItineraryCustomerSelectedDates &&
		booking.Status != repository.BookingStatusItineraryCustomerSubmitedSelection {
		booking.Status = repository.BookingStatusItineraryDraft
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

	booking.BookingDetails.ProviderPayByDate = hbeRoomType.ProviderPayByDate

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

	netRate := hbeRoomType.Rate.Total + hbeRoomType.Rate.SurchargeTotal
	grossProfitOnline := hbeRoomType.Rate.GrossProfitOnline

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
	booking.Total = marginOutput.SellRate
	booking.Commission = marginOutput.Commission
	booking.CommissionPayout = marginOutput.CommissionPayout
	booking.CommissionRr = marginOutput.CommissionCompany

	booking.BookingDetails.BillableTotal = hbeRoomType.Rate.BillableTotal
	booking.BookingDetails.BillableCurrency = hbeHotel.BillableCurrency

	m.PopulateFeeAndTaxes(hbeRoomType, booking.BookingDetails)

	if booking.ProviderId == 23 {

		booking.BookingDetails.PaymentOptions = hbeHotel.PaymentOptions
		booking.BookingDetails.DepositPolicies = hbeRoomType.DepositPolicies
	}

	bookingRepository.Save(booking)

	return nil
}

/*
func (m *ItineraryAction) GetPaymentOptions(paymentOptionLink string) *rapid.PaymentOptionResposne {
	rapidProfile := m.Context.Profile.GetVariableValueOrEmpty(repository.HotelCollectSettingsEnum)

	return rapid.NewHotelBookingProviderByDbProfile(rapidProfile, m.Context.Log).GetPaymentOptions(paymentOptionLink)
}

func (m *ItineraryAction) GetDepositPolicies(link string) []*rapid.DepositPolicy {
	rapidProfile := m.Context.Profile.GetVariableValueOrEmpty(repository.HotelCollectSettingsEnum)

	return rapid.NewHotelBookingProviderByDbProfile(rapidProfile, m.Context.Log).GetDepositPolicies(link)
}

*/

func (m *ItineraryAction) GenerateBookingNotes(notes []string) string {

	uniqueNotes := []string{}
	uniqueNotesMap := map[string]int{}

	for _, note := range notes {
		key := strings.ToLower(note)
		if _, ok := uniqueNotesMap[key]; !ok {
			uniqueNotes = append(uniqueNotes, utils.Nl2br(note))
		}
	}

	return strings.Join(uniqueNotes, "<br />")
}

func (m *ItineraryAction) PopulateFeeAndTaxes(hbeRoomType *models.RoomType, bookingDetails *repository.BookingDetails) {

	bookingDetails.Surcharges = []*repository.BookingSurcharge{}
	bookingDetails.HotelFees = []*repository.BookingSurcharge{}

	for _, surcharge := range hbeRoomType.Surcharges {

		item := &repository.BookingSurcharge{
			Name:           surcharge.Name,
			Type:           surcharge.Type,
			Amount:         surcharge.Amount,
			BillableAmount: surcharge.BillableAmount,
		}

		//bookingDetails.Surcharges = append(bookingDetails.Surcharges, item)
		bookingDetails.HotelFees = append(bookingDetails.HotelFees, item)
	}

	for _, tax := range hbeRoomType.Taxes {

		item := &repository.BookingSurcharge{
			Name:           tax.Name,
			Type:           tax.Type,
			Amount:         tax.Amount,
			BillableAmount: tax.Amount,
		}

		//bookingDetails.HotelFees = append(bookingDetails.HotelFees, item)
		bookingDetails.Surcharges = append(bookingDetails.Surcharges, item)
	}

}

/*

$surcharges = [];
foreach($roomType['Taxes'] as $surcharge) {
	$surcharges[] = new PropertyRoomTypeCharge([
		'type' => $surcharge['Type'],
		'amount' => $surcharge['Amount'],
		'name' => $surcharge['Name']
	]);
}
$hotelFees = [];
foreach($roomType['Surcharges'] as $hotelFee) {
	$hotelFees[] = new PropertyRoomTypeCharge([
		'type' => $hotelFee['Type'],
		'amount' => $hotelFee['Amount'],
		'name' => $hotelFee['Name'],
	]);
}



'Provider' => static::PROVIDER,
'ID' => $roomType['ShortRef'],
'RateCode' => $roomType['Ref'],
'Description' => $roomType['Description'],
'IncludesBreakfast' => $roomType['Breakfast'],
'NonRefundable' => $roomType['NonRefundable'],
'Promo' => $roomType['Promo'],
'PricePerNight' => $roomType['Rate']['PerNightBase'],//$roomType['Rate']['PerNight'],
'PricePerNightBase' => $roomType['Rate']['PerNightBase'],
'NightlyRateTotal' => $roomType['Rate']['Total'],
'Total' => $roomType['Rate']['Total'],
'CommissionableTotal' => $roomType['Rate']['Total'],
'Nights' => $roomType['Nights'],
'Rooms' => $numRooms,
'CancellationPolicy' => $roomType['CancellationPolicy'],
'FreeCancellation' => $roomType['FreeCancellationPolicy'],
'RoomNotes' => "",
'MaxOccupancy' => $roomType['NormalBeddingOccupancy'] + $roomType['ExtraBeddingOccupancy'],
'QuotedOccupancy' => $roomType['NormalBeddingOccupancy'],
'NumAvailable' => $roomType['RemainingRooms'],
'Surcharges' => $surcharges,
'HotelFees' => $hotelFees,
'BoardType' => isset($roomType['BoardTypeText']) ? $roomType['BoardTypeText'] : '',


$booking->roomId = $request->roomId;
$booking->roomRateCode = $request->roomRateCode;
$booking->roomNRF = $roomType->NonRefundable;
$booking->roomBreakfast = $roomType->IncludesBreakfast;
$booking->roomPromo = $roomType->Promo;
$booking->surcharges = $hotel->surcharges;
$booking->hotelFees = $hotel->hotelFees;
$booking->hotelNotes = $hotel->getCurrentProviderHotelNotes();

$booking->cancelPolicies = $hotel->cancellationPolicies;
$booking->freeCancellation = $hotel->freeCancellation;
$booking->setRooms($request->getRooms());

*/

func (m *ItineraryAction) GenerateHbeRequest(booking *repository.Booking) *models.HotelSearchRequest {

	//hotelMappings := m.HotelMappingRepository.ListHotelMappingByProviderAndEanHotelId(GetProviderIdForMapping(booking.ProviderId), booking.HotelId)
	hotelMappings := m.HotelMappingRepository.ListHotelMappingByProviderAndEanHotelId_EnabledOnly(utils2.GetProviderIdForMapping(booking.ProviderId), booking.HotelId)

	if len(hotelMappings) == 0 {

		fmt.Printf("%s", " no mappings")
		return nil
	}

	return m.GenerateHbeRequestUsingHotelMappings(booking, booking.ProviderId, hotelMappings)
}

func (m *ItineraryAction) GenerateHbeRequestByBookingAndProviderId(booking *repository.Booking, providerId int) *models.HotelSearchRequest {

	//hotelMappings := m.HotelMappingRepository.ListHotelMappingByProviderAndEanHotelId(GetProviderIdForMapping(booking.ProviderId), booking.HotelId)
	hotelMappings := m.HotelMappingRepository.ListHotelMappingByProviderAndEanHotelId_EnabledOnly(utils2.GetProviderIdForMapping(providerId), booking.HotelId)

	if len(hotelMappings) == 0 {

		fmt.Printf("%s", " no mappings")
		return nil
	}

	return m.GenerateHbeRequestUsingHotelMappings(booking, providerId, hotelMappings)
}

func (m *ItineraryAction) GenerateHbeRequestUsingHotelMappings(booking *repository.Booking, providerId int, hotelMappings []*repository.HotelMapping) *models.HotelSearchRequest {

	request := &models.HotelSearchRequest{ForceRate: true}

	request.AgencyId = booking.AgencyId
	request.UserId = booking.UserId

	request.ProviderId = providerId
	request.CheckIn = booking.CheckIn.Format(utils.LayoutYYYYMMDD)
	request.CheckOut = booking.CheckOut.Format(utils.LayoutYYYYMMDD)
	request.HotelIds = []string{hotelMappings[0].SupplierId}
	request.Details = true

	request.StrategyGroupId = booking.StrategyGroupId

	request.SpecificRoomRefs = []string{booking.BookingDetails.RoomRateCode}

	request.RoomId = booking.BookingDetails.RoomId
	request.RoomRateCode = booking.BookingDetails.RoomRateCode

	for _, room := range booking.BookingDetails.Rooms {

		roomRequest := &models.RoomRequest{

			Adults:   room.Adults,
			Children: room.Children,
			Cots:     0,
			ChildAges: func() []*models.ChildAge {

				ages := []*models.ChildAge{}

				for _, guest := range room.Guests {

					if guest.Type != "AD" {
						ages = append(ages, &models.ChildAge{Age: guest.Age})
					}
				}

				return ages
			}(),
		}

		fmt.Printf("room ------- %v \n", roomRequest)

		request.RequestedRooms = append(request.RequestedRooms, roomRequest)
	}

	return request
}
