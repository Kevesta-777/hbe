package directsupplier

import (
	"roomres/model/directsupplier"
	"roomres/repository"
	roomresutils "roomres/utils"
	"sort"
	"time"
)

func (m *DirectSupplierAction) Search(request *directsupplier.SearchRequest) *directsupplier.SearchResponse {

	/*
		requestData, _ := json.Marshal(request)
		fmt.Println("directsupplier request", string(requestData))

	*/

	if !m.CheckSearchRequest(request.CheckIn) {

		return &directsupplier.SearchResponse{
			Request: request,
			Items:   []*directsupplier.HotelSearchItem{},
		}
	}

	dateTo := request.CheckIn.AddDate(0, 0, request.Los-1)

	rooms := m.DsRoomRepository.ListByHotelIds(request.PartnerId, request.HotelIds)

	rooms = m.FilterRoomsByCapacity(request.Capacity, rooms)

	rates := m.DsRateRepository.ListByHotelIdsAndDates(
		request.PartnerId, request.HotelIds, request.CheckIn, dateTo, request.Los)

	allotments := m.DsAvailabilityRepository.ListByHotelIdsAndDates(
		request.PartnerId, request.HotelIds, request.CheckIn, dateTo)

	indexedHotels, indexedRooms := m.GroupRooms(rooms)

	m.AllocateRates(request.NumOfRooms, request.Los, indexedRooms, rates)
	m.AllocateAllotments(indexedRooms, allotments)

	indexedHotels = m.ProduceAvailableHotels(indexedHotels, request.Los, request.NumOfRooms)

	m.PrepareHotelRoomPricing(request.Los, request.NumOfRooms, indexedHotels)

	m.PopulateRoomsCancellationPolicy(request.CheckIn, request.Los, indexedHotels)

	m.SortHotelRooms(indexedHotels)

	/*
		responseData, _ := json.Marshal(&directsupplier.SearchResponse{
			Request: request,
			Items:   m.GenerateHotelSearchItems(indexedHotels),
		})
		fmt.Println("directsupplier responseData", string(responseData))

	*/

	return &directsupplier.SearchResponse{
		Request: request,
		Items:   m.GenerateHotelSearchItems(indexedHotels),
	}
}

func (m *DirectSupplierAction) CheckSearchRequest(checkIn time.Time) bool {

	now := roomresutils.GetCurrentLocalCompanyTime()

	if checkIn.AddDate(0, 0, -3).Before(now) {
		return false
	}

	return true
}

func (m *DirectSupplierAction) GenerateHotelSearchItems(indexedHotels map[int][]*directsupplier.Room) []*directsupplier.HotelSearchItem {

	items := []*directsupplier.HotelSearchItem{}

	for i := range indexedHotels {

		firstRoom := indexedHotels[i][0]

		items = append(items, &directsupplier.HotelSearchItem{
			HotelId:      i,
			CheapestRoom: firstRoom,
		})
	}

	return items
}

func (m *DirectSupplierAction) SortHotelRooms(indexedHotels map[int][]*directsupplier.Room) {

	for k := range indexedHotels {

		rooms := indexedHotels[k]

		sort.Slice(rooms, func(i, j int) bool {

			return rooms[i].TotalRate < rooms[j].TotalRate
		})

		indexedHotels[k] = rooms
	}
}

func (m *DirectSupplierAction) PrepareHotelRoomPricing(los, numOfRooms int, indexedHotels map[int][]*directsupplier.Room) {

	for i := range indexedHotels {

		for _, room := range indexedHotels[i] {

			m.PrepareRoomPricing(los, numOfRooms, room)
		}
	}
}

func (m *DirectSupplierAction) PrepareRoomPricing(los, numOfRooms int, room *directsupplier.Room) {

	room.TotalRate = -m.GetLongStayDiscount(los, numOfRooms, room)

	room.AverageDailyRate = 0

	for _, rate := range room.Rates {

		room.TotalRate += rate.Value
	}

	room.AverageDailyRate = room.TotalRate / len(room.Rates)
}

