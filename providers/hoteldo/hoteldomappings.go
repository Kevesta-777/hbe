package hoteldo

import (
	"bytes"
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"strings"
	"time"

	"roomres/repository"

	. "github.com/ahmetb/go-linq"
)

func checkValidation(hotelSearchRequest *models.HotelSearchRequest) bool {
	//maximum 5 rooms
	if len(hotelSearchRequest.RequestedRooms) > 5 {
		return false
	}

	//maximum 9 adults per room
	//maximum 3 children per room
	for _, room := range hotelSearchRequest.RequestedRooms {
		if room.Adults > 9 {
			return false
		}
		if room.Children > 3 {
			return false
		}
	}

	return true
}

func mapping_hbe_to_searchrequest(hotelSearchRequest *models.HotelSearchRequest, searchRequest *SearchRequest, hotelIdTransformer *HotelIdTransformer) {

	//	searchRequest.SearchDetails = &SearchDetails{}
	searchRequest.SearchDetails.StartDate = hotelSearchRequest.CheckIn
	searchRequest.SearchDetails.EndDate = hotelSearchRequest.CheckOut
	searchRequest.SearchDetails.MealPlan = ""
	searchRequest.SearchDetails.NumberOfRooms = len(hotelSearchRequest.RequestedRooms)
	searchRequest.SearchDetails.DestinationCode = 2
	searchRequest.SearchDetails.LanguageId = "ING"
	searchRequest.SearchDetails.Order = hotelSearchRequest.SortType

	maxCapacityRoom := models.FindMaxCapacityRoomRequest(hotelSearchRequest.RequestedRooms)

	searchRequest.SearchDetails.Details = hotelSearchRequest.Details

	for _, hotelId := range hotelSearchRequest.HotelIds {
		searchRequest.SearchDetails.HotelIds = append(searchRequest.SearchDetails.HotelIds, GetRawHotelId(hotelId))
	}

	for _, specificRoomRef := range hotelSearchRequest.SpecificRoomRefs {
		searchRequest.SearchDetails.SpecificRoomRefs = append(searchRequest.SearchDetails.SpecificRoomRefs, specificRoomRef)
	}

	for _, hbeRequestedRoom := range hotelSearchRequest.RequestedRooms {

		roomRequest := &RoomRequest{}

		mapping_hbe_roomrequest(hbeRequestedRoom, roomRequest, maxCapacityRoom)

		searchRequest.SearchDetails.RequestedRooms = append(searchRequest.SearchDetails.RequestedRooms, roomRequest)
	}
}

func mapping_hbe_roomrequest(hbeRequestedRoom *models.RoomRequest, roomRequest *RoomRequest, maxRoomRequest *models.RoomRequest) {

	roomRequest.Adults = maxRoomRequest.Adults
	roomRequest.Children = maxRoomRequest.Children

	if len(hbeRequestedRoom.ChildAges) > maxRoomRequest.Children {
		roomRequest.Children = len(hbeRequestedRoom.ChildAges)
	}

	for _, childAge := range hbeRequestedRoom.ChildAges {
		roomRequest.ChildAges = append(roomRequest.ChildAges, &ChildAge{Age: childAge.Age})
	}
}

func mapping_searchresponse_to_hbe(
	commissionProvider models.ICommissionProvider,
	repositoryFactory *repository.RepositoryFactory,
	searchResponse *SearchResponse,
	hbeHotelSearchRequest *models.HotelSearchRequest,
	hbeHotelSearchResponse *models.HotelSearchResponse,
	hotelIdTransformer *HotelIdTransformer,
	hotels []*HotelInformation) {

	los := hbeHotelSearchRequest.GetLos()

	for _, hotelItem := range searchResponse.Hotels {

		hbeHotel := &models.Hotel{}

		var hotelDetails []*HotelInformation

		From(hotels).WhereT(func(hotel *HotelInformation) bool {
			return hotel != nil && hotel.HotelDetail != nil && hotel.HotelDetail.Id == hotelItem.Id
		}).ToSlice(&hotelDetails)

		mapping_hotel_to_hbe(
			commissionProvider,
			hbeHotelSearchRequest,
			hotelItem,
			hbeHotel,
			los,
			hotelDetails,
		)

		if hbeHotel.CheapestRoom != nil {
			hbeHotelSearchResponse.Hotels = append(hbeHotelSearchResponse.Hotels, hbeHotel)
		}
	}
}

