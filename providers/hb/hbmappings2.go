package hb

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"strconv"
	"strings"
	"time"

	"roomres/utils"

	. "github.com/ahmetb/go-linq"
	//repository "../roomres/repository"
)

func mapping_hbe_to_checkraterequest(
	bookingRequest *models.BookingRequest,
	checkRateRequest *CheckRateRequest) {

	checkRateRequest.Language = "ENG"
	checkRateRequest.Upselling = "False"
	checkRateRequest.Rooms = []*SimpleRate{}

	for _, room := range bookingRequest.Hotel.Rooms {
		roomRefs := strings.Split(room.Ref, "^SEP^")
		for _, roomRef := range roomRefs {
			checkRateRequest.Rooms = append(checkRateRequest.Rooms, &SimpleRate{
				RateKey: roomRef,
			})
		}

		break
	}
}

func (m *HBClient) mapping_searchresponsedetail_to_hbe(
	logLocal utils.ILog,
	availabilityResponse *AvailabilityResponse,
	hotelSearchRequest *models.HotelSearchRequest,
	hbeHotelSearchResponse *models.HotelSearchResponse) {

	if availabilityResponse.Hotels == nil {
		return
	}

	hbeHotelSearchResponse.Hotels = []*models.Hotel{}
	for _, hotel := range availabilityResponse.Hotels.Hotels {

		hbeHotel := &models.Hotel{HotelId: fmt.Sprintf("%s-%d", hotel.DestinationCode, hotel.HotelId)}

		m.mapping_hoteldetail_to_hbe(logLocal, hotelSearchRequest, hotel, hbeHotel)

		if hbeHotel.CheapestRoom != nil {
			hbeHotelSearchResponse.Hotels = append(hbeHotelSearchResponse.Hotels, hbeHotel)
		}
	}
}

func (m *HBClient) mapping_hoteldetail_to_hbe(logLocal utils.ILog, hotelSearchRequest *models.HotelSearchRequest, hotel *Hotel, hbeHotel *models.Hotel) {

	roomRates := FindBestRoomDetailRateCombinations(hotelSearchRequest.RequestedRooms, hotel.Rooms)

	if hotelSearchRequest.UserId == 503 || hotelSearchRequest.UserId == 107 {

		requestData, _ := json.Marshal(hotelSearchRequest)
		logLocal.LogEvent(utils.EventTypeInfo1, " SendSearchRequest Dmitry1 - request data", fmt.Sprintf("%s %s", m.SearchEndPoint, string(requestData)))

		responseData, _ := json.Marshal(roomRates)
		logLocal.LogEvent(utils.EventTypeInfo1, " SendSearchRequest Dmitry1 - response data", fmt.Sprintf("%s %s", m.SearchEndPoint, string(responseData)))
	}

	hbeRoomTypes := []*models.RoomType{}
	specialRoomRefs := hotelSearchRequest.SpecificRoomRefs

	for _, roomRate := range roomRates {
		hbeRoomType := &models.RoomType{}

		if specialRoomRefs != nil && len(specialRoomRefs) > 0 {
			if !checkSpecialRoomRefs(specialRoomRefs, roomRate) {
				continue
			}
		}

		m.mapping_roomtypedetail_to_hbe(
			hotelSearchRequest.GetLos(),
			hotel,
			roomRate.Room,
			roomRate.Rate,
			hbeRoomType,
			len(hotelSearchRequest.RequestedRooms),
		)

		if hotelSearchRequest.Details && roomRate.Rate != nil && roomRate.Rate.Promotions != nil && len(roomRate.Rate.Promotions) > 0 {
			promotions := []*models.Promotion{}
			for _, promo := range roomRate.Rate.Promotions {

				if !DisplayPromo(promo.Code) {
					continue
				}

				promotions = append(promotions, &models.Promotion{
					Code:   promo.Code,
					Name:   promo.Name,
					Remark: promo.Remark,
				})
			}
			//set promotions
			hbeRoomType.RoomInfo = &models.RoomInfo{
				Promotions: promotions,
			}
		}

		hbeRoomTypes = append(hbeRoomTypes, hbeRoomType)
	}

	// bytes, _ = json.Marshal(hbeRoomTypes)
	// fmt.Println("hbeRoomTypes", string(bytes))

	if hotelSearchRequest.UserId == 503 || hotelSearchRequest.UserId == 107 {

		responseData, _ := json.Marshal(hbeRoomTypes)
		logLocal.LogEvent(utils.EventTypeInfo1, " SendSearchRequest Dmitry2 - response data", fmt.Sprintf("%s %s", m.SearchEndPoint, string(responseData)))
	}

	if len(hbeRoomTypes) > 0 {

		if len(hbeRoomTypes) > 1 {

			hbeRoomTypes = models.CompressRoomTypesListForHotelPage(hbeRoomTypes)
		}

		if hotelSearchRequest.UserId == 503 || hotelSearchRequest.UserId == 107 {

			responseData, _ := json.Marshal(hbeRoomTypes)
			logLocal.LogEvent(utils.EventTypeInfo1, " SendSearchRequest Dmitry3 - response data", fmt.Sprintf("%s", string(responseData)))
		}

		//sort room by price
		From(hbeRoomTypes).OrderBy(func(roomType interface{}) interface{} {
			return roomType.(*models.RoomType).Rate.PerNight
		}).ToSlice(&hbeHotel.RoomTypes)

		cheapestRoomType := hbeHotel.RoomTypes[0]
		hbeHotel.CheapestRoom = cheapestRoomType
	}
}

