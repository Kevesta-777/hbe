package rapid

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"roomres/constants"
	"roomres/hbemodels/models"
	rapidmodels "roomres/hbemodels/providers/rapid"
	"roomres/model/hotelprovidercontent"
	"roomres/providers/ean"
	"roomres/repository"
	"roomres/utils"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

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

func GetBoardType(roomRate *Rate) string {

	if roomRate.ValueAdds != nil {

		valueAdds := []*ValueAdd{}

		for _, item := range roomRate.ValueAdds {
			valueAdds = append(valueAdds, item)
		}

		// sort items by id so lower ids would take a priority
		sort.Slice(valueAdds, func(i, j int) bool {

			itemI := valueAdds[i]
			itemJ := valueAdds[j]

			return itemI.Id < itemJ.Id
		})

		for _, valueAdd := range valueAdds {

			if _, ok := mealValueAddCodes[valueAdd.Id]; ok {

				if valueAdd.Description == "" {
					return "Free Breakfast"
				}

				return valueAdd.Description
			}

			if strings.Contains(strings.ToLower(valueAdd.Description), "inclusive") {
				return valueAdd.Description
			}
		}
	}

	return "Room Only"
}

func mapping_hbe_to_searchrequest(hotelSearchRequest *models.HotelSearchRequest, searchRequest *SearchRequest, setting *rapidmodels.RapidSettings) {

	searchRequest.CheckIn = hotelSearchRequest.CheckIn
	searchRequest.CheckOut = hotelSearchRequest.CheckOut
	searchRequest.PropertyIds = hotelSearchRequest.HotelIds
	for idx, id := range searchRequest.PropertyIds {
		searchRequest.PropertyIds[idx] = GetRawHotelId(id)
	}
	searchRequest.RatePlanCount = len(hotelSearchRequest.RequestedRooms)
	occupancyStr := MakeOccupancyString(hotelSearchRequest)
	searchRequest.Occupancy = occupancyStr
	searchRequest.RoomId = ""
	searchRequest.Currency = setting.Currency
	searchRequest.CountryCode = setting.CountryCode
	if (hotelSearchRequest.SpecificRoomRefs != nil) && len(hotelSearchRequest.SpecificRoomRefs) != 0 {
		searchRequest.RoomId = hotelSearchRequest.SpecificRoomRefs[0]
	}

}

func mapping_hbe_to_pricecheckrequest2(bookingHotel *models.BookingHotel, priceCheckRequest *PriceCheckRequest) {

	type RefStruct struct {
		RoomId string
		Token  string
		RateId string
	}
	var ref RefStruct
	temp := bookingHotel.Rooms[0].Ref
	json.Unmarshal([]byte(temp), &ref)
	priceCheckRequest.PropertyId = bookingHotel.HotelId
	priceCheckRequest.RoomId = ref.RoomId
	priceCheckRequest.RateId = ref.RateId
	priceCheckRequest.Token = ref.Token
}

func mapping_hbe_to_pricecheckrequest(bookingRequest *models.BookingRequest, priceCheckRequest *PriceCheckRequest) {

	roomRef := RoomRef{}
	error := json.Unmarshal([]byte(bookingRequest.Hotel.Rooms[0].Ref), &roomRef)
	if error != nil {
		//fmt.Printf("result for prebook=%s", roomRef.RoomId)
	}

	priceCheckRequest.PropertyId = strings.Split(bookingRequest.Hotel.HotelId, "_")[1]
	priceCheckRequest.RoomId = roomRef.RoomId
	priceCheckRequest.RateId = roomRef.RateId
	// will get token from request/bedType/id
	priceCheckRequest.Token = strings.Split(bookingRequest.Hotel.Rooms[0].BedTypeId, "_____")[0]
}

func (m *RapidClient) mapping_searchresponse_to_hbe(
	hotels []*Hotel,
	hbeHotelSearchRequest *models.HotelSearchRequest,
	hbeHotelSearchResponse *models.HotelSearchResponse,
	repositoryFactory *repository.RepositoryFactory,
) {

	los := hbeHotelSearchRequest.GetLos()

	for _, hotelItem := range hotels {

		if hbeHotelSearchRequest.ProviderId == HotelCollectProviderId && hotelItem.DepositRequired() {
			continue
		}

		hbeHotel := &models.Hotel{}
		m.mapping_hotel_to_hbe(
			hbeHotelSearchRequest,
			hotelItem,
			hbeHotel,
			los,
			repositoryFactory,
		)
		if hbeHotel.CheapestRoom != nil {
			hbeHotelSearchResponse.Hotels = append(hbeHotelSearchResponse.Hotels, hbeHotel)
		}
	}
}

