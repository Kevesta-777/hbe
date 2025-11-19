package ean

import (
	"encoding/json"
	"fmt"
	"reflect"
	"roomres/hbemodels/models"
	repository "roomres/repository"
	"strconv"
	"strings"

	. "github.com/ahmetb/go-linq"
)

var mealValueAddCodes map[string]bool = map[string]bool{
	"2102":       true,
	"2103":       true,
	"2104":       true,
	"2105":       true,
	"2111":       true,
	"2193":       true,
	"2194":       true,
	"2205":       true,
	"2206":       true,
	"2207":       true,
	"1073742786": true,
	"1073742857": true}

func GetBoardType(valueAdds *ValueAdds) string {

	if valueAdds != nil {

		for _, valueAdd := range valueAdds.ValueAdd {

			if _, ok := mealValueAddCodes[valueAdd.Id]; ok {
				return valueAdd.Description
			}
		}
	}

	return "Room Only"
}

func ExcludeFakeHotelIds(hotelIds []string) []string {

	var validHotelIds []string

	From(hotelIds).Where(func(item interface{}) bool {
		id, err := strconv.ParseInt(item.(string), 10, 64)

		if err != nil {
			return false
		} else {

			if id >= int64(repository.EanHotelIdStart) {
				return false
			} else {
				return true
			}
		}
	}).ToSlice(&validHotelIds)

	return validHotelIds
}

func mapping_itineraryinfo_to_hbe(itineraryInfoResponse *ItineraryInfoResponse, response *models.BookingInfoResponse) {

	if itineraryInfoResponse == nil ||
		itineraryInfoResponse.Itinerary == nil ||
		itineraryInfoResponse.Itinerary.HotelConfirmation == nil {

		return
	}

	hotelConfirmations := []*HotelConfirmation{}

	if reflect.ValueOf(itineraryInfoResponse.Itinerary.HotelConfirmation).Kind() == reflect.Slice {
		bytes, _ := json.Marshal(itineraryInfoResponse.Itinerary.HotelConfirmation)
		err := json.Unmarshal(bytes, &hotelConfirmations)

		if err != nil {
			fmt.Println("Error in unmarshal", err.Error())
		}
	} else {
		var hotelConfirmation HotelConfirmation
		bytes, _ := json.Marshal(itineraryInfoResponse.Itinerary.HotelConfirmation)
		err := json.Unmarshal(bytes, &hotelConfirmation)
		if err != nil {
			fmt.Println("Error in unmarshal", err.Error())
		} else {
			hotelConfirmations = append(hotelConfirmations, &hotelConfirmation)
		}
	}

	if len(hotelConfirmations) == 0 || hotelConfirmations[0].HotelBookingInfo == nil {
		return
	}

	response.HotelSupplierId = strconv.Itoa(hotelConfirmations[0].HotelBookingInfo.HotelId)
	response.HotelPhoneNumber = GetDynamicValToString(hotelConfirmations[0].HotelBookingInfo.Phone)
}