func (m *DirectSupplierAction) GetLongStayDiscount(los, numOfRooms int, room *directsupplier.Room) int {

	return (los / repository.DSLongStayDays) * numOfRooms * room.LongStayDiscount * 100
}

func (m *DirectSupplierAction) PopulateHotelRoomRefs(indexedHotels map[int][]*directsupplier.Room) {

	for i := range indexedHotels {

		for _, room := range indexedHotels[i] {

			m.PopulateRoomRefs(room)
		}
	}
}

func (m *DirectSupplierAction) PopulateRoomRefs(room *directsupplier.Room) {

	room.Ref = (&directsupplier.RoomRef{
		Id:         room.Id,
		Meal:       room.Meal,
		Refundable: room.Refundable,
	}).EncodeToString()
}

func (m *DirectSupplierAction) PopulateRoomsCancellationPolicy(checkIn time.Time, los int, indexedHotels map[int][]*directsupplier.Room) {

	for i := range indexedHotels {

		for _, room := range indexedHotels[i] {

			room.Refundable = m.IsRoomRefundable(checkIn, room)

			if room.Refundable {
				room.CancellationPolicy = m.GenerateCancellationPolicy(checkIn, los, room.CancellationDeadlineThreshold, room.TotalRate)
			}
		}
	}
}

func (m *DirectSupplierAction) IsRoomRefundable(checkIn time.Time, room *directsupplier.Room) bool {

	now := roomresutils.GetCurrentLocalCompanyTime()

	return room.Refundable && checkIn.Add(-time.Hour*time.Duration(room.CancellationDeadlineThreshold)).After(now)
}

func (m *DirectSupplierAction) GenerateCancellationPolicy(checkIn time.Time, los int, cancellationDeadlineTreshold int, totalValue int) *directsupplier.CancellationPolicy {

	return &directsupplier.CancellationPolicy{
		Items: []*directsupplier.CancellationPolicyItem{
			&directsupplier.CancellationPolicyItem{
				DateFrom:     checkIn.Add(-time.Hour * time.Duration(cancellationDeadlineTreshold)),
				TotalPenalty: totalValue,
			},
		},
	}
}

func (m *DirectSupplierAction) ProduceAvailableHotels(indexedHotels map[int][]*directsupplier.Room, los, numOfRooms int) map[int][]*directsupplier.Room {

	indexedAvailableHotels := map[int][]*directsupplier.Room{}

	for i := range indexedHotels {

		availableRooms := []*directsupplier.Room{}

		for _, room := range indexedHotels[i] {

			if m.CheckRoomAvailability(room, los, numOfRooms) {
				availableRooms = append(availableRooms, room)
			}
		}

		if len(availableRooms) > 0 {
			indexedAvailableHotels[i] = availableRooms
		}
	}

	return indexedAvailableHotels
}

func (m *DirectSupplierAction) CheckRoomAvailability(room *directsupplier.Room, los, numOfRooms int) bool {

	if len(room.Rates) != los {
		return false
	}

	if len(room.Allotments) != los {
		return false
	}

	for _, allotment := range room.Allotments {

		if allotment.Value < numOfRooms {
			return false
		}
	}

	return true
}