func GenerateNotes(notes []*PreBookNote) string {

	var buf bytes.Buffer

	for _, note := range notes {

		if note.StartDate != "" {
			buf.WriteString(fmt.Sprintf("from %s", utils.GetCanonicDate(note.StartDate).Format(utils.LayoutDD_Month_YYYY)))
		}

		if note.EndDate != "" {
			buf.WriteString(fmt.Sprintf(" till %s:", utils.GetCanonicDate(note.EndDate).Format(utils.LayoutDD_Month_YYYY)))
		}

		buf.WriteString(fmt.Sprintf(" %s <br />", note.Text))
	}

	return buf.String()
}

func GetCurrencyPrice(currencyCode string, prices []*Price) *Price {

	for i := range prices {

		price := prices[i]

		if utils.StringsEqualIgnoreCase(currencyCode, price.Currency) {
			return price
		}
	}

	return nil
}

type Currency struct {
	Id   string `json:"Id"`
	Name string `json:"Name"`
	ISO  string `json:"ISO"`
}

type BookResponse struct {
	XMLName        xml.Name        `xml:"bookResult"`
	BookingRequest *BookingRequest `xml:"booking"`
	RequestString  string          `xml:"-"`
	ResponseString string          `xml:"-"`
}

func (m *RapidClient) mapping_hotel_to_hbe(
	hbeHotelSearchRequest *models.HotelSearchRequest,
	hotelItem *Hotel,
	hbeHotel *models.Hotel,
	los int,
	repositoryFactory *repository.RepositoryFactory,
) {

	/*
		if hbeHotelSearchRequest.Details && len(hbeHotelSearchRequest.SpecificRoomRefs) > 0 {

			requestData , requestErr :=json.Marshal(hbeHotelSearchRequest)
			responseData , responseErr :=json.Marshal(hotelItem)

			fmt.Println(string(requestData), requestErr)
			fmt.Println(string(responseData) , responseErr)
		}
	*/

	hbeRoomTypes := []*models.RoomType{}
	hbeHotel.HotelId = "rap_" + hotelItem.PropertyId
	hbeHotel.CheckInInstructions = hotelItem.CheckInInstructions
	hbeHotel.SpecialCheckInInstructions = hotelItem.SpecialInstructions
	indexStr := ""
	maxCapacityRoom := models.FindMaxCapacityRoomRequest(hbeHotelSearchRequest.RequestedRooms)
	adults := maxCapacityRoom.Adults
	adultsString := fmt.Sprintf("%d", adults)
	var ageList []string
	for _, ageObj := range maxCapacityRoom.ChildAges {
		ageList = append(ageList, fmt.Sprintf("%d", ageObj.Age))
		// fmt.Printf("split ever:%s", fmt.Sprintf("%d", ageObj.Age))
	}
	if len(ageList) > 0 {
		childString := strings.Join(ageList, ",")
		indexStr = adultsString + "-" + childString
	} else {
		indexStr = adultsString
	}

	numberOfRooms := len(hbeHotelSearchRequest.RequestedRooms)

	for _, Room := range hotelItem.Rooms {

		//str, _ := json.Marshal(Room)

		roomRef := RoomRef{}
		for _, selectedRate := range Room.Rates {
			if len(hbeHotelSearchRequest.SpecificRoomRefs) > 0 {
				ref := RoomRef{}
				err := json.Unmarshal([]byte(hbeHotelSearchRequest.SpecificRoomRefs[0]), &ref)

				if !(err == nil && Room.Id == ref.RoomId && selectedRate.Id == ref.RateId) {
					continue
				}
			}

			hbeRoomType := &models.RoomType{}
			hbeRoomType.Description = Room.RoomName

			if len(Room.Rates) > 0 && (selectedRate.OccupancyPricing != nil && selectedRate.OccupancyPricing[indexStr].Totals.Inclusive != nil) {
				occupancyRate := selectedRate.OccupancyPricing[indexStr]
				roomTotals := occupancyRate.Totals
				roomRef.RoomId = Room.Id
				roomRef.RateId = selectedRate.Id

				roomRef.RoomName = "" //Room.RoomName
				roomRef.TotalPrice = roomTotals.Inclusive.RequestCurrency.Value
				str, _ := json.Marshal(roomRef)
				hbeRoomType.Ref = fmt.Sprintf("%s", str)
				// fmt.Printf("\nnext merget = roomRef.RateId===%s\n", hbeRoomType.Ref)
				hbeRoomType.ShortRef = Room.Id
				hbeRoomType.OriginalRoomCode = Room.Id
				hbeRoomType.Rate = &models.Rate{}

				if value, err := strconv.ParseFloat(roomTotals.Inclusive.RequestCurrency.Value, 64); err == nil {
					hbeRoomType.Rate.Total = float32(value) * m.GetExchangeRateTo()
				}
				if value, err := strconv.ParseFloat(roomTotals.Inclusive.BillableCurrency.Value, 64); err == nil {
					hbeRoomType.Rate.BillableTotal = float32(value) * float32(numberOfRooms) * m.GetExchangeRateTo()
					hbeHotel.BillableCurrency = roomTotals.Inclusive.BillableCurrency.Currency
				}

				if value, err := strconv.ParseFloat(roomTotals.Exclusive.RequestCurrency.Value, 64); err == nil {
					hbeRoomType.Rate.NightlyRateTotal = float32(value) * m.GetExchangeRateTo()
				}

				hbeRoomType.Rate.SurchargeTotal = (hbeRoomType.Rate.Total - hbeRoomType.Rate.NightlyRateTotal) * float32(numberOfRooms)

				hotelCountryCode := "AU"

				if hbeHotelSearchRequest.Details {

					hotelMappingRepository := repositoryFactory.CreateHotelMappingRepository()
					mappings := hotelMappingRepository.ListHotelMappingByProviderAndSupplier(RapidOtaProviderId, []string{hbeHotel.HotelId})

					if len(mappings) > 0 {

						eanMappings := hotelMappingRepository.ListHotelMappingByProviderAndHotelId(ean.EanProviderId, []int64{mappings[0].SystemHotelId})

						if hotelId, err := strconv.Atoi(eanMappings[0].SupplierId); err == nil {
							hotelRepository := repositoryFactory.CreateHotelRepository()
							hotel := hotelRepository.Get(hotelId)

							hotelCountryCode = hotel.Country
						}
					}

					//set roominfo
					promotions := []*models.Promotion{}
					// if selectedRate.Promotions != nil && selectedRate.Promotions.ValueAdds != nil {
					// 	for _, valueAdd := range selectedRate.Promotions.ValueAdds {
					// 		promotions = append(promotions, &models.Promotion{
					// 			Code:   valueAdd.Id,
					// 			Name:   valueAdd.Category,
					// 			Remark: valueAdd.Description,
					// 		})
					// 	}
					// }
					inclusions := []*models.Inclusion{}
					if selectedRate.ValueAdds != nil {

						for _, valueAdd := range selectedRate.ValueAdds {
							inclusions = append(inclusions, &models.Inclusion{
								Name: valueAdd.Description,
							})
						}
					}

					//set beds
					beds := []*models.Bed{}
					if selectedRate.BedGroups != nil {
						for _, bedGroup := range selectedRate.BedGroups {
							beds = append(beds, &models.Bed{
								Description: bedGroup.Description,
							})
						}
					}
					hbeRoomType.RoomInfo = &models.RoomInfo{
						Promotions: promotions,
						Inclusions: inclusions,
						Beds:       beds,
					}
				}

				m.ApplyTaxAndServiceFees(hbeRoomType, &occupancyRate, hotelCountryCode, numberOfRooms)

				hbeRoomType.Rate.Total = hbeRoomType.Rate.NightlyRateTotal

				hbeRoomType.Rate.NightlyRateTotal = hbeRoomType.Rate.NightlyRateTotal * float32(numberOfRooms)

				hbeRoomType.Rate.PerNight = hbeRoomType.Rate.Total / float32(los)
				hbeRoomType.Rate.PerNightBase = hbeRoomType.Rate.NightlyRateTotal / float32(los)
				hbeRoomType.RemainingRooms = selectedRate.AvailableRooms
				hbeRoomType.PaymentOptionLink = selectedRate.RateLinks.PaymentOptions.Href
				if selectedRate.RateLinks.DepositPolicies != nil && selectedRate.RateLinks.DepositPolicies.Href != "" {
					hbeRoomType.DepositPoliciesLink = selectedRate.RateLinks.DepositPolicies.Href
				}
				// hbeRoomType.Surcharges

				m.ApplyFees(hbeRoomType, occupancyRate.Fees, numberOfRooms)
				m.ApplyGrossProfit(hbeRoomType, occupancyRate.Totals, numberOfRooms)
			}

			durationDays := hbeHotelSearchRequest.GetLos()
			nonRefundable := true
			//if hbeHotelSearchRequest.Details
			{
				//nonRefundable, hbeRoomType.CancellationPolicy, hbeRoomType.FreeCancellationPolicy, hbeRoomType.CancellationDeadline = m.GenerateCancellationPolicyShort(*selectedRate, durationDays, indexStr, numberOfRooms)
				nonRefundable, hbeRoomType.CancellationPolicy, hbeRoomType.FreeCancellationPolicy, hbeRoomType.CancellationDeadline =
					m.GenerateCancellationPolicyShortExtended(
						*selectedRate,
						hbeHotelSearchRequest.CheckIn,
						durationDays,
						indexStr,
						numberOfRooms)

				hbeRoomType.Breakfast = selectedRate.IncludesBreakfast()
				hbeRoomType.BoardTypeText = GetBoardType(selectedRate)
			}
			hbeRoomType.NonRefundable = nonRefundable
			if nonRefundable {
				hbeRoomType.CancellationPolicy = "Non-Refundable Cancellation Policy"
			}
			//hbeRoomType.Rate.CurrecyCode = selectedRate.OccupancyPricing[indexStr].Nights[0][1].Currency
			hbeRoomType.Rate.CurrecyCode = selectedRate.OccupancyPricing[indexStr].Nights[0][0].Currency
			bedGroups := selectedRate.BedGroups
			for key, value := range bedGroups {
				href := value.BedgroupLinks.PriceCheck.HRef
				token := strings.Split(href, "?token=")[1]
				bedType := models.BedType{}
				bedType.Id = token + "_____" + key
				bedType.Description = value.Description
				hbeRoomType.BedTypes = append(hbeRoomType.BedTypes, &bedType)
			}

			if len(hbeHotelSearchRequest.RequestedRooms) > 0 && hbeHotelSearchRequest.RequestedRooms[0].RequestedBedTypeId != "" {

				requestedKey := strings.Split(hbeHotelSearchRequest.RequestedRooms[0].RequestedBedTypeId, "_____")[1]

				for key, value := range bedGroups {

					if key == requestedKey {

						hbeRoomType.SelectedBedType = value.Description
						break
					}
				}
			}

			hbeRoomTypes = append(hbeRoomTypes, hbeRoomType)
		}
	}

	if hbeHotelSearchRequest.Details {

		var wg sync.WaitGroup
		wg.Add(2)

		go func() {

			var hotelprovidercontentPolicy *hotelprovidercontent.Policy

			hotelprovidercontentPolicy = m.HotelProviderContentAction.GetPolicies(constants.RapidOta, fmt.Sprintf("rap_%s", hotelItem.PropertyId))

			if hotelprovidercontentPolicy != nil {
				hbeHotel.CheckInInstructions = hotelprovidercontentPolicy.CheckInInstructions
				hbeHotel.SpecialCheckInInstructions = hotelprovidercontentPolicy.SpecialCheckInInstructions
				hbeHotel.PoliciesText = hotelprovidercontentPolicy.Policies
				hbeHotel.FeesText = hotelprovidercontentPolicy.Fees
			}

			// var rapidHotelSpecific = repositoryFactory.CreateRapidHotelSpecificRepository().Get(utils.ConvertStringToInt64(hotelItem.PropertyId))
			// if rapidHotelSpecific != nil {
			// 	hbeHotel.CheckInInstructions = rapidHotelSpecific.CheckInInstructions
			// 	hbeHotel.SpecialCheckInInstructions = rapidHotelSpecific.SpecialCheckInInstructions
			// 	// hbeHotel.Notes = rapidHotelSpecific.Notes
			// 	hbeHotel.PoliciesText = rapidHotelSpecific.PoliciesText
			// 	hbeHotel.FeesText = rapidHotelSpecific.FeesText

			// 	hbeHotel.TripAdvisorRating = float32(rapidHotelSpecific.Rating)
			// 	hbeHotel.TripAdvisorRatingUrl = rapidHotelSpecific.RatingImageUrl
			// 	hbeHotel.TripAdvisorReviewCount = rapidHotelSpecific.Counting
			// }

			wg.Done()
		}()

		go func() {

			var providerHotelContent = repositoryFactory.
				CreateHotelProviderContentRepository().
				GetByProviderHotelRefItemEnum(
					models.RapidOTA,
					fmt.Sprintf("rap_%s", hotelItem.PropertyId),
					repository.ContentItemEnum_Description)

			if providerHotelContent != nil {

				var descriptions = hotelprovidercontent.NewDescriptions(providerHotelContent)

				if descriptions != nil {

					var renovationDescription = descriptions.GetByTypeName("renovations")

					if renovationDescription != nil {
						hbeHotel.RenovationsText = renovationDescription.Body
					}
				}
			}

			wg.Done()
		}()

		wg.Wait()
	}
	// for _, testType := range hbeRoomTypes {
	// 	fmt.Printf("\nfull testtype watch=%s\n", testType.Ref)
	// }

	if hbeHotelSearchRequest.Details && len(hbeRoomTypes) > 1 {
		hbeRoomTypes = models.CompressRoomTypesListForHotelPage(hbeRoomTypes)
	}

	if len(hbeHotelSearchRequest.SpecificRoomRefs) > 0 && m.Settings.ProviderId == 23 {
		//fetch payment options
		//hbeRoomType.PaymentOptionLink = selectedRate.RateLinks.PaymentOptions.Href
		for _, roomType := range hbeRoomTypes {
			if hbeHotel.PaymentOptions == nil || len(hbeHotel.PaymentOptions) == 0 {
				paymentOptionsRes := m.GetPaymentOptions(roomType.PaymentOptionLink)
				if paymentOptionsRes != nil && paymentOptionsRes.CreditCard != nil {
					paymentOptions := []*repository.CardOption{}
					for _, option := range paymentOptionsRes.CreditCard.CardOptions {
						paymentOptions = append(paymentOptions, &repository.CardOption{
							Name:              option.Name,
							CardType:          option.CardType,
							ProcessingCountry: option.ProcessingCountry,
						})
					}

					hbeHotel.PaymentOptions = paymentOptions
				}
			}

			roomType.DepositPolicies = []*repository.DepositPolicy{}

			if roomType.DepositPoliciesLink != "" {
				depositPolicies := m.GetDepositPolicies(roomType.DepositPoliciesLink)
				if len(depositPolicies) > 0 {
					for _, option := range depositPolicies {
						roomType.DepositPolicies = append(roomType.DepositPolicies, &repository.DepositPolicy{
							Amount: utils.ConvertStringToFloat32(option.Amount) * float32(numberOfRooms),
							Due:    option.Due,
						})
					}
				}
			}

			if len(roomType.DepositPolicies) == 0 {
				roomType.DepositPolicies = append(roomType.DepositPolicies, &repository.DepositPolicy{
					Amount: 0.0,
					Due:    "",
				})
			}
		}
	}

	From(hbeRoomTypes).OrderBy(func(roomType interface{}) interface{} {
		return roomType.(*models.RoomType).Rate.PerNight
	}).ToSlice(&hbeHotel.RoomTypes)

	if len(hbeHotel.RoomTypes) > 0 {
		hbeHotel.CheapestRoom = hbeHotel.RoomTypes[0]
	}
}

