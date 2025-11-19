package dida

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"roomres/utils"
	"strconv"
	"strings"
	"time"

	. "github.com/ahmetb/go-linq"
)

const (
	DidaHotelPrefix string = "dida_"
)

const (
	layout     string = "2006-01-02"
	layoutTime string = "2006-01-02T15:04:05"
)

func mapping_hbe_bookinglistrequest(hbeBookingReportRequest *models.BookingReportRequest, bookingListRequest *SearchBookingRequest) {

	bookingListRequest.SearchBy = &SearchBy{
		BookingInfo: &BookingInfo{
			BookDateRange: &DateRange{
				From: hbeBookingReportRequest.BookingDateFrom.Format(layoutTime),
				To:   hbeBookingReportRequest.BookingDateTo.Format(layoutTime),
			},
		},
	}
}

func ExtractDidaHotelId(hotelId string) string {

	if strings.Index(strings.ToLower(hotelId), strings.ToLower(DidaHotelPrefix)) == 0 {

		return hotelId[len(DidaHotelPrefix):]
	} else {
		return hotelId
	}
}

func getHotelIds(hotelSearchRequest *models.HotelSearchRequest) []string {
	hotelIds := []string{}
	for _, hotelId := range hotelSearchRequest.HotelIds {
		hotelIds = append(hotelIds, utils.ExtractSupplierHotelId(DidaHotelPrefix, hotelId))
	}

	return hotelIds
}

func GenerateBookingNotes(bookingDetail *BookingDetail) []string {

	notes := []string{}

	for _, room := range bookingDetail.Hotel.RatePlanList {

		notes = append(notes, room.RatePlanName)
	}

	return notes
}

func mapping_hbe_to_searchrequest(
	hotelSearchRequest *models.HotelSearchRequest,
	priceSearchRequest *PriceSearchRequest) {

	for _, hotelId := range hotelSearchRequest.HotelIds {

		value := hotelId

		value = ExtractDidaHotelId(value)

		/*
			if strings.Index(value, "-") >= 0 {

				values := strings.Split(value, "-")
				value = values[1]
			}
		*/

		id, err := strconv.Atoi(value)
		if err != nil {
			panic(err)
		}

		priceSearchRequest.HotelIDList = append(priceSearchRequest.HotelIDList, id)
	}

	priceSearchRequest.CheckOutDate = hotelSearchRequest.CheckOut
	priceSearchRequest.CheckInDate = hotelSearchRequest.CheckIn

	// maxCapacityRoom := models.FindMaxCapacityRoomRequest(hotelSearchRequest.RequestedRooms)
	maxCapacityRoom := hotelSearchRequest.RequestedRooms[0]
	var rooms, adults, children int = 0, 0, 0

	childrenAges := []int{}

	for i, room := range hotelSearchRequest.RequestedRooms {

		requestedRoom := hotelSearchRequest.RequestedRooms[i]

		if requestedRoom.Adults > maxCapacityRoom.Adults ||
			requestedRoom.Children+len(requestedRoom.ChildAges) > maxCapacityRoom.Children+len(maxCapacityRoom.ChildAges) {

			maxCapacityRoom = requestedRoom
		}

		rooms += 1
		// adults += maxCapacityRoom.Adults
		// children += maxCapacityRoom.Children
		adults = maxCapacityRoom.Adults
		children = maxCapacityRoom.Children

		if room.ChildAges != nil {
			for _, childAge := range room.ChildAges {
				childrenAges = append(childrenAges, childAge.Age)
			}
		}
	}

	if len(childrenAges) < children {
		for i := 0; i < children-len(childrenAges); i++ {
			childrenAges = append(childrenAges, childrenAges[0])
		}
	}

	priceSearchRequest.IsRealTime = &IsRealTime{
		Value:     true,
		RoomCount: rooms,
	}

	priceSearchRequest.RealTimeOccupancy = &RealTimeOccupancy{
		AdultCount: adults,
		ChildCount: children,
	}

	if children > 0 {
		priceSearchRequest.RealTimeOccupancy.ChildAgeDetails = childrenAges
	}

}

