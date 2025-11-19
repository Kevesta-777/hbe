package derby

import (
	"encoding/json"
	"roomres/hbemodels/models"
	"strings"
	"time"

	"roomres/repository"
	"roomres/utils"
)

func mapping_searchresponse_to_hbe(
	commissionProvider models.ICommissionProvider,
	repositoryFactory *repository.RepositoryFactory,
	searchResponses []*SearchResponse,
	hbeHotelSearchRequest *models.HotelSearchRequest,
	hbeHotelSearchResponse *models.HotelSearchResponse,
	hotelInfos []*HotelDetailResponse,
	settings *DerbySettings,
) {

	los := hbeHotelSearchRequest.GetLos()

	//fmt.Println("searchResponse.Hotels = %d\n", len(searchResponses))

	for _, hotelItem := range searchResponses {
		if hotelItem == nil {
			continue
		}
		hbeHotel := &models.Hotel{}

		for _, hotelInfo := range hotelInfos {
			if hotelInfo.HotelId == hotelItem.HotelId {
				hotelItem.Rooms = hotelInfo.Products
				break
			}
		}

		mapping_hotel_to_hbe(
			commissionProvider,
			repositoryFactory,
			hbeHotelSearchRequest,
			hotelItem,
			hbeHotel,
			los,
			settings,
		)

		if hbeHotel.CheapestRoom != nil {
			hbeHotelSearchResponse.Hotels = append(hbeHotelSearchResponse.Hotels, hbeHotel)
		}
	}
}

func mapping_searchmultipleresponse_to_hbe(
	commissionProvider models.ICommissionProvider,
	repositoryFactory *repository.RepositoryFactory,
	searchResponses []*SearchMultipleResponse,
	hbeHotelSearchRequest *models.HotelSearchRequest,
	hbeHotelSearchResponse *models.HotelSearchResponse,
	hotelInfos []*HotelDetailResponse,
	settings *DerbySettings,
) {

	los := hbeHotelSearchRequest.GetLos()

	//fmt.Println("searchResponse.Hotels = %d\n", len(searchResponse.Hotels))

	for _, multipleResponse := range searchResponses {

		for _, hotelItem := range multipleResponse.AvailHotels {
			hbeHotel := &models.Hotel{}
			hotel := &SearchResponse{
				HotelId:   hotelItem.HotelId,
				StayRange: hotelItem.StayRange,
				RoomRates: hotelItem.AvailRoomRates,
			}

			for _, hotelInfo := range hotelInfos {
				if hotelInfo.HotelId == hotel.HotelId {
					hotel.Rooms = hotelInfo.Products
					break
				}
			}

			mapping_hotel_to_hbe(
				commissionProvider,
				repositoryFactory,
				hbeHotelSearchRequest,
				hotel,
				hbeHotel,
				los,
				settings,
			)

			if hbeHotel.CheapestRoom != nil {
				hbeHotelSearchResponse.Hotels = append(hbeHotelSearchResponse.Hotels, hbeHotel)
			}
		}
	}
}

func AdjustGuestName(guestName string) string {
	return strings.TrimSpace(guestName)
}