func mapping_hotel_to_hbe(
	commissionProvider models.ICommissionProvider,
	hbeHotelSearchRequest *models.HotelSearchRequest,
	hotelItem *Hotel,
	hbeHotel *models.Hotel,
	los int,
	hotelDetails []*HotelInformation,
) {

	hbeHotel.HotelId = fmt.Sprintf("hdo_%d", hotelItem.Id) // hotelIdTransformer.GenerateJacHotelId(propertyResult.PropertyReferenceId)
	hbeHotel.CustomTag = hotelItem.CategoryId              // propertyResult.PropertyId
	hbeHotel.Notes = hotelItem.Description

	hbeRoomTypes := []*models.RoomType{}

	var additionalNote bytes.Buffer
	if hbeHotelSearchRequest.Details && hbeHotelSearchRequest.SpecificRoomRefs != nil && len(hbeHotelSearchRequest.SpecificRoomRefs) > 0 {
		if len(hotelDetails) > 0 && hotelDetails[0].HotelDetail != nil {
			additionalNote.WriteString("\n\n<br/><br/>")
			if len(hotelDetails[0].HotelDetail.Facilities) > 0 {
				additionalNote.WriteString("<b>Facilities</b>")
				additionalNote.WriteString("<ul>")
				for _, facility := range hotelDetails[0].HotelDetail.Facilities {
					additionalNote.WriteString(fmt.Sprintf("<li>%s", facility.Name))
					if facility.ExtraCharge {
						additionalNote.WriteString(" - Extra Charge</li>")
					}
				}
				additionalNote.WriteString("</ul>")
			}
			if len(hotelDetails[0].HotelDetail.Services) > 0 {
				additionalNote.WriteString("<b>Services</b>")
				additionalNote.WriteString("<ul>")
				for _, service := range hotelDetails[0].HotelDetail.Services {
					additionalNote.WriteString(fmt.Sprintf("<li>%s", service.Name))
					if service.ExtraCharge {
						additionalNote.WriteString(" - Extra Charge</li>")
					}
				}
				additionalNote.WriteString("</ul>\n")
			}
		}
	}

	for _, Room := range hotelItem.Rooms {

		hbeRoomType := &models.RoomType{}
		hbeRoomType.Description = Room.Name

		for _, MP := range Room.MealPlans {
			var Total float32 = MP.Total
			// for _, NightlyRate := range MP.NightsDetail {
			// 	Total += NightlyRate.Total
			// }
			hbeRoomType.Rate = &models.Rate{}
			hbeRoomType.Rate.PerNight = Total / float32(los)
			hbeRoomType.Rate.PerNightBase = Total / float32(los)
			hbeRoomType.Rate.CurrecyCode = MP.Currency
			hbeRoomType.Rate.NightlyRateTotal = Total
			hbeRoomType.Rate.Total = Total

			roomRef := RoomRef{
				Amount:     Total,
				Status:     MP.RateDetails[0].Available.Status,
				RateKey:    MP.RateDetails[0].RateKey,
				PaxCount:   MP.RateDetails[0].PaxCount,
				RoomsCount: MP.RateDetails[0].RoomsCount,
			}

			//additionals
			roomRef.MarketId = MP.MarketId
			roomRef.Contract = MP.Contract
			roomRef.Currency = MP.Currency
			roomRef.Mealplan = MP.Id
			roomRef.RoomType = Room.Id

			//check special refs
			if hbeHotelSearchRequest.Details && hbeHotelSearchRequest.SpecificRoomRefs != nil && len(hbeHotelSearchRequest.SpecificRoomRefs) > 0 {
				var isMatched = false
				for _, roomRefStr := range hbeHotelSearchRequest.SpecificRoomRefs {
					var specialRoomRef RoomRef
					e := json.Unmarshal([]byte(roomRefStr), &specialRoomRef)
					if e == nil {
						if specialRoomRef.RoomType != "" && specialRoomRef.RoomType != roomRef.RoomType {
							continue
						}
						if specialRoomRef.MarketId != "" && specialRoomRef.MarketId != roomRef.MarketId {
							continue
						}
						if specialRoomRef.Mealplan != "" && specialRoomRef.Mealplan != roomRef.Mealplan {
							continue
						}
						if specialRoomRef.RateKey != "" && specialRoomRef.RateKey != roomRef.RateKey {
							continue
						}
						if specialRoomRef.Amount != 0 && specialRoomRef.Amount < roomRef.Amount {
							continue
						}
						if specialRoomRef.Status != "" && specialRoomRef.Status != roomRef.Status {
							continue
						}
						if specialRoomRef.PaxCount != "" && specialRoomRef.PaxCount != roomRef.PaxCount {
							continue
						}
						if specialRoomRef.RoomsCount != 0 && specialRoomRef.RoomsCount != roomRef.RoomsCount {
							continue
						}

						//fmt.Printf("Found match\n")
						isMatched = true
						break
					}
				}

				if !isMatched {
					continue
				}
			}

			roomRefStr, err := json.Marshal(roomRef)
			if err == nil {
				hbeRoomType.Ref = string(roomRefStr)
				hbeRoomType.ShortRef = MP.RateDetails[0].RateKey
				hbeRoomType.OriginalRoomCode = MP.RateDetails[0].RateKey
			}

			if hbeHotelSearchRequest.Details {
				hbeRoomType.Nights = len(MP.NightsDetail)

				// if hbeRoomType.NonRefundable == true {
				// 	hbeRoomType.FreeCancellationPolicy = ""
				// }
				hbeRoomType.NonRefundable = true

				if (len(MP.RateDetails) > 0) && (MP.RateDetails[0].CancellationPolicy != nil) {
					hbeRoomType.CancellationPolicy = GenerateCancellationPolicyShort(commissionProvider, MP.RateDetails[0].CancellationPolicy, hbeHotelSearchRequest.CheckIn)
					hbeRoomType.FreeCancellationPolicy = GetFreeCancelDate(MP.RateDetails[0].CancellationPolicy, hbeHotelSearchRequest.CheckIn)

					hbeRoomType.NonRefundable = MP.RateDetails[0].CancellationPolicy.IsNonRefundable || IsNonRefundableRoom(Room.Name)
					if !hbeRoomType.NonRefundable {
						hbeRoomType.CancellationDeadline = MP.RateDetails[0].CancellationPolicy.PaymentLimitDay
					}
				}

				if hbeRoomType.NonRefundable {
					hbeRoomType.CancellationPolicy = "Non-Refundable Cancellation Policy"
				}

				hbeRoomType.Taxes = []*models.Tax{}
				hbeRoomType.Taxes = append(hbeRoomType.Taxes, &models.Tax{
					Type:   "Tax",
					Amount: (MP.RateDetails[0].Total - MP.RateDetails[0].GrossTotal),
				})

				if len(MP.Promotions) > 0 {
					hbeRoomType.Promo = true
				} else {
					hbeRoomType.Promo = false
				}
			}

			//break //  to get 1 information for 1 room ; originally 1 exist

			if hbeHotelSearchRequest.Details == true {
				hbeRoomType.NormalBeddingOccupancy = Room.CapacityAdults + Room.CapacityKids
				hbeRoomType.ExtraBeddingOccupancy = Room.CapacityExtras
				hbeRoomType.Notes = Room.RoomView + "\n" + hotelItem.AdditionalCharges + additionalNote.String()
				hbeRoomType.Breakfast = HasBreakfast(MP.Name)
				hbeRoomType.BoardTypeText = MP.Name //+ ", " + Room.Bedding
				hbeRoomType.RemainingRooms = len(hotelItem.Rooms)
			}

			hbeRoomTypes = append(hbeRoomTypes, hbeRoomType)
		}
	}

	From(hbeRoomTypes).OrderBy(func(roomType interface{}) interface{} {
		return roomType.(*models.RoomType).Rate.PerNight
	}).ToSlice(&hbeHotel.RoomTypes)

	if len(hbeHotel.RoomTypes) > 0 {
		hbeHotel.CheapestRoom = hbeHotel.RoomTypes[0]
	}

	if !hbeHotelSearchRequest.Details {
		hbeHotel.RoomTypes = []*models.RoomType{}

		if hbeHotel.CheapestRoom != nil {
			hbeHotel.CheapestRoom.Ref = ""
			hbeHotel.CheapestRoom.ShortRef = ""
		}
	} else {
		if hbeHotelSearchRequest.Details {
			hbeHotel.Notes = hbeHotel.Notes + "\n" + hotelItem.AdditionalCharges + additionalNote.String()
		}
		// {
		// 	j, _ := json.Marshal(hbeHotel)

		// 	fmt.Printf("---Spcific Itim response Request Json %s \n", string(j))
		// }
	}
}

