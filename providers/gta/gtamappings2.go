package gta

import (
	"crypto/rand"
	"fmt"
	"roomres/hbemodels/models"
	"strings"
	"time"

	//repository "roomres/repository"

	. "github.com/ahmetb/go-linq"
)

/*
func mapping_searchresponsedetail_to_hbe(
	searchResponse *SearchResponse,
	hotelSearchRequest *hbecommon.HotelSearchRequest,
	hotelSearchResponse *hbecommon.HotelSearchResponse,
) {
	hotelSearchResponse.Hotels = []*hbecommon.Hotel{}

	for _, hotel := range searchResponse.Hotels {
		roomCategories := []*HotelRoomCategory{}
		for _, paxRoom := range hotel.HotelPaxRooms {
			for _, roomCategory := range paxRoom.HotelRoomCategories {
				if len(hotelSearchRequest.SpecificRoomRefs) > 0 {
					if !checkElementInArray(hotelSearchRequest.SpecificRoomRefs, roomCategory.Id) {
						continue
					}
				}
				roomCategories = append(roomCategories, roomCategory)
			}
		}

		if len(roomCategories) > 0 {
			hbeHotel := &hbecommon.Hotel{}

			mapping_hoteldetail_to_hbe(roomCategories, hotel, hbeHotel, hotelSearchRequest.GetLos())

			hotelSearchResponse.Hotels = append(hotelSearchResponse.Hotels, hbeHotel)
		}
	}
}
*/
func GetRoomsDetail(hotelSearchRequest *models.HotelSearchRequest, hotel *Hotel) (bool, []*RoomCombination) {

	if len(hotel.HotelPaxRooms) < len(hotelSearchRequest.RequestedRooms) {
		return false, nil
	}

	roomCombinations := []*RoomCombination{}

	for i := 1; i <= len(hotelSearchRequest.RequestedRooms); i++ {

		roomCheck := false
		for _, hotelPaxRoom := range hotel.HotelPaxRooms {
			if hotelPaxRoom.RoomIndex == i && len(hotelPaxRoom.HotelRoomCategories) > 0 {
				var hotelRoomCategories []*HotelRoomCategory

				From(hotelPaxRoom.HotelRoomCategories).OrderBy(func(category interface{}) interface{} {
					return category.(*HotelRoomCategory).RoomCategoryPrice.Price
				}).ToSlice(&hotelRoomCategories)

				roomCombinations = append(roomCombinations, &RoomCombination{
					HotelPaxRoom:      hotelPaxRoom,
					HotelRoomCategory: hotelRoomCategories[0]})

				roomCheck = true
				break
			}
		}

		if !roomCheck {
			return false, nil
		}
	}

	return true, roomCombinations
}

/*
func mapping_hoteldetail_to_hbe(
	roomCategories []*HotelRoomCategory,
	hotel *Hotel,
	hbeHotel *hbecommon.Hotel,
	los int,
) {
	hbeHotel.HotelId = fmt.Sprintf("%[1]s;%[2]s", hotel.HotelCity.Code, hotel.HotelItemCode.Code)

	hbeHotel.CheapestRoom = &hbecommon.RoomType{}
	roomTypes := []*hbecommon.RoomType{}
	mapping_roomtypedetail_to_hbe(
		roomCategories,
		&roomTypes, los)

	//fmt.Printf("Len of room types = %d\n", len(roomTypes))
	From(roomTypes).OrderBy(func(roomType interface{}) interface{} {
		return roomType.(*hbecommon.RoomType).Rate.PerNight
	}).ToSlice(&roomTypes)

	if len(roomTypes) > 0 {
		hbeHotel.CheapestRoom = roomTypes[0]
		hbeHotel.RoomTypes = roomTypes
	}
}
*/
/*
func mapping_roomtypedetail_to_hbe(
	roomCategories []*HotelRoomCategory,
	roomTypes *[]*hbecommon.RoomType,
	los int,
) {

	for idx, roomCategory := range roomCategories {
		//fmt.Printf("roomCategory = %+v\n", roomCategory)
		roomType := hbecommon.RoomType{
			Taxes:       []*hbecommon.Tax{},
			Surcharges:  []*hbecommon.Surcharge{},
			ShortRef:    ConvertIntToString(idx + 1),
			Ref:         roomCategory.Id,
			Description: roomCategory.Description,
			Rate: &hbecommon.Rate{
				PerNight:     roomCategory.RoomCategoryPrice.Price / float32(los),
				PerNightBase: roomCategory.RoomCategoryPrice.Price / float32(los),
				Total:        roomCategory.RoomCategoryPrice.Price,
			},
			CancellationPolicy:     GenerateCancellationPolicyShort(roomCategory.ChargeConditions.ChargeConditions),
			FreeCancellationPolicy: GetFreeCancelDate(roomCategory.ChargeConditions.ChargeConditions),
		}

		*roomTypes = append(*roomTypes, &roomType)
	}

}*/