func makePreBookingRequest(hbeBookingRequest *models.BookingRequest, preBookingRequest *PreBookingRequest) {
	preBookingRequest.ReservationIds = &ReservationIds{
		DistributorResId: RandSeq(10),
		// DerbyResId:       GenerateDerbyResID(),
		// SupplierResId:    GenerateSupplierResID(),
	}

	hotel := hbeBookingRequest.Hotel
	preBookingRequest.HotelId = utils.ExtractSupplierHotelId(DerbyHotelPrefix, hotel.HotelId)
	preBookingRequest.StayRange = &StayRange{
		CheckIn:  hbeBookingRequest.CheckIn,
		CheckOut: hbeBookingRequest.CheckOut,
	}
	preBookingRequest.ContactPerson = &Guest{
		FirstName: AdjustGuestName(hbeBookingRequest.Customer.FirstName),
		LastName:  AdjustGuestName(hbeBookingRequest.Customer.LastName),
		Email:     hbeBookingRequest.Customer.Email,
		Phone:     hbeBookingRequest.Customer.PhoneAreaCode + hbeBookingRequest.Customer.PhoneNumber,
		Index: 1,
	}

	preBookingRequest.Guests = []*Guest{}

	roomCount := 0
	adultCount := 0
	childCount := 0
	childAges := []int{}
	//amountBeforeTax := float32(0.0)
	//amountAfterTax := float32(0.0)
	preBookingRequest.RoomRates = []*RoomRate{}

	roomCount = len(hotel.Rooms) //room.Count
	adultCount = hotel.Rooms[0].Adults
	childCount = hotel.Rooms[0].Children
	for _, guest := range hotel.Rooms[0].Guests {
		if !guest.IsAdult && len(childAges) < childCount {
			childAges = append(childAges, guest.Age)
		}
	}
	for roomIndex, room := range hotel.Rooms {
		for _, guest := range room.Guests {
			if guest.FirstName != "" && guest.LastName != "" {
				preBookingRequest.Guests = append(preBookingRequest.Guests, &Guest{
					FirstName: AdjustGuestName(guest.FirstName),
					LastName:  AdjustGuestName(guest.LastName),
					Index:     roomIndex + 1, // room index to start from 1
				})
			}
		}
	}

	var roomRate RoomRate
	_ = json.Unmarshal([]byte(hotel.Rooms[0].Ref), &roomRate)
	preBookingRequest.RoomRates = append(preBookingRequest.RoomRates, &roomRate)
	// if roomRate.AmountBeforeTax != nil {
	// 	for _, tax := range roomRate.AmountBeforeTax {
	// 		amountBeforeTax += tax
	// 	}
	// }
	// if roomRate.AmountAfterTax != nil {
	// 	for _, tax := range roomRate.AmountAfterTax {
	// 		amountAfterTax += tax
	// 	}
	// }

	preBookingRequest.RoomCriteria = &RoomCriteria{
		RoomCount:  roomCount,
		AdultCount: adultCount,
		ChildCount: childCount,
		ChildAges:  childAges,
	}

	preBookingRequest.Total = &Total{
		AmountBeforeTax: hbeBookingRequest.Total,
		AmountAfterTax:  hbeBookingRequest.Total,
	}
}

func makeBookingRequest(preBookRequest *PreBookingRequest, preBookResponse *PreBookResponse) *BookingRequest {
	bookingRequest := &BookingRequest{
		Header:         preBookRequest.Header,
		ReservationIds: preBookRequest.ReservationIds,
		Iata:           preBookRequest.Iata,
		HotelId:        preBookRequest.HotelId,
		StayRange:      preBookRequest.StayRange,
		ContactPerson:  preBookRequest.ContactPerson,
		RoomCriteria:   preBookRequest.RoomCriteria,
		Total:          preBookRequest.Total,
		Payment:        preBookRequest.Payment,
		LoyaltyAccount: preBookRequest.LoyaltyAccount,
		Guests:         preBookRequest.Guests,
		Comments:       preBookRequest.Comments,
		RoomRates:      preBookRequest.RoomRates,
		BookingToken:   preBookResponse.BookingToken,
	}

	return bookingRequest
}

func mapping_bookresponse_to_hbe(
	bookResponse *BookResponse,
	hbeBookingRequest *models.BookingRequest,
	bookingResponse *models.BookingResponse) {

	const (
		BookingFailureExceptionType1 string = "Booking failed (Component Failure)"
		BookingFailureExceptionType2 string = "Failed to book third party component"
	)

	bookingResult := bookResponse

	if bookingResult == nil {
		return
	}

	if bookingResult.ReservationIds != nil {
		bookingResponse.BookingStatus = models.BookingStatusConfirmedEnum
		bookingResponse.Booking = &models.Booking{
			Ref:               "SE" + bookingResult.ReservationIds.SupplierResId,
			ItineraryId:       bookingResult.ReservationIds.DerbyResId,
			SupplierReference: bookingResult.ReservationIds.DistributorResId,
		}
	} else {
		bookingResponse.BookingStatus = models.BookingStatusFailedEnum
		bookingResponse.ErrorMessages = []*models.ErrorMessage{
			&models.ErrorMessage{Message: "Failed to booking reservation"}}
	}
}

