package webbed

import (
	"bytes"
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"roomres/repository"
	"strconv"
	"strings"
	"time"

	"roomres/utils"

	. "github.com/ahmetb/go-linq"
)

func mapping_hbe_to_searchrequest(hotelSearchRequest *models.HotelSearchRequest, searchRequest *SearchRequest) {

	searchRequest.HotelPageRequest = hotelSearchRequest.Details
	searchRequest.BookingPageRequest = hotelSearchRequest.SpecificRoomRefs != nil && len(hotelSearchRequest.SpecificRoomRefs) > 0
	searchRequest.HbeSearchRequest = hotelSearchRequest

	//	searchRequest.SearchDetails = &SearchDetails{}
	searchRequest.CheckInDate = hotelSearchRequest.CheckIn
	searchRequest.CheckOutDate = hotelSearchRequest.CheckOut
	searchRequest.Language = "en"
	searchRequest.NumberOfRooms = ConvertIntToString(len(hotelSearchRequest.RequestedRooms))

	searchRequest.HotelIDs = hotelSearchRequest.HotelIds
	for idx, id := range searchRequest.HotelIDs {
		searchRequest.HotelIDs[idx] = GetRawHotelId(id)
	}

	searchRequest.B2c = "0"

	if hotelSearchRequest.MinPrice > 0 {
		searchRequest.MinPrice = ConvertFloat32ToString(hotelSearchRequest.MinPrice)
	}
	if hotelSearchRequest.MaxPrice > 0 {
		searchRequest.MaxPrice = ConvertFloat32ToString(hotelSearchRequest.MaxPrice)
	}

	maxCapacityRoom := models.FindMaxCapacityRoomRequest(hotelSearchRequest.RequestedRooms)

	ages := []string{}
	NumberOfAdults := 0
	infants := 0
	for range hotelSearchRequest.RequestedRooms {
		NumberOfAdults += maxCapacityRoom.Adults

		if len(maxCapacityRoom.ChildAges) > 0 {
			for _, childAge := range maxCapacityRoom.ChildAges {
				if childAge.Age < 2 {
					infants++
				} else {
					ages = append(ages, ConvertIntToString(childAge.Age))
				}
			}
		}
	}
	if len(ages) > 0 {
		searchRequest.ChildrenAges = strings.Join(ages, ",")
	}

	/*
		if infants > 1 {
			infants = 1
		}
	*/

	searchRequest.NumberOfAdults = ConvertIntToString(NumberOfAdults)
	searchRequest.NumberOfChildren = ConvertIntToString(len(ages))
	searchRequest.Infant = ConvertIntToString(infants)
}

