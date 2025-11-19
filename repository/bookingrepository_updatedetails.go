package repository

import (
	"encoding/json"
	"errors"
	"fmt"
	"roomres/utils"
	"strconv"
)

const (
	BookingDetailsUpdateFlagNotes uint32 = 1 << iota
	BookingDetailsUpdateFlagRooms
	BookingDetailsUpdateFlagBalance
	BookingDetailsDeleteFlagRooms
	BookingDetailsUpdateHotelInfo
	BookingDetailsUpdateBoardType
)

func (m *BookingRepository) UnmarshalBookingDetails(detailsJson string) (map[string]*json.RawMessage, error) {
	var s map[string]*json.RawMessage

	err := json.Unmarshal([]byte(detailsJson), &s)

	return s, err
}

func (m *BookingRepository) MergeBookingDetails(updateFlags uint32, currentBookingDetails map[string]*json.RawMessage, bookingDetails *BookingDetails, roomIndexToDelete int) map[string]*json.RawMessage {

	if updateFlags&BookingDetailsDeleteFlagRooms != 0 {

		/*
			var rawDetail map[string]*json.RawMessage
			resultStr, err := json.Marshal(bookingDetails)

			err = json.Unmarshal(resultStr, &rawDetail)
			if err == nil {
				fmt.Println("currentBookingDetails:", rawDetail)
			}

			currentBookingDetails = rawDetail

		*/

		var roomsRaw []map[string]*json.RawMessage

		err := json.Unmarshal(*currentBookingDetails["rooms"], &roomsRaw)

		if err == nil {

			var roomsRawToInclude []map[string]*json.RawMessage

			for i := range roomsRaw {

				if i != roomIndexToDelete {
					roomsRawToInclude = append(roomsRawToInclude, roomsRaw[i])
				}
			}

			roomsRaw = roomsRawToInclude

			roomsRawBytes, errRoomsRawBytes := json.Marshal(roomsRaw)

			if errRoomsRawBytes == nil {

				roomsRawUpdated := json.RawMessage(roomsRawBytes)

				currentBookingDetails["rooms"] = &roomsRawUpdated
			}
		}
	}

	if updateFlags&BookingDetailsUpdateFlagNotes != 0 {

		currentBookingDetails["notes"] = utils.GenerateRawMessageString(bookingDetails.Notes)
	}

	if updateFlags&BookingDetailsUpdateHotelInfo != 0 {
		currentBookingDetails["hotelName"] = utils.GenerateRawMessageString(bookingDetails.HotelName)
		currentBookingDetails["hotelAddress"] = utils.GenerateRawMessageString(bookingDetails.HotelAddress)

	}

	if updateFlags&BookingDetailsUpdateBoardType != 0 {

		var roomsRaw []map[string]*json.RawMessage

		err := json.Unmarshal(*currentBookingDetails["rooms"], &roomsRaw)

		if err == nil {

			for i := range bookingDetails.Rooms {

				sourceRoom := bookingDetails.Rooms[i]

				roomsRaw[i]["boardType"] = utils.GenerateRawMessageString(sourceRoom.BoardType)
			}
		}

		roomsRawBytes, errRoomsRawBytes := json.Marshal(roomsRaw)

		if errRoomsRawBytes == nil {

			roomsRawUpdated := json.RawMessage(roomsRawBytes)

			currentBookingDetails["rooms"] = &roomsRawUpdated
		}
	}

	if updateFlags&BookingDetailsUpdateFlagBalance != 0 {

		if bookingDetails.Balance != nil {
			currentBookingDetails["balance"] = utils.GenerateRawMessageNumber(fmt.Sprintf("%g", *bookingDetails.Balance))
		} else {
			delete(currentBookingDetails, "balance")
		}
	}

	if updateFlags&BookingDetailsUpdateFlagRooms != 0 {

		var roomsRaw []map[string]*json.RawMessage

		err := json.Unmarshal(*currentBookingDetails["rooms"], &roomsRaw)

		if err == nil {

			for i := range roomsRaw {

				if len(bookingDetails.Rooms) <= i {
					continue
				}

				sourceRoom := bookingDetails.Rooms[i]

				roomsRaw[i]["adults"] = utils.GenerateRawMessageNumber(strconv.Itoa(sourceRoom.Adults))
				roomsRaw[i]["children"] = utils.GenerateRawMessageNumber(strconv.Itoa(sourceRoom.Children))
				roomsRaw[i]["phone"] = utils.GenerateRawMessageString(sourceRoom.Phone)

				var guestsRaw []map[string]*json.RawMessage

				errGuests := json.Unmarshal(*roomsRaw[i]["guests"], &guestsRaw)

				if errGuests != nil {
					continue
				}

				if len(guestsRaw) != len(sourceRoom.Guests) {

					guestsBytes, errGuestsBytes := json.Marshal(sourceRoom.Guests)

					if errGuestsBytes != nil {
						continue
					}

					guestRawUpdated := json.RawMessage(guestsBytes)
					roomsRaw[i]["guests"] = &guestRawUpdated
				} else {

					for j := range guestsRaw {

						if len(sourceRoom.Guests) <= j {
							continue
						}

						sourceGuest := sourceRoom.Guests[j]

						guestsRaw[j]["firstname"] = utils.GenerateRawMessageString(sourceGuest.FirstName)
						guestsRaw[j]["lastname"] = utils.GenerateRawMessageString(sourceGuest.LastName)
						guestsRaw[j]["type"] = utils.GenerateRawMessageString(sourceGuest.Type)

						// to do a data cleaning
						if !sourceGuest.IsChild() && sourceGuest.Age == 0 {
							delete(guestsRaw[j], "age")
						} else {
							guestsRaw[j]["age"] = utils.GenerateRawMessageNumber(strconv.Itoa(sourceGuest.Age))
						}
					}
					guestsBytes, errGuestsBytes := json.Marshal(guestsRaw)

					if errGuestsBytes != nil {
						continue
					}

					guestRawUpdated := json.RawMessage(guestsBytes)
					roomsRaw[i]["guests"] = &guestRawUpdated
				}

			}

			roomsRawBytes, errRoomsRawBytes := json.Marshal(roomsRaw)

			if errRoomsRawBytes == nil {

				roomsRawUpdated := json.RawMessage(roomsRawBytes)

				currentBookingDetails["rooms"] = &roomsRawUpdated
			}
		}

	}

	return currentBookingDetails
}