func (m *HBClient) mapping_roomtypedetail_to_hbe(los int, hotel *Hotel, room *Room, rate *Rate, hbeRoomType *models.RoomType, roomCount int) {

	hbeRoomType.ShortRef = room.Code
	hbeRoomType.OriginalRoomCode = room.Code
	rateKeys := []string{}
	for i := 0; i < roomCount; i++ {
		rateKeys = append(rateKeys, rate.RateKey)
	}
	hbeRoomType.Ref = strings.Join(rateKeys, "^SEP^")

	hbeRoomType.Description = room.Name

	hbeRoomType.Taxes = []*models.Tax{}
	hbeRoomType.Surcharges = []*models.Surcharge{}

	hbeRoomType.Notes = rate.RateComments

	hbeRoomType.Rate = &models.Rate{
		PerNight:     rate.NetValue / float32(los),
		PerNightBase: rate.NetValue / float32(los),
		Total:        rate.NetValue,
		CurrecyCode:  hotel.CurrencyCode,
	}

	hbeRoomType.NonRefundable = true
	if rate.CancellationPolicies != nil && len(rate.CancellationPolicies) > 0 {
		hbeRoomType.CancellationPolicy = m.GenerateCancellationPolicyShort(rate.CancellationPolicies)
		hbeRoomType.FreeCancellationPolicy = GetFreeCancelDate(rate.CancellationPolicies)
		hbeRoomType.CancellationDeadline = GenerateCancellationDeadline(rate.CancellationPolicies)

		if hbeRoomType.CancellationDeadline != "" {
			cd, _ := time.Parse(utils.LayoutYYYYMMDD, hbeRoomType.CancellationDeadline)
			cd = cd.AddDate(0, 0, -1)
			if cd.After(time.Now()) {
				hbeRoomType.NonRefundable = false
			}
		}
	}

	hbeRoomType.Breakfast = rate.IncludesBreakfast()
	hbeRoomType.BoardTypeText = rate.GetBoardType()

	if !(rate.BoardCode == "RO" || hbeRoomType.BoardTypeText == "" || strings.ToUpper(hbeRoomType.BoardTypeText) == "SELF CATERING") {
		hbeRoomType.Breakfast = true
	}

	var totalTaxInclusive float32

	if rate.Taxes != nil && len(rate.Taxes.Taxes) > 0 {

		for _, taxItem := range rate.Taxes.Taxes {

			if !taxItem.Included {

				clientAmount, err := strconv.ParseFloat(taxItem.ClientAmount, 32)

				if err != nil {
					continue
				}

				hbeRoomType.Surcharges = append(hbeRoomType.Surcharges, &models.Surcharge{
					Type:           "Fee",
					Name:           "Resort Fee",
					Amount:         float32(clientAmount) * float32(roomCount),
					BillableAmount: float32(clientAmount) * float32(roomCount),
				})
			} else {

				clientAmount, err := strconv.ParseFloat(taxItem.ClientAmount, 32)

				if err != nil {
					continue
				}

				sellAmount := m.CommissionProvider.CalculateSellRate(float32(clientAmount))

				totalTaxInclusive += float32(clientAmount)

				hbeRoomType.Taxes = append(hbeRoomType.Taxes, &models.Tax{
					Type:   "TaxAndServiceFee",
					Amount: sellAmount * float32(roomCount),
					Name:   "Taxes and Fees",
				})
			}
		}
	}

	hbeRoomType.Rate.PerNightBase -= totalTaxInclusive / float32(los)
}

