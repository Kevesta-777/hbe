package derby

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"strings"

	"roomres/repository"
	"roomres/utils"

	. "github.com/ahmetb/go-linq"
)

const (
	DerbyHotelPrefix string = "drb_"

	DerbyProviderId int = 15
)

func IsBreakfast(mealPlan string) bool {

	if mealPlan == "" ||
		strings.ToUpper(mealPlan) == "RO" ||
		strings.ToUpper(mealPlan) == "SC" {

		return false
	}

	return true
}

func GenerateBoardText(mealPlan string) string {

	switch strings.ToUpper(mealPlan) {

	case "RO", "SC":
		return ""
	case "BB":
		return "Bed and Breakfast"
	case "HB":
		return "Half Board"
	case "FB":
		return "Full Board"
	case "AL":
		return "All Inclusive (no alcoholic drinks)"
	case "DB":
		return "Dinner Buffet"
	case "BL":
		return "Breakfast and Lunch"
	case "AI":
		return "All Inclusive"
	}

	return ""
}

func getHotelIds(hotelSearchRequest *models.HotelSearchRequest) []string {
	hotelIds := []string{}
	for _, hotelId := range hotelSearchRequest.HotelIds {
		hotelIds = append(hotelIds, utils.ExtractSupplierHotelId(DerbyHotelPrefix, hotelId))
	}

	return hotelIds
}

func mapping_hbe_to_searchrequest(hotelSearchRequest *models.HotelSearchRequest) []*SearchRequest {
	requests := []*SearchRequest{}

	for _, hotelId := range hotelSearchRequest.HotelIds {
		var paxMap map[string]*RoomCriteria = map[string]*RoomCriteria{}
		for _, requestRoom := range hotelSearchRequest.RequestedRooms {
			key := fmt.Sprintf("%d-%d", requestRoom.Adults, requestRoom.Children)
			if _, ok := paxMap[key]; !ok {
				//do something here
				ages := []int{}
				for _, childAge := range requestRoom.ChildAges {
					ages = append(ages, childAge.Age)
				}

				paxMap[key] = &RoomCriteria{
					RoomCount:  1,
					AdultCount: requestRoom.Adults,
					ChildCount: requestRoom.Children,
					ChildAges:  ages,
				}
			} else {
				paxMap[key].RoomCount++
			}
		}

		for _, pax := range paxMap {
			searchRequest := &SearchRequest{}
			searchRequest.HotelId = utils.ExtractSupplierHotelId(DerbyHotelPrefix, hotelId)
			searchRequest.StayRange = &StayRange{
				CheckIn:  hotelSearchRequest.CheckIn,
				CheckOut: hotelSearchRequest.CheckOut,
			}

			searchRequest.Iata = "string"
			searchRequest.RoomCriteria = pax
			requests = append(requests, searchRequest)
		}
	}

	return requests
}

func mapping_hbe_to_searchmultirequest(hotelSearchRequest *models.HotelSearchRequest, supplierId string) []*SearchMultipleRequest {
	requests := []*SearchMultipleRequest{}

	var paxMap map[string]*RoomCriteria = map[string]*RoomCriteria{}
	for _, requestRoom := range hotelSearchRequest.RequestedRooms {
		key := fmt.Sprintf("%d-%d", requestRoom.Adults, requestRoom.Children)
		if _, ok := paxMap[key]; !ok {
			//do something here
			ages := []int{}
			for _, childAge := range requestRoom.ChildAges {
				ages = append(ages, childAge.Age)
			}

			paxMap[key] = &RoomCriteria{
				RoomCount:  1,
				AdultCount: requestRoom.Adults,
				ChildCount: requestRoom.Children,
				ChildAges:  ages,
			}
		} else {
			paxMap[key].RoomCount++
		}
	}

	for _, pax := range paxMap {
		searchRequest := &SearchMultipleRequest{}
		searchRequest.StayRange = &StayRange{
			CheckIn:  hotelSearchRequest.CheckIn,
			CheckOut: hotelSearchRequest.CheckOut,
		}

		searchRequest.Iata = "string"
		searchRequest.RoomCriteria = pax
		searchRequest.Hotels = []*HotelRequest{}
		for _, hotelId := range hotelSearchRequest.HotelIds {
			searchRequest.Hotels = append(searchRequest.Hotels, &HotelRequest{
				HotelId:    utils.ExtractSupplierHotelId(DerbyHotelPrefix, hotelId),
				SupplierId: supplierId,
				Status:     "Actived",
			})
		}
		requests = append(requests, searchRequest)
	}

	return requests
}