func makeBookingRequest(hbeBookingRequest *models.BookingRequest, bookingRequest *BookingRequest) {

	{
		j, _ := json.Marshal(hbeBookingRequest.Hotel)

		fmt.Printf("---Booking Request Json %s \n", string(j))
	}

	bookingRequest.Firstname = hbeBookingRequest.Customer.FirstName
	bookingRequest.Lastname = hbeBookingRequest.Customer.LastName
	bookingRequest.Emailaddress = hbeBookingRequest.Customer.Email

	bookingRequest.Phones = []*Phone{}
	bookingRequest.Phones = append(bookingRequest.Phones, &Phone{
		Type:   "2",
		Number: hbeBookingRequest.Customer.PhoneNumber,
	})

	bookingRequest.Hotels = []*HotelBook{}
	//hotelId := hbeBookingRequest.Hotel.HotelId
	hotel := hbeBookingRequest.Hotel
	var roomRef0 RoomRef
	err := json.Unmarshal([]byte(hotel.Rooms[0].Ref), &roomRef0)
	if err != nil {
		fmt.Printf("Request parsing error %s", err.Error())
		return
	}

	var payment CreditPayment

	payment.Amount = roomRef0.Amount
	payment.Currency = roomRef0.Currency

	/*err = json.Unmarshal([]byte(hbeBookingRequest.InternalRef), &payment)
	if err != nil {
		fmt.Printf("Request parsing error %s", err.Error())
		return
	}*/

	fd, _ := time.Parse("2006-01-02", hbeBookingRequest.CheckIn)
	td, _ := time.Parse("2006-01-02", hbeBookingRequest.CheckOut)

	hotelBook := &HotelBook{
		Hotelid:       GetRawHotelId(hotel.HotelId),
		Roomtype:      roomRef0.RoomType,
		Mealplan:      roomRef0.Mealplan,
		Datearrival:   fd.Format("20060102"),
		Datedeparture: td.Format("20060102"),
		Marketid:      roomRef0.MarketId,
		Contractid:    roomRef0.Contract,
		Currency:      roomRef0.Currency,
		Rooms:         []*BookingRoom{},
	}

	roomsCount := roomRef0.RoomsCount
	paxes := strings.Split(roomRef0.PaxCount, "|")
	rateKeys := strings.Split(roomRef0.RateKey, "|")
	for idx := 0; idx < roomsCount; idx++ {
		pax := paxes[0]
		rateKey := rateKeys[0]
		if len(paxes) == roomsCount {
			pax = paxes[idx]
		}
		if len(rateKeys) == roomsCount {
			rateKey = rateKeys[idx]
		}
		adult, children, k1a, k2a, k3a := getResources(pax)
		room := &BookingRoom{
			Name:     hotel.Rooms[0].Guests[idx].FirstName,
			Lastname: hotel.Rooms[0].Guests[idx].LastName,
			Amount:   roomRef0.Amount / float32(roomsCount),
			Status:   roomRef0.Status,
			RateKey:  rateKey,
			Adults:   adult,
			Kids:     children,
			K1a:      k1a,
			K2a:      k2a,
			K3a:      k3a,
		}

		hotelBook.Rooms = append(hotelBook.Rooms, room)
	}

	bookingRequest.Total = roomRef0.Amount
	payment.Amount = roomRef0.Amount
	bookingRequest.CreditPayment = &payment

	bookingRequest.Hotels = append(bookingRequest.Hotels, hotelBook)
}

