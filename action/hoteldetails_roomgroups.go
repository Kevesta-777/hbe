package action

import (
	"encoding/json"
	"fmt"
	"regexp"
	"roomres/action/deferred"
	utils2 "roomres/action/utils"
	"roomres/constants"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/model/hotelprovidercontent"
	"roomres/repository"
	"roomres/utils"
	"sort"
	"strings"
	"sync"

	. "github.com/ahmetb/go-linq"
)

const (
	MinRoomRateCardsPerGroup = 1
	MaxRoomRateCardsPerGroup = 4
)

var (
	DefaultCapacityKeyword_DOUBLE string = "double"
	DefaultCapacityKeyword_KING   string = "king"
	DefaultCapacityKeyword_QUEEN  string = "queen"

	CapacityKeywords []string = []string{"twin", "triple", "quad"}
)

func (m *HotelDetailAction) PrepareRoom(room *model.HotelRoom) {

	if strings.ToLower(room.BoardType) == "habitación y desayuno" {
		room.BoardType = "Bed and Breakfast"
	}
}

func (m *HotelDetailAction) GenerateRoomRateCards(roomGroupByType *model.RoomGroupByType, rooms []*model.HotelRoom) []*model.RoomRateCard {

	type HotelRoomIndex struct {
		HotelRoom *model.HotelRoom
		RoomIndex int
	}

	indexedRooms := map[string][]*HotelRoomIndex{}

	for _, roomIndex := range roomGroupByType.RoomIndexes {

		room := rooms[roomIndex]

		//key := room.Id
		key := fmt.Sprintf("%d_%s", room.Provider, room.Description)

		if _, ok := indexedRooms[key]; !ok {
			indexedRooms[key] = []*HotelRoomIndex{}
		}

		indexedRooms[key] = append(indexedRooms[key], &HotelRoomIndex{HotelRoom: room, RoomIndex: roomIndex})
	}

	indexedRoomsSeparated := map[string][]*HotelRoomIndex{}

	for key := range indexedRooms {

		items := indexedRooms[key]

		indexedBreakfastItems := map[string][]*HotelRoomIndex{}

		for _, item := range items {

			if item.HotelRoom.IncludesBreakfast {

				breakfastKey := fmt.Sprintf(
					"%s_%s",
					key,
					strings.ToLower(utils.MultiReplace(item.HotelRoom.BoardType, " ", "")))

				if _, ok := indexedBreakfastItems[breakfastKey]; !ok {
					indexedBreakfastItems[breakfastKey] = []*HotelRoomIndex{}
				}

				indexedBreakfastItems[breakfastKey] = append(indexedBreakfastItems[breakfastKey], item)
			}
		}

		if len(indexedBreakfastItems) > 1 {

			updatedItems := []*HotelRoomIndex{}

			for _, item := range items {

				if !item.HotelRoom.IncludesBreakfast {
					updatedItems = append(updatedItems, item)
				}
			}

			selectedFlag := false
			for keyBreakfast := range indexedBreakfastItems {
				if !selectedFlag {
					updatedItems = append(updatedItems, indexedBreakfastItems[keyBreakfast]...)
					selectedFlag = true
				} else {
					indexedRoomsSeparated[keyBreakfast] = indexedBreakfastItems[keyBreakfast]
				}
			}

			indexedRooms[key] = updatedItems
		}
	}

	for key := range indexedRoomsSeparated {

		if len(indexedRoomsSeparated[key]) > 0 {
			indexedRooms[key] = indexedRoomsSeparated[key]

			m.Context.Log.LogEvent(
				utils.EventTypeInfo1,
				"GenerateRoomRateCards",
				fmt.Sprintf("Degrouping breakfast: %s %d", key, len(indexedRoomsSeparated[key])),
			)
		}
	}

	roomRateCards := []*model.RoomRateCard{}

	for /*roomId*/ _, items := range indexedRooms {

		roomRateCard := &model.RoomRateCard{
			RoomId:                       items[0].HotelRoom.Id, //roomId,
			RoomIndexes:                  []int{},
			NonRefundableWithBreakfast:   -1,
			RefundableWithBreakfast:      -1,
			NonRefundableWithNoBreakfast: -1,
			RefundableWithNoBreakfast:    -1,
		}

		sort.Slice(items, func(i, j int) bool {

			roomI := rooms[items[i].RoomIndex]
			roomJ := rooms[items[j].RoomIndex]

			return roomI.Total > roomJ.Total
		})

		for _, item := range items {

			if item.HotelRoom.IncludesBreakfast {
				if item.HotelRoom.NonRefundable {
					roomRateCard.NonRefundableWithBreakfast = item.RoomIndex
				} else {
					roomRateCard.RefundableWithBreakfast = item.RoomIndex
				}
			} else {
				if item.HotelRoom.NonRefundable {
					roomRateCard.NonRefundableWithNoBreakfast = item.RoomIndex
				} else {
					roomRateCard.RefundableWithNoBreakfast = item.RoomIndex
				}
			}

			if roomRateCard.RoomInfo == nil || roomRateCard.RoomInfo.Images == nil || len(roomRateCard.RoomInfo.Images) == 0 {

				roomRateCard.RoomInfo = item.HotelRoom.RoomInfo
			}

			if roomRateCard.ProviderRoomInfo == nil && item.HotelRoom.ProviderRoomInfo != nil {
				roomRateCard.ProviderRoomInfo = item.HotelRoom.ProviderRoomInfo
			}

			if roomRateCard.ProviderRoomInfo == nil && item.HotelRoom.ProviderRoomInfo == nil && item.HotelRoom.Provider == 9 && item.HotelRoom.MaxAdult != 0 {

				roomRateCard.ProviderRoomInfo = &hotelprovidercontent.Room{
					MaxAdults:   item.HotelRoom.MaxAdult,
					MaxChildren: item.HotelRoom.MaxChildren,
					MaxOccupancy: &hotelprovidercontent.MaxOccupancy{
						Total:    item.HotelRoom.MaxOccupancy,
						Adults:   item.HotelRoom.MaxAdult,
						Children: item.HotelRoom.MaxChildren,
					},
				}
			}

			roomRateCard.RoomIndexes = append(roomRateCard.RoomIndexes, item.RoomIndex)
		}

		if len(items) > 0 {
			roomRateCards = append(roomRateCards, roomRateCard)
		}
	}

	sort.Slice(roomRateCards, func(i, j int) bool {

		cardI := roomRateCards[i]
		cardJ := roomRateCards[j]

		return cardI.GetCheapestRate(rooms) < cardJ.GetCheapestRate(rooms)
	})

	return roomRateCards
}