func mapping_searchresponse_to_hbe(
	priceSearchResponse *PriceSearchResponse,
	hotelSearchRequest *models.HotelSearchRequest,
	hbeHotelSearchResponse *models.HotelSearchResponse) {

	if priceSearchResponse.PriceSearchResponseSuccess == nil {
		return
	}

	hbeHotelSearchResponse.Hotels = []*models.Hotel{}

	los := hotelSearchRequest.GetLos()

	if priceSearchResponse != nil && priceSearchResponse.PriceSearchResponseSuccess != nil && priceSearchResponse.PriceSearchResponseSuccess.PriceDetails != nil {
		for _, hotel := range priceSearchResponse.PriceSearchResponseSuccess.PriceDetails.HotelList {

			// hbeHotel := &models.Hotel{HotelId: fmt.Sprintf("%s-%d", hotel.Destination.CityCode, hotel.HotelID)}

			hbeHotel := &models.Hotel{HotelId: fmt.Sprintf("dida_%d", hotel.HotelID)}

			mapping_hotel_to_hbe(hotelSearchRequest, hotel, hbeHotel, los)

			if hbeHotel.CheapestRoom != nil {
				hbeHotelSearchResponse.Hotels = append(hbeHotelSearchResponse.Hotels, hbeHotel)
			}
		}
	}
}

func mapping_hotel_to_hbe(hotelSearchRequest *models.HotelSearchRequest, hotel *HotelDetail, hbeHotel *models.Hotel, los int) {

	hbeRoomTypes := []*models.RoomType{}

	for _, ratePlan := range hotel.RatePlanList {
		hbeRoomType := &models.RoomType{}

		total := ratePlan.TotalPrice

		hbeRoomType.Rate = &models.Rate{
			PerNight:         total / float32(los),
			PerNightBase:     total / float32(los),
			CurrecyCode:      ratePlan.Currency,
			NightlyRateTotal: total,
			Total:            total,
		}

		roomRef := &RoomRef{
			BlockId: ratePlan.RatePlanID,
			RoomId:  ratePlan.RoomTypeID,
		}

		hbeRoomType.Description = ratePlan.RoomName
		hbeRoomType.NormalBeddingOccupancy = ratePlan.StandardOccupancy

		str, _ := json.Marshal(roomRef)
		hbeRoomType.Ref = string(str)
		hbeRoomType.ShortRef = ratePlan.RatePlanID
		hbeRoomType.OriginalRoomCode = ConvertIntToString(ratePlan.RoomTypeID)
		hbeRoomTypes = append(hbeRoomTypes, hbeRoomType)
	}

	From(hbeRoomTypes).OrderBy(func(roomType interface{}) interface{} {
		return roomType.(*models.RoomType).Rate.PerNight
	}).ToSlice(&hbeHotel.RoomTypes)

	if len(hbeHotel.RoomTypes) > 0 {
		hbeHotel.CheapestRoom = hbeHotel.RoomTypes[0]
	}

	if !hotelSearchRequest.Details {
		hbeHotel.RoomTypes = []*models.RoomType{}

		if hbeHotel.CheapestRoom != nil {
			hbeHotel.CheapestRoom.Ref = ""
			hbeHotel.CheapestRoom.ShortRef = ""
		}
	}
}

