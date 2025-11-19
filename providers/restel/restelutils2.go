package restel

import "encoding/json"

func DecodeRoomRef(value string) *RoomLine {

	var roomRef RoomLine
	error := json.Unmarshal([]byte(value), &roomRef)
	if error != nil {
		return nil
	}

	return &roomRef
}
