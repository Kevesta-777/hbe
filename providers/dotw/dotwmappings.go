package dotw

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"roomres/hbemodels/models"
	"roomres/utils"
	"strings"

	//"github.com/go-errors/errors"

	. "github.com/ahmetb/go-linq"
)

func mapping_hbe_bookingcancelrequest(hbeBookingCancelRequest *models.BookingCancelRequest, bookingCancelRequest *BookingCancelRequest) {

	bookingCancelRequest.ActionBookingCancel.BookingCancelDetails = &BookingCancelDetails{

		BookingType: 1,
		BookingCode: hbeBookingCancelRequest.Ref,
	}
}

func mapping_hbe_bookingconfirmrequest(settings *DotwSettings, foundRateBasises []*RateBasis, bookingRequest *models.BookingRequest, bookingConfirmRequest *BookingConfirmRequest) {

	if len(bookingRequest.Hotel.Rooms) == 0 {
		log.Fatal("Rooms are not selected")
	}

	bookingConfirmRequest.ActionBookingConfirm.BookingRequestDetails = GenerateBookingRequestDetails(settings, foundRateBasises, bookingRequest)
}

func mapping_hbe_bookingsaverequest(settings *DotwSettings, foundRateBasises []*RateBasis, bookingRequest *models.BookingRequest, bookingSaveRequest *BookingSaveRequest) {

	if len(bookingRequest.Hotel.Rooms) == 0 {
		log.Fatal("Rooms are not selected")
	}

	bookingSaveRequest.ActionBookingSave.BookingRequestDetails = GenerateBookingRequestDetails(settings, foundRateBasises, bookingRequest)
}

func mapping_hbe_to_getroomsrequest(settings *DotwSettings, hbeHotelSearchRequest *models.HotelSearchRequest, hotelSearchRequest *HotelSearchRequest) {

	hotelSearchRequest.ActionGetRooms.BookingDetails = GenerateBookingDetails(settings, hbeHotelSearchRequest)

	hotelId, cityId := ExtractDotwHotelId(hbeHotelSearchRequest.HotelIds[0])

	hotelSearchRequest.ActionGetRooms.BookingDetails.ProductId = hotelId
	hotelSearchRequest.ActionGetRooms.BookingDetails.CityCode = cityId
}

func mapping_hbe_to_searchbookingsrequest(hbeBookingReportRequest *models.BookingReportRequest, searchBookingsRequest *SearchBookingsRequest) {

	searchBookingsRequest.ActionSearchBookings.SearchBookingsRequestDetail = &SearchBookingsRequestDetail{
		BookingType: 1,
		ServiceDate: &ServiceDate{
			Type: "bookingdate",
			From: hbeBookingReportRequest.BookingDateFrom.Format(IsoLayout),
			To:   hbeBookingReportRequest.BookingDateTo.Format(IsoLayout),
		},
	}
}

func mapping_hbe_bookingrequest_to_getroomsrequest(settings *DotwSettings, hbeBookingRequest *models.BookingRequest, hotelSearchRequest *HotelSearchRequest) {

	hotelSearchRequest.ActionGetRooms.BookingDetails = GenerateBookingDetailsByBookingRequest(settings, hbeBookingRequest)

	hotelId, cityId := ExtractDotwHotelId(hbeBookingRequest.Hotel.HotelId)

	hotelSearchRequest.ActionGetRooms.BookingDetails.ProductId = hotelId
	hotelSearchRequest.ActionGetRooms.BookingDetails.CityCode = cityId
}

func mapping_hbe_to_searchrequest(settings *DotwSettings, hotelSearchRequest *models.HotelSearchRequest, searchRequest *SearchRequest) {

	searchRequest.ActionSearchHotels.HotelIds = hotelSearchRequest.HotelIds
	searchRequest.ActionSearchHotels.BookingDetails = GenerateBookingDetails(settings, hotelSearchRequest)
}

func mapping_searchresponse_to_hbe(
	searchResponse *SearchResponse,
	hbeHotelSearchRequest *models.HotelSearchRequest,
	hbeHotelSearchResponse *models.HotelSearchResponse,
	indexRequestsByHotelId map[string]*SearchRequest) {

	for _, hotelItem := range searchResponse.Items {

		searchRequest, ok := indexRequestsByHotelId[hotelItem.HotelId]
		if !ok {
			continue
		}

		hbeHotel := &models.Hotel{}

		mapping_searchresponsehotel_to_hbe(
			hbeHotelSearchRequest,
			searchResponse,
			hotelItem,
			hbeHotel,
			hbeHotelSearchRequest.GetLos(),
			searchRequest,
		)

		if hbeHotel.CheapestRoom != nil {
			hbeHotelSearchResponse.Hotels = append(hbeHotelSearchResponse.Hotels, hbeHotel)
		}
	}
}