func (m *BookingRepository) EncodeBookingDetails(bookingDetails map[string]*json.RawMessage) (string, error) {

	data, err := json.Marshal(bookingDetails)

	return string(data), err
}

func (m *BookingRepository) UpdateBookingDetails(updateFlags uint32, bookingId int, bookingDetails *BookingDetails) error {

	return m.UpdateBookingDetailsAll(updateFlags, bookingId, bookingDetails, 0)
}

func (m *BookingRepository) UpdateBookingDetailsAll(updateFlags uint32, bookingId int, bookingDetails *BookingDetails, roomIndexToDelete int) error {

	var booking = m.Get(bookingId)

	if booking == nil {
		return errors.New("booking")
	}

	if booking.Details == "" || booking.Details == "null" {
		booking.Details = "{}"
	}

	currentBookingDetails, err := m.UnmarshalBookingDetails(booking.Details)

	if err != nil {
		return errors.New("currentBookingDetails")
	}

	updatedBookingDetails := m.MergeBookingDetails(updateFlags, currentBookingDetails, bookingDetails, roomIndexToDelete)

	bookingDetailsJson, errEncode := m.EncodeBookingDetails(updatedBookingDetails)
	fmt.Println("bookingDetailsJson:", bookingDetailsJson)
	if errEncode != nil {
		return errors.New("errEncode" + errEncode.Error())
	}

	ormDb := m.GetConnection()

	errUpdate := ormDb.Exec(`update bookings set details = ? where id = ?`, bookingDetailsJson, bookingId)

	return errUpdate.Error
}
