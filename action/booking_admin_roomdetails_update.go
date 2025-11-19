package action

import (
	"bytes"
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"time"
)

func (m *BookingAction) UpdateBookingRoomDetails(request *model.BookingUpdateRoomDetailsRequest) *model.BookingUpdateRoomDetailsResponse {

	var booking = m.BookingRepository.Get(request.BookingId)

	if booking == nil {
		return &model.BookingUpdateRoomDetailsResponse{ReturnCode: 0}
	}

	var updateNotes bytes.Buffer

	rooms := []*repository.BookingRoom{}

	for i, room := range request.Rooms {

		if i >= len(booking.BookingDetails.Rooms) {
			continue
		}

		roomToUpdate := booking.BookingDetails.Rooms[i]

		var updateRoomNotes bytes.Buffer

		if roomToUpdate.Adults != room.Adults {

			updateRoomNotes.WriteString(fmt.Sprintf("- Adults: %d => %d \n", roomToUpdate.Adults, room.Adults))
		}

		if roomToUpdate.Children != room.Children {

			updateRoomNotes.WriteString(fmt.Sprintf("- Children: %d => %d \n", roomToUpdate.Children, room.Children))
		}

		if roomToUpdate.Phone != room.Phone {

			updateRoomNotes.WriteString(fmt.Sprintf("- Phone: %s => %s \n", roomToUpdate.Phone, room.Phone))
		}

		roomToUpdate.Adults = room.Adults
		roomToUpdate.Children = room.Children
		roomToUpdate.Phone = room.Phone
		var updateRoomGuestNotes bytes.Buffer
		if len(room.Guests) != len(roomToUpdate.Guests) {
			roomToUpdate.Guests = []*repository.BookingRoomGuest{}
			for _, guestFromFront := range room.Guests {
				temp := &repository.BookingRoomGuest{
					Type:      guestFromFront.Type,
					FirstName: guestFromFront.FirstName,
					LastName:  guestFromFront.LastName,
					Age:       guestFromFront.Age,
				}
				roomToUpdate.Guests = append(roomToUpdate.Guests, temp)
			}
			updateNotes.WriteString(fmt.Sprintf("Guests added/removed"))
		} else {

			for j, guest := range room.Guests {

				if j >= len(roomToUpdate.Guests) {
					continue

				} else {

					guestToUpdate := roomToUpdate.Guests[j]

					if guestToUpdate.Type != guest.Type {

						updateRoomGuestNotes.WriteString(fmt.Sprintf("-- Type: %s => %s \n", guestToUpdate.Type, guest.Type))
					}
					if guestToUpdate.FirstName != guest.FirstName {

						updateRoomGuestNotes.WriteString(fmt.Sprintf("-- FirstName: %s => %s \n", guestToUpdate.FirstName, guest.FirstName))
					}
					if guestToUpdate.LastName != guest.LastName {

						updateRoomGuestNotes.WriteString(fmt.Sprintf("-- LastName: %s => %s \n", guestToUpdate.LastName, guest.LastName))
					}
					if guestToUpdate.Age != guest.Age {

						updateRoomGuestNotes.WriteString(fmt.Sprintf("-- Age: %d => %d \n", guestToUpdate.Age, guest.Age))
					}

					guestToUpdate.Type = guest.Type
					guestToUpdate.FirstName = guest.FirstName
					guestToUpdate.LastName = guest.LastName
					guestToUpdate.Age = guest.Age
				}
				if updateRoomGuestNotes.Len() > 0 {
					updateRoomNotes.WriteString(fmt.Sprintf("- Guest #%d:\n%s", j+1, updateRoomGuestNotes.String()))
				}
			}
		}

		if updateRoomNotes.Len() > 0 {
			updateNotes.WriteString(fmt.Sprintf("Room #%d:\n%s", i+1, updateRoomNotes.String()))
		}

		rooms = append(rooms, roomToUpdate)

	}

	booking.BookingDetails.Rooms = rooms
	if updateNotes.Len() > 0 {
		bookingUpdateNote := fmt.Sprintf("updated room details: \n%s", updateNotes.String())

		userName := fmt.Sprintf("%s %s", m.Context.User.FirstName, m.Context.User.LastName)

		bookingUpdateNote = utils.GenerateBookingNote(utils.GetLocalCompanyTime(time.Now().UTC()), userName, bookingUpdateNote)

		booking.BookingDetails.Notes = utils.AppendBookingNote(booking.BookingDetails.Notes, []string{bookingUpdateNote})

		m.BookingRepository.UpdateBookingDetails(
			repository.BookingDetailsUpdateFlagNotes|repository.BookingDetailsUpdateFlagRooms,
			booking.BookingId, booking.BookingDetails)
	}

	return &model.BookingUpdateRoomDetailsResponse{ReturnCode: 1}
}

func (m *BookingAction) DeleteBookingRoom(roomId int, request *model.BookingUpdateRoomDetailsRequest) *model.BookingUpdateRoomDetailsResponse {

	var booking = m.BookingRepository.Get(request.BookingId)

	if booking == nil {
		return &model.BookingUpdateRoomDetailsResponse{ReturnCode: 0}
	}

	var updateNotes bytes.Buffer

	rooms := []*repository.BookingRoom{}

	updateNotes.WriteString(fmt.Sprintf("- Room %d:  DELETED\n", roomId))

	for i := range booking.BookingDetails.Rooms {

		if i != roomId-1 {
			rooms = append(rooms, booking.BookingDetails.Rooms[i])
		}
	}

	booking.BookingDetails.Rooms = rooms

	bookingUpdateNote := fmt.Sprintf("%s", updateNotes.String())

	userName := fmt.Sprintf("%s %s", m.Context.User.FirstName, m.Context.User.LastName)

	bookingUpdateNote = utils.GenerateBookingNote(utils.GetLocalCompanyTime(time.Now().UTC()), userName, bookingUpdateNote)

	booking.BookingDetails.Notes = utils.AppendBookingNote(booking.BookingDetails.Notes, []string{bookingUpdateNote})

	m.BookingRepository.UpdateBookingDetailsAll(
		repository.BookingDetailsDeleteFlagRooms|repository.BookingDetailsUpdateFlagNotes,
		booking.BookingId, booking.BookingDetails, roomId-1)

	return &model.BookingUpdateRoomDetailsResponse{ReturnCode: 1}
}