func mapping_searchresponsehotel_to_hbe(
	hbeHotelSearchRequest *models.HotelSearchRequest,
	searchResponse *SearchResponse,
	item *SearchResultItem,
	hbeHotel *models.Hotel,
	los int, searchRequest *SearchRequest) {

	bestRoom, bestRoomType, bestRateBasis := item.FindBestRateBasis()

	if bestRoom == nil || bestRoomType == nil || bestRateBasis == nil {
		return
	}

	hbeHotel.HotelId = GenerateDotwHotelId(item.HotelId, searchRequest.ActionSearchHotels.CityCode)

	hbeHotel.RoomTypes = []*models.RoomType{}
	hbeHotel.CheapestRoom = &models.RoomType{}

	hbeHotel.CheapestRoom.Rate = &models.Rate{}

	hbeHotel.CheapestRoom.Rate.PerNight = bestRateBasis.Total.Value / float32(los)
	hbeHotel.CheapestRoom.Rate.PerNightBase = bestRateBasis.Total.Value / float32(los)

	if bestRateBasis.TotalMinimumSelling != nil {
		hbeHotel.CheapestRoom.Rate.MinimumSellingTotal = bestRateBasis.TotalMinimumSelling.Value / float32(los)
	}

	hbeHotel.CheapestRoom.ShortRef = fmt.Sprintf("%s-%d-%d", bestRoomType.RoomTypeCode, bestRateBasis.Id, bestRateBasis.RateType.Code)
	hbeHotel.CheapestRoom.Ref = hbeHotel.CheapestRoom.ShortRef

	hbeHotel.CheapestRoom.Surcharges = []*models.Surcharge{}
	hbeHotel.CheapestRoom.Taxes = []*models.Tax{}

	hbeHotel.AllPaxNamesRequired = true
}

func mapping_getroomsresponse_to_hbe(
	commissionProvider models.ICommissionProvider,
	hotelSearchRequest *HotelSearchRequest,
	hotelSearchResponse *HotelSearchResponse,
	hbeHotelSearchRequest *models.HotelSearchRequest,
	hbeHotelSearchResponse *models.HotelSearchResponse,
	defaultCurrency int,
) {

	if hotelSearchResponse == nil || hotelSearchResponse.Hotel == nil {
		return
	}

	hbeHotel := &models.Hotel{}

	hbeHotel.HotelId = GenerateDotwHotelId(
		hotelSearchRequest.ActionGetRooms.BookingDetails.ProductId,
		hotelSearchRequest.ActionGetRooms.BookingDetails.CityCode)

	hbeRoomTypes := []*models.RoomType{}

	specificRoomRefs := []*RoomTypeRefs{}

	for _, ref := range hbeHotelSearchRequest.SpecificRoomRefs {

		roomRef := DecodeRoomTypeRef(ref)

		specificRoomRefs = append(specificRoomRefs, roomRef)
	}

	groups := GroupByRateBasis(hotelSearchResponse.Hotel.Rooms)

	fmt.Printf("GROUP:: %v \n", groups)

	for _, rateBases := range groups {

		if len(rateBases) == len(hbeHotelSearchRequest.RequestedRooms) {

			check := func() bool {

				// check Changed Occupancy rates
				for _, rateBaseItem := range rateBases {

					if strings.TrimSpace(rateBaseItem.ChangedOccupancy) != "" {
						return false
					}
				}

				if len(rateBases) == 1 {
					return true
				}

				for i := 1; i < len(rateBases); i++ {

					if rateBases[0].Total.Value != rateBases[i].Total.Value {
						return false
					}
				}

				return true
			}()

			roomTypes := func() []*HotelRoomType {

				items := []*HotelRoomType{}

				for _, rateBase := range rateBases {

					items = append(items, rateBase.RoomType)
				}

				return items
			}()

			if check {

				hbeRoomType := &models.RoomType{}

				mapping_ratebasis_to_hbe(
					commissionProvider,
					roomTypes,
					rateBases,
					hbeRoomType,
					hbeHotelSearchRequest.GetLos(),
					len(hbeHotelSearchRequest.SpecificRoomRefs) > 0,
					defaultCurrency,
				)

				if len(specificRoomRefs) > 0 {

					roomRefs := DecodeRoomTypeRef(hbeRoomType.Ref)

					for _, specificRoomRef := range specificRoomRefs {

						if roomRefs.Refs[0].RoomTypeCode == specificRoomRef.Refs[0].RoomTypeCode &&
							roomRefs.Refs[0].RateBasisId == specificRoomRef.Refs[0].RateBasisId &&
							roomRefs.Refs[0].RateBasisRunNo == specificRoomRef.Refs[0].RateBasisRunNo {

							hbeRoomTypes = append(hbeRoomTypes, hbeRoomType)

							hbeHotel.AllPaxNamesRequired = (rateBases[0].PassengerNamesRequired > 1)

							fmt.Printf("MATCH %s-%d-%d \n", roomRefs.Refs[0].RoomTypeCode, roomRefs.Refs[0].RateBasisId, roomRefs.Refs[0].RateBasisRunNo)
						}
					}
				} else {
					hbeRoomTypes = append(hbeRoomTypes, hbeRoomType)
				}
			}
		}
	}

	From(hbeRoomTypes).Sort(func(i interface{}, j interface{}) bool {
		return i.(*models.RoomType).Rate.PerNight < j.(*models.RoomType).Rate.PerNight
	}).ToSlice(&hbeHotel.RoomTypes)

	if len(hbeHotel.RoomTypes) > 0 {
		hbeHotel.CheapestRoom = hbeHotel.RoomTypes[0]
	}

	if len(specificRoomRefs) > 0 {
		var hotelNotes bytes.Buffer

		for i, hbeRoomType := range hbeHotel.RoomTypes {

			if i > 0 {
				hotelNotes.WriteString("\n")
			}

			hotelNotes.WriteString(hbeRoomType.Notes)
		}

		hbeHotel.Notes = hotelNotes.String()
	}

	hbeHotelSearchResponse.Hotels = []*models.Hotel{hbeHotel}
}