func mapping_hotel_to_hbe(
	commissionProvider models.ICommissionProvider,
	repositoryFactory *repository.RepositoryFactory,
	hbeHotelSearchRequest *models.HotelSearchRequest,
	hotelItem *SearchResponse,
	hbeHotel *models.Hotel,
	los int,
	settings *DerbySettings,
) {

	hbeHotel.HotelId = fmt.Sprintf("%s%s", DerbyHotelPrefix, hotelItem.HotelId)
	hbeRoomTypes := []*models.RoomType{}

	//roomCount := hotelItem.RoomCriteria.RoomCount
	//fmt.Printf("hotelItem.RoomTypes = %d\n", len(hotelItem.RoomTypes))
	for _, Room := range hotelItem.RoomRates {
		hbeRoomType := &models.RoomType{}

		var total float32 = 0.0
		var beforeTaxTotal float32 = 0.0
		for _, amt := range Room.AmountBeforeTax {
			beforeTaxTotal += amt
		}

		if Room.AmountAfterTax != nil {
			for _, amt := range Room.AmountAfterTax {
				total += amt
			}
		} else {
			total = beforeTaxTotal
		}

		//total = float32(roomCount) * total

		hbeRoomType.Rate = &models.Rate{
			PerNight:         total / float32(los),
			PerNightBase:     total / float32(los),
			CurrecyCode:      Room.Currency,
			NightlyRateTotal: total,
			Total:            total,
		}

		roomRef := &RoomRef{
			RoomId:          Room.RoomId,
			RateId:          Room.RateId,
			Currency:        Room.Currency,
			MealPlan:        Room.MealPlan,
			AmountBeforeTax: Room.AmountBeforeTax,
			AmountAfterTax:  Room.AmountAfterTax,
		}

		var roomInfo *RoomInfo = nil
		for _, room := range hotelItem.Rooms {
			if room.RoomId == Room.RoomId {
				roomInfo = room
				break
			}
		}

		if roomInfo != nil {
			// roomRef.RoomName = roomInfo.RoomName
			// roomRef.RateName = roomInfo.RateName
			roomRef.Occupancy = roomInfo.Occupancy
			hbeRoomType.Description = roomInfo.RoomName

			if roomInfo.Occupancy != nil {
				hbeRoomType.NormalBeddingOccupancy = roomInfo.Occupancy.MaxOccupancy
			}
		}

		//hbeRoomType.NormalBeddingOccupancy = hotelItem.RoomCriteria.AdultCount + hotelItem.RoomCriteria.ChildCount
		productRemarkRepository := repositoryFactory.CreateProductRemarkRepository()

		//check special refs
		if hbeHotelSearchRequest.Details == true && hbeHotelSearchRequest.SpecificRoomRefs != nil && len(hbeHotelSearchRequest.SpecificRoomRefs) > 0 {
			var isMatched = false

			for _, roomRefStr := range hbeHotelSearchRequest.SpecificRoomRefs {
				var specialRoomRef SpecialRoomRef
				err := json.Unmarshal([]byte(roomRefStr), &specialRoomRef)
				if err == nil {
					if specialRoomRef.RoomId != "" && specialRoomRef.RoomId != Room.RoomId {
						continue
					}
					if specialRoomRef.RateId != "" && specialRoomRef.RateId != Room.RateId {
						continue
					}
					if specialRoomRef.MealPlan != "" && specialRoomRef.MealPlan != Room.MealPlan {
						continue
					}
					if specialRoomRef.Currency != "" && specialRoomRef.Currency != Room.Currency {
						continue
					}

					isMatched = true
					break
				}
			}

			if !isMatched {
				continue
			}

			//populate hotel notes
			hbeHotel.Notes = productRemarkRepository.GetProductRemark(hbeHotelSearchRequest.ProviderId, hbeHotel.HotelId, roomRef.RateId)
		}

		str, _ := json.Marshal(roomRef)
		hbeRoomType.Ref = string(str)
		hbeRoomType.ShortRef = roomRef.RateId //fmt.Sprintf("%d", i)
		hbeRoomType.OriginalRoomCode = roomRef.RateId
		hbeRoomType.NonRefundable = true
		if hbeHotelSearchRequest.Details == true {
			hbeRoomType.Nights = los

			hbeRoomType.BoardTypeText = GenerateBoardText(Room.MealPlan)
			hbeRoomType.Breakfast = IsBreakfast(Room.MealPlan)

			if Room.CancelPolicy != nil {
				cancellableDeadline := ""
				hbeRoomType.CancellationPolicy = GenerateCancellationPolicyShort(commissionProvider, Room.CancelPolicy, hbeHotelSearchRequest.CheckIn, total, los)
				hbeRoomType.FreeCancellationPolicy, cancellableDeadline = GetFreeCancelDate(Room.CancelPolicy, hbeHotelSearchRequest.CheckIn)

				if hbeRoomType.FreeCancellationPolicy != "" {
					hbeRoomType.NonRefundable = false
					if cancellableDeadline != "" {
						hbeRoomType.CancellationDeadline = ConvertToISODate(cancellableDeadline)
					}
				}
			}

			if Room.Fees != nil {
				hbeRoomType.Taxes = []*models.Tax{}

				for _, fee := range Room.Fees {
					amount := float32(0.0)
					if fee.Fee.AmountType == "Percent" {
						amount = fee.Fee.Amount * total / 100.0
					} else {
						amount = fee.Fee.Amount
					}

					hbeRoomType.Taxes = append(hbeRoomType.Taxes, &models.Tax{
						Type:   fee.Fee.Type,
						Amount: amount,
						Name:   fee.Fee.Name,
					})
				}
			}

			//allocate room notes
			hbeRoomType.Notes = productRemarkRepository.GetProductRemarkForRoom(hbeHotelSearchRequest.ProviderId, hbeHotel.HotelId, roomRef.RateId)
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