func (m *HotelDetailAction) FilterRoomGroupByType(roomGroupByType *model.RoomGroupByType, unGroupGroup *model.RoomGroupByType) {

	if len(roomGroupByType.RoomRateCards) == MinRoomRateCardsPerGroup {
		return
	}

	//delta := len(roomGroupByType.RoomRateCards) - MaxRoomRateCardsPerGroup

	roomRateCards := []*model.RoomRateCard{}

	for i := len(roomGroupByType.RoomRateCards) - 1; i >= 0; i-- {

		item := roomGroupByType.RoomRateCards[i]

		if i < MinRoomRateCardsPerGroup {
			roomRateCards = append([]*model.RoomRateCard{item}, roomRateCards...)
			continue
		}

		if roomGroupByType.OneOfTheBest(item.NonRefundableWithNoBreakfast) || roomGroupByType.OneOfTheBest(item.NonRefundableWithBreakfast) ||
			roomGroupByType.OneOfTheBest(item.RefundableWithNoBreakfast) || roomGroupByType.OneOfTheBest(item.RefundableWithBreakfast) {

			roomRateCards = append([]*model.RoomRateCard{item}, roomRateCards...)
			continue
		}

		/*
			if item.CheckRoomImages() {

				roomRateCards = append([]*model.RoomRateCard{item}, roomRateCards...)
				continue
			}

		*/

		// to filter out otherwise and to add to UnGroupedGroup
		//delta--
		unGroupGroup.RoomRateCards = append(unGroupGroup.RoomRateCards, item)
	}

	if len(roomRateCards) > MaxRoomRateCardsPerGroup {

		unGroupGroup.RoomRateCards = append(unGroupGroup.RoomRateCards, roomRateCards[MaxRoomRateCardsPerGroup-1:]...)
		roomRateCards = roomRateCards[:MaxRoomRateCardsPerGroup]
	}

	roomGroupByType.RoomRateCards = roomRateCards
}