func mapping_ratebasis_to_hbe(
	commissionProvider models.ICommissionProvider,
	roomTypes []*HotelRoomType,
	rateBases []*RateBasis,
	hbeRoomType *models.RoomType, los int, specificRoom bool, defaultCurrency int) {

	roomRef := EncodeRoomTypeRef(
		&RoomTypeRefs{
			Refs: func() []*RoomTypeRef {

				refs := []*RoomTypeRef{}

				for i, rateBasis := range rateBases {

					refs = append(refs, &RoomTypeRef{
						Allocation:        rateBasis.AllocationDetails,
						RoomTypeCode:      roomTypes[i].RoomTypeCode,
						RateBasisId:       rateBasis.Id,
						RateBasisRunNo:    rateBasis.RunNo,
						ValidForOccupancy: rateBasis.ValidForOccupancy,
						RequiredPaxNames:  rateBasis.PassengerNamesRequired,
					})
				}

				return refs
			}(),
		})

	hbeRoomType.Ref = roomRef
	hbeRoomType.ShortRef = roomRef
	hbeRoomType.OriginalRoomCode = roomRef

	hbeRoomType.Description = roomTypes[0].Name
	hbeRoomType.Promo = false

	hbeRoomType.Breakfast = (rateBases[0].Id == RateBasisBreakfast)

	if len(rateBases[0].MealInclusions) > 0 {

		mealName := rateBases[0].MealInclusions[0].MealName

		if mealName != "" && strings.ToLower(mealName) != "no meals" && strings.ToLower(mealName) != "room only" {
			hbeRoomType.Breakfast = true
			hbeRoomType.BoardTypeText = mealName
		}
	}

	hbeRoomType.BoardTypeText = RefineBoardTypeText(hbeRoomType.BoardTypeText)

	if !hbeRoomType.Breakfast {
		hbeRoomType.BoardTypeText = "Room Only"
	}

	hbeRoomType.NormalBeddingOccupancy = roomTypes[0].RoomInfo.MaxOccupancy
	hbeRoomType.ExtraBeddingOccupancy = 0
	hbeRoomType.MaxAdult = roomTypes[0].RoomInfo.MaxAdult
	hbeRoomType.MaxAdultWithChildren = roomTypes[0].RoomInfo.MaxAdultWithChildren
	hbeRoomType.MaxChildren = roomTypes[0].RoomInfo.MaxChildren

	cxlPolicyText, shortCxlPolicyText, nonRefundable, cancellationDeadline := GenerateCancellationPolicy(commissionProvider, rateBases[0], len(rateBases), defaultCurrency)

	hbeRoomType.NonRefundable = nonRefundable
	hbeRoomType.CancellationDeadline = cancellationDeadline

	if specificRoom {
		hbeRoomType.CancellationPolicy = cxlPolicyText
		hbeRoomType.FreeCancellationPolicy = shortCxlPolicyText
	} else {
		hbeRoomType.CancellationPolicy = shortCxlPolicyText
		hbeRoomType.FreeCancellationPolicy = shortCxlPolicyText
	}

	if hbeRoomType.NonRefundable || hbeRoomType.CancellationPolicy == "" || hbeRoomType.FreeCancellationPolicy == "" || hbeRoomType.CancellationDeadline == "" {
		hbeRoomType.CancellationPolicy = "This is a non-refundable booking."
		hbeRoomType.NonRefundable = true
	}

	hbeRoomType.Notes = rateBases[0].Notes.Text

	hbeRoomType.Rate = &models.Rate{}

	hbeRoomType.Rate.PerNight = rateBases[0].Total.Value / float32(los)
	hbeRoomType.Rate.PerNightBase = rateBases[0].Total.Value / float32(los)

	hbeRoomType.Surcharges = []*models.Surcharge{}
	hbeRoomType.Taxes = []*models.Tax{}

	//fmt.Println("DOTW ChangedOccupancy>>", rateBases[0].ChangedOccupancy, "<<")
}

