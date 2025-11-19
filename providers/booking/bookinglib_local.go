package booking

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"

	"roomres/repository"
	"roomres/utils"

	. "github.com/ahmetb/go-linq"
)

const (
	BookingHotelPrefix string = "bkn_"

	BookingProviderId int = 17
)

func getHotelIds(hotelSearchRequest *models.HotelSearchRequest) []string {
	hotelIds := []string{}
	for _, hotelId := range hotelSearchRequest.HotelIds {
		hotelIds = append(hotelIds, utils.ExtractSupplierHotelId(BookingHotelPrefix, hotelId))
	}

	return hotelIds
}

func mapping_hbe_to_searchblockrequest(hotelSearchRequest *models.HotelSearchRequest) *SearchBlockRequest {
	request := &SearchBlockRequest{
		CheckIn:  hotelSearchRequest.CheckIn,
		CheckOut: hotelSearchRequest.CheckOut,
	}

	roomRequests := []*RoomRequest{}

	for _, requestRoom := range hotelSearchRequest.RequestedRooms {
		roomRequest := &RoomRequest{
			Adults:   requestRoom.Adults,
			Children: requestRoom.Children,
		}
		for _, childAge := range requestRoom.ChildAges {
			roomRequest.Ages = append(roomRequest.Ages, childAge.Age)
		}

		roomRequests = append(roomRequests, roomRequest)
	}

	request.Rooms = roomRequests

	for _, hotelId := range hotelSearchRequest.HotelIds {
		rawHotelId := utils.ExtractSupplierHotelId(BookingHotelPrefix, hotelId)
		request.HotelIds = append(request.HotelIds, rawHotelId)
	}

	if hotelSearchRequest.SpecificRoomRefs != nil {
		for _, specialRoomRef := range hotelSearchRequest.SpecificRoomRefs {
			roomRef := &RoomRef{}
			err := json.Unmarshal([]byte(specialRoomRef), roomRef)
			if err == nil {
				request.BlockIds = append(request.BlockIds, roomRef.BlockId)
			}
		}
	}

	return request
}

func mapping_hbe_to_searchhotelrequest(hotelSearchRequest *models.HotelSearchRequest) *SearchHotelRequest {
	request := &SearchHotelRequest{
		CheckIn:  hotelSearchRequest.CheckIn,
		CheckOut: hotelSearchRequest.CheckOut,
	}

	roomRequests := []*RoomRequest{}

	for _, requestRoom := range hotelSearchRequest.RequestedRooms {
		roomRequest := &RoomRequest{
			Adults:   requestRoom.Adults,
			Children: requestRoom.Children,
		}
		for _, childAge := range requestRoom.ChildAges {
			roomRequest.Ages = append(roomRequest.Ages, childAge.Age)
		}

		roomRequests = append(roomRequests, roomRequest)
	}

	request.Rooms = roomRequests

	for _, hotelId := range hotelSearchRequest.HotelIds {
		rawHotelId := utils.ExtractSupplierHotelId(BookingHotelPrefix, hotelId)
		request.HotelIds = append(request.HotelIds, rawHotelId)
	}
	return request
}