func makeBookingContent(hbeBookingRequest *models.BookingRequest, currencyCode string) *AddBookingRequest {

	hbeBookingRequest = AdjustHbeBookingRequest(hbeBookingRequest)

	compoundHotelId := hbeBookingRequest.Hotel.HotelId
	hotelCodes := strings.Split(compoundHotelId, ";")
	BookingItems := &BookingItems{
		BookingItems: []*BookingRequestItem{},
	}
	PaxNames := &PaxNames{}

	idx := 0
	for i, room := range hbeBookingRequest.Hotel.Rooms {

		BookingRequestItem := &BookingRequestItem{
			ItemType: "hotel",
			//ExpectedPrice: hbeBookingRequest.Total / float32(len(hbeBookingRequest.Hotel.Rooms)),
			ItemReference: i + 1,
			ItemCity: &ItemCity{
				Code: hotelCodes[0],
			},
			ItemCode: &ItemCode2{
				Code: hotelCodes[1],
			},
			CheckInDate:  hbeBookingRequest.CheckIn,
			CheckOutDate: hbeBookingRequest.CheckOut,
		}

		PaxIds := []int{}

		for _, guest := range room.Guests {
			idx++
			PaxNames.PaxNames = append(PaxNames.PaxNames, &PaxName{
				PaxId: idx,

				PaxType: func() string {

					if guest.IsAdult {
						return "adult"
					} else {
						return "child"
					}

				}(),

				ChildAge: func() int {

					if guest.IsAdult {
						return 0
					} else {
						return guest.Age
					}

				}(),

				PaxName: guest.FirstName + " " + guest.LastName,
			})
			PaxIds = append(PaxIds, idx)
		}

		hotelRooms := []*HotelRoom{}

		HotelRoom := &HotelRoom{
			Id: room.Ref,
			//Code:   getHotelRoomCode(len(PaxIds)),
			Adults:   room.Adults,
			Children: room.Children,
			Cots:     room.Cots,
			PaxIds:   PaxIds,
		}

		hotelRooms = append(hotelRooms, HotelRoom)

		BookingRequestItem.HotelRooms = hotelRooms

		BookingItems.BookingItems = append(BookingItems.BookingItems, BookingRequestItem)
	}
	/*BookingRequestItem.HotelRooms = &HotelRooms{
		HotelRooms: hotelRooms,
	}*/

	bookingContent := &AddBookingRequest{
		Currency:             currencyCode,
		BookingReference:     hbeBookingRequest.InternalRef, //makeBookingRefernce(),
		BookingDepartureDate: hbeBookingRequest.CheckIn,
		PaxNames:             PaxNames,
		BookingItems:         BookingItems,
	}

	return bookingContent
}

func (m *GtaClient) mapping_bookresponse_to_hbe(
	bookResponse *BookingResponse,
	hbeBookingRequest *models.BookingRequest,
	bookingResponse *models.BookingResponse) {

	const (
		BookingFailureExceptionType1 string = "Booking failed (Component Failure)"
		BookingFailureExceptionType2 string = "Failed to book third party component"
	)

	bookingResult := bookResponse.BookingResponseData

	if bookingResult == nil {
		return
	}

	if strings.TrimSpace(bookingResult.BookingStatus.Code) == "C" {
		bookingResponse.BookingStatus = models.BookingStatusConfirmedEnum

		referenceId := ""

		for _, ref := range bookingResult.BookingReferences.BookingReferences {
			if ref.ReferenceSource == "api" {
				referenceId = ref.Value
			}
		}
		bookItem := bookingResult.BookingItems.BookingResponseItems[0]
		bookingResponse.Booking = &models.Booking{
			Ref:                    referenceId,
			ItineraryId:            bookItem.ItemConfirmationReference,
			Total:                  bookItem.ItemPrice.Nett,
			CancellationPolicy:     m.GenerateCancellationPolicyShort(bookItem.ChargeConditions),
			FreeCancellationPolicy: m.GetFreeCancelDate(bookItem.ChargeConditions),
		}
	} else {
		bookingResponse.BookingStatus = models.BookingStatusFailedEnum
		bookingResponse.ErrorMessages = []*models.ErrorMessage{
			&models.ErrorMessage{Message: "Failed to booking reservation"}}
	}
}

func mapping_cancelresponse_to_hbe(
	cancelResponse *CancelResponse,
	hbeBookingCancelRequest *models.BookingCancelRequest,
	bookingCancelResponse *models.BookingCancelResponse) {

	if cancelResponse.BookingResponseData != nil && strings.TrimSpace(cancelResponse.BookingResponseData.BookingStatus.Code) == "X" {
		referenceId := ""
		cancelResult := cancelResponse.BookingResponseData
		for _, ref := range cancelResult.BookingReferences.BookingReferences {
			if ref.ReferenceSource == "client" {
				referenceId = ref.Value
			}
		}

		bookingCancelResponse.Status = "200"
		bookingCancelResponse.Ref = referenceId
	} else {
		bookingCancelResponse.Status = "Failed"
	}
}

func makeBookingRefernce() string {
	//Need to create unique ID...
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("B%s-%x", time.Now().Format("2006010215"), b[0:4])
}

func getHotelRoomCode(guests int) string {
	if guests == 1 {
		return "SB"
	} else if guests == 2 {
		return "DB"
	} else if guests == 3 {
		return "TR"
	} else if guests == 4 {
		return "Q"
	} else {
		return "TB"
	}
}