func mapping_bookingerror_to_hbe(
	errorResponse *ErrorResponse,
	bookingResponse *models.BookingResponse) {

	const (
		BookingFailureExceptionType1 string = "Booking failed (Component Failure)"
		BookingFailureExceptionType2 string = "Failed to book third party component"
	)

	bookingResponse.BookingStatus = models.BookingStatusFailedEnum

	if errorResponse.ErrorCode == "InconsistentRate" {
		idx := strings.Index(errorResponse.ErrorMessage, "but hotel is")
		if idx > 0 {
			amountMsg := errorResponse.ErrorMessage[idx+13:]
			bookingResponse.ErrorMessages = []*models.ErrorMessage{
				&models.ErrorMessage{Message: "Total amount must be " + amountMsg}}
		} else {
			bookingResponse.ErrorMessages = []*models.ErrorMessage{
				&models.ErrorMessage{Message: "Failed to booking reservation"}}
		}
	} else {
		bookingResponse.ErrorMessages = []*models.ErrorMessage{
			&models.ErrorMessage{Message: "Failed to booking reservation"}}
	}
}

func mapping_cancelresponse_to_hbe(
	cancelResult *BookingCancelResponse,
	hbeBookingCancelRequest *models.BookingCancelRequest,
	bookingCancelResponse *models.BookingCancelResponse) {

	if cancelResult == nil {
		bookingCancelResponse.Status = "Failed"
		return
	}

	if cancelResult.CancellationId != "" {
		bookingCancelResponse.Status = "200"
		bookingCancelResponse.InternalRef = cancelResult.ReservationIds.DistributorResId
		bookingCancelResponse.Ref = cancelResult.ReservationIds.DerbyResId
		bookingCancelResponse.CancelRef = cancelResult.CancellationId
	} else {
		bookingCancelResponse.Status = "Failed"
	}
}

func SplitBatchSearchRequest(searchRequest *SearchRequest, maxBatchSize int) []*SearchRequest {

	// batches := []*SearchRequest{}

	// var counter int = 0
	// for counter < len(searchRequest.HotelIDs) {

	// 	batch := searchRequest.Clone()

	// 	var batchSize int = maxBatchSize
	// 	if counter+batchSize > len(searchRequest.HotelIDs) {

	// 		batchSize = len(searchRequest.HotelIDs) - counter
	// 	}

	// 	batch.HotelIDs = searchRequest.HotelIDs[counter : counter+batchSize]

	// 	batches = append(batches, batch)

	// 	counter += batchSize
	// }

	// return batches

	return nil
}

func mapping_hbe_to_bookingdetailrequest(request *models.BookingInfoRequest) *BookingDetailRequest {
	bookingDetailRequest := &BookingDetailRequest{
		ReservationIds: &ReservationIds{
			DistributorResId: request.SupplierRef,
		},
	}

	return bookingDetailRequest
}

func mapping_hbe_to_bookingreportrequest(request *models.BookingReportRequest) []*BookingReportRequest {
	bookingReportRequests := []*BookingReportRequest{}
	bookingFrom := request.BookingDateFrom
	bookingTo := request.BookingDateTo

	days := int(bookingTo.Sub(bookingFrom).Hours() / 24)

	for i := 0; i < days+1; i++ {
		fromDate := bookingFrom.Add(time.Hour * 24 * time.Duration(i)).Format("2006-01-02")
		toDate := bookingFrom.Add(time.Hour * 24 * time.Duration(i+1)).Format("2006-01-02")

		bookingReportRequests = append(bookingReportRequests, &BookingReportRequest{
			DateRange: &DateRange{
				StartDate: fromDate,
				EndDate:   toDate,
			},
		})
	}

	return bookingReportRequests
}

