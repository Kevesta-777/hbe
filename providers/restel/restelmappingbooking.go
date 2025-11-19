package restel

import (
	"encoding/json"
	"fmt"
	"math"
	"roomres/hbemodels/models"
	"time"

	"strings"
)

// func mapping_hbe_prebookrequest(
// 	hbeBookingRequest *hbecommon.BookingRequest,
// 	index int) *RestelBookingRequest {

// 	//tempCheckIn, _ := time.Parse("2006-01-02", hbeBookingRequest.CheckIn)
// 	//tempCheckOut, _ := time.Parse("2006-01-02", hbeBookingRequest.CheckOut)

// 	hotelIdIndexes := strings.Split(GetRawHotelId(hbeBookingRequest.Hotel.HotelId), "|")
// 	room := hbeBookingRequest.Hotel.Rooms[index]
// 	//creditCardInfo := hbeBookingRequest.CreditCardInfo
// 	customerInfo := hbeBookingRequest.Customer

// 	var roomRef RoomLine
// 	err := json.Unmarshal([]byte(room.Ref), &roomRef)
// 	if err != nil {
// 		fmt.Errorf("Cannot parse room ref field : %s, err=%s\n", room.Ref, err)
// 		return nil
// 	}

// 	/*
// 		var internalRef InternalRef
// 		err = json.Unmarshal([]byte(hbeBookingRequest.InternalRef), &internalRef)
// 		if err != nil {
// 			fmt.Printf("Cannot parse InternalRef field : %s, err=%s\n", hbeBookingRequest.InternalRef, err)
// 			return nil
// 		}
// 	*/

// 	/*
// 		var ccExpireDate time.Time
// 		if creditCardInfo.ExpiryDate != "" {
// 			ccExpireDate, err = time.Parse("20060102", creditCardInfo.ExpiryDate)
// 			if err != nil {
// 				fmt.Printf("Cannot parse credit card expire date : %s, err=%s\n", creditCardInfo.ExpiryDate, err)
// 				return nil
// 			}
// 		}*/

// 	var primaryGuest *hbecommon.Guest = nil
// 	for _, guest := range room.Guests {
// 		if guest.Primary {
// 			primaryGuest = guest
// 			break
// 		}
// 	}

// 	if primaryGuest == nil {
// 		return nil
// 	}

// 	restelBookingParam := &RestelBookingRequest{
// 		HotelCode:         hotelIdIndexes[0],
// 		GuestName:         primaryGuest.FirstName + " " + primaryGuest.LastName,
// 		Remarks:           "",                            //internalRef.Remark,
// 		InternalUse:       hbeBookingRequest.InternalRef, //internalRef.InternalUse,
// 		PaymentForm:       25,                            //44,                            //internalRef.PaymentForm,
// 		GuestContactEmail: customerInfo.Email,
// 		GuestContactPhone: customerInfo.PhoneNumber,
// 		SimpleLines: &SimpleLines{
// 			CompressedAvailability: roomRef.CompressedAvailability,
// 			//OccupantsNames:         makeOccupantsNames(room),
// 		},
// 		Paxes: makeOccupants(room),
// 	}

// 	//fmt.Printf("Credit card information %+v, %s\n", creditCardInfo, creditCardInfo.CardType)

// 	/*
// 		if internalRef.PaymentForm != 44 && creditCardInfo.CardType != "" {
// 			//TODO : need to validate creditcard type etc ...

// 			restelBookingParam.CreditCardType = creditCardInfo.CardType
// 			restelBookingParam.CreditCadNumber = creditCardInfo.Number
// 			restelBookingParam.CVV = creditCardInfo.Cvc
// 			restelBookingParam.MonthOfExpire = ccExpireDate.Format("01")
// 			restelBookingParam.YearOfExpire = ccExpireDate.Format("2006")
// 			restelBookingParam.HolderName = creditCardInfo.HolderName
// 		}*/

// 	return restelBookingParam
// }

