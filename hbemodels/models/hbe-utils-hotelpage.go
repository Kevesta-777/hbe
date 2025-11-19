package models

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func CompressRoomTypesListForHotelPage(roomTypes []*RoomType) []*RoomType {

	indexedRoomTypes := map[string]*RoomType{}

	for _, roomType := range roomTypes {

		key := fmt.Sprintf("%s|%s|%s|%s",
			roomType.ShortRef,
			strconv.FormatBool(roomType.Breakfast),
			strings.ToLower(roomType.FreeCancellationPolicy),
			strings.ToLower(roomType.BoardTypeText))

		if bestRoomType, ok := indexedRoomTypes[key]; !ok {

			indexedRoomTypes[key] = roomType
		} else {

			if bestRoomType.Rate.PerNight > roomType.Rate.PerNight {

				indexedRoomTypes[key] = roomType
			}
		}
	}

	roomTypesByShortRef := map[string][]*RoomType{}

	for _, roomType := range indexedRoomTypes {

		key := fmt.Sprintf("%s|%s|%s",
			roomType.ShortRef,
			strconv.FormatBool(roomType.Breakfast),
			strconv.FormatBool(roomType.NonRefundable))

		if _, ok := roomTypesByShortRef[key]; !ok {
			roomTypesByShortRef[key] = []*RoomType{}
		}

		roomTypesByShortRef[key] = append(roomTypesByShortRef[key], roomType)
	}

	roomTypesByShortRefSorted := map[string][]*RoomType{}

	for key, roomTypeArray := range roomTypesByShortRef {

		sort.Slice(roomTypeArray, func(i, j int) bool {
			return roomTypeArray[i].Rate.PerNight < roomTypeArray[j].Rate.PerNight
		})

		roomTypesByShortRefSorted[key] = roomTypeArray
	}

	compressedList := []*RoomType{}

	for _, roomTypeArray := range roomTypesByShortRefSorted {

		for i, roomType := range roomTypeArray {

			if i > 0 {
				roomType.ShortRef = fmt.Sprintf("%s_%d", roomType.ShortRef, i+1)
			}

			compressedList = append(compressedList, roomType)
		}
	}

	return compressedList
}