func mapping_bookresponse_to_hbe(
	commissionProvider models.ICommissionProvider,
	bookResponse *BookingResponse,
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

	if bookingResult.Confirmationid != "0" {
		if bookingResult.Statusbooking == "CO" && bookingResult.Statusinternet == "CO" && (bookingResult.Statuspayment == "PA" || bookingResult.Statuspayment == "OP") {
			bookingResponse.BookingStatus = models.BookingStatusConfirmedEnum
		} else {
			bookingResponse.BookingStatus = models.BookingStatusFailedEnum
		}

		bookingResponse.Booking = &models.Booking{
			Ref:          bookingResult.Confirmationid,
			SupplierName: bookingResult.Operatorname,
			Total:        bookingResult.Total,
		}

		if bookingResult.Rooms != nil {
			room := bookingResult.Rooms[0]
			bookingResponse.Booking.CancellationPolicy = GenerateCancellationPolicyShort(commissionProvider, room.CancellationPolicy, hbeBookingRequest.CheckIn)
			bookingResponse.Booking.FreeCancellationPolicy = GetFreeCancelDate(room.CancellationPolicy, hbeBookingRequest.CheckIn)
		}

	} else {
		bookingResponse.BookingStatus = models.BookingStatusFailedEnum
		bookingResponse.ErrorMessages = []*models.ErrorMessage{
			&models.ErrorMessage{Message: "Failed to booking reservation"}}
	}
}