func (m *WebBedClient) mapping_searchresponse_to_hbe(
	searchResponse *SearchResponse,
	preBookResponse *PreBookResponse,
	hbeHotelSearchRequest *models.HotelSearchRequest,
	hbeHotelSearchResponse *models.HotelSearchResponse,
	ProfileCurrency string) {

	los := hbeHotelSearchRequest.GetLos()

	//fmt.Println("searchResponse.Hotels = %d\n", len(searchResponse.Hotels))

	for _, hotelItem := range searchResponse.Hotels {

		hbeHotel := &models.Hotel{}

		m.mapping_hotel_to_hbe(
			preBookResponse,
			hbeHotelSearchRequest,
			hotelItem,
			hbeHotel,
			los,
			ProfileCurrency,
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

func (m *WebBedClient) mapping_hotel_to_hbe(
	preBookResponse *PreBookResponse,
	hbeHotelSearchRequest *models.HotelSearchRequest,
	hotelItem *Hotel,
	hbeHotel *models.Hotel,
	los int,
	ProfileCurrency string) {

	//fmt.Printf("hotelItem=%+v\n", hotelItem)

	hbeHotel.HotelId = "wbb_" + hotelItem.Id
	//hbeHotel.CustomTag = hotelItem.Type
	hbeHotel.Notes = hotelItem.Description

	if len(hotelItem.Notes) > 0 {
		hbeHotel.Notes = fmt.Sprintf("%s<br />%s", hbeHotel.Notes, GenerateNotes(hotelItem.Notes))
	}

	hbeRoomTypes := []*models.RoomType{}

	//fmt.Printf("hotelItem.RoomTypes = %d\n", len(hotelItem.RoomTypes))
	//roomIndex := 1
	for i, RoomType := range hotelItem.RoomTypes {
		//fmt.Printf("Rooms = %d\n", len(RoomType.Rooms))
		for _, Room := range RoomType.Rooms {
			for _, meal := range Room.Meals {

				//create room type per room
				hbeRoomType := &models.RoomType{}
				hbeRoomType.Description = RoomType.RoomType

				var Total float32 = 0
				CurrencyCode := m.Settings.ProfileCurrency

				//price := GetCurrencyPrice("AUD", meal.Prices)
				price := GetCurrencyPrice(m.Settings.ProfileCurrency, meal.Prices)

				//Total = price.Price
				Total = price.Price / float32(len(hbeHotelSearchRequest.RequestedRooms)) //meal.Prices[0].Price
				CurrencyCode = price.Currency                                            //meal.Prices[0].Currency

				if meal.Id == "3" {
					hbeRoomType.Breakfast = true
					hbeRoomType.BoardTypeText = meal.Name

				} else if meal.Id == "1" {

					hbeRoomType.Breakfast = false
					hbeRoomType.BoardTypeText = "Room Only"
				} else {

					//fmt.Printf("hotel %s meal %s \n", hbeHotel.HotelId, meal.Name)

					hbeRoomType.Description = fmt.Sprintf("%s - %s", hbeRoomType.Description, meal.Name)

					if strings.ToLower(meal.Name) == "all inclusive" {
						hbeRoomType.Breakfast = true
						hbeRoomType.BoardTypeText = meal.Name
					}
				}

				if !hbeRoomType.Breakfast {
					hbeRoomType.BoardTypeText = "Room Only"
				}

				hbeRoomType.Rate = &models.Rate{}
				hbeRoomType.Rate.PerNight = Total / float32(los)
				hbeRoomType.Rate.PerNightBase = Total / float32(los)
				hbeRoomType.Rate.CurrecyCode = CurrencyCode
				hbeRoomType.Rate.NightlyRateTotal = Total
				hbeRoomType.Rate.Total = Total

				roomRefA := &RoomRef{Code: Room.Id, MealId: meal.Id, PreBookCode: "", Price: Total}
				hbeRoomType.Ref = EncodeRoomRef(roomRefA)
				//hbeRoomType.ShortRef = strconv.Itoa(roomIndex)
				hbeRoomType.ShortRef = strconv.Itoa(i)
				//hbeRoomType.OriginalRoomCode = strconv.Itoa(i)
				hbeRoomType.OriginalRoomCode = RoomType.RoomTypeID

				if len(Room.Notes) > 0 {

					//fmt.Printf(">>>>>>>> %s \n %s", GenerateNotes(Room.Notes), hbeHotel.HotelId)

					hbeHotel.Notes = fmt.Sprintf("%s<br />%s", hbeHotel.Notes, GenerateNotes(Room.Notes))
				}

				var preservePrevValues = false

				//check special refs
				if hbeHotelSearchRequest.SpecificRoomRefs != nil && len(hbeHotelSearchRequest.SpecificRoomRefs) > 0 {
					var isMatched = false
					for _, roomRefStr := range hbeHotelSearchRequest.SpecificRoomRefs {

						roomRefB := DecodeRoomRef(roomRefStr)

						if roomRefA.Code == roomRefB.Code && roomRefA.MealId == roomRefB.MealId {
							isMatched = true

							roomRefA.PreBookCode = roomRefB.PreBookCode
							roomRefA.Price = roomRefB.Price

							hbeRoomType.Ref = EncodeRoomRef(roomRefA)

							if roomRefB.PreBookCode != "" && !hbeHotelSearchRequest.ForceRate && roomRefB.Price > 0 {

								hbeRoomType.Rate.PerNight = roomRefB.Price / float32(los)
								hbeRoomType.Rate.PerNightBase = roomRefB.Price / float32(los)
								hbeRoomType.Rate.CurrecyCode = CurrencyCode
								hbeRoomType.Rate.NightlyRateTotal = roomRefB.Price
								hbeRoomType.Rate.Total = roomRefB.Price

								if rt := m.GetRoomType(roomRefB.HashId); rt != nil {

									preservePrevValues = true

									hbeRoomType.CancellationPolicy = rt.CancellationPolicy
									hbeRoomType.FreeCancellationPolicy = rt.FreeCancellationPolicy
									hbeRoomType.Notes = rt.Notes
									hbeRoomType.NonRefundable = rt.NonRefundable
									hbeRoomType.CancellationDeadline = rt.CancellationDeadline

									hbeHotel.Notes = fmt.Sprintf("%s<br /><br />%s", hbeHotel.Notes, hbeRoomType.Notes)
								}

								//fmt.Printf(" RECOVERY From Hash %v  \n", *hbeRoomType)
							}

							break
						}
					}

					if !isMatched {
						continue
					}
				}

				if hbeHotelSearchRequest.Details {
					hbeRoomType.Nights = los

					hbeRoomType.NonRefundable = true

					if Room.CancellationPolicies != nil && len(Room.CancellationPolicies) > 0 {

						if !preservePrevValues {

							finalTotal := m.CommissionProvider.CalculateSellRate(hbeRoomType.Rate.Total * float32(len(hbeHotelSearchRequest.RequestedRooms)))

							Room.CancellationPolicies = SortCancellationPolicies(Room.CancellationPolicies)

							hbeRoomType.CancellationPolicy = GenerateCancellationPolicyShort(Room.CancellationPolicies, hbeHotelSearchRequest.CheckIn, finalTotal, ProfileCurrency)
							hbeRoomType.FreeCancellationPolicy, hbeRoomType.CancellationDeadline = GetFreeCancelDate(Room.CancellationPolicies, hbeHotelSearchRequest.CheckIn)

							if Room.CancellationPolicies[0].Deadline == "" && ConvertStringToFloat32(Room.CancellationPolicies[0].Percentage) > 0.0 {
								hbeRoomType.NonRefundable = true
								hbeRoomType.FreeCancellationPolicy, hbeRoomType.CancellationDeadline = "", ""
							} else {
								hbeRoomType.NonRefundable = false
							}

							if hbeRoomType.NonRefundable {
								hbeRoomType.CancellationPolicy += "<b>Please note that this booking is non-refundable and non-amendable.</b><br />" //+ hbeRoomType.CancellationPolicy
							}

							//fmt.Printf(">>>>> %s  ---- %s -- %s \n", hbeRoomType.FreeCancellationPolicy, hbeRoomType.CancellationDeadline, hbeRoomType.NonRefundable)
						}
					}
				}
				if hbeHotelSearchRequest.Details {
					hbeRoomType.NormalBeddingOccupancy = Room.Beds
					hbeRoomType.ExtraBeddingOccupancy = Room.Extrabeds
				}

				if preBookResponse != nil {

					fmt.Printf(">>>>> WEBBEDS  pre book response %v \n", *preBookResponse)

					price, err := strconv.ParseFloat(preBookResponse.Price, 64)

					// test only
					//price = 2000.0

					if err == nil {

						price /= float64(len(hbeHotelSearchRequest.RequestedRooms))

						hbeRoomType.Rate.PerNight = float32(price) / float32(los)
						hbeRoomType.Rate.PerNightBase = float32(price) / float32(los)
						hbeRoomType.Rate.CurrecyCode = CurrencyCode
						hbeRoomType.Rate.NightlyRateTotal = float32(price)
						hbeRoomType.Rate.Total = float32(price)

						hbeRoomType.NonRefundable = true

						finalTotal := m.CommissionProvider.CalculateSellRate(hbeRoomType.Rate.Total * float32(len(hbeHotelSearchRequest.RequestedRooms)))

						if preBookResponse.CancellationPolicies != nil && len(preBookResponse.CancellationPolicies) > 0 {

							preBookResponse.CancellationPolicies = SortCancellationPolicies(preBookResponse.CancellationPolicies)

							hbeRoomType.CancellationPolicy = GenerateCancellationPolicyShort(preBookResponse.CancellationPolicies, hbeHotelSearchRequest.CheckIn, finalTotal, ProfileCurrency)
							hbeRoomType.FreeCancellationPolicy, hbeRoomType.CancellationDeadline = GetFreeCancelDate(preBookResponse.CancellationPolicies, hbeHotelSearchRequest.CheckIn)

							if preBookResponse.CancellationPolicies[0].Deadline == "" && ConvertStringToFloat32(preBookResponse.CancellationPolicies[0].Percentage) > 0.0 {
								hbeRoomType.NonRefundable = true
								hbeRoomType.FreeCancellationPolicy, hbeRoomType.CancellationDeadline = "", ""
							} else {
								hbeRoomType.NonRefundable = false
							}

							if hbeRoomType.NonRefundable {
								//hbeRoomType.CancellationPolicy += "<b>Please note that this booking is non-refundable and non-amendable.</b><br />" + hbeRoomType.CancellationPolicy
								hbeRoomType.CancellationPolicy = "<b>Please note that this booking is non-refundable and non-amendable.</b><br />"
							}

						}

						if len(preBookResponse.Notes) > 0 {

							//fmt.Printf(">>>>>>>> %s \n %s", GenerateNotes(Room.Notes), hbeHotel.HotelId)

							hbeRoomType.Notes = GenerateNotes(preBookResponse.Notes)

							hbeHotel.Notes = fmt.Sprintf("%s<br /><br />%s", hbeHotel.Notes, hbeRoomType.Notes)
						}

						// save hash value
						hashId := m.SaveRoomType(hbeRoomType)

						roomRef := DecodeRoomRef(hbeRoomType.Ref)

						roomRef.PreBookCode = preBookResponse.PreBookCode
						roomRef.Price = float32(price) // added
						roomRef.HashId = hashId

						hbeRoomType.Ref = EncodeRoomRef(roomRef)
					}
				}

				//fmt.Printf(" RECOVERY  FINAL From Hash %v  \n", *hbeRoomType)

				hbeRoomTypes = append(hbeRoomTypes, hbeRoomType)
				//roomIndex++

			}
		}
	}

	//fmt.Printf("hbeRoomTypes = %+v\n", hbeRoomTypes)

	if len(hbeRoomTypes) > 1 {

		hbeRoomTypes = models.CompressRoomTypesListForHotelPage(hbeRoomTypes)
	}

	From(hbeRoomTypes).OrderBy(func(roomType interface{}) interface{} {
		return roomType.(*models.RoomType).Rate.PerNight
	}).ToSlice(&hbeHotel.RoomTypes)

	if len(hbeHotel.RoomTypes) > 0 {
		hbeHotel.CheapestRoom = hbeHotel.RoomTypes[0]

		//fmt.Printf(" RECOVERY BEST From Hash %v  \n", *hbeHotel.CheapestRoom)
	}

	if !hbeHotelSearchRequest.Details {
		hbeHotel.RoomTypes = []*models.RoomType{}

		// if hbeHotel.CheapestRoom != nil {
		// 	hbeHotel.CheapestRoom.Ref = ""
		// 	hbeHotel.CheapestRoom.ShortRef = ""
		// }
	}
}

func (m *WebBedClient) SaveRoomType(hbeRoomType *models.RoomType) int64 {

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

func (m *WebBedClient) GetRoomType(hashId int64) *models.RoomType {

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

/*

searchRequest.CheckInDate = hotelSearchRequest.CheckIn
searchRequest.CheckOutDate = hotelSearchRequest.CheckOut
searchRequest.Language = "en"
searchRequest.NumberOfRooms = ConvertIntToString(len(hotelSearchRequest.RequestedRooms))

searchRequest.HotelIDs = hotelSearchRequest.HotelIds
for idx, id := range searchRequest.HotelIDs {
	searchRequest.HotelIDs[idx] = GetRawHotelId(id)
}

searchRequest.B2c = "0"

if hotelSearchRequest.MinPrice > 0 {
	searchRequest.MinPrice = ConvertFloat32ToString(hotelSearchRequest.MinPrice)
}
if hotelSearchRequest.MaxPrice > 0 {
	searchRequest.MaxPrice = ConvertFloat32ToString(hotelSearchRequest.MaxPrice)
}

ages := []string{}
NumberOfAdults := 0
infants := 0
for _, requestRoom := range hotelSearchRequest.RequestedRooms {
	NumberOfAdults += requestRoom.Adults

	if len(requestRoom.ChildAges) > 0 {
		for _, childAge := range requestRoom.ChildAges {
			if childAge.Age < 2 {
				infants++
			} else {
				ages = append(ages, ConvertIntToString(childAge.Age))
			}
		}
	}
}
if len(ages) > 0 {
	searchRequest.ChildrenAges = strings.Join(ages, ",")
}
searchRequest.NumberOfAdults = ConvertIntToString(NumberOfAdults)
searchRequest.NumberOfChildren = ConvertIntToString(len(ages))
searchRequest.Infant = ConvertIntToString(infants)

*/

func makePreBookingRequestBySearchRequest(hbeSearchRequest *models.HotelSearchRequest, preBookingRequest *PreBookingRequest) {

	preBookingRequest.CheckInDate = hbeSearchRequest.CheckIn
	preBookingRequest.CheckOutDate = hbeSearchRequest.CheckOut

	ages := []string{}
	numberOfAdults := 0
	infants := 0

	for _, requestRoom := range hbeSearchRequest.RequestedRooms {
		numberOfAdults += requestRoom.Adults

		if len(requestRoom.ChildAges) > 0 {

			childAges := OrderChildAges(requestRoom.ChildAges)

			for _, childAge := range childAges /*requestRoom.ChildAges*/ {
				if childAge.Age < 2 {
					infants++
				} else {
					ages = append(ages, ConvertIntToString(childAge.Age))
				}
			}
		}
	}

	ref := hbeSearchRequest.SpecificRoomRefs[0]
	roomRef := DecodeRoomRef(ref)

	preBookingRequest.RoomId = roomRef.Code
	preBookingRequest.MealId = roomRef.MealId
	preBookingRequest.Rooms = len(hbeSearchRequest.RequestedRooms)
	preBookingRequest.Adults = numberOfAdults
	preBookingRequest.Children = len(ages)
	preBookingRequest.ChildrenAges = strings.Join(ages, ",")
	preBookingRequest.SearchPrice = fmt.Sprintf("%.0f", roomRef.Price)

	if infants > 1 {
		infants = 1
	}

	preBookingRequest.Infant = infants
	preBookingRequest.B2c = 0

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

	preBookingRequest.CheckInDate = hbeBookingRequest.CheckIn
	preBookingRequest.CheckOutDate = hbeBookingRequest.CheckOut

	room := hbeBookingRequest.Hotel.Rooms[0]
	preBookingRequest.RoomId = room.Ref
	preBookingRequest.Rooms = room.Count
	preBookingRequest.Adults = room.Adults
	preBookingRequest.Children = room.Children
	preBookingRequest.B2c = 0
	preBookingRequest.Infant = 0
	preBookingRequest.Guests = room.Guests

	/*
		var specialRequest SpecialRequest
		if room.SpecialRequest != "" {
			err := json.Unmarshal([]byte(room.SpecialRequest), &specialRequest)
			if err != nil {
				fmt.Printf("Request parsing error")
				return
			}
			preBookingRequest.MealId = specialRequest.MealId
		}*/
	preBookingRequest.MealId = "1"

	if room.Children > 0 {
		ages := []string{}

		guests := OrderGuests(models.PopulateOriginalOrderIndex(room.Guests))

		for _, guest := range guests /*room.Guests*/ {
			if !guest.IsAdult {
				if guest.Age < 2 {
					preBookingRequest.Infant++
				} else {
					ages = append(ages, ConvertIntToString(guest.Age))
				}
			}
		}

		if preBookingRequest.Infant > 1 {
			preBookingRequest.Infant = 1
		}

		preBookingRequest.ChildrenAges = strings.Join(ages, ",")
		preBookingRequest.Children = len(ages)
	}
}

func PrepareArgument(value string) string {
	return utils.UrlEncode(strings.Trim(value, " "))
}

func makeBookingRequest(hbeBookingRequest *models.BookingRequest) *BookingRequest {

	room := hbeBookingRequest.Hotel.Rooms[0]
	roomRef := DecodeRoomRef(room.Ref)

	if roomRef.PreBookCode != "" {
		bookingRequest := &BookingRequest{
			CheckInDate:     hbeBookingRequest.CheckIn,
			CheckOutDate:    hbeBookingRequest.CheckOut,
			RoomId:          roomRef.Code,
			Rooms:           len(hbeBookingRequest.Hotel.Rooms),
			Adults:          0,
			Children:        0,
			B2c:             0,
			Infant:          0,
			Email:           hbeBookingRequest.Customer.Email,
			PreBookCode:     roomRef.PreBookCode,
			PaymentMethodId: "1", // '1' is invoice
			YourRef:         hbeBookingRequest.InternalRef,
			MealId:          roomRef.MealId,
		}

		adultIdx := 0
		childIdx := 0

		for _, room := range hbeBookingRequest.Hotel.Rooms {

			guests := OrderGuests(models.PopulateOriginalOrderIndex(room.Guests))

			for _, guest := range guests /*room.Guests*/ {

				fmt.Printf("GUEST %v \n", *guest)

				if guest.IsAdult {
					adultIdx++
					SetField(bookingRequest, "AdultGuest"+ConvertIntToString(adultIdx)+"FirstName", PrepareArgument(guest.FirstName))
					SetField(bookingRequest, "AdultGuest"+ConvertIntToString(adultIdx)+"LastName", PrepareArgument(guest.LastName))

					bookingRequest.Adults++
				} else {
					if guest.Age > 1 {
						childIdx++
						SetField(bookingRequest, "ChildrenGuest"+ConvertIntToString(childIdx)+"FirstName", PrepareArgument(guest.FirstName))
						SetField(bookingRequest, "ChildrenGuest"+ConvertIntToString(childIdx)+"LastName", PrepareArgument(guest.LastName))
						SetField(bookingRequest, "ChildrenGuestAge"+ConvertIntToString(childIdx), ConvertIntToString(guest.Age))

						bookingRequest.Children++
					} else {
						bookingRequest.Infant++
					}
				}
			}

		}

		if bookingRequest.Infant > 1 {
			bookingRequest.Infant = 1
		}

		return bookingRequest
	}

	return nil
}

func (m *WebBedClient) mapping_bookresponse_to_hbe(
	bookResponse *BookResponse,
	hbeBookingRequest *models.BookingRequest,
	bookingResponse *models.BookingResponse,
	ProfileCurrency string) {

	const (
		BookingFailureExceptionType1 string = "Booking failed (Component Failure)"
		BookingFailureExceptionType2 string = "Failed to book third party component"
	)

	bookingResult := bookResponse

	if bookingResult == nil {
		return
	}

	if bookingResult.Booking != nil && bookingResult.Booking.BookingNumber != "" {
		bookingResponse.BookingStatus = models.BookingStatusConfirmedEnum

		var Total float32 = 0
		for _, Price := range bookingResult.Booking.Prices {
			if Price.Currency == bookingResult.Booking.Currency {
				Total = Price.Price
			}
		}

		bookingResponse.Booking = &models.Booking{
			Ref:   bookingResult.Booking.BookingNumber,
			Total: Total,
		}

		if bookingResult.Booking.CancellationPolicies != nil && len(bookingResult.Booking.CancellationPolicies) > 0 {

			finalTotal := m.CommissionProvider.CalculateSellRate(Total * float32(len(hbeBookingRequest.Hotel.Rooms)))

			bookingResult.Booking.CancellationPolicies = SortCancellationPolicies(bookingResult.Booking.CancellationPolicies)

			bookingResponse.Booking.CancellationPolicy = GenerateCancellationPolicyShort(bookingResult.Booking.CancellationPolicies, hbeBookingRequest.CheckIn, finalTotal, ProfileCurrency)
			bookingResponse.Booking.FreeCancellationPolicy, _ = GetFreeCancelDate(bookingResult.Booking.CancellationPolicies, hbeBookingRequest.CheckIn)

			if bookingResult.Booking.CancellationPolicies[0].Deadline == "" && ConvertStringToFloat32(bookingResult.Booking.CancellationPolicies[0].Percentage) > 0.0 {
				bookingResponse.Booking.CancellationPolicy = "<b>Please note that this booking is non-refundable and non-amendable.</b><br />" //+ bookingResponse.Booking.CancellationPolicy
			}
		}

	} else {
		bookingResponse.BookingStatus = models.BookingStatusFailedEnum
		bookingResponse.ErrorMessages = []*models.ErrorMessage{
			&models.ErrorMessage{Message: "Failed to make a reservation"}}
	}
	bookingResponse.BookingLog = utils.GenerateProviderBookingGenericJsonFromObject(bookResponse)
}

func mapping_cancelresponse_to_hbe(
	cancelResult *BookingCancelResponse,
	hbeBookingCancelRequest *models.BookingCancelRequest,
	bookingCancelResponse *models.BookingCancelResponse) {

	if cancelResult == nil {
		bookingCancelResponse.Status = "Failed"
		return
	}

	if cancelResult.Code == 1 {
		bookingCancelResponse.Status = "200"
		if len(cancelResult.Cancellationfees) > 0 {
			bookingCancelResponse.Payment = &models.Payment{
				Currency:        cancelResult.Cancellationfees[0].Currency,
				AmountInclusive: cancelResult.Cancellationfees[0].Price,
			}
		}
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
	for counter < len(searchRequest.HotelIDs) {

		batch := searchRequest.Clone()

		var batchSize int = maxBatchSize
		if counter+batchSize > len(searchRequest.HotelIDs) {

			batchSize = len(searchRequest.HotelIDs) - counter
		}

		batch.HotelIDs = searchRequest.HotelIDs[counter : counter+batchSize]

		batches = append(batches, batch)

		counter += batchSize
	}

	return batches
}

func mapping_bookingreport_to_hbe(response *BookingInformationResponse, request *models.BookingReportRequest, bookingReportResponse *models.BookingReportResponse) {
	bookings := []*models.BookingReport{}
	for _, booking := range response.Bookings {
		status := models.BookingReportStatusConfirmed
		var amount float32
		currency := booking.Currency
		for _, price := range booking.Prices {
			if price.Currency == currency {
				amount = price.Price
				break
			}
		}

		if booking.Status == "Active" {
			status = models.BookingReportStatusConfirmed
		} else {
			status = models.BookingReportStatusNotConfirmed
		}

		detail, _ := json.Marshal(booking)
		hbeBooking := &models.BookingReport{
			Ref:              booking.BookingNumber,
			InternalRef:      booking.YourRef,
			CheckIn:          utils.GetCanonicDate(booking.CheckIn),
			CheckOut:         utils.GetCanonicDate(booking.CheckOut),
			BookingDate:      utils.GetCanonicDate(booking.Bookingdate),
			HotelSupplierRef: booking.HotelId,
			HotelName:        booking.HotelName,
			CityName:         "",
			StatusRaw:        booking.Status,
			Status:           status,
			NoRooms:          utils.ConvertStringToInt(booking.NumOfRooms),
			Total:            amount,
			Currency:         currency,
			Detail:           string(detail),
		}

		if booking.CancellationPolicies != nil && len(booking.CancellationPolicies) > 0 {
			checkIn := hbeBooking.CheckIn.Format("2006-01-02")
			hbeBooking.FreeCancellation, _ = GetFreeCancelDate(booking.CancellationPolicies, checkIn)
		}

		bookings = append(bookings, hbeBooking)
	}

	bookingReportResponse.Bookings = bookings
}

func mapping_bookinginfo_hbe(response *BookingInformationResponse) *models.BookingInfoResponse {
	if response == nil || response.Bookings == nil || len(response.Bookings) == 0 {
		return nil
	}

	booking := response.Bookings[0]
	var amount float32
	currency := booking.Currency
	for _, price := range booking.Prices {
		if price.Currency == currency {
			amount = price.Price
			break
		}
	}

	detail, _ := json.Marshal(booking)
	hbeBooking := &models.BookingInfoResponse{
		BookingId:   booking.BookingNumber,
		Status:      booking.Status,
		Hotel:       booking.HotelName,
		HotelId:     booking.HotelId,
		CheckIn:     booking.CheckIn,
		CheckOut:    booking.CheckOut,
		RoomType:    booking.RoomType,
		RoomsNo:     utils.ConvertStringToInt(booking.NumOfRooms),
		TotalAmount: amount,
		Currency:    currency,
		Detail:      string(detail),
	}

	return hbeBooking
}
