package hotelbeds

import (
	"encoding/json"
	"fmt"
	"roomres/model/hotelbeds"
)

func (m *HotelbedsContentAction) ListRoomTypes() []*hotelbeds.RoomType {

	roomTypes := []*hotelbeds.RoomType{}

	lastTo := 1

	for true {

		err, data := m.HotelbedsClientAction.SendContentRequest(&hotelbeds.Request{
			ContentUrl: m.HotelbedsClientAction.Settings.ContentRoomTypes,
			From:       lastTo,
			To:         lastTo + RoomTypesBatchSize,
		})

		if err != nil {
			fmt.Println("error", err, string(data))
			break
		}

		var roomTypesResponse *hotelbeds.RoomTypesResponse

		parsingError := json.Unmarshal(data, &roomTypesResponse)

		if parsingError != nil {

			fmt.Println("Parsing Error", parsingError)
			break
		}

		if roomTypesResponse == nil || len(roomTypesResponse.RoomTypes) == 0 {
			break
		}

		roomTypes = append(roomTypes, roomTypesResponse.RoomTypes...)
		lastTo += RoomTypesBatchSize
	}

	return roomTypes
}

func (m *HotelbedsContentAction) MapRoomTypes() map[string]*hotelbeds.RoomType {

	mapRoomTypes := map[string]*hotelbeds.RoomType{}

	for _, roomType := range m.ListRoomTypes() {

		//fmt.Print(roomType.Code, " ")

		mapRoomTypes[roomType.Code] = roomType
	}

	return mapRoomTypes
}