func (m *HotelDetailAction) NormalizeRoomName(name string) string {
	subs := strings.Split(name, " ")
	ret := []string{}
	for _, sub := range subs {
		if sub != "" {
			ret = append(ret, strings.ToUpper(sub[0:1])+strings.ToLower(sub[1:]))
		}
	}

	return strings.Join(ret, " ")
}

func (m *HotelDetailAction) GetRawRoomGroupName(roomType string) string {
	roomType = strings.ToLower(roomType)
	m1 := regexp.MustCompile(`\([a-z ]+\)`)
	roomType = m1.ReplaceAllString(roomType, "")

	//roomType = strings.ReplaceAll(roomType, "view", "")
	roomType = strings.ReplaceAll(roomType, "front", "view")
	roomType = strings.ReplaceAll(roomType, "city", "")
	roomType = strings.ReplaceAll(roomType, "ocean", "")
	roomType = strings.ReplaceAll(roomType, "river", "")
	roomType = strings.ReplaceAll(roomType, "harbour", "")
	roomType = strings.ReplaceAll(roomType, "partial", "")
	roomType = strings.ReplaceAll(roomType, "accessible", "")
	roomType = strings.ReplaceAll(roomType, "de luxe", "deluxe")
	roomType = strings.ReplaceAll(roomType, "free breakfast", "")

	subs := strings.Split(roomType, " ")
	ret := []string{}
	for _, sub := range subs {
		sub = strings.ReplaceAll(sub, "room", "")
		sub = strings.ReplaceAll(sub, "bed", "")
		sub = strings.ReplaceAll(sub, "with", "")
		sub = strings.ReplaceAll(sub, "only", "")
		sub = strings.ReplaceAll(sub, "or", "")
		sub = strings.ReplaceAll(sub, "-", "")
		sub = strings.ReplaceAll(sub, ",", "")
		sub = strings.ReplaceAll(sub, "(", "")
		sub = strings.ReplaceAll(sub, ")", "")
		sub = strings.ReplaceAll(sub, "1", "")

		sub = strings.ReplaceAll(sub, "guest", "standard")
		//sub = strings.ReplaceAll(sub, "twin", "double")
		sub = strings.ReplaceAll(sub, "superior", "premier")
		if sub != "" {
			ret = append(ret, strings.ToUpper(sub[0:1])+strings.ToLower(sub[1:]))
		}
	}
	return strings.Join(ret, " ")
}

type GroupName struct {
	OriginalName string
	Name         string
	Items        []string
}

func (m *GroupName) CheckCapacitySpecific() bool {

	for _, item := range m.Items {

		for _, capacityKeyword := range CapacityKeywords {

			if capacityKeyword == item {
				return true
			}
		}
	}

	return false
}

func (m *GroupName) PopulateGroupName() {

	if !m.CheckCapacitySpecific() {
		m.Items = append(m.Items, DefaultCapacityKeyword_DOUBLE)
		m.Items = append(m.Items, DefaultCapacityKeyword_KING)
		m.Items = append(m.Items, DefaultCapacityKeyword_QUEEN)
	}
}

func (m *GroupName) Refresh() {

	m.PopulateGroupName()

	m.Items = utils.DistinctStrings(m.Items)

	sort.Strings(m.Items)

	m.Name = strings.Join(m.Items, " ")
}

func (m *HotelDetailAction) GenerateGroupName(groupName string) *GroupName {

	groupNameLowCase := strings.ToLower(groupName)

	groupNameObj := &GroupName{OriginalName: groupName, Items: strings.Split(groupNameLowCase, " ")}

	groupNameObj.Refresh()

	return groupNameObj

}

func (m *HotelDetailAction) GetRoomGroupName(roomType string) string {

	group := m.GenerateGroupName(m.GetRawRoomGroupName(roomType))

	return group.Name
}