func FindBestRoomDetailRateCombinations(roomRequests []*models.RoomRequest, rooms []*Room) []*RoomRate {

	roomRates := map[string]*RoomRate{}
	rateCount := 0

	for _, room := range rooms {

		for _, rate := range room.Rates {
			rateCount++
			if strings.ToUpper(rate.RateType) != "BOOKABLE" && strings.ToUpper(rate.RateType) != "RECHECK" {
				continue
			}

			if strings.ToUpper(rate.RateType) == "RECHECK" && len(roomRequests) > 1 {
				continue
			}

			rate.NetValue = rate.GetNet()

			if roomRate, ok := roomRates[rate.RateKey]; !ok {
				roomRates[rate.RateKey] = &RoomRate{Room: room, Rate: rate, OccupanciesFits: 0}
			} else {

				if roomRate.Rate.NetValue > rate.NetValue {
					roomRate.Room = room
					roomRate.Rate = rate
				}
			}
		}
	}

	for _, roomRequest := range roomRequests {
		for _, roomRate := range roomRates {
			if roomRate.Rate.Adults >= roomRequest.Adults && roomRate.Rate.Children >= roomRequest.Children {
				roomRate.OccupanciesFits++
			}
		}
	}

	validCombinations := []*RoomRate{}

	for _, roomRate := range roomRates {
		if roomRate.OccupanciesFits == len(roomRequests) {
			validCombinations = append(validCombinations, roomRate)
		}
	}

	return validCombinations
}

func checkSpecialRoomRefs(specialRoomRefs []string, roomRate *RoomRate) bool {
	for _, specialRoomRef := range specialRoomRefs {
		params := strings.Split(specialRoomRef, "|")
		roomRateParams := strings.Split(roomRate.Rate.RateKey, "|")

		for i := 0; i < 11; i++ {
			if len(params) > i && params[i] != "" && params[i] != roomRateParams[i] {
				return false
			}
		}
	}
	return true
}

func makeBookingRequest(hbeBookingRequest *models.BookingRequest, bookingRequest *BookingRequest) {
	bookingRequest.ClientReference = hbeBookingRequest.InternalRef //"IntegrationAgency"
	bookingRequest.Holder = &Holder{
		FirstName: hbeBookingRequest.Customer.FirstName,
		LastName:  hbeBookingRequest.Customer.LastName,
	}
	bookingRooms := []*BookingRoom{}
	//hotelId := hbeBookingRequest.Hotel.HotelId
	for _, room := range hbeBookingRequest.Hotel.Rooms {
		bookingPaxes := []*BookingPax{}
		paxInfo := strings.Split(strings.Split(room.Ref, "|")[9], "~")
		expectedAdults := utils.ConvertStringToInt(paxInfo[1])
		expectedChildren := utils.ConvertStringToInt(paxInfo[2])

		fmt.Printf("PAX INFO = %d, %d\n", expectedAdults, expectedChildren)

		for _, guest := range room.Guests {
			gender := "AD"
			if !guest.IsAdult {
				gender = "CH"
				expectedChildren--
			} else {
				expectedAdults--
			}
			bookingPaxes = append(bookingPaxes, &BookingPax{
				RoomID:    "1",
				Type:      gender,
				FirstName: guest.FirstName,
				LastName:  guest.LastName,
			})
		}

		if expectedAdults > 0 {
			for i := 0; i < expectedAdults; i++ {
				bookingPaxes = append(bookingPaxes, &BookingPax{
					RoomID: "1",
					Type:   "AD",
				})
			}
		}
		if expectedChildren > 0 {
			for i := 0; i < expectedChildren; i++ {
				bookingPaxes = append(bookingPaxes, &BookingPax{
					RoomID: "1",
					Type:   "CH",
				})
			}
		}

		bookingRooms = append(bookingRooms, &BookingRoom{
			RateKey: room.Ref,
			Paxes:   bookingPaxes,
		})
	}

	bookingRequest.BookingRooms = bookingRooms
}