func mapping_bookingreport_to_hbe(responses []*BookingReportResponse, request *models.BookingReportRequest, bookingReportResponse *models.BookingReportResponse) {
	bookings := []*models.BookingReport{}
	for _, responseData := range responses {
		if responseData.Reservations == nil {
			continue
		}
		for _, response := range responseData.Reservations {
			supplierResId := response.ReservationIds.SupplierResId
			supplierResIds := strings.Split(supplierResId, ";")
			status := models.BookingReportStatusConfirmed
			var amount float32
			if response.Total.AmountAfterTax > 0 {
				amount = response.Total.AmountAfterTax
			} else {
				amount = response.Total.AmountBeforeTax
			}
			if response.Status == "Confirmed" {
				status = models.BookingReportStatusConfirmed
			} else {
				status = models.BookingReportStatusNotConfirmed
			}
			for _, supplierId := range supplierResIds {
				detail, _ := json.Marshal(response)
				bookings = append(bookings, &models.BookingReport{
					Ref:              "SE" + supplierId,
					InternalRef:      response.ReservationIds.DistributorResId,
					CheckIn:          utils.GetCanonicDate(response.StayRange.CheckIn),
					CheckOut:         utils.GetCanonicDate(response.StayRange.CheckOut),
					BookingDate:      request.BookingDateFrom,
					HotelSupplierRef: response.HotelId,
					HotelName:        "",
					CityName:         "",
					StatusRaw:        response.Status,
					Status:           status,
					NoRooms:          response.RoomCriteria.RoomCount,
					Total:            amount,
					Currency:         "",
					Detail:           string(detail),
				})
			}
		}
	}

	bookingReportResponse.Bookings = bookings

	// if len(bookings) > 0 {
	// 	bookingReportResponse.MoreBookings = true
	// } else {
	// 	bookingReportResponse.MoreBookings = false
	// }
}

func mapping_bookingdetail_to_hbe(responseData *BookingReportResponse, request *models.BookingInfoRequest, bookingInfoResponse *models.BookingInfoResponse) {
	if responseData.Reservations == nil || len(responseData.Reservations) == 0 {
		return
	}
	response := responseData.Reservations[0]
	supplierResId := strings.Split(response.ReservationIds.SupplierResId, ";")[0]
	var amount float32
	if response.Total.AmountAfterTax > 0 {
		amount = response.Total.AmountAfterTax
	} else {
		amount = response.Total.AmountBeforeTax
	}

	detail, _ := json.Marshal(response)
	// bookingInfoResponse.BookingUrl = booking.SelfServiceURL
	bookingInfoResponse.BookingId = supplierResId
	bookingInfoResponse.CancellationId = response.CancellationId
	bookingInfoResponse.Status = response.Status
	bookingInfoResponse.HotelId = response.HotelId
	// bookingInfoResponse.Country =     booking.Country
	// bookingInfoResponse.City =        booking.City
	// bookingInfoResponse.Hotel =       booking.Hotel
	bookingInfoResponse.CheckIn = response.StayRange.CheckIn
	bookingInfoResponse.CheckOut = response.StayRange.CheckOut
	// bookingInfoResponse.RoomType =    booking.RoomType
	bookingInfoResponse.RoomsNo = response.RoomCriteria.RoomCount
	// bookingInfoResponse.RatePlan =    booking.TotalRateUSD.RatePlan
	// bookingInfoResponse.Currency =    "USD"
	// bookingInfoResponse.RateType =    booking.TotalRateUSD.RateType
	// bookingInfoResponse.NetAmount =   roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Exclusive),
	// bookingInfoResponse.Tax =         roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Tax),
	// bookingInfoResponse.Fee =         roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Fees),
	bookingInfoResponse.TotalAmount = amount
	bookingInfoResponse.Detail = string(detail)

	guests := []*models.Guest{}
	var contact *models.Guest = nil
	if response.Guests != nil && len(response.Guests) > 0 {
		for _, guest := range response.Guests {
			guests = append(guests, &models.Guest{
				FirstName: guest.FirstName,
				LastName:  guest.LastName,
				Email:     guest.Email,
				Phone:     guest.Phone,
				Address:   guest.Address,
			})
		}
	}
	if response.ContactPerson != nil {
		contact = &models.Guest{
			FirstName: response.ContactPerson.FirstName,
			LastName:  response.ContactPerson.LastName,
			Email:     response.ContactPerson.Email,
			Phone:     response.ContactPerson.Phone,
			Address:   response.ContactPerson.Address,
		}
	}

	bookingInfoResponse.Guests = guests
	bookingInfoResponse.Contact = contact

	if response.RoomCriteria != nil {
		bookingInfoResponse.PaxInfo = &models.PaxInfo{
			RoomCount: response.RoomCriteria.RoomCount,
			Adults:    response.RoomCriteria.AdultCount,
			Children:  response.RoomCriteria.ChildCount,
			ChildAges: response.RoomCriteria.ChildAges,
		}
	}

	return
}