func (m *HotelDetailAction) GetHotelDetailRooms(request *model.HotelDetailRequest) *model.HotelDetailRoomsResponse {

	// requestedAt := time.Now().UTC()

	//searchResponses, roomsContent := m.GetRooms(request)
	searchResponses, roomsContent := m.GetRoomsWithCache(request)

	// inventory := []model.IProviderInventory{}

	//bytes, _ := json.Marshal(searchResponses)
	fmt.Println("searchResponses", len(searchResponses))

	From(searchResponses).Where(func(item interface{}) bool {
		resp := item.(*models.HotelSearchResponse)
		if resp == nil || resp.Hotels == nil || len(resp.Hotels) == 0 {
			return false
		}

		hotel := resp.Hotels[0]
		if hotel == nil {
			return false
		}

		return true
	}).ToSlice(&searchResponses)

	// for _, item := range searchResponses {
	// 	inventory = append(inventory, item)
	// }

	// // inventory = m.ProviderInventoryAction.SortSupportingProviderInventory(m.Context.Profile.Id, request.ProviderId, inventory)

	// searchResponses = []*models.HotelSearchResponse{}
	// for _, invItem := range inventory {
	// 	searchResponses = append(searchResponses, invItem.(*models.HotelSearchResponse))
	// }

	// result := &model.Inventory{
	// 	Rooms:      []*model.HotelRoom{},
	// 	HotelNotes: map[int]string{},
	// }
	rooms := []*model.HotelRoom{}
	roomTypes := []*model.RoomGroupByType{}
	roomTypesIndexed := map[string]*model.RoomGroupByType{}
	hotelNotes := map[int]string{}
	//providerHotelDetailsList := []*model.ProviderHotelDetails{}
	var deferRuleContext *deferred.DeferRuleContext

	for _, searchResponse := range searchResponses {
		if searchResponse != nil && searchResponse.Hotels != nil {

			for _, hotel := range searchResponse.Hotels {
				if hotel.RoomTypes != nil {

					// providerHotelDetails := &model.ProviderHotelDetails{Hotel: hotel}
					// providerHotelDetailsList = append(providerHotelDetailsList, providerHotelDetails)

					providerRoomsContent := roomsContent[hotel.ProviderId]

					for _, roomType := range hotel.RoomTypes {

						var providerRoom *hotelprovidercontent.Room

						if providerRoomsContent != nil && providerRoomsContent.Rooms != nil {

							for _, room := range providerRoomsContent.Rooms {

								if room.Code == roomType.OriginalRoomCode {
									providerRoom = room
									break
								}
							}
						}

						room := m.MakeRoomInformation(len(request.RequestedRooms), request.GetLos(), roomType, hotel.ProviderId, providerRoom, nil)

						// check filters here
						if !request.FilterRoomOnly() && !room.IncludesBreakfast {
							continue
						}

						if !request.FilterBedAndBreakfast() && room.IncludesBreakfast {
							continue
						}

						if !request.FilterNonRefundable() && room.NonRefundable {
							continue
						}

						if !request.FilterFreeCancellation() && !room.NonRefundable {
							continue
						}

						bnplDate, providerExt := deferred.ProduceBNPLCxlAndProviderExt(room.CancellationDeadline, room.ProviderPayByDate)

						deferRuleContext, room.DeferPayInDays = m.DeferRuleAction.GetDeferPayInDaysWithContextCxlDeadline(
							deferRuleContext,
							m.Context.Profile.Id, room.Provider, providerExt, request.AgencyId,
							bnplDate)

						if !request.FilterPay7Days() && !room.IsPayLate() {
							continue
						}

						if !request.FilterPayLater() && room.IsPayLate() {
							continue
						}

						rooms = append(rooms, room)
					}
				}

				if hotel.ProviderId == constants.EANOta || hotel.ProviderId == constants.EANPkg || hotel.ProviderId == constants.RapidOta || hotel.ProviderId == constants.RapidPkg {
					hotelNotes[hotel.ProviderId] = m.ItineraryAction.GenerateProviderNotes(hotel)
				} else {
					if len(rooms) == 1 && request.RoomId != "" {
						hotelNotes[hotel.ProviderId] = hotel.Notes
					}
				}

				if hotelNotes[hotel.ProviderId] == "" && hotel.Notes != "" {
					hotelNotes[hotel.ProviderId] = hotel.Notes
				}
			}
		}
	}

	ungroupedRoomIndexes := []int{}

	for index, room := range rooms {

		m.PrepareRoom(room)

		var existType *model.RoomGroupByType = nil

		roomGroupName := m.GetRoomGroupName(room.Description)
		existType = roomTypesIndexed[roomGroupName]

		/*
			for _, t := range roomTypes {
				// fmt.Println("-------------", room.Description, m.GetRoomGroupName(room.Description))
				if m.GetRoomGroupName(room.Description) == t.Name {
					existType = t
					break
				}
			}

		*/

		if existType == nil {
			existType = &model.RoomGroupByType{
				Name:                                roomGroupName, //m.GetRoomGroupName(room.Description),
				RoomInfo:                            room.RoomInfo,
				RoomIndexes:                         []int{index},
				CheapestPrice:                       room.Total,
				RefundableWithBreakfast:             -1,
				NonRefundableWithBreakfast:          -1,
				RefundableWithNoBreakfast:           -1,
				NonRefundableWithNoBreakfast:        -1,
				RefundableWithBreakfastImage:        -1,
				NonRefundableWithBreakfastImage:     -1,
				RefundableWithNoBreakfastImage:      -1,
				NonRefundableWithNoBreakfastImage:   -1,
				RefundableWithBreakfastPayLate:      -1,
				NonRefundableWithBreakfastPayLate:   -1,
				RefundableWithNoBreakfastPayLate:    -1,
				NonRefundableWithNoBreakfastPayLate: -1,
			}
			roomTypes = append(roomTypes, existType)
			roomTypesIndexed[roomGroupName] = existType
		} else {
			existType.RoomIndexes = append(existType.RoomIndexes, index)
			if room.Total < existType.CheapestPrice {
				existType.CheapestPrice = room.Total
			}
		}

		if existType.Image == nil && room.CheckRoomImages() {
			existType.Image = room.RoomInfo.Images[0]
		}
		if existType.Image == nil && room.ProviderRoomInfo != nil && room.ProviderRoomInfo.Images != nil && len(room.ProviderRoomInfo.Images) > 0 {
			if room.ProviderRoomInfo.Images[0].Urls != nil && len(room.ProviderRoomInfo.Images[0].Urls) > 0 {
				existType.Image = &models.Image{
					Caption:  room.ProviderRoomInfo.Images[0].Caption,
					ImageUrl: room.ProviderRoomInfo.Images[0].Urls[0].ImageUrl,
				}
			}
		}

		if room.IncludesBreakfast {
			if room.NonRefundable {
				if existType.NonRefundableWithBreakfast == -1 {
					existType.NonRefundableWithBreakfast = index
				} else if room.Total < rooms[existType.NonRefundableWithBreakfast].Total {
					ungroupedRoomIndexes = append(ungroupedRoomIndexes, existType.NonRefundableWithBreakfast)
					existType.NonRefundableWithBreakfast = index
				} else {
					ungroupedRoomIndexes = append(ungroupedRoomIndexes, index)
				}
			} else {
				if existType.RefundableWithBreakfast == -1 {
					existType.RefundableWithBreakfast = index
				} else if room.Total < rooms[existType.RefundableWithBreakfast].Total {
					ungroupedRoomIndexes = append(ungroupedRoomIndexes, existType.RefundableWithBreakfast)
					existType.RefundableWithBreakfast = index
				} else {
					ungroupedRoomIndexes = append(ungroupedRoomIndexes, index)
				}
			}
		} else {
			if room.NonRefundable {
				if existType.NonRefundableWithNoBreakfast == -1 {
					existType.NonRefundableWithNoBreakfast = index
				} else if room.Total < rooms[existType.NonRefundableWithNoBreakfast].Total {
					existType.NonRefundableWithNoBreakfast = index
					ungroupedRoomIndexes = append(ungroupedRoomIndexes, existType.NonRefundableWithNoBreakfast)
				} else {
					ungroupedRoomIndexes = append(ungroupedRoomIndexes, index)
				}
			} else {
				if existType.RefundableWithNoBreakfast == -1 {
					existType.RefundableWithNoBreakfast = index
				} else if room.Total < rooms[existType.RefundableWithNoBreakfast].Total {
					existType.RefundableWithNoBreakfast = index
					ungroupedRoomIndexes = append(ungroupedRoomIndexes, existType.RefundableWithNoBreakfast)
				} else {
					ungroupedRoomIndexes = append(ungroupedRoomIndexes, index)
				}
			}
		}

		if room.CheckRoomImages() || room.CheckProviderRoomImages() {

			if room.IncludesBreakfast {
				if room.NonRefundable {
					if existType.NonRefundableWithBreakfastImage == -1 {
						existType.NonRefundableWithBreakfastImage = index
					} else if room.Total < rooms[existType.NonRefundableWithBreakfastImage].Total {
						existType.NonRefundableWithBreakfastImage = index
					}
				} else {
					if existType.RefundableWithBreakfastImage == -1 {
						existType.RefundableWithBreakfastImage = index
					} else if room.Total < rooms[existType.RefundableWithBreakfastImage].Total {
						existType.RefundableWithBreakfastImage = index
					}
				}
			} else {
				if room.NonRefundable {
					if existType.NonRefundableWithNoBreakfastImage == -1 {
						existType.NonRefundableWithNoBreakfastImage = index
					} else if room.Total < rooms[existType.NonRefundableWithNoBreakfastImage].Total {
						existType.NonRefundableWithNoBreakfastImage = index
					}
				} else {
					if existType.RefundableWithNoBreakfastImage == -1 {
						existType.RefundableWithNoBreakfastImage = index
					} else if room.Total < rooms[existType.RefundableWithNoBreakfastImage].Total {
						existType.RefundableWithNoBreakfastImage = index
					}
				}
			}
		}

		if room.IsPayLate() {

			if room.IncludesBreakfast {
				if room.NonRefundable {
					if existType.NonRefundableWithBreakfastPayLate == -1 {
						existType.NonRefundableWithBreakfastPayLate = index
					} else if room.Total < rooms[existType.NonRefundableWithBreakfastPayLate].Total {
						existType.NonRefundableWithBreakfastPayLate = index
					}
				} else {
					if existType.RefundableWithBreakfastPayLate == -1 {
						existType.RefundableWithBreakfastPayLate = index
					} else if room.Total < rooms[existType.RefundableWithBreakfastPayLate].Total {
						existType.RefundableWithBreakfastPayLate = index
					}
				}
			} else {
				if room.NonRefundable {
					if existType.NonRefundableWithNoBreakfastPayLate == -1 {
						existType.NonRefundableWithNoBreakfastPayLate = index
					} else if room.Total < rooms[existType.NonRefundableWithNoBreakfastPayLate].Total {
						existType.NonRefundableWithNoBreakfastPayLate = index
					}
				} else {
					if existType.RefundableWithNoBreakfastPayLate == -1 {
						existType.RefundableWithNoBreakfastPayLate = index
					} else if room.Total < rooms[existType.RefundableWithNoBreakfastPayLate].Total {
						existType.RefundableWithNoBreakfastPayLate = index
					}
				}
			}
		}

	}

	// unset expensive not refundables
	for _, roomType := range roomTypes {

		if roomType.NonRefundableWithNoBreakfast >= 0 {

			if roomType.RefundableWithBreakfast >= 0 {

				if rooms[roomType.NonRefundableWithNoBreakfast].Total >= rooms[roomType.RefundableWithBreakfast].Total {

					//ungroupedRoomIndexes = append(ungroupedRoomIndexes, roomType.NonRefundableWithNoBreakfast)

					roomType.NonRefundableWithNoBreakfast = -1
				}
			}

			if roomType.NonRefundableWithNoBreakfast >= 0 && roomType.RefundableWithNoBreakfast >= 0 {

				if rooms[roomType.NonRefundableWithNoBreakfast].Total >= rooms[roomType.RefundableWithNoBreakfast].Total {

					//ungroupedRoomIndexes = append(ungroupedRoomIndexes, roomType.NonRefundableWithNoBreakfast)

					roomType.NonRefundableWithNoBreakfast = -1
				}
			}
		}

		if roomType.NonRefundableWithBreakfast >= 0 {

			if roomType.RefundableWithBreakfast >= 0 {

				if rooms[roomType.NonRefundableWithBreakfast].Total >= rooms[roomType.RefundableWithBreakfast].Total {

					//ungroupedRoomIndexes = append(ungroupedRoomIndexes, roomType.NonRefundableWithBreakfast)

					roomType.NonRefundableWithBreakfast = -1
				}
			}
		}
	}

	//sort room types by cheapest price
	sort.Slice(roomTypes, func(i, j int) bool {

		roomType1 := roomTypes[i]
		roomType2 := roomTypes[j]

		/*if roomType1.Image != nil && roomType2.Image == nil {
			return true
		}
		if roomType1.Image == nil && roomType2.Image != nil {
			return false
		}*/

		return roomType1.CheapestPrice < roomType2.CheapestPrice
	})

	recommendedRooms := m.MakeRecommendedRooms(rooms)

	for _, room := range rooms {
		room.Description = m.NormalizeRoomName(room.Description)
	}

	/*
		for _, roomType := range roomTypes {
			roomType.Name = rooms[roomType.RoomIndexes[0]].Description
		}

	*/

	unGroupedGroup := &model.RoomGroupByType{
		Name:                                "Ungrouped",
		RoomInfo:                            nil,
		RoomIndexes:                         ungroupedRoomIndexes,
		RefundableWithBreakfast:             -1,
		NonRefundableWithBreakfast:          -1,
		RefundableWithNoBreakfast:           -1,
		NonRefundableWithNoBreakfast:        -1,
		RefundableWithBreakfastImage:        -1,
		NonRefundableWithBreakfastImage:     -1,
		RefundableWithNoBreakfastImage:      -1,
		NonRefundableWithNoBreakfastImage:   -1,
		RefundableWithBreakfastPayLate:      -1,
		NonRefundableWithBreakfastPayLate:   -1,
		RefundableWithNoBreakfastPayLate:    -1,
		NonRefundableWithNoBreakfastPayLate: -1,
	}

	// generate room rate cards for normal groups
	for _, roomType := range roomTypes {

		roomType.RoomRateCards = m.GenerateRoomRateCards(roomType, rooms)
	}

	// generate room rate cards for UnGroup Group
	unGroupedGroup.RoomRateCards = m.GenerateRoomRateCards(unGroupedGroup, rooms)

	/*
		// populate defer pay in days
		var wg sync.WaitGroup
		wg.Add(1)

		go func() {

			var deferRuleContext *deferred.DeferRuleContext

			for _, room := range rooms {

				deferRuleContext, room.DeferPayInDays = m.DeferRuleAction.GetDeferPayInDaysWithContextCxlDeadline(
					deferRuleContext,
					m.Context.Profile.Id, room.Provider, request.AgencyId,
					room.CancellationDeadline)
			}

			wg.Done()
		}()
	*/

	// filtering for normal groups
	for _, roomType := range roomTypes {

		m.FilterRoomGroupByType(roomType, unGroupedGroup)
	}

	// remove duplicates from unGrouped
	unGroupedGroup.RoomRateCards = utils.RemoveDuplicatesWithKeyVariator(unGroupedGroup.RoomRateCards,
		func(item *model.RoomRateCard) string {

			if item.RefundableWithBreakfast >= 0 && item.RefundableWithNoBreakfast >= 0 {

				return fmt.Sprintf(
					"%d_%d_%d_%d",
					-1,
					item.RefundableWithBreakfast,
					item.RefundableWithNoBreakfast,
					-1)
			}

			return fmt.Sprintf(
				"%d_%d_%d_%d",
				item.NonRefundableWithBreakfast,
				item.RefundableWithBreakfast,
				item.RefundableWithNoBreakfast,
				item.NonRefundableWithNoBreakfast)
		},
		func(item *model.RoomRateCard) []string {
			return []string{
				fmt.Sprintf("%d_%d_%d_%d", item.NonRefundableWithBreakfast, -1, -1, -1),
				fmt.Sprintf("%d_%d_%d_%d", -1, item.RefundableWithBreakfast, -1, -1),
				fmt.Sprintf("%d_%d_%d_%d", -1, -1, item.RefundableWithNoBreakfast, -1),
				fmt.Sprintf("%d_%d_%d_%d", -1, -1, -1, item.NonRefundableWithNoBreakfast),
			}
		},
		fmt.Sprintf("%d_%d_%d_%d", -1, -1, -1, -1),
		func(itemA *model.RoomRateCard, itemB *model.RoomRateCard) bool {
			return itemA.RatesCounter() > itemB.RatesCounter()
		},
	)

	// sort ungrouped Group
	sort.Slice(unGroupedGroup.RoomRateCards, func(i, j int) bool {

		cardI := unGroupedGroup.RoomRateCards[i]
		cardJ := unGroupedGroup.RoomRateCards[j]

		return cardI.GetCheapestRate(rooms) < cardJ.GetCheapestRate(rooms)
	})

	roomTypes = append(roomTypes, unGroupedGroup)

	//wg.Wait()

	return &model.HotelDetailRoomsResponse{
		RoomGroupsByType: roomTypes,
		HotelNotes:       hotelNotes,
		Rooms:            rooms,
		RecommendedRooms: recommendedRooms,
	}
}