func (m *DidaClient) makeBookingRequest(hbeBookingRequest *models.BookingRequest, bookingRequest *CreateBookingRequest, clientReference string) {

	bookingRequest.CommonHeader.Header = &Header{
		ClientID:   m.ClientID,
		LicenseKey: m.LicenseKey,
	}
	bookingRequest.CheckInDate = hbeBookingRequest.CheckIn
	bookingRequest.CheckOutDate = hbeBookingRequest.CheckOut
	bookingRequest.ReferenceNo = clientReference // hbeBookingRequest.Hotel.Rooms[0].Ref
	bookingRequest.ClientReference = hbeBookingRequest.InternalRef
	bookingRequest.Contact = &Contact{
		Name: &Name{
			First: hbeBookingRequest.Customer.FirstName,
			Last:  hbeBookingRequest.Customer.LastName,
		},
		Email: hbeBookingRequest.Customer.Email,
		Phone: hbeBookingRequest.Customer.PhoneNumber,
	}
	guestList := []*GuestDetail{}

	for i, room := range hbeBookingRequest.Hotel.Rooms {

		bookingRequest.NumOfRooms = len(hbeBookingRequest.Hotel.Rooms)

		guests := []*GuestInfo{}
		// paxInfo := strings.Split(strings.Split(room.Ref, "|")[9], "~")
		// expectedAdults := utils.ConvertStringToInt(paxInfo[1])
		// expectedChildren := utils.ConvertStringToInt(paxInfo[2])

		// fmt.Printf("PAX INFO = %d, %d\n", expectedAdults, expectedChildren)

		for _, guest := range room.Guests {

			if len(guest.FirstName) > 0 {
				guests = append(guests, &GuestInfo{
					IsAdult: guest.IsAdult,
					Name: &Name{
						First: guest.FirstName,
						Last:  guest.LastName,
					},
					// Age: guest.Age,
				})
			}
		}

		guestList = append(guestList, &GuestDetail{
			RoomNum:    i + 1,
			GuestInfos: guests,
		})
	}

	bookingRequest.GuestList = guestList
}