func mapping_itinerarylist_to_hbe(itineraryListResponse *ItineraryListResponse, response *models.BookingReportResponse) {
	if itineraryListResponse == nil ||
		itineraryListResponse.ItineraryList == nil {

		return
	}
	itineraryList := []Itinerary{}
	if reflect.ValueOf(itineraryListResponse.ItineraryList).Kind() == reflect.Slice {
		bytes, _ := json.Marshal(itineraryListResponse.ItineraryList)
		err := json.Unmarshal(bytes, &itineraryList)

		if err != nil {
			fmt.Println("Error in unmarshal", err.Error())
		}
	} else {
		var itinerary Itinerary
		bytes, _ := json.Marshal(itineraryListResponse.ItineraryList)
		err := json.Unmarshal(bytes, &itinerary)
		if err != nil {
			fmt.Println("Error in unmarshal", err.Error())
		} else {
			itineraryList = append(itineraryList, itinerary)
		}
	}

	bookings := []*models.BookingReport{}

	// for _, itinerary := range itineraryList {
	// 	status := models.BookingReportStatusConfirmed

	// 	hotelConfirmations := []*HotelConfirmation{}

	// 	if reflect.ValueOf(itinerary.HotelConfirmation).Kind() == reflect.Slice {
	// 		bytes, _ := json.Marshal(itinerary.HotelConfirmation)
	// 		err := json.Unmarshal(bytes, &hotelConfirmations)

	// 		if err != nil {
	// 			fmt.Println("Error in unmarshal", err.Error())
	// 		}
	// 	} else {
	// 		var hotelConfirmation HotelConfirmation
	// 		bytes, _ := json.Marshal(itinerary.HotelConfirmation)
	// 		err := json.Unmarshal(bytes, &hotelConfirmation)
	// 		if err != nil {
	// 			fmt.Println("Error in unmarshal", err.Error())
	// 		} else {
	// 			hotelConfirmations = append(hotelConfirmations, &hotelConfirmation)
	// 		}
	// 	}
	// 	if hotelConfirmations[0].Status == "CF" {
	// 		status = models.BookingReportStatusConfirmed
	// 	} else {
	// 		status = models.BookingReportStatusNotConfirmed
	// 	}
	// 	detail, _ := json.Marshal(itinerary)

	// 	loc, _ := time.LoadLocation("UTC")
	// 	offset, _ := timezone.New().GetOffset(strings.Split(itinerary.CreationTime, " ")[1])
	// 	var refund float32 = 0
	// 	var total float32 = 0
	// 	for _, hotelConfirm := range hotelConfirmations {
	// 		if hotelConfirm.GenericRefund != nil {
	// 			refund += hotelConfirm.GenericRefund.RefundAmount
	// 		}
	// 		total += utils.ConvertStringToFloat32(hotelConfirm.RateInfo.ChargeableRateInfo.Total)
	// 	}

	// 	bookings = append(bookings, &models.BookingReport{
	// 		Ref:              utils.ConvertInt64ToString(itinerary.ItineraryId),
	// 		InternalRef:      "",
	// 		CheckIn:          utils.ConvertStringToTimeWithFormat(itinerary.ItineraryStartDate, "01/02/2006"),
	// 		CheckOut:         utils.ConvertStringToTimeWithFormat(itinerary.ItineraryEndDate, "01/02/2006"),
	// 		BookingDate:      utils.ConvertStringToTimeWithFormatAndLocation(itinerary.CreationDate+" "+itinerary.CreationTime, "01/02/2006 15:04:05 MST", loc).Add(time.Second * time.Duration(offset)),
	// 		HotelSupplierRef: utils.ConvertIntToString(hotelConfirmations[0].HotelBookingInfo.HotelId),
	// 		HotelName:        hotelConfirmations[0].HotelBookingInfo.Name,
	// 		CityName:         hotelConfirmations[0].HotelBookingInfo.City,
	// 		StatusRaw:        hotelConfirmations[0].Status,
	// 		Status:           status,
	// 		NoRooms:          0,
	// 		Total:            total,
	// 		Refunded:         refund,
	// 		Currency:         hotelConfirmations[0].RateInfo.ChargeableRateInfo.CurrencyCode,
	// 		Detail:           string(detail),
	// 	})
	// }

	response.Bookings = bookings
}

func mapping_hbe_to_itineraryinforequest(hbeBookingInfoRquest *models.BookingInfoRequest, itineraryInfoRequest *ItineraryInfoRequest) {

	itineraryInfoRequest.ItineraryId = hbeBookingInfoRquest.BookingId
	itineraryInfoRequest.BookingEmail = hbeBookingInfoRquest.BookingEmail
	//itineraryInfoRequest.CurrencyCode = hbeBookingInfoRquest.CurrencyCode
}

func mapping_hbe_to_basehotelrequest(hotelSearchRequest *models.HotelSearchRequest, baseHotelRequest *BaseHotelRequest) {

	baseHotelRequest.CheckIn, _ = GetDateFromISOString(hotelSearchRequest.CheckIn)
	baseHotelRequest.CheckOut, _ = GetDateFromISOString(hotelSearchRequest.CheckOut)
	baseHotelRequest.IsPackage = hotelSearchRequest.ProviderId == EanPackageProviderId

	baseHotelRequest.SpecificRoomRefs = hotelSearchRequest.SpecificRoomRefs

	baseHotelRequest.MinorRev = "30"
	//searchRequest.CurrencyCode = hotelSearchRequest.CurrencyCode
	baseHotelRequest.ApiExperience = "PARTNER_AFFILIATE"

	for _, hbeRequestedRoom := range hotelSearchRequest.RequestedRooms {

		paxes := []int{hbeRequestedRoom.Adults}

		if hbeRequestedRoom.Cots > 0 {
			for j := 0; j < hbeRequestedRoom.Cots; j++ {
				paxes = append(paxes, 1)
			}
		}

		for _, childAge := range hbeRequestedRoom.ChildAges {
			paxes = append(paxes, childAge.Age)
		}

		baseHotelRequest.RequestedRooms = append(baseHotelRequest.RequestedRooms, paxes)
	}

}