func mapping_searchbookingsresponse_to_hbe(
	searchBookingsResponse *SearchBookingsResponse,
	responses []*BookingDetailResponse,
	hbeBookingReportResponse *models.BookingReportResponse,
) {
	hbeBookingReportResponse.MoreBookings = false
	hbeBookingReportResponse.Bookings = []*models.BookingReport{}

	if len(responses) == 0 {
		return
	}

	//hbeBookingReportResponse.MoreBookings = true

	for _, bookingDetailResponse := range responses {
		booking := bookingDetailResponse.Product
		detail, _ := json.Marshal(booking)
		status := models.BookingReportStatusNotConfirmed
		if booking.GetStatus() == "Confirmed" {
			status = models.BookingReportStatusConfirmed
		}
		var bookingItems []*BookingItem
		From(searchBookingsResponse.Bookings).Where(func(i interface{}) bool {

			return i.(*BookingItem).BookingCode == booking.BookingCode

		}).ToSlice(&bookingItems)

		shortCxlPolicy, _ := GenerateCancellationPolicyText2(booking.CancellationRules)
		price := utils.ConvertStringToFloat32(strings.Replace(booking.Price, ",", "", -1))
		hbeBookingReportResponse.Bookings = append(hbeBookingReportResponse.Bookings, &models.BookingReport{
			Ref:              booking.BookingCode,
			InternalRef:      booking.BookingReferenceNumber,
			CheckIn:          ConvertToDate2(booking.From),
			CheckOut:         ConvertToDate2(booking.To),
			BookingDate:      ConvertToDate2(bookingItems[0].BookingDate),
			HotelSupplierRef: booking.ServiceId,
			HotelName:        booking.ServiceName,
			CityName:         booking.ServiceLocation,
			StatusRaw:        booking.GetStatus(),
			Status:           status,
			// NoRooms:          0,
			Total:            price,
			FreeCancellation: shortCxlPolicy,
			Currency:         booking.Currency,
			Detail:           string(detail),
		})
	}
}

func mapping_bookingdetail_hbe(
	bookingDetailResponse *BookingDetailResponse,
) *models.BookingInfoResponse {
	if bookingDetailResponse == nil || bookingDetailResponse.Product == nil {
		return nil
	}

	booking := bookingDetailResponse.Product
	detail, _ := json.Marshal(booking)
	var price float32 = 0
	if booking.PenaltiesApplied != nil && len(booking.PenaltiesApplied.PenaltyApplied) > 0 {
		price = booking.PenaltiesApplied.PenaltyApplied[0].Value.Value
	} else {
		price = 0 //utils.ConvertStringToFloat32(strings.Replace(booking.Price, ",", "", -1))
	}

	return &models.BookingInfoResponse{
		HotelSupplierId: booking.BookingReferenceNumber,
		BookingId:       booking.BookingCode,
		Status:          booking.GetStatus(),
		Detail:          string(detail),
		TotalAmount:     price,
		NetAmount:       utils.ConvertStringToFloat32(strings.Replace(booking.Price, ",", "", -1)),
		CheckIn:         booking.From,
		CheckOut:        booking.To,
		Hotel:           booking.ServiceName,
		HotelId:         booking.ServiceId,
		City:            booking.ServiceLocation,
		Currency:        booking.Currency,
	}
}
