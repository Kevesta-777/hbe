package action

import (
	"roomres/model"
	"strings"

	. "github.com/ahmetb/go-linq"
)

func (m *HotelDetailAction) MakeRecommendedRooms(rooms []*model.HotelRoom) *model.RecommendedRooms {
	recommendedRooms := &model.RecommendedRooms{}
	roomIndexes := []int{}
	//exclusive
	recommendedRooms.ExclusiveIndex, recommendedRooms.ExclusiveValue = m.GetRoomIndexValue(rooms, nil, roomIndexes)

	//cheapest rate
	cheapestRooms := []*model.HotelRoom{}
	From(rooms).Sort(func(i interface{}, j interface{}) bool {

		room1 := i.(*model.HotelRoom)
		room2 := j.(*model.HotelRoom)

		return room1.Total < room2.Total
	}).ToSlice(&cheapestRooms)

	var cheapestRoom *model.HotelRoom = nil
	var secondCheapestRoom *model.HotelRoom = nil
	var thirdCheapestRoom *model.HotelRoom = nil
	if len(cheapestRooms) > 0 {
		cheapestRoom = cheapestRooms[0]
	}
	if len(cheapestRooms) > 1 {
		secondCheapestRoom = cheapestRooms[1]
	}
	if len(cheapestRooms) > 2 {
		thirdCheapestRoom = cheapestRooms[2]
	}

	recommendedRooms.CheapestRateIndex, recommendedRooms.CheapestRateValue = m.GetRoomIndexValue(rooms, cheapestRoom, roomIndexes)
	recommendedRooms.SecondCheapestRateIndex, recommendedRooms.SecondCheapestRateValue = m.GetRoomIndexValue(rooms, secondCheapestRoom, roomIndexes)
	recommendedRooms.ThirdCheapestRateIndex, recommendedRooms.ThirdCheapestRateValue = m.GetRoomIndexValue(rooms, thirdCheapestRoom, roomIndexes)

	// all cheap rooms
	for _, room := range cheapestRooms {
		roomIndex, roomRateValue := m.GetRoomIndexValue(rooms, room, roomIndexes)

		recommendedRooms.CheapestRoomIndexes = append(recommendedRooms.CheapestRoomIndexes, roomIndex)
		recommendedRooms.CheapestRateValues = append(recommendedRooms.CheapestRateValues, roomRateValue)
	}

	//refundable
	refundableRoom := From(rooms).Where(func(i interface{}) bool {
		return !i.(*model.HotelRoom).NonRefundable
	}).Sort(func(i interface{}, j interface{}) bool {

		room1 := i.(*model.HotelRoom)
		room2 := j.(*model.HotelRoom)

		return room1.Total < room2.Total
	}).First()
	recommendedRooms.CheapestRefundableIndex, recommendedRooms.CheapestRefundableValue = m.GetRoomIndexValue(rooms, refundableRoom, roomIndexes)

	//with breakfast
	breakfastRoom := From(rooms).Where(func(i interface{}) bool {
		return i.(*model.HotelRoom).IncludesBreakfast
	}).Sort(func(i interface{}, j interface{}) bool {

		room1 := i.(*model.HotelRoom)
		room2 := j.(*model.HotelRoom)

		return room1.Total < room2.Total
	}).First()
	recommendedRooms.CheapestRateBreakfastIndex, recommendedRooms.CheapestRateBreakfastValue = m.GetRoomIndexValue(rooms, breakfastRoom, roomIndexes)

	//refundable with breakfast
	refundableWithbreakfastRoom := From(rooms).Where(func(i interface{}) bool {
		return i.(*model.HotelRoom).IncludesBreakfast && !i.(*model.HotelRoom).NonRefundable
	}).Sort(func(i interface{}, j interface{}) bool {

		room1 := i.(*model.HotelRoom)
		room2 := j.(*model.HotelRoom)

		return room1.Total < room2.Total
	}).First()
	recommendedRooms.CheapestRefundableWithBreakfastIndex, recommendedRooms.CheapestRefundableWithBreakfastValue = m.GetRoomIndexValue(rooms, refundableWithbreakfastRoom, roomIndexes)

	//with suit
	suitRoom := From(rooms).Where(func(i interface{}) bool {
		description := strings.ToUpper(i.(*model.HotelRoom).Description)
		return strings.Contains(description, "SUIT")
	}).Sort(func(i interface{}, j interface{}) bool {
		room1 := i.(*model.HotelRoom)
		room2 := j.(*model.HotelRoom)

		return room1.Total < room2.Total
	}).First()

	recommendedRooms.CheapestIncludeSuitIndex, recommendedRooms.CheapestIncludeSuitValue = m.GetRoomIndexValue(rooms, suitRoom, roomIndexes)

	//refundable including suit
	refundableIncludeSuitRoom := From(rooms).Where(func(i interface{}) bool {
		description := strings.ToUpper(i.(*model.HotelRoom).Description)
		return strings.Contains(description, "SUIT") && !i.(*model.HotelRoom).NonRefundable
	}).Sort(func(i interface{}, j interface{}) bool {

		room1 := i.(*model.HotelRoom)
		room2 := j.(*model.HotelRoom)

		return room1.Total < room2.Total
	}).First()
	recommendedRooms.CheapestRefundableIncludeSuitIndex, recommendedRooms.CheapestRefundableIncludeSuitValue = m.GetRoomIndexValue(rooms, refundableIncludeSuitRoom, roomIndexes)

	//breakfast including suit
	breakfastIncludeSuitRoom := From(rooms).Where(func(i interface{}) bool {
		description := strings.ToUpper(i.(*model.HotelRoom).Description)
		return strings.Contains(description, "SUIT") && i.(*model.HotelRoom).IncludesBreakfast
	}).Sort(func(i interface{}, j interface{}) bool {

		room1 := i.(*model.HotelRoom)
		room2 := j.(*model.HotelRoom)

		return room1.Total < room2.Total
	}).First()
	recommendedRooms.CheapestRateBreakfastIncludeSuitIndex, recommendedRooms.CheapestRateBreakfastIncludeSuitValue = m.GetRoomIndexValue(rooms, breakfastIncludeSuitRoom, roomIndexes)

	//refundable with breakfast including suit
	refundableWithbreakfastIncludeSuitRoom := From(rooms).Where(func(i interface{}) bool {
		description := strings.ToUpper(i.(*model.HotelRoom).Description)
		return strings.Contains(description, "SUIT") && i.(*model.HotelRoom).IncludesBreakfast && !i.(*model.HotelRoom).NonRefundable
	}).Sort(func(i interface{}, j interface{}) bool {

		room1 := i.(*model.HotelRoom)
		room2 := j.(*model.HotelRoom)

		return room1.Total < room2.Total
	}).First()
	recommendedRooms.CheapestRefundableWithBreakfastIncludeSuitIndex, recommendedRooms.CheapestRefundableWithBreakfastIncludeSuitValue = m.GetRoomIndexValue(rooms, refundableWithbreakfastIncludeSuitRoom, roomIndexes)

	//with family
	familyRoom := From(rooms).Where(func(i interface{}) bool {
		description := strings.ToUpper(i.(*model.HotelRoom).Description)
		return strings.Contains(description, "FAMILY")
	}).Sort(func(i interface{}, j interface{}) bool {

		room1 := i.(*model.HotelRoom)
		room2 := j.(*model.HotelRoom)

		return room1.Total < room2.Total
	}).First()

	recommendedRooms.CheapestIncludeFamilyIndex, recommendedRooms.CheapestIncludeFamilyValue = m.GetRoomIndexValue(rooms, familyRoom, roomIndexes)

	//refundable including family
	refundableIncludeFamilyRoom := From(rooms).Where(func(i interface{}) bool {
		description := strings.ToUpper(i.(*model.HotelRoom).Description)
		return strings.Contains(description, "FAMILY") && !i.(*model.HotelRoom).NonRefundable
	}).Sort(func(i interface{}, j interface{}) bool {

		room1 := i.(*model.HotelRoom)
		room2 := j.(*model.HotelRoom)

		return room1.Total < room2.Total
	}).First()
	recommendedRooms.CheapestRefundableIncludeFamilyIndex, recommendedRooms.CheapestRefundableIncludeFamilyValue = m.GetRoomIndexValue(rooms, refundableIncludeFamilyRoom, roomIndexes)

	//breakfast including family
	breakfastIncludeFamilyRoom := From(rooms).Where(func(i interface{}) bool {
		description := strings.ToUpper(i.(*model.HotelRoom).Description)
		return strings.Contains(description, "FAMILY") && i.(*model.HotelRoom).IncludesBreakfast
	}).Sort(func(i interface{}, j interface{}) bool {

		room1 := i.(*model.HotelRoom)
		room2 := j.(*model.HotelRoom)

		return room1.Total < room2.Total
	}).First()
	recommendedRooms.CheapestRateBreakfastIncludeFamilyIndex, recommendedRooms.CheapestRateBreakfastIncludeFamilyValue = m.GetRoomIndexValue(rooms, breakfastIncludeFamilyRoom, roomIndexes)

	//refundable with breakfast including family
	refundableWithbreakfastIncludeFamilyRoom := From(rooms).Where(func(i interface{}) bool {
		description := strings.ToUpper(i.(*model.HotelRoom).Description)
		return strings.Contains(description, "FAMILY") && i.(*model.HotelRoom).IncludesBreakfast && !i.(*model.HotelRoom).NonRefundable
	}).Sort(func(i interface{}, j interface{}) bool {

		room1 := i.(*model.HotelRoom)
		room2 := j.(*model.HotelRoom)

		return room1.Total < room2.Total
	}).First()
	recommendedRooms.CheapestRefundableWithBreakfastIncludeFamilyIndex, recommendedRooms.CheapestRefundableWithBreakfastIncludeFamilyValue = m.GetRoomIndexValue(rooms, refundableWithbreakfastIncludeFamilyRoom, roomIndexes)

	//with deluxe
	deluxeRoom := From(rooms).Where(func(i interface{}) bool {
		description := strings.ToUpper(i.(*model.HotelRoom).Description)
		return strings.Contains(description, "DELUXE")
	}).Sort(func(i interface{}, j interface{}) bool {

		room1 := i.(*model.HotelRoom)
		room2 := j.(*model.HotelRoom)

		return room1.Total < room2.Total
	}).First()

	recommendedRooms.CheapestIncludeDeluxeIndex, recommendedRooms.CheapestIncludeDeluxeValue = m.GetRoomIndexValue(rooms, deluxeRoom, roomIndexes)

	//refundable including deluxe
	refundableIncludeDeluxeRoom := From(rooms).Where(func(i interface{}) bool {
		description := strings.ToUpper(i.(*model.HotelRoom).Description)
		return strings.Contains(description, "DELUXE") && !i.(*model.HotelRoom).NonRefundable
	}).Sort(func(i interface{}, j interface{}) bool {

		room1 := i.(*model.HotelRoom)
		room2 := j.(*model.HotelRoom)

		return room1.Total < room2.Total
	}).First()
	recommendedRooms.CheapestRefundableIncludeDeluxeIndex, recommendedRooms.CheapestRefundableIncludeDeluxeValue = m.GetRoomIndexValue(rooms, refundableIncludeDeluxeRoom, roomIndexes)

	//breakfast including deluxe
	breakfastIncludeDeluxeRoom := From(rooms).Where(func(i interface{}) bool {
		description := strings.ToUpper(i.(*model.HotelRoom).Description)
		return strings.Contains(description, "DELUXE") && i.(*model.HotelRoom).IncludesBreakfast
	}).Sort(func(i interface{}, j interface{}) bool {

		room1 := i.(*model.HotelRoom)
		room2 := j.(*model.HotelRoom)

		return room1.Total < room2.Total
	}).First()
	recommendedRooms.CheapestRateBreakfastIncludeDeluxeIndex, recommendedRooms.CheapestRateBreakfastIncludeDeluxeValue = m.GetRoomIndexValue(rooms, breakfastIncludeDeluxeRoom, roomIndexes)

	//refundable with breakfast including deluxe
	refundableWithbreakfastIncludeDeluxeRoom := From(rooms).Where(func(i interface{}) bool {
		description := strings.ToUpper(i.(*model.HotelRoom).Description)
		return strings.Contains(description, "DELUXE") && i.(*model.HotelRoom).IncludesBreakfast && !i.(*model.HotelRoom).NonRefundable
	}).Sort(func(i interface{}, j interface{}) bool {

		room1 := i.(*model.HotelRoom)
		room2 := j.(*model.HotelRoom)

		return room1.Total < room2.Total
	}).First()
	recommendedRooms.CheapestRefundableWithBreakfastIncludeDeluxeIndex, recommendedRooms.CheapestRefundableWithBreakfastIncludeDeluxeValue = m.GetRoomIndexValue(rooms, refundableWithbreakfastIncludeDeluxeRoom, roomIndexes)

	//with superior or premier
	superioroom := From(rooms).Where(func(i interface{}) bool {
		description := strings.ToUpper(i.(*model.HotelRoom).Description)
		return strings.Contains(description, "SUPERIOR") || strings.Contains(description, "PREMIER")
	}).Sort(func(i interface{}, j interface{}) bool {

		room1 := i.(*model.HotelRoom)
		room2 := j.(*model.HotelRoom)

		return room1.Total < room2.Total
	}).First()

	recommendedRooms.CheapestIncludeSuperiorIndex, recommendedRooms.CheapestIncludeSuperiorValue = m.GetRoomIndexValue(rooms, superioroom, roomIndexes)

	//refundable including superior or premier
	refundableIncludeSuperiorRoom := From(rooms).Where(func(i interface{}) bool {
		description := strings.ToUpper(i.(*model.HotelRoom).Description)
		return strings.Contains(description, "SUPERIOR") || strings.Contains(description, "PREMIER") && !i.(*model.HotelRoom).NonRefundable
	}).Sort(func(i interface{}, j interface{}) bool {

		room1 := i.(*model.HotelRoom)
		room2 := j.(*model.HotelRoom)

		return room1.Total < room2.Total
	}).First()
	recommendedRooms.CheapestRefundableIncludeSuperiorIndex, recommendedRooms.CheapestRefundableIncludeSuperiorValue = m.GetRoomIndexValue(rooms, refundableIncludeSuperiorRoom, roomIndexes)

	//breakfast including superior or premier
	breakfastIncludeSuperiorRoom := From(rooms).Where(func(i interface{}) bool {
		description := strings.ToUpper(i.(*model.HotelRoom).Description)
		return strings.Contains(description, "SUPERIOR") || strings.Contains(description, "PREMIER") && i.(*model.HotelRoom).IncludesBreakfast
	}).Sort(func(i interface{}, j interface{}) bool {

		room1 := i.(*model.HotelRoom)
		room2 := j.(*model.HotelRoom)

		return room1.Total < room2.Total
	}).First()
	recommendedRooms.CheapestRateBreakfastIncludeSuperiorIndex, recommendedRooms.CheapestRateBreakfastIncludeSuperiorValue = m.GetRoomIndexValue(rooms, breakfastIncludeSuperiorRoom, roomIndexes)

	//refundable with breakfast including superior or premier
	refundableWithbreakfastIncludeSuperiorRoom := From(rooms).Where(func(i interface{}) bool {
		description := strings.ToUpper(i.(*model.HotelRoom).Description)
		return strings.Contains(description, "SUPERIOR") || strings.Contains(description, "PREMIER") && i.(*model.HotelRoom).IncludesBreakfast && !i.(*model.HotelRoom).NonRefundable
	}).Sort(func(i interface{}, j interface{}) bool {

		room1 := i.(*model.HotelRoom)
		room2 := j.(*model.HotelRoom)

		return room1.Total < room2.Total
	}).First()
	recommendedRooms.CheapestRefundableWithBreakfastIncludeSuperiorIndex, recommendedRooms.CheapestRefundableWithBreakfastIncludeSuperiorValue = m.GetRoomIndexValue(rooms, refundableWithbreakfastIncludeSuperiorRoom, roomIndexes)

	return recommendedRooms
}

func (m *HotelDetailAction) GetRoomIndexValue(rooms []*model.HotelRoom, roomInf interface{}, roomIndexes []int) (int, float32) {
	if roomInf == nil {
		return -1, 0
	}

	room := roomInf.(*model.HotelRoom)
	if room == nil {
		return -1, 0
	}

	var index int = -1

	for idx, r := range rooms {
		if r != nil && r.RateCode == room.RateCode && r.Id == room.Id {
			index = idx
			break
		}
	}

	// if index >= 0 && len(roomIndexes) > 0 {
	// 	for _, item := range roomIndexes {
	// 		if index == item {
	// 			index = -1
	// 			break
	// 		}
	// 	}
	// }

	// if index >= 0 {
	// 	roomIndexes = append(roomIndexes, index)
	// }

	return index, room.Total
}
