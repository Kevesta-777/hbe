package hoteldo

import "encoding/json"

func DecodeRoomRef(value string) *RoomRef {

	var roomRef RoomRef
	error := json.Unmarshal([]byte(value), &roomRef)
	if error != nil {
		return nil
	}

	return &roomRef
}

