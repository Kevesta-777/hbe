package action

import (
	"encoding/json"
	"fmt"
	dsaction "roomres/action/directsupplier"
	"roomres/hbemodels/models"
	"roomres/model/hotelprovidercontent"
	"roomres/repository"
	"time"
)

func (m *DirectSupplierInventoryAction) UpdateRoomsContent(dsHotelId int) {

	rooms, err := m.GetRooms(dsHotelId)

	if err != nil {
		return
	}

	contentRooms := &hotelprovidercontent.Rooms{}

	for _, room := range rooms {

		r := &hotelprovidercontent.Room{
			Name:        room.Name,
			Code:        fmt.Sprintf("%d", room.Id),
			Description: room.Name,
		}

		for i, image := range room.RoomDetails.Images {

			roomImage := &hotelprovidercontent.RoomImage{
				Primary: i == 0,
				Urls:    []*hotelprovidercontent.RoomImageUrl{},
			}

			roomImage.Urls = append(roomImage.Urls, &hotelprovidercontent.RoomImageUrl{
				ImageUrl: image.PreviewUrl,
				Size:     "100px",
			})

			r.Images = append(r.Images, roomImage)
		}

		contentRooms.Rooms = append(contentRooms.Rooms, r)
	}

	if contentRooms != nil && len(contentRooms.Rooms) > 0 {

		itemData, _ := json.Marshal(contentRooms)

		//hotelRef := fmt.Sprintf("%d", dsHotelId)
		hotelRef := dsaction.DsHotelIdToHbeHotelRef(dsHotelId)

		item := &repository.HotelProviderContent{
			ProviderId:      models.DirectSupplier,
			HotelRef:        hotelRef,
			ContentItemEnum: repository.ContentItemEnum_Rooms,
			ContentItemData: string(itemData),
			UpdatedAt:       time.Now().UTC(),
		}

		var current = m.HotelProviderContentRepository.GetByProviderHotelRefItemEnum(
			models.DirectSupplier,
			hotelRef,
			repository.ContentItemEnum_Rooms)

		if current == nil {
			m.HotelProviderContentRepository.Create(item)
		} else {
			current.ContentItemData = item.ContentItemData
			current.UpdatedAt = item.UpdatedAt
			m.HotelProviderContentRepository.UpdateData(current)
		}

	}
}