func mapping_hbe_to_searchrequest(hotelSearchRequest *models.HotelSearchRequest, searchRequest *SearchRequest) {

	mapping_hbe_to_basehotelrequest(hotelSearchRequest, &searchRequest.BaseHotelRequest)

	searchRequest.IncludeDetails = true
	searchRequest.IncludeHotelFeeBreakdown = false
	searchRequest.NumberOfResults = 200
	searchRequest.HotelIds = ExcludeFakeHotelIds(hotelSearchRequest.HotelIds)
}

func mapping_hbe_to_hotelavailabilityrequest(hotelSearchRequest *models.HotelSearchRequest, hotelAvailabilityRequest *HotelRoomAvailabilityRequest) {

	mapping_hbe_to_basehotelrequest(hotelSearchRequest, &hotelAvailabilityRequest.BaseHotelRequest)

	hotelAvailabilityRequest.HotelId = hotelSearchRequest.HotelIds[0]
}

func mapping_hotelavailabilityresponse_to_hbe(request *HotelRoomAvailabilityRequest, hotelRoomAvailabilityResponse *HotelRoomAvailabilityResponse, hotelSearchResponse *models.HotelSearchResponse) {

	hbeHotel := &models.Hotel{}

	hbeHotel.TripAdvisorRating = hotelRoomAvailabilityResponse.TripAdvisorRating
	hbeHotel.TripAdvisorRatingUrl = hotelRoomAvailabilityResponse.TripAdvisorRatingUrl
	hbeHotel.TripAdvisorReviewCount = hotelRoomAvailabilityResponse.TripAdvisorReviewCount
	hbeHotel.CheckInInstructions = hotelRoomAvailabilityResponse.CheckInInstructions
	hbeHotel.SpecialCheckInInstructions = hotelRoomAvailabilityResponse.SpecialCheckInInstructions

	hotelSearchResponse.Hotels = append(hotelSearchResponse.Hotels, hbeHotel)

	hbeRoomTypesHash := map[string]*models.RoomType{}

	for _, roomRate := range hotelRoomAvailabilityResponse.HotelRoomResponse {

		if roomRate.RateInfos == nil {
			continue
		}

		for _, rateInfo := range roomRate.RateInfos.RateInfo {

			if rateInfo.ChargeableRateInfo == nil {
				continue
			}

			hbeRoom := &models.RoomType{}

			mapping_roombeds_to_hbe(roomRate, hbeRoom)
			mapping_roomrate_to_hbe(request, roomRate, rateInfo, hbeRoom)

			if !request.RetreiveSpecificRoomRefs() || request.CheckSpecificRoomRefs(hbeRoom.Ref) {

				hashCode := GetRoomTypeHash(roomRate, rateInfo)

				if hbeRoomH, ok := hbeRoomTypesHash[hashCode]; ok {

					if hbeRoomH.Rate.Total > hbeRoom.Rate.Total {
						hbeRoomTypesHash[hashCode] = hbeRoom
					}
				} else {
					hbeRoomTypesHash[hashCode] = hbeRoom
				}
			}
		}
	}

	hbeRooms := []*models.RoomType{}

	for _, hbeRoom := range hbeRoomTypesHash {
		hbeRooms = append(hbeRooms, hbeRoom)
	}

	From(hbeRooms).OrderBy(func(roomType interface{}) interface{} {
		return roomType.(*models.RoomType).Rate.PerNight
	}).ToSlice(&hbeHotel.RoomTypes)
}

func GetRoomTypeHash(roomRateDetails *RoomRateDetails, rateInfo *RateInfo) string {

	var includeBreakfast bool = false
	if roomRateDetails.ValueAdds != nil {
		includeBreakfast = roomRateDetails.ValueAdds.IncludesBreakfast()
	}

	var nonRefundable bool = false
	nonRefundable = rateInfo.NonRefundable

	return strings.Join([]string{strconv.FormatInt(roomRateDetails.RoomTypeCode, 10),
		strconv.FormatBool(nonRefundable),
		strconv.FormatBool(includeBreakfast)}, "|")
}