func (m *HotelDetailAction) GetRooms(request *model.HotelDetailRequest) ([]*models.HotelSearchResponse, map[int]*hotelprovidercontent.Rooms) {

	rules := m.ProviderInventoryAction.ListEnabledSupportingProviderInventoryRules(m.Context.Profile.Id, request.ProviderId, m.ProviderRepository.ListProviders())
	fmt.Println("rules", rules)
	affliateProfile := m.AffiliateProfileRepository.Get(m.Context.Agency.AffiliateProfileId)

	requests := []*HotelDetailRequestWithSupplierId{}
	reqBytes, _ := json.Marshal(request)

	providerIds := []int{request.ProviderId}

	for _, rule := range rules {
		providerIds = append(providerIds, rule.SupportingProviderId)
	}
	for _, providerId := range providerIds {

		if affliateProfile.CheckSupplierExclusion(providerId) {
			continue
		}

		if m.Context.Agency.CheckSupplierExclusion(providerId, m.Context.Profile.GetVariableValueOrEmpty(repository.ProvidersExcludedByDefaultEnum)) {
			continue
		}

		hotelMappings := m.HotelMappingRepository.ListHotelMappingByProviderAndEanHotelId_EnabledOnly(
			utils2.GetProviderIdForMapping(providerId), request.HotelFilterId)

		if len(hotelMappings) == 0 {

			fmt.Println("no mappings ", request.HotelFilterId, " ", providerId)

			continue
		}

		cloneRequest := &model.HotelDetailRequest{}
		json.Unmarshal(reqBytes, cloneRequest)

		cloneRequest.ProviderId = providerId

		requests = append(requests, &HotelDetailRequestWithSupplierId{
			Request:         cloneRequest,
			SupplierHotelId: hotelMappings[0].SupplierId,
		})

	}

	roomsContent := map[int]*hotelprovidercontent.Rooms{}

	var wg sync.WaitGroup
	wg.Add(1)

	go func() {

		defer func() {
			if err := recover(); err != nil {
				fmt.Println("GetInventory HotelProviderContentAction.GetRooms Recovered ", err)
			}
		}()

		for _, request := range requests {

			var hotelProviderRooms = m.HotelProviderContentAction.GetRooms(
				request.Request.ProviderId,
				request.SupplierHotelId,
			)

			roomsContent[request.Request.ProviderId] = hotelProviderRooms
		}

		wg.Done()
	}()

	responses := m.SearchRequests(requests)

	wg.Wait()

	return responses, roomsContent
}