func (m *DidaClient) mapping_bookresponse_to_hbe(
	bookResponse *CreateBookingResponse,
	hbeBookingRequest *models.BookingRequest,
	bookingResponse *models.BookingResponse) {

	const (
		BookingFailureExceptionType1 string = "Booking failed (Component Failure)"
		BookingFailureExceptionType2 string = "Failed to book third party component"
	)

	bookingResult := bookResponse.CreateBookingResponseSuccess

	if bookingResult == nil {

		message := ""

		if bookResponse.ErrorType != nil {
			message = bookResponse.ErrorType.Message
			if (bookResponse.ErrorType.Code == "3015" || bookResponse.ErrorType.Code == "3016") || (strings.EqualFold(message, BookingErrorInvalidAvailability) || strings.EqualFold(message, BookingErrorFailedToConfirm)) {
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

	if bookingResult.BookingDetails != nil {

		bookingDetail := bookingResult.BookingDetails

		bookingResponse.BookingStatus = models.BookingStatusConfirmedEnum

		policies := m.HotelProviderContentAction.GetPolicies(hbeBookingRequest.ProviderId, hbeBookingRequest.Hotel.HotelId)

		bookingResponse.Booking = &models.Booking{
			Ref:               bookingDetail.BookingID,
			ItineraryId:       bookingDetail.ClientReference,
			SupplierReference: "",
			SupplierName:      "",
			Total:             bookingDetail.TotalPrice,
		}

		if policies != nil {

			bookingResponse.Booking.Notes = append(bookingResponse.Booking.Notes, []string{policies.CombinedNotes}...)
		}

		if bookingDetail.Hotel.CancellationPolicyList != nil && len(bookingDetail.Hotel.CancellationPolicyList) > 0 {
			bookingResponse.Booking.CancellationPolicy = m.GenerateCancellationPolicyShort(bookingDetail.Hotel.CancellationPolicyList)
			bookingResponse.Booking.FreeCancellationPolicy = GetFreeCancelDate(bookingDetail.Hotel.CancellationPolicyList)
		}

		bookingResponse.ProviderBooking = utils.GenerateProviderBookingGenericJsonFromObject(bookingResult)
		bookingResponse.BookingLog = utils.GenerateProviderBookingGenericJsonFromObject(bookResponse)

	} else {
		message := ""

		if bookResponse.ErrorType != nil {
			message = bookResponse.ErrorType.Message
		}

		bookingResponse.BookingStatus = models.BookingStatusFailedEnum
		bookingResponse.ErrorMessages = []*models.ErrorMessage{
			&models.ErrorMessage{Message: message}}
	}
}

func (m *DidaClient) mapping_hbe_to_checkraterequest(
	bookingRequest *models.BookingRequest,
	priceConfirmRequest *PriceConfirmRequest) {

	roomOccupancies := []*RoomOccupancy{}

	priceConfirmRequest.CommonHeader.Header = &Header{
		ClientID:   m.ClientID,
		LicenseKey: m.LicenseKey,
	}

	if bookingRequest.Hotel != nil {

		value := bookingRequest.Hotel.HotelId
		value = ExtractDidaHotelId(value)
		id, err := strconv.Atoi(value)
		if err != nil {
			panic(err)
		}
		priceConfirmRequest.HotelID = id
		priceConfirmRequest.NumOfRooms = len(bookingRequest.Hotel.Rooms)

		for i, room := range bookingRequest.Hotel.Rooms {

			if i == 0 {
				priceConfirmRequest.RatePlanID = room.Ref
			}

			roomOccupancies = append(roomOccupancies, &RoomOccupancy{
				ChildCount: room.Children,
				AdultCount: room.Adults,
				RoomNum:    i + 1,
				ChildAgeDetails: func() []int {
					ages := []int{}
					for _, guest := range room.Guests {
						if !guest.IsAdult {
							ages = append(ages, guest.Age)
						}
					}
					return ages
				}(),
			})
		}
	}

	priceConfirmRequest.PreBook = true
	priceConfirmRequest.CheckOutDate = bookingRequest.CheckOut
	priceConfirmRequest.CheckInDate = bookingRequest.CheckIn
	priceConfirmRequest.OccupancyDetails = roomOccupancies
	priceConfirmRequest.Currency = m.ProfileCurrency
	priceConfirmRequest.Nationality = m.ProfileUserCountry
}

func (m *DidaClient) mapping_hbe_search_checkratesrequest(
	hotelSearchRequest *models.HotelSearchRequest,
	priceConfirmRequest *PriceConfirmRequest) {

	priceConfirmRequest.CommonHeader.Header = &Header{
		ClientID:   m.ClientID,
		LicenseKey: m.LicenseKey,
	}
	for i, hotelId := range hotelSearchRequest.HotelIds {
		if i > 0 {
			break
		}
		value := hotelId

		value = ExtractDidaHotelId(value)

		id, err := strconv.Atoi(value)
		if err != nil {
			panic(err)
		}

		priceConfirmRequest.HotelID = id
	}

	priceConfirmRequest.PreBook = true
	priceConfirmRequest.CheckOutDate = hotelSearchRequest.CheckOut
	priceConfirmRequest.CheckInDate = hotelSearchRequest.CheckIn
	priceConfirmRequest.NumOfRooms = len(hotelSearchRequest.RequestedRooms)

	roomOccupancies := []*RoomOccupancy{}
	for i, requestedRoom := range hotelSearchRequest.RequestedRooms {
		roomOccupancies = append(roomOccupancies, &RoomOccupancy{
			ChildCount: requestedRoom.Children,
			AdultCount: requestedRoom.Adults,
			RoomNum:    i + 1,
			ChildAgeDetails: func() []int {
				ages := []int{}
				for _, childAge := range requestedRoom.ChildAges {
					ages = append(ages, childAge.Age)
				}
				return ages
			}(),
		})
	}

	priceConfirmRequest.OccupancyDetails = roomOccupancies
	priceConfirmRequest.RatePlanID = hotelSearchRequest.RoomId
	priceConfirmRequest.Currency = m.ProfileCurrency
	priceConfirmRequest.Nationality = m.ProfileUserCountry

}

func (m *DidaClient) mapping_searchresponsedetail_to_hbe(
	logLocal utils.ILog,
	priceSearchResponse *PriceSearchResponse,
	hotelSearchRequest *models.HotelSearchRequest,
	hbeHotelSearchResponse *models.HotelSearchResponse) {

	hbeHotelSearchResponse.Hotels = []*models.Hotel{}

	if priceSearchResponse != nil && priceSearchResponse.PriceSearchResponseSuccess != nil && priceSearchResponse.PriceSearchResponseSuccess.PriceDetails != nil &&
		len(priceSearchResponse.PriceSearchResponseSuccess.PriceDetails.HotelList) > 0 {
		for _, hotel := range priceSearchResponse.PriceSearchResponseSuccess.PriceDetails.HotelList {

			hbeHotel := &models.Hotel{HotelId: fmt.Sprintf("dida_%d", hotel.HotelID)}

			m.mapping_hoteldetail_to_hbe(logLocal, hotelSearchRequest, hotel, hbeHotel, hotelSearchRequest.GetLos())

			if hbeHotel.CheapestRoom != nil {
				hbeHotelSearchResponse.Hotels = append(hbeHotelSearchResponse.Hotels, hbeHotel)
			}
		}
	}
}

func (m *DidaClient) mapping_hoteldetail_to_hbe(logLocal utils.ILog, hotelSearchRequest *models.HotelSearchRequest, hotel *HotelDetail, hbeHotel *models.Hotel, los int) {

	hbeRoomTypes := []*models.RoomType{}

	if hotelSearchRequest.UserId == 503 || hotelSearchRequest.UserId == 107 {

		responseData, _ := json.Marshal(hbeRoomTypes)
		logLocal.LogEvent(utils.EventTypeInfo1, " SendSearchRequest Dmitry2 - response data", fmt.Sprintf("%s", string(responseData)))
	}

	m.mapping_roomtypedetail_to_hbe(
		hotel.RatePlanList,
		&hbeRoomTypes, los)

	if hotelSearchRequest.Details && len(hotelSearchRequest.SpecificRoomRefs) > 0 {
		hbeHotel.RoomTypes = hbeRoomTypes
		policies := m.HotelProviderContentAction.GetPolicies(hotelSearchRequest.ProviderId, hbeHotel.HotelId)

		if policies != nil {
			hbeHotel.Notes = policies.CombinedNotes
		}
		roomType := hbeHotel.RoomTypes[0]
		roomType.NonRefundable = true
		roomType.CancellationPolicy = "This is a non-refundable booking."
		if hotel.CancellationPolicyList != nil && len(hotel.CancellationPolicyList) > 0 {
			roomType.NonRefundable = false
			roomType.CancellationPolicy = m.GenerateCancellationPolicyShort(hotel.CancellationPolicyList)
			roomType.FreeCancellationPolicy = GetFreeCancelDate(hotel.CancellationPolicyList)
			roomType.CancellationDeadline = GenerateCancellationDeadline(hotel.CancellationPolicyList)

			if roomType.CancellationDeadline == "" || roomType.FreeCancellationPolicy == "" {
				roomType.CancellationPolicy = "This is a non-refundable booking."
				roomType.FreeCancellationPolicy = ""
				roomType.NonRefundable = true
			}
		}
	} else {
		//sort room by price
		From(hbeRoomTypes).OrderBy(func(roomType interface{}) interface{} {
			return roomType.(*models.RoomType).Rate.PerNight
		}).ToSlice(&hbeHotel.RoomTypes)
	}
	cheapestRoomType := hbeHotel.RoomTypes[0]
	hbeHotel.CheapestRoom = cheapestRoomType
}

func (m *DidaClient) mapping_roomtypedetail_to_hbe(
	ratePlans []*RatePlan,
	roomTypes *[]*models.RoomType,
	los int,
) {

	// type BookingRoomRef struct {
	// 	RatePlanID string `json:"rp"`
	// }

	for _, ratePlan := range ratePlans {

		roomType := &models.RoomType{
			Taxes:            []*models.Tax{},
			Surcharges:       []*models.Surcharge{},
			ShortRef:         ratePlan.RatePlanID,
			Ref:              ratePlan.RatePlanID,
			OriginalRoomCode: ConvertIntToString(ratePlan.RoomTypeID),
			Description:      ratePlan.RatePlanName,
			Rate: &models.Rate{
				PerNight:     ratePlan.TotalPrice / float32(los),
				PerNightBase: ratePlan.TotalPrice / float32(los),
				Total:        ratePlan.TotalPrice,
			},
			NormalBeddingOccupancy: ratePlan.StandardOccupancy,
			Notes:                  ratePlan.RatePlanName,
			Breakfast:              ratePlan.IncludesBreakfast(),
			BoardTypeText:          ratePlan.PriceList[0].GetMealType(),
			BedTypes: func() []*models.BedType {

				bedTypes := []*models.BedType{}

				bedTypes = append(bedTypes, &models.BedType{
					Id:          ConvertIntToString(ratePlan.BedType),
					Description: ratePlan.GetBedType(),
				})

				return bedTypes

			}(),
		}

		roomType.NonRefundable = true
		roomType.CancellationPolicy = "This is a non-refundable booking."
		if ratePlan.RatePlanCancellationPolicyList != nil && len(ratePlan.RatePlanCancellationPolicyList) > 0 {
			roomType.NonRefundable = false
			roomType.CancellationPolicy = m.GenerateCancellationPolicyShort(ratePlan.RatePlanCancellationPolicyList)
			roomType.FreeCancellationPolicy = GetFreeCancelDate(ratePlan.RatePlanCancellationPolicyList)
			roomType.CancellationDeadline = GenerateCancellationDeadline(ratePlan.RatePlanCancellationPolicyList)

			if roomType.CancellationDeadline == "" || roomType.FreeCancellationPolicy == "" {
				roomType.CancellationPolicy = "This is a non-refundable booking."
				roomType.FreeCancellationPolicy = ""
				roomType.NonRefundable = true
			}
		}

		*roomTypes = append(*roomTypes, roomType)
	}

}

func mapping_cancelresponse_to_hbe(
	cancelResponse *CancelBookingResponse,
	hbeBookingCancelRequest *models.BookingCancelRequest,
	bookingCancelResponse *models.BookingCancelResponse) {

	cancelResult := cancelResponse.CancelBookingResponseSuccess

	if cancelResult == nil {
		bookingCancelResponse.Status = "Failed"
		return
	} else {
		bookingCancelResponse.Status = "200"
		bookingCancelResponse.Ref = cancelResponse.CancelBookingResponseSuccess.BookingID
		bookingCancelResponse.CancelRef = cancelResponse.CancelBookingResponseSuccess.ConfirmID
	}
}

func mapping_errormessage_to_hbe(errorType *ErrorType, hbeErrorMessage *models.ErrorMessage) {

	hbeErrorMessage.Code = errorType.Code
	hbeErrorMessage.Message = errorType.Message
}

func (m *DidaClient) mapping_bookinglistresponse_hbe(bookingDetailsResponse []*BookingDetail, hbeResponse *models.BookingReportResponse) {

	hbeResponse.Bookings = []*models.BookingReport{}

	for _, bookingListItem := range bookingDetailsResponse {

		checkIn, _ := time.Parse(utils.LayoutYYYYMMDDHHMMSS, bookingListItem.CheckInDate)
		checkOut, _ := time.Parse(utils.LayoutYYYYMMDDHHMMSS, bookingListItem.CheckOutDate)
		bookingDate, _ := time.Parse(utils.LayoutYYYYMMDDHHMMSSNNN, bookingListItem.OrderDate)

		hbeResponse.Bookings = append(hbeResponse.Bookings, &models.BookingReport{
			Ref:         bookingListItem.BookingID,
			InternalRef: bookingListItem.ClientReference,

			CheckIn:            checkIn,
			CheckOut:           checkOut,
			BookingDate:        bookingDate,
			HotelSupplierRef:   ConvertIntToString(bookingListItem.Hotel.HotelID),
			HotelName:          bookingListItem.Hotel.HotelName,
			CityName:           bookingListItem.Hotel.Destination.CityCode,
			StatusRaw:          GetDidaStatus(bookingListItem.Status),
			NoRooms:            bookingListItem.NumOfRooms,
			Total:              bookingListItem.TotalPrice,
			Currency:           m.ProfileCurrency,
			CancellationPolicy: m.GenerateCancellationPolicyShort(bookingListItem.Hotel.CancellationPolicyList),
			FreeCancellation:   GetFreeCancelDate(bookingListItem.Hotel.CancellationPolicyList),
		})
	}

	//hbeResponse.MoreBookings = len(hbeResponse.Bookings) > 0
}