func (m *HBClient) mapping_bookresponse_to_hbe(
	bookResponse *BookingResponse,
	hbeBookingRequest *models.BookingRequest,
	bookingResponse *models.BookingResponse) {

	const (
		BookingFailureExceptionType1 string = "Booking failed (Component Failure)"
		BookingFailureExceptionType2 string = "Failed to book third party component"
	)

	bookingResult := bookResponse.BookingResult

	if bookingResult == nil {

		message := ""

		if bookResponse.Error != nil {
			message = bookResponse.Error.Message
			if bookResponse.Error.Code == "PRODUCT_ERROR" && (strings.EqualFold(message, BookingErrorInsufficientAllotment) || strings.EqualFold(message, BookingErrorMinimumStayViolated)) {
				bookingResponse.BookingStatus = models.BookingStatusFailedRestartEnum
				bookingResponse.ErrorMessages = []*models.ErrorMessage{
					&models.ErrorMessage{Message: message}}
				return
			}
		}

		bookingResponse.BookingStatus = models.BookingStatusFailedEnum
		bookingResponse.ErrorMessages = []*models.ErrorMessage{
			&models.ErrorMessage{Message: message}}

		return
	}

	if bookingResult.Status == "CONFIRMED" {
		bookingResponse.BookingStatus = models.BookingStatusConfirmedEnum

		bookingResponse.Booking = &models.Booking{
			Ref:               bookingResult.Reference,
			ItineraryId:       bookingResult.ClientReference,
			SupplierReference: "",
			SupplierName:      "",
			Total:             bookingResult.TotalNet,
			Notes:             GenerateBookingNotes(bookingResult),
		}

		if bookingResult.Hotel.Rooms != nil {
			room := bookingResult.Hotel.Rooms[0]
			if room.Rates != nil && len(room.Rates) > 0 {
				bookingResponse.Booking.CancellationPolicy = m.GenerateCancellationPolicyShort(room.Rates[0].CancellationPolicies)
				bookingResponse.Booking.FreeCancellationPolicy = GetFreeCancelDate(room.Rates[0].CancellationPolicies)
			}
		}

		bookingResponse.ProviderBooking = utils.GenerateProviderBookingGenericJsonFromObject(bookingResult)
		bookingResponse.BookingLog = utils.GenerateProviderBookingGenericJsonFromObject(bookResponse)

	} else {
		message := ""

		if bookResponse.Error != nil {
			message = bookResponse.Error.Message
		}

		bookingResponse.BookingStatus = models.BookingStatusFailedEnum
		bookingResponse.ErrorMessages = []*models.ErrorMessage{
			&models.ErrorMessage{Message: message}}
	}
}

func GenerateBookingNotes(bookingResult *BookingResult) []string {

	notes := []string{}

	for _, room := range bookingResult.Hotel.Rooms {

		for _, rate := range room.Rates {

			notes = append(notes, rate.RateComments)
		}
	}

	return notes
}

func mapping_cancelresponse_to_hbe(
	cancelResponse *BookingResponse,
	hbeBookingCancelRequest *models.BookingCancelRequest,
	bookingCancelResponse *models.BookingCancelResponse) {

	cancelResult := cancelResponse.BookingResult

	if cancelResult == nil {
		bookingCancelResponse.Status = "Failed"
		return
	}

	if cancelResult.Status == "CANCELLED" {
		bookingCancelResponse.Status = "200"
		bookingCancelResponse.Ref = hbeBookingCancelRequest.Ref
	} else {
		bookingCancelResponse.Status = "Failed"
	}
}
