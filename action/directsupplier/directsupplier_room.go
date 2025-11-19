package directsupplier

import "roomres/model/directsupplier"

func (m *DirectSupplierAction) Room(request *directsupplier.RoomRequest) *directsupplier.RoomResponse {

	if !m.CheckSearchRequest(request.CheckIn) {

		return m.EmptyRoomResponse(request)
	}

	roomRef, _ := directsupplier.NewRoomRef(request.RoomRef)

	dateTo := request.CheckIn.AddDate(0, 0, request.Los-1)

	rooms := m.DsRoomRepository.ListByHotelIdRoomIds(request.PartnerId, request.HotelId, []int{roomRef.Id})

	//rooms = m.FilterRoomsByCapacity(request.Capacity, rooms)

	rates := m.DsRateRepository.ListByHotelIdRoomIdsAndDates(
		request.PartnerId, request.HotelId, []int{roomRef.Id}, request.CheckIn, dateTo, request.Los)

	allotments := m.DsAvailabilityRepository.ListByHotelIdRoomIdAndDates(
		request.PartnerId, request.HotelId, []int{roomRef.Id}, request.CheckIn, dateTo)

	indexedHotels, indexedRooms := m.GroupRooms(rooms)

	m.AllocateRates(request.NumOfRooms, request.Los, indexedRooms, rates)
	m.AllocateAllotments(indexedRooms, allotments)

	indexedHotels = m.ProduceAvailableHotels(indexedHotels, request.Los, request.NumOfRooms)

	m.PrepareHotelRoomPricing(request.Los, request.NumOfRooms, indexedHotels)

	indexedHotels = m.FilterRoomsByRef(roomRef, indexedHotels)

	m.PopulateHotelRoomRefs(indexedHotels)

	m.PopulateRoomsCancellationPolicy(request.CheckIn, request.Los, indexedHotels)

	if rooms, ok := indexedHotels[request.HotelId]; ok {

		return &directsupplier.RoomResponse{
			Request: request,
			Rooms:   rooms,
		}
	}

	return m.EmptyRoomResponse(request)
}

func (m *DirectSupplierAction) EmptyRoomResponse(request *directsupplier.RoomRequest) *directsupplier.RoomResponse {

	return &directsupplier.RoomResponse{
		Request: request,
		Rooms:   []*directsupplier.Room{},
	}
}

func (m *DirectSupplierAction) FilterRoomsByRef(roomRef *directsupplier.RoomRef, indexedHotels map[int][]*directsupplier.Room) map[int][]*directsupplier.Room {

	indexedHotelsFiltered := map[int][]*directsupplier.Room{}

	for hotelId, rooms := range indexedHotels {

		for _, room := range rooms {

			if room.IsEqual(roomRef) {

				if _, ok := indexedHotelsFiltered[hotelId]; !ok {
					indexedHotelsFiltered[hotelId] = []*directsupplier.Room{}
				}

				indexedHotelsFiltered[hotelId] = append(indexedHotelsFiltered[hotelId], room)
			}
		}
	}

	return indexedHotelsFiltered
}