func mapping_cancelresponse_to_hbe(
	cancelResults []*BookingCancelResponse,
	hbeBookingCancelRequest *models.BookingCancelRequest,
	bookingCancelResponse *models.BookingCancelResponse) {

	if len(cancelResults) == 0 {
		bookingCancelResponse.Status = "Failed"
		return
	}

	cancelNumbers := []string{}

	for _, cancelResult := range cancelResults {
		if cancelResult.Status == "CA" {
			cancelNumbers = append(cancelNumbers, cancelResult.Number)
		}
	}

	if len(cancelNumbers) == len(cancelResults) {
		bookingCancelResponse.Status = "200"
		bookingCancelResponse.Ref = strings.Join(cancelNumbers, ",")
	} else {
		bookingCancelResponse.Status = "Failed"
	}
}

func SplitBatchSearchRequests(searchRequest *SearchRequest, maxBatchSize int) []*SearchRequest {

	batches := []*SearchRequest{}

	batches = append(batches, SplitBatchSearchRequest(searchRequest, maxBatchSize)...)

	return batches
}

func SplitBatchSearchRequest(searchRequest *SearchRequest, maxBatchSize int) []*SearchRequest {

	batches := []*SearchRequest{}

	var counter int = 0
	for counter < len(searchRequest.SearchDetails.HotelIds) {

		batch := searchRequest.Clone()

		var batchSize int = maxBatchSize
		if counter+batchSize > len(searchRequest.SearchDetails.HotelIds) {

			batchSize = len(searchRequest.SearchDetails.HotelIds) - counter
		}

		batch.SearchDetails.HotelIds = searchRequest.SearchDetails.HotelIds[counter : counter+batchSize]

		batches = append(batches, batch)

		counter += batchSize
	}

	return batches
}
