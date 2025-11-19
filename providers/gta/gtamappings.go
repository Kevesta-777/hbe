package gta

import (
	"fmt"
	"roomres/hbemodels/models"
	repository "roomres/repository"
	roomresutils "roomres/utils"
	"strconv"
	"strings"
	"time"

	. "github.com/ahmetb/go-linq"
)

func mapping_hbe_to_bookingreportrequest(reportRequestHBE *models.BookingReportRequest, reportRequest *SearchBookingRequest) {

	reportRequest.BookingDateRange = &BookingDateRange{
		DateType: "creation",
		FromDate: reportRequestHBE.BookingDateFrom.Format(roomresutils.LayoutYYYYMMDD),
		ToDate:   reportRequestHBE.BookingDateTo.Format(roomresutils.LayoutYYYYMMDD),
	}
}

func mapping_bookingreportresponse_to_hbe(searchBooking *SearchBooking, searchBookingItem *SearchBookingItemServiceResponse, reportResponseHBE *models.BookingReportResponse) {

	hbeBooking := &models.BookingReport{}

	hbeBooking.Ref = func() string {
		if ref := searchBooking.GetReference("api"); ref != nil {
			return ref.Value
		}
		return ""
	}()

	hbeBooking.InternalRef = func() string {
		if ref := searchBooking.GetReference("client"); ref != nil {
			return ref.Value
		}
		return ""
	}()

	if searchBookingItem.SearchBookingItemResponse == nil {
		return
	}

	if item := From(searchBookingItem.SearchBookingItemResponse.BookingItems).Where(func(item interface{}) bool {
		return strings.ToUpper(item.(*BookingItem).ItemType) == "HOTEL"
	}).First(); item != nil {

		hotelBookingItem := item.(*BookingItem)

		hbeBooking.CheckIn, _ = time.Parse(roomresutils.LayoutYYYYMMDD, hotelBookingItem.CheckIn)
		hbeBooking.CheckOut, _ = time.Parse(roomresutils.LayoutYYYYMMDD, hotelBookingItem.CheckOut)

		hbeBooking.HotelName = hotelBookingItem.HotelName
		hbeBooking.CityName = hotelBookingItem.CityName

		hbeBooking.Total = searchBookingItem.SearchBookingItemResponse.BookingPrice.Gross

		if searchBookingItem.SearchBookingItemResponse.BookingStatus.IsConfirmed() {
			hbeBooking.Status = models.BookingReportStatusConfirmed
		} else {
			hbeBooking.Status = models.BookingReportStatusNotConfirmed
		}

		reportResponseHBE.Bookings = append(reportResponseHBE.Bookings, hbeBooking)
	}
}

func mapping_hbe_to_searchiteminformationrequest(request *models.BookingInfoRequest, hotelMappings []*repository.HotelMapping, searchItemInformationServiceRequest *SearchItemInformationServiceRequest) {

	hotelMapping := hotelMappings[0]

	hotelCodes := strings.Split(hotelMapping.SupplierId, ";")

	searchItemInformationServiceRequest.SearchItemInformationRequest = &SearchItemInformationRequest{}

	searchItemInformationServiceRequest.SearchItemInformationRequest.ItemType = "hotel"
	searchItemInformationServiceRequest.SearchItemInformationRequest.ItemCode = hotelCodes[1]

	searchItemInformationServiceRequest.SearchItemInformationRequest.ItemDestination = &ItemDestination{DestinationType: "city", DestinationCode: hotelCodes[0]}
}

func mapping_searchiteminformationrequest_to_hbe(searchItemInformationServiceResponse *SearchItemInformationServiceResponse, response *models.BookingInfoResponse) {

	if searchItemInformationServiceResponse == nil ||
		len(searchItemInformationServiceResponse.SearchItems) == 0 ||
		searchItemInformationServiceResponse.SearchItems[0].HotelInformation == nil {
		return
	}

	response.HotelPhoneNumber = searchItemInformationServiceResponse.SearchItems[0].HotelInformation.Telephone
}

/*
func mapping_searchresponse_to_hbe_old(
	searchResponse *SearchResponse,
	hotelSearchRequest *hbecommon.HotelSearchRequest,
	hotelSearchResponse *hbecommon.HotelSearchResponse,
) {

	hotelSearchResponse.Hotels = []*hbecommon.Hotel{}

	for _, hotel := range searchResponse.Hotels {

		if ok, roomCombinations := GetRooms(hotelSearchRequest, hotel); ok {

			hbeHotel := &hbecommon.Hotel{}

			mapping_hotel_to_hbe(roomCombinations, hotel, hbeHotel, hotelSearchRequest.GetLos())

			hotelSearchResponse.Hotels = append(hotelSearchResponse.Hotels, hbeHotel)
		}

	}
}*/