func mapping_hbe_prebookrequest2(
	hbeBookingRequest *models.BookingRequest,
) *RestelBookingRequest {

	//tempCheckIn, _ := time.Parse("2006-01-02", hbeBookingRequest.CheckIn)
	//tempCheckOut, _ := time.Parse("2006-01-02", hbeBookingRequest.CheckOut)

	hotelIdIndexes := strings.Split(GetRawHotelId(hbeBookingRequest.Hotel.HotelId), "|")
	rooms := hbeBookingRequest.Hotel.Rooms
	//creditCardInfo := hbeBookingRequest.CreditCardInfo
	customerInfo := hbeBookingRequest.Customer

	var primaryGuest *models.Guest = nil
	for _, guest := range rooms[0].Guests {
		if guest.Primary {
			primaryGuest = guest
			break
		}
	}

	if primaryGuest == nil {
		return nil
	}
	restelBookingParam := &RestelBookingRequest{
		HotelCode:         hotelIdIndexes[0],
		GuestName:         primaryGuest.FirstName + " " + primaryGuest.LastName,
		Remarks:           "",                            //internalRef.Remark,
		InternalUse:       hbeBookingRequest.InternalRef, //internalRef.InternalUse,
		PaymentForm:       25,                            //44,                            //internalRef.PaymentForm,
		GuestContactEmail: customerInfo.Email,
		GuestContactPhone: customerInfo.PhoneNumber,
		SimpleLines: &SimpleLines{
			CompressedAvailability: []string{},
			//OccupantsNames:         makeOccupantsNames(room),
		},
		Paxes: makeOccupants(rooms),
	}
	room := rooms[0]
	var roomRef RoomLine
	err := json.Unmarshal([]byte(room.Ref), &roomRef)
	if err != nil {
		fmt.Errorf("Cannot parse room ref field : %s, err=%s\n", room.Ref, err)
		return nil
	}
	for _, line := range roomRef.CompressedAvailability {
		restelBookingParam.SimpleLines.CompressedAvailability = append(restelBookingParam.SimpleLines.CompressedAvailability, line)
	}

	return restelBookingParam
}

func makeOccupantsNames(room *models.BookingRoom) string {
	var guestNames []string //name1#surname1#.#age1#
	for _, guest := range room.Guests {
		guestNames = append(guestNames, guest.LastName+"#"+guest.FirstName+"#.#"+ConvertIntToString(guest.Age))
	}

	return strings.Join(guestNames, "@") + "@"
}

func makeOccupants(rooms []*models.BookingRoom) []*Pax {
	paxes := []*Pax{} //name1#surname1#.#age1#
	fmt.Println("makeOccupants", rooms)
	maxChildAges := []int{}
	for _, room := range rooms {
		if room.Children > 0 && room.Children > len(maxChildAges) {
			maxChildAges = []int{}
			for _, guest := range room.Guests {
				if !guest.IsAdult {
					maxChildAges = append(maxChildAges, guest.Age)
				}
			}
		}
	}
	for _, room := range rooms {
		adultsCount := 0
		childIndex := 0
		for _, guest := range room.Guests {
			var age int = guest.Age
			if guest.IsAdult {
				age = 35
				adultsCount++
			} else {
				childIndex++
			}
			paxes = append(paxes, &Pax{
				Title:   guest.Title,
				Name:    guest.FirstName,
				Surname: guest.LastName,
				Age:     age,
			})
		}
		var roomRef RoomLine
		json.Unmarshal([]byte(room.Ref), &roomRef)
		paxInfo := strings.Split(strings.Split(roomRef.CompressedAvailability[0], "#")[10], "-")
		maxCapacity := ConvertStringToInt(paxInfo[0]) + ConvertStringToInt(strings.Split(paxInfo[1], ":")[0])
		if len(room.Guests) < maxCapacity {
			remainAdults := ConvertStringToInt(paxInfo[0]) - adultsCount
			for i := 0; i < (maxCapacity - len(room.Guests)); i++ {
				age := 0
				if remainAdults > 0 {
					age = 35
					remainAdults--
				} else {
					age = maxChildAges[childIndex]
					childIndex++
				}
				paxes = append(paxes, &Pax{
					Title:   "Mr",
					Name:    fmt.Sprintf("FirstName%d", i+1),
					Surname: fmt.Sprintf("LastName%d", i+1),
					Age:     age,
				})
			}
		}
	}

	return paxes
}