/*
return md5(implode('-', [$this->ID, (bool)$this->NonRefundable ? '1' : '0', (bool)$this->IncludesBreakfast ? '1' : '0']));
*/

func mapping_roombeds_to_hbe(roomRateDetails *RoomRateDetails, hbeRoom *models.RoomType) {

	if roomRateDetails.BedTypes != nil {

		for _, bedType := range roomRateDetails.BedTypes.BedType {

			hbeBedType := &models.BedType{
				Id:          bedType.Id,
				Description: bedType.Description,
			}

			hbeRoom.BedTypes = append(hbeRoom.BedTypes, hbeBedType)
		}
	}
}

func MarshallRoomRef(roomTypeCode, rateCode int64) string {
	return MarshallRoomRefStr(fmt.Sprintf("%d", roomTypeCode), fmt.Sprintf("%d", rateCode))
}

func MarshallRoomRefStr(roomTypeCode, rateCode string) string {
	return fmt.Sprintf("%s|%s", roomTypeCode, rateCode)
}

func UnMarshallRoomRef(roomRef string) (int64, int64) {

	items := strings.Split(roomRef, "|")

	roomTypeCode, _ := strconv.ParseInt(items[0], 10, 64)
	rateCode, _ := strconv.ParseInt(items[1], 10, 64)

	return roomTypeCode, rateCode
}

func mapping_roomrate_to_hbe(request *HotelRoomAvailabilityRequest, roomRateDetails *RoomRateDetails, rateInfo *RateInfo, hbeRoom *models.RoomType) {

	hbeRoom.Surcharges = []*models.Surcharge{}
	hbeRoom.Taxes = []*models.Tax{}

	hbeRoom.NonRefundable = rateInfo.NonRefundable

	hbeRoom.BoardTypeText = GetBoardType(roomRateDetails.ValueAdds)

	hbeRoom.ShortRef = strconv.FormatInt(roomRateDetails.RoomTypeCode, 10)
	hbeRoom.OriginalRoomCode = strconv.FormatInt(roomRateDetails.RoomTypeCode, 10)
	hbeRoom.Ref = MarshallRoomRef(roomRateDetails.RoomTypeCode, roomRateDetails.RateCode) //strconv.FormatInt(roomRateDetails.RateCode, 10)

	if !rateInfo.NonRefundable {
		hbeRoom.FreeCancellationPolicy = GenerateFreeCancellationPolicyText(request.CheckIn, rateInfo.CancelPolicyInfoList)
		hbeRoom.CancellationDeadline = GenerateCancellationDeadline(request.CheckIn, rateInfo.CancelPolicyInfoList)
	}

	hbeRoom.CancellationPolicy = rateInfo.CancellationPolicy

	hbeRoom.Promo = rateInfo.Promo

	hbeRoom.Description = roomRateDetails.RoomTypeDescription
	hbeRoom.Breakfast = roomRateDetails.IncludesBreakfast()

	mapping_rate_to_hbe(rateInfo, hbeRoom)

	if rateInfo.ChargeableRateInfo != nil && rateInfo.ChargeableRateInfo.Surcharges != nil {

		surcharges := []Surcharge{}
		temp, _ := json.Marshal(rateInfo.ChargeableRateInfo.Surcharges)
		fmt.Println("Surcharges", string(temp))

		if reflect.ValueOf(rateInfo.ChargeableRateInfo.Surcharges.Surcharge).Kind() == reflect.Slice {
			bytes, _ := json.Marshal(rateInfo.ChargeableRateInfo.Surcharges.Surcharge)
			err := json.Unmarshal(bytes, &surcharges)
			// for _, item := range list {
			// 	fmt.Println("ITEM", item)
			// 	itineraryList = append(itineraryList, item.(Itinerary))
			// }

			if err != nil {
				fmt.Println("Error in unmarshal", err.Error())
			}
		} else {
			var temp Surcharge
			bytes, _ := json.Marshal(rateInfo.ChargeableRateInfo.Surcharges.Surcharge)
			err := json.Unmarshal(bytes, &temp)
			if err != nil {
				fmt.Println("Error in unmarshal", err.Error())
			} else {
				surcharges = append(surcharges, temp)
			}
		}

		temp, _ = json.Marshal(surcharges)
		fmt.Println("Surcharges", string(temp))
		for _, surcharge := range surcharges {

			//hbeSurcharge := &hbecommon.Surcharge{}
			hbeSurcharge := &models.Tax{}

			hbeSurcharge.Type = surcharge.Type
			hbeSurcharge.Name = "Tax Recovery Charges and Service Fees"

			amount, _ := strconv.ParseFloat(surcharge.Amount, 64)
			hbeSurcharge.Amount = float32(amount)

			//hbeRoom.Surcharges = append(hbeRoom.Surcharges, hbeSurcharge)
			hbeRoom.Taxes = append(hbeRoom.Taxes, hbeSurcharge)
		}
	}
}