func (m *GtaClient) mapping_searchresponse_to_hbe(
	searchResponse *SearchResponse,
	hotelSearchRequest *models.HotelSearchRequest,
	hotelSearchResponse *models.HotelSearchResponse,
) {

	hotelSearchResponse.Hotels = []*models.Hotel{}

	for _, hotel := range searchResponse.Hotels {

		if ok, roomCombinations := GetAllRooms(hotelSearchRequest, hotel); ok {

			if len(roomCombinations) == 0 || len(roomCombinations[0]) == 0 {
				continue
			}

			hbeHotel := &models.Hotel{}

			m.mapping_hotel_to_hbe(hotelSearchRequest.Details, roomCombinations, hotel, hbeHotel, hotelSearchRequest.GetLos())

			hotelSearchResponse.Hotels = append(hotelSearchResponse.Hotels, hbeHotel)
		}

	}
}

type RoomCombination struct {
	HotelPaxRoom      *HotelPaxRoom
	HotelRoomCategory *HotelRoomCategory
}

func GetRooms(hotelSearchRequest *models.HotelSearchRequest, hotel *Hotel) (bool, []*RoomCombination) {

	if len(hotel.HotelPaxRooms) < len(hotelSearchRequest.RequestedRooms) {
		return false, nil
	}

	roomCombinations := []*RoomCombination{}

	for i := 1; i <= len(hotelSearchRequest.RequestedRooms); i++ {

		roomCheck := false
		for _, hotelPaxRoom := range hotel.HotelPaxRooms {
			if hotelPaxRoom.RoomIndex == i && len(hotelPaxRoom.HotelRoomCategories) > 0 {

				var hotelRoomCategories []*HotelRoomCategory

				From(hotelPaxRoom.HotelRoomCategories). /*Where(func(category interface{}) bool {
						return hotelSearchRequest.SpecificRoomRefsOk(category.(*HotelRoomCategory).Id)
					}).*/OrderBy(func(category interface{}) interface{} {
						return category.(*HotelRoomCategory).RoomCategoryPrice.Price
					}).ToSlice(&hotelRoomCategories)

				if len(hotelRoomCategories) == 0 {
					roomCheck = false
					break
				}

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

func GetAllRooms(hotelSearchRequest *models.HotelSearchRequest, hotel *Hotel) (bool, [][]*RoomCombination) {

	if len(hotel.HotelPaxRooms) < len(hotelSearchRequest.RequestedRooms) {
		return false, nil
	}

	roomCombinationsMap := map[string][]*RoomCombination{}

	for i := 1; i <= len(hotelSearchRequest.RequestedRooms); i++ {

		roomCheck := false
		for _, hotelPaxRoom := range hotel.HotelPaxRooms {
			if hotelPaxRoom.RoomIndex == i && len(hotelPaxRoom.HotelRoomCategories) > 0 {

				var hotelRoomCategories []*HotelRoomCategory

				From(hotelPaxRoom.HotelRoomCategories).Where(func(category interface{}) bool {
					return hotelSearchRequest.SpecificRoomRefsOk(category.(*HotelRoomCategory).Id)
				}).OrderBy(func(category interface{}) interface{} {
					return category.(*HotelRoomCategory).RoomCategoryPrice.Price
				}).ToSlice(&hotelRoomCategories)

				if len(hotelRoomCategories) == 0 {
					roomCheck = false
					break
				}

				for _, roomCategory := range hotelRoomCategories {

					if _, ok := roomCombinationsMap[roomCategory.Id]; !ok {
						roomCombinationsMap[roomCategory.Id] = []*RoomCombination{}
					}

					roomCombinationsMap[roomCategory.Id] = append(roomCombinationsMap[roomCategory.Id], &RoomCombination{
						HotelPaxRoom:      hotelPaxRoom,
						HotelRoomCategory: roomCategory})

				}

				roomCheck = true
				break
			}
		}

		if !roomCheck {
			return false, nil
		}
	}

	roomCombinations := [][]*RoomCombination{}

	for _, combinations := range roomCombinationsMap {

		if len(combinations) != len(hotelSearchRequest.RequestedRooms) {
			continue
		}

		roomCombinations = append(roomCombinations, combinations)
	}

	From(roomCombinations).OrderBy(func(arg1 interface{}) interface{} {

		combinations := arg1.([]*RoomCombination)

		total := float32(0.0)

		for _, combination := range combinations {
			total += combination.HotelRoomCategory.RoomCategoryPrice.Price
		}

		return total

	}).ToSlice(&roomCombinations)

	return true, roomCombinations
}

func (m *GtaClient) mapping_hotel_to_hbe_old(
	roomCombinations []*RoomCombination,
	hotel *Hotel,
	hbeHotel *models.Hotel,
	los int,

) {

	hbeHotel.HotelId = fmt.Sprintf("%[1]s;%[2]s", hotel.HotelCity.Code, hotel.HotelItemCode.Code)

	hbeHotel.CheapestRoom = &models.RoomType{}

	m.mapping_roomtype_to_hbe(
		roomCombinations[0].HotelPaxRoom,
		hbeHotel.CheapestRoom, los)

	total := From(roomCombinations).Select(func(roomCombination interface{}) interface{} {
		return roomCombination.(*RoomCombination).HotelRoomCategory.RoomCategoryPrice.Price
	}).SumFloats()

	total = total / float64(los) / float64(len(roomCombinations))

	hbeHotel.CheapestRoom.Rate.PerNight = float32(total)
	hbeHotel.CheapestRoom.Rate.PerNightBase = float32(total)
}

func (m *GtaClient) mapping_hotel_to_hbe(
	details bool,
	roomCombinations [][]*RoomCombination,
	hotel *Hotel,
	hbeHotel *models.Hotel,
	los int,

) {

	hbeHotel.HotelId = fmt.Sprintf("%[1]s;%[2]s", hotel.HotelCity.Code, hotel.HotelItemCode.Code)

	hbeHotel.CheapestRoom = &models.RoomType{}

	m.mapping_roomtype_to_hbe(
		roomCombinations[0][0].HotelPaxRoom,
		hbeHotel.CheapestRoom, los)

	total := From(roomCombinations[0]).Select(func(roomCombination interface{}) interface{} {
		return roomCombination.(*RoomCombination).HotelRoomCategory.RoomCategoryPrice.Price
	}).SumFloats()

	total = total / float64(los) / float64(len(roomCombinations[0]))

	hbeHotel.CheapestRoom.Rate.PerNight = float32(total)
	hbeHotel.CheapestRoom.Rate.PerNightBase = float32(total)

	if !details {
		return
	}

	for i, combination := range roomCombinations {

		hbeRoomType := &models.RoomType{}

		m.mapping_combination_to_hbe_roomtype(i+1, combination, hbeRoomType, los)

		hbeHotel.RoomTypes = append(hbeHotel.RoomTypes, hbeRoomType)
	}

}

func (m *GtaClient) mapping_combination_to_hbe_roomtype(index int, combination []*RoomCombination, hbeRoomType *models.RoomType, los int) {

	hbeRoomType.Taxes = []*models.Tax{}
	hbeRoomType.Surcharges = []*models.Surcharge{}

	roomCategory := combination[0].HotelRoomCategory

	hbeRoomType.ShortRef = strconv.Itoa(index)
	hbeRoomType.Ref = roomCategory.Id

	hbeRoomType.Description = roomCategory.Description

	total := From(combination).Select(func(roomCombination interface{}) interface{} {
		return roomCombination.(*RoomCombination).HotelRoomCategory.RoomCategoryPrice.Price
	}).SumFloats()

	totalPerNight := total / float64(los) / float64(len(combination))

	hbeRoomType.Rate = &models.Rate{}
	hbeRoomType.Rate.PerNight = float32(totalPerNight)
	hbeRoomType.Rate.PerNightBase = float32(totalPerNight)

	hbeRoomType.CancellationPolicy = m.GenerateCancellationPolicyShort(roomCategory.ChargeConditions.ChargeConditions)
	hbeRoomType.FreeCancellationPolicy = m.GetFreeCancelDate(roomCategory.ChargeConditions.ChargeConditions)

	hbeRoomType.CancellationDeadline = m.GenerateCancellationDeadline(roomCategory.ChargeConditions.ChargeConditions)

	hbeRoomType.Breakfast = roomCategory.IncludeBreakfast()
	hbeRoomType.BoardTypeText = roomCategory.GetBoardType()
}

func (m *GtaClient) mapping_roomtype_to_hbe(
	paxRoom *HotelPaxRoom,
	roomType *models.RoomType,
	los int,
) {

	roomType.Taxes = []*models.Tax{}
	roomType.Surcharges = []*models.Surcharge{}

	roomCategory := paxRoom.HotelRoomCategories[0]

	roomType.ShortRef = roomCategory.Id
	roomType.Ref = roomCategory.Id

	roomType.Description = roomCategory.Description

	roomType.Rate = &models.Rate{}
	roomType.Rate.PerNight = roomCategory.RoomCategoryPrice.Price / float32(los)
	roomType.Rate.PerNightBase = roomCategory.RoomCategoryPrice.Price / float32(los)
}

func mapping_hbe_to_SearchHotelPricePaxRequests(hotelsPerBatch int, hotelSearchRequest *models.HotelSearchRequest, requests *[]*SearchHotelPricePaxRequest) {

	hotelSearchRequest = AdjustHbeSearchRequest(hotelSearchRequest)

	destinationGroups := SplitDestinationGroups(hotelsPerBatch, CreateDestinationGroups(hotelSearchRequest.HotelIds))

	for _, destinationGroup := range destinationGroups {

		request := &SearchHotelPricePaxRequest{}

		mapping_hbe_to_SearchHotelPricePaxRequest(hotelSearchRequest, destinationGroup, request)

		*requests = append(*requests, request)
	}
}

func mapping_hbe_to_SearchHotelPricePaxRequest(hotelSearchRequest *models.HotelSearchRequest, destinationGroup *DestinationGroup, request *SearchHotelPricePaxRequest) {

	request.CheckInDate = hotelSearchRequest.CheckIn
	request.CheckOutDate = hotelSearchRequest.CheckOut
	request.IncludePriceBreakdown = &IncludePriceBreakdown{}
	request.IncludeChargeConditions = &IncludeChargeConditions{DateFormatResponse: true}
	request.ImmediateConfirmationOnly = &ImmediateConfirmationOnly{}

	/*
		maxAdults := From(hotelSearchRequest.RequestedRooms).Select(func(requestedRoom interface{}) interface{} {
			return requestedRoom.(hbecommon.RoomRequest).Adults
		}).Max().(int)
	*/

	maxRequestedRoom := hotelSearchRequest.RequestedRooms[0]
	for i := 1; i < len(hotelSearchRequest.RequestedRooms); i++ {

		requestedRoom := hotelSearchRequest.RequestedRooms[i]

		if requestedRoom.Adults > maxRequestedRoom.Adults ||
			requestedRoom.Cots+len(requestedRoom.ChildAges) > maxRequestedRoom.Cots+len(maxRequestedRoom.ChildAges) {

			maxRequestedRoom = requestedRoom
		}
	}

	request.PaxRooms = []*PaxRoom{}
	for i, hbeRequestedRoom := range hotelSearchRequest.RequestedRooms {

		paxRoom := &PaxRoom{}

		mapping_hbe_RequestedRoom(hbeRequestedRoom, paxRoom, i+1, hbeRequestedRoom /*, maxRequestedRoom*/)

		request.PaxRooms = append(request.PaxRooms, paxRoom)
	}

	request.ItemDestination = &ItemDestination{DestinationType: "city", DestinationCode: destinationGroup.DestinationCode}
	request.ItemCodes = []*ItemCode{}

	for _, hotelId := range destinationGroup.HotelIds {

		itemCode := &ItemCode{ItemCodeText: hotelId}

		request.ItemCodes = append(request.ItemCodes, itemCode)
	}
}

func mapping_hbe_RequestedRoom(hbeRequestedRoom *models.RoomRequest, requestedPaxRoom *PaxRoom, index int, maxRequestedRoom *models.RoomRequest) {

	requestedPaxRoom.RoomIndex = index
	requestedPaxRoom.Adults = maxRequestedRoom.Adults //hbeRequestedRoom.Adults
	requestedPaxRoom.Cots = hbeRequestedRoom.Cots

	for _, childAge := range maxRequestedRoom.ChildAges /*hbeRequestedRoom.ChildAges*/ {
		requestedPaxRoom.ChildAges = append(requestedPaxRoom.ChildAges, &ChildAge{Age: childAge.Age})
	}
}

/**
 * From GTA docs - Prices Searches & Bookings for Children.pdf
 * Only a maximum of 2 <Age> elements are allowed inside <ChildAges>
 * If there are more than 2 children, we need to use the youngest 2 as child, and consider
 * the others as adults
 *
 * Because of this, we need to change the guest type of child guests inside a BookingRoom object
 *
 * Ref: http://xml-support.gta-travel.com/gta_xml_api/showthread.php?t=319
 */

func AdjustHbeSearchRequest(hotelSearchRequest *models.HotelSearchRequest) *models.HotelSearchRequest {

	for i, _ := range hotelSearchRequest.RequestedRooms {
		hotelSearchRequest.RequestedRooms[i] = AdjusHbeRoomRequest(AdjusHbeRoomRequestBabyCots(hotelSearchRequest.RequestedRooms[i]))
	}

	return hotelSearchRequest
}

func AdjustHbeBookingRequest(hbeBookingRequest *models.BookingRequest) *models.BookingRequest {

	for i, _ := range hbeBookingRequest.Hotel.Rooms {
		hbeBookingRequest.Hotel.Rooms[i] = AdjustHbeBookingRoom(AdjusHbeBookingRoomBabyCots(hbeBookingRequest.Hotel.Rooms[i]))
	}

	return hbeBookingRequest
}

func AdjusHbeRoomRequestBabyCots(hbeRequestedRoom *models.RoomRequest) *models.RoomRequest {

	if hbeRequestedRoom.Cots > 0 {
		return hbeRequestedRoom
	}

	ages := []*models.ChildAge{}
	cots := 0
	for _, age := range hbeRequestedRoom.ChildAges {

		if age.Age >= MIN_CHILD_AGE {
			ages = append(ages, age)
		} else {
			cots++
		}
	}

	hbeRequestedRoom.ChildAges = ages
	hbeRequestedRoom.Children = len(ages)

	hbeRequestedRoom.Cots = cots

	return hbeRequestedRoom
}

func AdjusHbeRoomRequest(hbeRequestedRoom *models.RoomRequest) *models.RoomRequest {

	ages := []*models.ChildAge{}
	for _, age := range hbeRequestedRoom.ChildAges {
		if age.Age >= MIN_CHILD_AGE {
			ages = append(ages, age)
		}
	}

	if len(ages) > MAX_CHILDREN {

		From(ages).OrderBy(func(arg1 interface{}) interface{} {
			return arg1.(*models.ChildAge).Age
		}).ToSlice(&ages)

		adultAges := ages[2:]
		numChange := len(adultAges)
		hbeRequestedRoom.Adults += numChange
		hbeRequestedRoom.Children -= numChange
		hbeRequestedRoom.ChildAges = ages[:2]
	}

	return hbeRequestedRoom
}

func AdjusHbeBookingRoomBabyCots(hbeBookingRoom *models.BookingRoom) *models.BookingRoom {

	if hbeBookingRoom.Cots > 0 {
		return hbeBookingRoom
	}

	guests := []*models.Guest{}
	cots := 0
	children := 0
	for _, guest := range hbeBookingRoom.Guests {

		if guest.IsAdult || guest.Age >= MIN_CHILD_AGE {
			guests = append(guests, guest)
			if !guest.IsAdult {
				children++
			}
		} else {
			cots++
		}
	}

	hbeBookingRoom.Guests = guests
	hbeBookingRoom.Cots = cots
	hbeBookingRoom.Children = children

	return hbeBookingRoom
}

func AdjustHbeBookingRoom(hbeBookingRoom *models.BookingRoom) *models.BookingRoom {

	guests := []*models.Guest{}
	for _, guest := range hbeBookingRoom.Guests {

		if guest.Age >= MIN_CHILD_AGE {
			guests = append(guests, guest)
		}
	}

	if len(guests) > MAX_CHILDREN {

		From(guests).OrderBy(func(arg1 interface{}) interface{} {
			return arg1.(*models.Guest).Age
		}).ToSlice(&guests)

		adultAges := guests[2:]
		numChange := len(adultAges)
		hbeBookingRoom.Adults += numChange
		hbeBookingRoom.Children -= numChange

		for _, adultAge := range adultAges {
			adultAge.Age = 0
			adultAge.IsAdult = true
		}
	}

	return hbeBookingRoom
}

/*
protected function amendBookingRoomChildrenCount(BookingRoom &$room)
{
	$ages = $room->getChildAges(static::MIN_CHILD_AGE);
	if (count($ages) > static::MAX_CHILDREN) {
		$adultAges = array_splice($ages, 2);
		$numChange = count($adultAges);
		$room->adults += $numChange;
		$room->children -= $numChange;
		$room->setChildAges($ages);

		foreach($room->getGuests() as $guest) {
			if ($guest->type == BookingRoomGuest::TYPE_CHILD && in_array($guest->age, $adultAges)) {
				$guest->type = BookingRoomGuest::TYPE_ADULT;
			}
		}
	}
}

*/