func (m *RapidClient) SaveRoomType(hbeRoomType *models.RoomType) int64 {

	var hashId int64

	if data, err := json.Marshal(hbeRoomType); err == nil {

		externalHashTableRepository := m.HotelProviderSettings.RepositoryFactory.CreateExternalHashTableRepository()

		externalHashTable := &repository.ExternalHashTable{}
		externalHashTable.CreatedDate = time.Now()
		externalHashTable.HashValue = string(data)

		externalHashTableRepository.Save(externalHashTable)

		hashId = externalHashTable.HashId
	}

	return hashId
}

func (m *RapidClient) GetRoomType(hashId int64) *models.RoomType {

	externalHashTableRepository := m.HotelProviderSettings.RepositoryFactory.CreateExternalHashTableRepository()

	externalHashTable := externalHashTableRepository.Get(hashId)

	if externalHashTable != nil {

		var hbeRoomType models.RoomType

		err := json.Unmarshal([]byte(externalHashTable.HashValue), &hbeRoomType)

		if err == nil {

			return &hbeRoomType
		}
	}

	return nil
}

func makePreBookingRequestBySearchRequest(hbeSearchRequest *models.HotelSearchRequest, preBookingRequest *PreBookingRequest) {

}

func OrderChildAges(ages []*models.ChildAge) []*models.ChildAge {

	From(ages).Sort(func(i, j interface{}) bool {

		ageA := i.(*models.ChildAge)
		ageB := j.(*models.ChildAge)

		if ageA.Age < ageB.Age {
			return true
		}

		return false
	}).ToSlice(&ages)

	return ages
}

