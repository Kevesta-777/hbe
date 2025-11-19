package directsupplier

import (
	"roomres/model/directsupplier"
	"roomres/repository"
	"strconv"
	"time"
)

func (m *DirectSupplierAction) CheckBookRoom(request *directsupplier.BookingRequest) *directsupplier.RoomResponse {

	var roomsResponse = m.Room(&directsupplier.RoomRequest{
		PartnerId:  request.PartnerId,
		HotelId:    request.HotelId,
		RoomRef:    request.RoomRef,
		CheckIn:    request.CheckIn,
		Los:        request.Los,
		NumOfRooms: request.NumOfRooms,
		Capacity:   request.Capacity,
	})

	return roomsResponse
}

func (m *DirectSupplierAction) Book(request *directsupplier.BookingRequest) *directsupplier.BookingResponse {

	roomsResponse := m.Room(&directsupplier.RoomRequest{
		PartnerId:  request.PartnerId,
		HotelId:    request.HotelId,
		RoomRef:    request.RoomRef,
		CheckIn:    request.CheckIn,
		Los:        request.Los,
		NumOfRooms: request.NumOfRooms,
		Capacity:   request.Capacity,
	})

	if len(roomsResponse.Rooms) > 0 {

		if m.AllocateRoomAllotments(request.BookingId, roomsResponse.Rooms[0].Id, request.CheckIn, request.Los, request.NumOfRooms) {

			return &directsupplier.BookingResponse{
				Request:                   request,
				Room:                      roomsResponse.Rooms[0],
				BookingStatus:             directsupplier.BookingStatusConfirmed,
				BookingConfirmationNumber: strconv.Itoa(request.BookingId),
			}
		}
	}

	return &directsupplier.BookingResponse{
		Request:                   request,
		BookingStatus:             directsupplier.BookingStatusUnavailable,
		BookingConfirmationNumber: "",
	}
}

func (m *DirectSupplierAction) AllocateRoomAllotments(bookingId, roomId int, checkIn time.Time, los, numOfRooms int) bool {

	allotmentsUsed := []*repository.DsAvailabilityUsed{}

	for i := 0; i < los; i++ {

		allotmentsUsed = append(allotmentsUsed, &repository.DsAvailabilityUsed{
			RoomId:     roomId,
			Date:       checkIn.AddDate(0, 0, i),
			BookingId:  bookingId,
			Allotments: numOfRooms,
			CreatedAt:  time.Now().UTC(),
			UpdatedAt:  time.Now().UTC(),
		})
	}

	for _, allotmentUsed := range allotmentsUsed {

		m.DsAvailabilityUsedRepository.Save(allotmentUsed)
	}

	return true
}