func mapping_rate_to_hbe(rateInfo *RateInfo, hbeRoom *models.RoomType) {

	var err error
	var value float64

	hbeRoom.Rate = &models.Rate{}
	value, err = strconv.ParseFloat(rateInfo.ChargeableRateInfo.AverageRate, 32)

	if err != nil {
		panic(err)
	}

	hbeRoom.Rate.PerNight = float32(value)

	value, err =
		strconv.ParseFloat(rateInfo.ChargeableRateInfo.AverageBaseRate, 32)

	if err != nil {
		panic(err)
	}

	hbeRoom.Rate.PerNightBase = float32(value)

	value, err = strconv.ParseFloat(rateInfo.ChargeableRateInfo.NightlyRateTotal, 32)

	if err != nil {
		panic(err)
	}

	hbeRoom.Rate.NightlyRateTotal = float32(value)

	if rateInfo.ChargeableRateInfo.SurchargeTotal == "" {

		hbeRoom.Rate.SurchargeTotal = 0

	} else {

		value, err = strconv.ParseFloat(rateInfo.ChargeableRateInfo.SurchargeTotal, 32)

		if err != nil {
			panic(fmt.Sprintf("SurchargeTotal %s %v", rateInfo.ChargeableRateInfo.SurchargeTotal, err))
		}

		hbeRoom.Rate.SurchargeTotal = float32(value)
	}

	value, err = strconv.ParseFloat(rateInfo.ChargeableRateInfo.CommissionableTotal, 32)

	if err != nil {
		panic(err)
	}

	hbeRoom.Rate.CommissionableTotal = float32(value)

	value, err = strconv.ParseFloat(rateInfo.ChargeableRateInfo.Total, 32)

	if err != nil {
		panic(fmt.Sprintf("Total %s %v", rateInfo.ChargeableRateInfo.Total, err))
	}

	hbeRoom.Rate.Total = float32(value)

	value, err = strconv.ParseFloat(rateInfo.ChargeableRateInfo.GrossProfitOnline, 32)

	if err != nil {
		panic(fmt.Sprintf("Total %s %v", rateInfo.ChargeableRateInfo.GrossProfitOnline, err))
	}

	hbeRoom.Rate.GrossProfitOnline = float32(value)

}

func mapping_searchresponse_to_hbe(searchResponse *SearchResponse,
	hotelSearchRequest *models.HotelSearchRequest,
	hotelSearchResponse *models.HotelSearchResponse,
) {

	if searchResponse.HotelList != nil {

		for _, hotel := range searchResponse.HotelList.HotelSummary {

			hbeHotel := &models.Hotel{}

			mapping_hotel_to_hbe(hotelSearchRequest, hotel, hbeHotel, hotelSearchRequest.GetLos())

			hotelSearchResponse.Hotels = append(hotelSearchResponse.Hotels, hbeHotel)
		}
	}
}

