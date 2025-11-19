package directsupplier

import "roomres/model/directsupplier"

func (m *DirectSupplierAction) Hotel(request *directsupplier.HotelRequest) *directsupplier.HotelResponse {

	if !m.CheckSearchRequest(request.CheckIn) {

		return m.EmptyHotelResponse(request)
	}

	dateTo := request.CheckIn.AddDate(0, 0, request.Los-1)

	rooms := m.DsRoomRepository.ListByHotelIds(request.PartnerId, []int{request.HotelId})

	rooms = m.FilterRoomsByCapacity(request.Capacity, rooms)

	rates := m.DsRateRepository.ListByHotelIdsAndDates(
		request.PartnerId, []int{request.HotelId}, request.CheckIn, dateTo, request.Los)

	allotments := m.DsAvailabilityRepository.ListByHotelIdsAndDates(
		request.PartnerId, []int{request.HotelId}, request.CheckIn, dateTo)

	indexedHotels, indexedRooms := m.GroupRooms(rooms)

	m.AllocateRates(request.NumOfRooms, request.Los, indexedRooms, rates)
	m.AllocateAllotments(indexedRooms, allotments)

	indexedHotels = m.ProduceAvailableHotels(indexedHotels, request.Los, request.NumOfRooms)

	m.PrepareHotelRoomPricing(request.Los, request.NumOfRooms, indexedHotels)
	m.PopulateHotelRoomRefs(indexedHotels)
	m.PopulateRoomsCancellationPolicy(request.CheckIn, request.Los, indexedHotels)

	m.SortHotelRooms(indexedHotels)

	if rooms, ok := indexedHotels[request.HotelId]; ok {

		return &directsupplier.HotelResponse{
			Request: request,
			Rooms:   rooms,
		}
	}

	return m.EmptyHotelResponse(request)
}

func (m *DirectSupplierAction) EmptyHotelResponse(request *directsupplier.HotelRequest) *directsupplier.HotelResponse {

	return &directsupplier.HotelResponse{
		Request: request,
		Rooms:   []*directsupplier.Room{},
	}
}