func OrderGuests(guests []*models.Guest) []*models.Guest {

	From(guests).Sort(func(i, j interface{}) bool {

		guestA := i.(*models.Guest)
		guestB := j.(*models.Guest)

		if !guestA.IsAdult && guestB.IsAdult {
			return true
		} else if guestA.IsAdult && !guestB.IsAdult {
			return false
		} else if guestA.IsAdult && guestB.IsAdult {
			//return true
			return guestA.OriginalOrderIndex < guestB.OriginalOrderIndex
		}

		if guestA.Age < guestB.Age {
			return true
		}

		return false
	}).ToSlice(&guests)

	return guests
}

func makePreBookingRequest(hbeBookingRequest *models.BookingRequest, preBookingRequest *PreBookingRequest) {

}

func PrepareArgument(value string) string {
	return utils.UrlEncode(strings.Trim(value, " "))
}

func makeBookingRequest(hbeBookingRequest *models.BookingRequest) *BookingRequest {

	return nil
}

func mapping_bookresponse_to_hbe(
	bookingResponse *BookingResponse,
	hbeBookingRequest *models.BookingRequest,
	hbebookingResponse *models.BookingResponse) {

	if bookingResponse.ItineraryId != "" {
		hbebookingResponse.BookingStatus = models.BookingStatusConfirmedEnum
		bookingRef := BookingRef{}
		if bookingResponse.Links != nil {
			if bookingResponse.Links.CancelLinks != nil {
				bookingRef.CancelUrl = bookingResponse.Links.CancelLinks.HRef
			}
			if bookingResponse.Links.RetrieveLinks != nil {
				bookingRef.CancelUrl = bookingResponse.Links.RetrieveLinks.HRef
			}
			if bookingResponse.Links.ResumeLinks != nil {
				bookingRef.CancelUrl = bookingResponse.Links.ResumeLinks.HRef
			}

		}
		bookingRef.RetrieveUrl = bookingResponse.Links.RetrieveLinks.HRef
		bookingRef.AffiliateRef = hbeBookingRequest.InternalRef
		bookingRef.ItineraryId = bookingResponse.ItineraryId
		//str, _ := json.Marshal(bookingRef)
		hbebookingResponse.Booking = &models.Booking{
			Ref:         bookingResponse.ItineraryId,
			ItineraryId: bookingResponse.ItineraryId,
		}
	}

}

func mapping_cancelresponse_to_hbe(
	cancelResult *BookingCancelResponse,
	hbeBookingCancelRequest *models.BookingCancelRequest,
	bookingCancelResponse *models.BookingCancelResponse) {

}

func SplitBatchSearchRequests(searchRequest *SearchRequest, maxBatchSize int) []*SearchRequest {

	batches := []*SearchRequest{}

	batches = append(batches, SplitBatchSearchRequest(searchRequest, maxBatchSize)...)

	return batches
}

func SplitBatchSearchRequest(searchRequest *SearchRequest, maxBatchSize int) []*SearchRequest {

	batches := []*SearchRequest{}

	var counter int = 0
	for counter < len(searchRequest.PropertyIds) {

		batch := searchRequest.Clone()

		var batchSize int = maxBatchSize
		if counter+batchSize > len(searchRequest.PropertyIds) {

			batchSize = len(searchRequest.PropertyIds) - counter
		}

		batch.PropertyIds = searchRequest.PropertyIds[counter : counter+batchSize]

		batches = append(batches, batch)

		counter += batchSize
	}

	return batches
}

func mapping_bookingreport_to_hbe(response *BookingInformationResponse, request *models.BookingReportRequest, bookingReportResponse *models.BookingReportResponse) {

}