func (m *DirectSupplierAction) AllocateRates(numOfRooms, los int, indexedRooms map[int][]*directsupplier.Room, rates []*repository.DsRate) {

	for _, rate := range rates {

		if rooms, ok := indexedRooms[rate.RoomId]; ok {

			for _, room := range rooms {

				if room.Meal && room.Refundable {

					if !rate.Meal || !rate.Flexible {
						continue
					}

					// check meal flexible rate and then add
					room.Rates = append(room.Rates, &directsupplier.Rate{
						Date:  rate.DateFrom,
						Value: (rate.Rate + rate.MealPremium + rate.FlexiblePremium) * numOfRooms,
					})

					continue
				}

				if room.Meal {

					if !rate.Meal {
						continue
					}

					// check meal rate and then add
					room.Rates = append(room.Rates, &directsupplier.Rate{
						Date:  rate.DateFrom,
						Value: (rate.Rate + rate.MealPremium) * numOfRooms,
					})
					continue
				}

				if room.Refundable {

					if !rate.Flexible {
						continue
					}

					// check flexible rate and then add
					room.Rates = append(room.Rates, &directsupplier.Rate{
						Date:  rate.DateFrom,
						Value: (rate.Rate + rate.FlexiblePremium) * numOfRooms,
					})
					continue
				}

				room.Rates = append(room.Rates, &directsupplier.Rate{
					Date:  rate.DateFrom,
					Value: rate.Rate * numOfRooms,
				})
			}
		}
	}
}

func (m *DirectSupplierAction) AllocateAllotments(indexedRooms map[int][]*directsupplier.Room, allotments []*repository.DsAvailability) {

	for _, allotment := range allotments {

		if rooms, ok := indexedRooms[allotment.RoomId]; ok {

			for _, room := range rooms {

				room.Allotments = append(room.Allotments, &directsupplier.Allotment{
					Date:  allotment.Date,
					Value: allotment.Allotments,
				})
			}
		}
	}
}

func (m *DirectSupplierAction) FilterRoomsByCapacity(capacity *directsupplier.RoomCapacity, rooms []*repository.DsRoom) []*repository.DsRoom {

	filteredRooms := []*repository.DsRoom{}

	for _, room := range rooms {

		if m.CheckRoomCapacity(capacity, room) {

			filteredRooms = append(filteredRooms, room)
		}
	}

	return filteredRooms
}

func (m *DirectSupplierAction) CheckRoomCapacity(capacity *directsupplier.RoomCapacity, room *repository.DsRoom) bool {

	if capacity.Adults+capacity.Children > room.MaxOccupancy {
		return false
	}

	actualAdults := capacity.Adults
	actualChildren := 0

	for _, age := range capacity.ChildrenAges {

		if age <= room.ChildAgePolicy {
			actualChildren++
		} else {
			actualAdults++
		}
	}

	if capacity.Adults > room.MaxAdults {
		return false
	}

	if capacity.Children > room.MaxChildren {
		return false
	}

	return true
}

func (m *DirectSupplierAction) GroupRooms(rooms []*repository.DsRoom) (
	indexedHotels map[int][]*directsupplier.Room,
	indexedRooms map[int][]*directsupplier.Room) {

	indexedHotels = map[int][]*directsupplier.Room{}
	indexedRooms = map[int][]*directsupplier.Room{}

	for _, room := range rooms {

		if _, ok := indexedRooms[room.Id]; !ok {

			indexedRooms[room.Id] = []*directsupplier.Room{}
		}

		for _, meal := range []bool{false, true} {

			for _, refundable := range []bool{false, true} {

				indexedRooms[room.Id] = append(indexedRooms[room.Id], &directsupplier.Room{
					Id:                            room.Id,
					Name:                          room.Name,
					Meal:                          meal,
					MealName:                      room.MealName,
					Refundable:                    refundable,
					CancellationDeadlineThreshold: room.CancellationDeadlineThreshold,
					LongStayDiscount:              room.LongStayDiscount,
					Notes:                         room.RoomNote,
					Rates:                         []*directsupplier.Rate{},
					Allotments:                    []*directsupplier.Allotment{},
				})
			}
		}

		if _, ok := indexedHotels[room.HotelId]; !ok {

			indexedHotels[room.HotelId] = []*directsupplier.Room{}
		}

		indexedHotels[room.HotelId] = append(indexedHotels[room.HotelId], indexedRooms[room.Id]...)
	}

	return
}