func mapping_hotel_to_hbe(
	hotelSearchRequest *models.HotelSearchRequest,
	hotel *HotelSummaryItem,
	hbeHotel *models.Hotel,
	los int,
) {

	hbeHotel.HotelId = strconv.FormatInt(hotel.HotelId, 10)

	hbeHotel.TripAdvisorRating = hotel.TripAdvisorRating
	hbeHotel.TripAdvisorRatingUrl = hotel.TripAdvisorRatingUrl
	hbeHotel.TripAdvisorReviewCount = hotel.TripAdvisorReviewCount

	if hotel.RoomRateDetailsList != nil && hotel.RoomRateDetailsList.RoomRateDetails != nil {

		hbeHotel.CheapestRoom = &models.RoomType{}

		hbeHotel.CheapestRoom.Taxes = []*models.Tax{}
		hbeHotel.CheapestRoom.Surcharges = []*models.Surcharge{}

		hbeHotel.CheapestRoom.ShortRef = strconv.FormatInt(hotel.RoomRateDetailsList.RoomRateDetails.RoomTypeCode, 10)
		hbeHotel.CheapestRoom.Ref = strconv.FormatInt(hotel.RoomRateDetailsList.RoomRateDetails.RateCode, 10)

		if strings.ToUpper(hotel.RoomRateDetailsList.RoomRateDetails.RateInfos.RateInfo[0].RateType) == strings.ToUpper(RateType_MerchantPackage) {
			hbeHotel.CheapestRoom.IsPackage = 1
		} else {
			hbeHotel.CheapestRoom.IsPackage = 0
		}

		/* EAN dev enviroment does not resurn package rate
		if hotelSearchRequest.ProviderId == EanPackageProviderId {
			hbeHotel.CheapestRoom.IsPackage = 1
		} else {
			hbeHotel.CheapestRoom.IsPackage = 0
		}
		*/

		var err error
		var value float64

		hbeHotel.CheapestRoom.Rate = &models.Rate{}
		value, err = strconv.ParseFloat(hotel.RoomRateDetailsList.RoomRateDetails.
			RateInfos.RateInfo[0].ChargeableRateInfo.AverageRate, 32)

		if err != nil {
			panic(err)
		}

		hbeHotel.CheapestRoom.Rate.PerNight = float32(value)

		value, err =
			strconv.ParseFloat(hotel.RoomRateDetailsList.RoomRateDetails.
				RateInfos.RateInfo[0].ChargeableRateInfo.AverageBaseRate, 32)

		if err != nil {
			panic(err)
		}

		hbeHotel.CheapestRoom.Rate.PerNightBase = float32(value)

		value, err = strconv.ParseFloat(hotel.RoomRateDetailsList.RoomRateDetails.
			RateInfos.RateInfo[0].ChargeableRateInfo.NightlyRateTotal, 32)

		if err != nil {
			panic(err)
		}

		hbeHotel.CheapestRoom.Rate.NightlyRateTotal = float32(value)

		if hotel.RoomRateDetailsList.RoomRateDetails.
			RateInfos.RateInfo[0].ChargeableRateInfo.SurchargeTotal == "" {

			hbeHotel.CheapestRoom.Rate.SurchargeTotal = 0

		} else {

			value, err = strconv.ParseFloat(hotel.RoomRateDetailsList.RoomRateDetails.
				RateInfos.RateInfo[0].ChargeableRateInfo.SurchargeTotal, 32)

			if err != nil {
				panic(fmt.Sprintf("SurchargeTotal %s %v", hotel.RoomRateDetailsList.RoomRateDetails.
					RateInfos.RateInfo[0].ChargeableRateInfo.SurchargeTotal, err))
			}

			hbeHotel.CheapestRoom.Rate.SurchargeTotal = float32(value)
		}

		value, err = strconv.ParseFloat(hotel.RoomRateDetailsList.RoomRateDetails.
			RateInfos.RateInfo[0].ChargeableRateInfo.CommissionableTotal, 32)

		if err != nil {
			panic(err)
		}

		hbeHotel.CheapestRoom.Rate.CommissionableTotal = float32(value)

		value, err = strconv.ParseFloat(hotel.RoomRateDetailsList.RoomRateDetails.
			RateInfos.RateInfo[0].ChargeableRateInfo.Total, 32)

		if err != nil {
			panic(fmt.Sprintf("Total %s %v", hotel.RoomRateDetailsList.RoomRateDetails.
				RateInfos.RateInfo[0].ChargeableRateInfo.Total, err))
		}

		hbeHotel.CheapestRoom.Rate.Total = float32(value)

		value, err = strconv.ParseFloat(hotel.RoomRateDetailsList.RoomRateDetails.
			RateInfos.RateInfo[0].ChargeableRateInfo.GrossProfitOnline, 32)

		if err != nil {
			panic(fmt.Sprintf("Total %s %v", hotel.RoomRateDetailsList.RoomRateDetails.
				RateInfos.RateInfo[0].ChargeableRateInfo.GrossProfitOnline, err))
		}

		hbeHotel.CheapestRoom.Rate.GrossProfitOnline = float32(value)

	}
}