func mapping_hotel_to_hbe(
	commissionProvider models.ICommissionProvider,
	repositoryFactory *repository.RepositoryFactory,
	hbeHotelSearchRequest *models.HotelSearchRequest,
	hotelItem *HotelItem,
	hbeHotel *models.Hotel,
	los int,
	settings *BookingSettings,
) {
	hbeHotel.HotelId = fmt.Sprintf("%s%d", BookingHotelPrefix, hotelItem.HotelId)
	hbeRoomTypes := []*models.RoomType{}

	//roomCount := hotelItem.RoomCriteria.RoomCount
	//fmt.Printf("hotelItem.RoomTypes = %d\n", len(hotelItem.RoomTypes))
	for _, Room := range hotelItem.Rooms {
		hbeRoomType := &models.RoomType{}

		total := Room.Price

		hbeRoomType.Rate = &models.Rate{
			PerNight:         total / float32(los),
			PerNightBase:     total / float32(los),
			CurrecyCode:      hotelItem.HotelCurrencyCode,
			NightlyRateTotal: total,
			Total:            total,
		}

		roomRef := &RoomRef{
			BlockId: Room.BlockId,
			RoomId:  Room.RoomId,
		}

		hbeRoomType.Description = Room.RoomName
		hbeRoomType.NormalBeddingOccupancy = Room.Adults + len(Room.Children)

		str, _ := json.Marshal(roomRef)
		hbeRoomType.Ref = string(str)
		hbeRoomType.ShortRef = Room.BlockId
		hbeRoomType.OriginalRoomCode = Room.BlockId
		hbeRoomType.NonRefundable = !Room.Refundable
		// if hbeHotelSearchRequest.Details == true {
		// 	hbeRoomType.Nights = los

		// 	hbeRoomType.BoardTypeText = GenerateBoardText(Room.MealPlan)
		// 	hbeRoomType.Breakfast = IsBreakfast(Room.MealPlan)

		// 	if Room.CancelPolicy != nil {
		// 		cancellableDeadline := ""
		// 		hbeRoomType.CancellationPolicy, cancellableDeadline = GenerateCancellationPolicyShort(commissionProvider, Room.CancelPolicy, hbeHotelSearchRequest.CheckIn, total, los)
		// 		hbeRoomType.FreeCancellationPolicy = GetFreeCancelDate(Room.CancelPolicy, hbeHotelSearchRequest.CheckIn)

		// 		if hbeRoomType.FreeCancellationPolicy != "" {
		// 			hbeRoomType.NonRefundable = false
		// 			if cancellableDeadline != "" {
		// 				hbeRoomType.CancellationDeadline = ConvertToISODate(cancellableDeadline)
		// 			}
		// 		}
		// 	}

		// 	if Room.Fees != nil {
		// 		hbeRoomType.Taxes = []*hbecommon.Tax{}

		// 		for _, fee := range Room.Fees {
		// 			amount := float32(0.0)
		// 			if fee.Fee.AmountType == "Percent" {
		// 				amount = fee.Fee.Amount * total / 100.0
		// 			} else {
		// 				amount = fee.Fee.Amount
		// 			}

		// 			hbeRoomType.Taxes = append(hbeRoomType.Taxes, &hbecommon.Tax{
		// 				Type:   fee.Fee.Type,
		// 				Amount: amount,
		// 				Name:   fee.Fee.Name,
		// 			})
		// 		}
		// 	}

		// 	//allocate room notes
		// 	hbeRoomType.Notes = productRemarkRepository.GetProductRemarkForRoom(hbeHotelSearchRequest.ProviderId, hbeHotel.HotelId, roomRef.RateId)
		// }

		hbeRoomTypes = append(hbeRoomTypes, hbeRoomType)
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
	}
}

func mapping_block_to_hbe(
	commissionProvider models.ICommissionProvider,
	repositoryFactory *repository.RepositoryFactory,
	hbeHotelSearchRequest *models.HotelSearchRequest,
	hotelItem *BlockItem,
	hbeHotel *models.Hotel,
	los int,
	settings *BookingSettings,
) {
	hbeHotel.HotelId = fmt.Sprintf("%s%d", BookingHotelPrefix, hotelItem.HotelId)
	hbeRoomTypes := []*models.RoomType{}

	for _, Block := range hotelItem.Blocks {
		hbeRoomType := &models.RoomType{}

		total := Block.MinPrice.Price

		hbeRoomType.Rate = &models.Rate{
			PerNight:         total / float32(los),
			PerNightBase:     total / float32(los),
			CurrecyCode:      Block.MinPrice.Currency,
			NightlyRateTotal: total,
			Total:            total,
		}

		// roomRef := &RoomRef{
		// 	BlockId: Block.BlockId,
		// 	RoomId:  Block.RoomId,
		// }

		hbeRoomType.Description = Block.Name
		hbeRoomType.NormalBeddingOccupancy = Block.MaxOccupancy

		//str, _ := json.Marshal(roomRef)
		hbeRoomType.Ref = Block.BlockId //string(str)
		hbeRoomType.ShortRef = Block.BlockId
		hbeRoomType.OriginalRoomCode = Block.BlockId
		hbeRoomType.NonRefundable = true
		if hbeHotelSearchRequest.Details == true {
			hbeRoomType.Nights = los

			hbeRoomType.BoardTypeText = Block.MealplanDescription
			hbeRoomType.Breakfast = Block.BreakfastIncluded

			if Block.CancellationInfo != nil {
				cancellableDeadline := ""
				hbeRoomType.CancellationPolicy, cancellableDeadline = GenerateCancellationPolicyShort(commissionProvider, Block.CancellationInfo, hbeHotelSearchRequest.CheckIn, total, los)
				hbeRoomType.FreeCancellationPolicy = GetFreeCancelDate(Block.CancellationInfo)
				hbeRoomType.CancellationDeadline = cancellableDeadline

				if hbeRoomType.CancellationDeadline != "" {
					hbeRoomType.NonRefundable = false
				}
			}

			if Block.MinPrice.ExtraChargesBreakdown != nil {
				hbeRoomType.Taxes = []*models.Tax{}

				for _, extraCharge := range Block.MinPrice.ExtraChargesBreakdown.ExtraCharges {
					hbeRoomType.Taxes = append(hbeRoomType.Taxes, &models.Tax{
						Type:   extraCharge.Type,
						Amount: extraCharge.Amount,
						Name:   extraCharge.Name,
					})
				}
			}

			//allocate room notes
			hbeRoomType.Notes = Block.RoomDescription
			hbeRoomType.RemainingRooms = Block.NumberOfRoomsLeft
		}

		hbeRoomTypes = append(hbeRoomTypes, hbeRoomType)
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
	}
}