func mapping_hbe_bookingrequest_to_prebookrequest(
	hbeBookingRequest *models.BookingRequest) []*PreBookRequest {
	preBookRequests := []*PreBookRequest{}
	fmt.Printf("Room counts = %d\n", len(hbeBookingRequest.Hotel.Rooms))
	// for idx = 0; idx < len(hbeBookingRequest.Hotel.Rooms); idx++ {
	// 	preBookRequests = append(preBookRequests, &PreBookRequest{
	// 		RestelBookingParam: mapping_hbe_prebookrequest(hbeBookingRequest, idx),
	// 	})
	// }
	preBookRequests = append(preBookRequests, &PreBookRequest{
		RestelBookingParam: mapping_hbe_prebookrequest2(hbeBookingRequest),
	})
	return preBookRequests
}

func makeBookingConfirmRequest(
	hbeBookingRequest *models.BookingRequest,
	preBookingResponse *PreBookResponse,
	confirmBookRequest *ConfirmBookRequest) {
	confirmBookingParam := confirmBookRequest.RestelConfirmBookingParam
	confirmBookingParam.BookingNumber = preBookingResponse.ParamPreBookResult.BookingNumber
	confirmBookingParam.Action = "AE"
}

func (m *RestelClient) mapping_bookresponse_to_hbe(
	bookResponse *ConfirmBookResponse,
	preBookResponse *PreBookResponse,
	bookingResponse *models.BookingResponse,
	roomCxlResponse *CancelFeeDetailResponse,
	hbeBookingRequest *models.BookingRequest) {

	const (
		BookingFailureExceptionType1 string = "Booking failed (Component Failure)"
		BookingFailureExceptionType2 string = "Failed to book third party component"
	)

	if bookResponse.ConfirmBookResponseParam.Status == "00" {

		bookingResponse.BookingStatus = models.BookingStatusConfirmedEnum

		bookingResponse.Booking = &models.Booking{
			Ref: fmt.Sprintf(
				"%s|%s",
				preBookResponse.ParamPreBookResult.BookingNumber,
				bookResponse.ConfirmBookResponseParam.ShortBookingNumber),
			ItineraryId:       bookResponse.ConfirmBookResponseParam.ShortBookingNumber,
			SupplierReference: preBookResponse.ParamPreBookResult.Remarks,
			Total:             preBookResponse.ParamPreBookResult.TotalReservationAmount}

		bookingResponse.NewTotalPrice = preBookResponse.ParamPreBookResult.TotalReservationAmount

		if roomCxlResponse != nil {
			if roomCxlResponse != nil && len(roomCxlResponse.CancelFeeDetailResponseParam.CancelPolicies) > 0 {
				bookingResponse.Booking.FreeCancellationPolicy, _ = GetFreeCancelDate(
					roomCxlResponse.CancelFeeDetailResponseParam.CancelPolicies,
					hbeBookingRequest.CheckIn,
				)

				total := preBookResponse.ParamPreBookResult.TotalReservationAmount
				checkOut, _ := time.Parse("2006-01-02", hbeBookingRequest.CheckOut)
				checkIn, _ := time.Parse("2006-01-02", hbeBookingRequest.CheckIn)

				deltaDays := float32(math.Floor(checkOut.Sub(checkIn).Hours() / 24))

				finalTotal := m.CommissionProvider.CalculateSellRate(preBookResponse.ParamPreBookResult.TotalReservationAmount)

				bookingResponse.Booking.CancellationPolicy = GenerateCancellationPolicyShort(
					roomCxlResponse.CancelFeeDetailResponseParam.CancelPolicies,
					hbeBookingRequest.CheckIn, total/deltaDays,
					finalTotal)
			}
		}
	} else {
		bookingResponse.BookingStatus = models.BookingStatusFailedEnum
		bookingResponse.ErrorMessages = []*models.ErrorMessage{
			&models.ErrorMessage{Message: "Failed to confirm book number(" + preBookResponse.ParamPreBookResult.BookingNumber + ")"}}

	}
}
