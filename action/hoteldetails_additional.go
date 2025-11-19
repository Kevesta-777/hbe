package action

import (
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/model/hotelprovidercontent"
	"roomres/utils"
	"time"

	. "github.com/ahmetb/go-linq"
)

func (m *HotelDetailAction) PrepareAdditionalInventorySources(request *model.HotelDetailRequest) *model.Inventory {

	requestedAt := time.Now().UTC()

	searchResponses, roomsContent := m.GetInventory(request, request.ProviderId)
	inventory := []model.IProviderInventory{}

	//bytes, _ := json.Marshal(searchResponses)
	//fmt.Println(string(bytes))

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

	for _, item := range searchResponses {
		inventory = append(inventory, item)
	}

	inventory = m.ProviderInventoryAction.SortSupportingProviderInventory(m.Context.Profile.Id, request.ProviderId, inventory)

	searchResponses = []*models.HotelSearchResponse{}
	for _, invItem := range inventory {
		searchResponses = append(searchResponses, invItem.(*models.HotelSearchResponse))
	}

	result := &model.Inventory{
		Rooms:      []*model.HotelRoom{},
		HotelNotes: map[int]string{},
	}

	providerHotelDetailsList := []*model.ProviderHotelDetails{}

	for _, searchResponse := range searchResponses {
		if searchResponse != nil && searchResponse.Hotels != nil {

			for _, hotel := range searchResponse.Hotels {
				if hotel.RoomTypes != nil {

					providerHotelDetails := &model.ProviderHotelDetails{Hotel: hotel}
					providerHotelDetailsList = append(providerHotelDetailsList, providerHotelDetails)

					var providerRoomsContent *hotelprovidercontent.Rooms

					providerRoomsContent = roomsContent[hotel.ProviderId]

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
						result.Rooms = append(result.Rooms, room)

						providerHotelDetails.Rooms = append(providerHotelDetails.Rooms, room)
						providerHotelDetails.HbeRoomTypes = append(providerHotelDetails.HbeRoomTypes, roomType)
					}
				}

				if hotel.ProviderId == 1 || hotel.ProviderId == 5 || hotel.ProviderId == 18 || hotel.ProviderId == 19 {
					result.HotelNotes[hotel.ProviderId] = m.ItineraryAction.GenerateProviderNotes(hotel)
				} else {
					if len(result.Rooms) == 1 && request.RoomId != "" {
						result.HotelNotes[hotel.ProviderId] = hotel.Notes
					}
				}
			}
		}
	}

	result.RecommendedRooms = m.MakeRecommendedRooms(result.Rooms)

	m.Context.PriceLogTaskQueueManager.AddTaskItem(&utils.TaskItem{
		Payload: &model.PricelogPayload{
			ActionTypeId:  model.PricelogPayloadTypeId_HotelAdditionals,
			ActionId:      request.ActionId,
			ProfileId:     m.Context.Profile.Id,
			RequestedAt:   requestedAt,
			RequestValue:  request,
			ResponseValue: providerHotelDetailsList,
		},
	})

	return result
}
