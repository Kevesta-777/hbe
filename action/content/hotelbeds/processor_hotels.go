package hotelbeds

import (
	"encoding/json"
	"fmt"
	"roomres/model/hotelbeds"
	"roomres/model/hotelprovidercontent"
	"roomres/repository"
	"roomres/utils"
	"strconv"
	"strings"
	"time"
)

const (
	RoomFacilityGroupCode = 60
	BedInfoGroupCode      = 61
	RoomSizeFacilityCode  = 295
)

func (m *HotelbedsContentAction) ProcessSpecificHotels(specificHotelIds []string) {

	context := m.LoadContext()

	for _, id := range specificHotelIds {

		err, data := m.HotelbedsClientAction.SendSpecificContentRequest(&hotelbeds.Request{
			ContentUrl: m.HotelbedsClientAction.Settings.ContentHotels + "/" + id + "/details",
		})

		if err != nil {
			fmt.Println("error", err, string(data))
		}

		var hotelDetailsResponse *hotelbeds.HotelDetailsResponse

		parsingError := json.Unmarshal(data, &hotelDetailsResponse)

		if parsingError != nil {

			fmt.Println("Parsing Error", parsingError)
		}

		if hotelDetailsResponse.Hotel != nil {

			hotel := &hotelbeds.Hotel{
				Code:            hotelDetailsResponse.Hotel.Code,
				DestinationCode: hotelDetailsResponse.Hotel.Destination.Code,
				Rooms:           hotelDetailsResponse.Hotel.Rooms,
				Images:          hotelDetailsResponse.Hotel.Images,
			}

			m.ProcessHotel(context, hotel)
		}
	}

}

func (m *HotelbedsContentAction) ProcessAllHotels() {

	context := m.LoadContext()

	hotelsPerBatch := 100

	lastTo := 1

	for true {

		err, data := m.HotelbedsClientAction.SendContentRequest(&hotelbeds.Request{
			ContentUrl: m.HotelbedsClientAction.Settings.ContentHotels,
			From:       lastTo,
			To:         lastTo + hotelsPerBatch,
		})

		if err != nil {
			fmt.Println("error", err, string(data))
		}

		var hotelsResponse *hotelbeds.HotelsResponse

		parsingError := json.Unmarshal(data, &hotelsResponse)

		if parsingError != nil {

			fmt.Println("Parsing Error", parsingError)
		}

		if hotelsResponse == nil || len(hotelsResponse.Hotels) == 0 {
			break
		}

		fmt.Println("Hotels Received:", len(hotelsResponse.Hotels), " last index ", lastTo)

		for _, hotel := range hotelsResponse.Hotels {

			m.ProcessHotel(context, hotel)
		}

		fmt.Println("Hotels Processed:", len(hotelsResponse.Hotels), " last index ", lastTo)

		lastTo += hotelsPerBatch
	}

}

func (m *HotelbedsContentAction) ProcessHotel(context *hotelbeds.Context, hotel *hotelbeds.Hotel) {

	hotelContents := m.HotelProviderContentRepository.ListShortByProviderHotelRef(
		3,
		fmt.Sprintf("%s-%d", /*hotel.DestinationCode*/ "DDD", hotel.Code))

	hotelContentsIndexed := map[int]*repository.HotelProviderContent{}

	for _, content := range hotelContents {
		hotelContentsIndexed[content.ContentItemEnum] = content
	}

	var findContentItem = func(contentItemEnum int) *repository.HotelProviderContent {

		if content, ok := hotelContentsIndexed[contentItemEnum]; ok {
			return content
		}

		return nil
	}

	{
		var extract = m.ExtractRooms(context, hotel)

		if extract != nil && len(extract.Rooms) > 0 {

			itemData, _ := json.Marshal(extract)

			item := &repository.HotelProviderContent{
				ProviderId:      3,
				HotelRef:        fmt.Sprintf("%s-%d", /*hotel.DestinationCode*/ "DDD", hotel.Code),
				ContentItemEnum: repository.ContentItemEnum_Rooms,
				ContentItemData: string(itemData),
				UpdatedAt:       time.Now().UTC(),
			}

			var current = findContentItem(repository.ContentItemEnum_Rooms)

			if current == nil {
				m.HotelProviderContentRepository.Create(item)
			} else {
				current.ContentItemData = item.ContentItemData
				current.UpdatedAt = item.UpdatedAt
				m.HotelProviderContentRepository.UpdateData(current)
			}

		}
	}

}

func (m *HotelbedsContentAction) ExtractRooms(context *hotelbeds.Context, hotel *hotelbeds.Hotel) *hotelprovidercontent.Rooms {

	indexedRoomImages := map[string][]*hotelbeds.Image{}

	for _, image := range hotel.Images {

		key := strings.ToUpper(image.RoomCode)

		if _, ok := indexedRoomImages[key]; !ok {
			indexedRoomImages[key] = []*hotelbeds.Image{}
		}

		indexedRoomImages[key] = append(indexedRoomImages[key], image)
	}

	rooms := &hotelprovidercontent.Rooms{}

	if hotel.Rooms == nil || len(hotel.Rooms) == 0 {
		return rooms
	}

	for _, room := range hotel.Rooms {

		//fmt.Println("room ", *room)

		roomImages, foundImages := indexedRoomImages[room.RoomCode]

		roomType, foundRoomType := context.RoomTypes[room.RoomCode]

		//fmt.Println("room data : ", foundImages, foundRoomType, len(context.RoomTypes))

		if !foundRoomType {
			continue
		}

		r := &hotelprovidercontent.Room{
			Name:        roomType.Description,
			Code:        room.RoomCode,
			Description: roomType.Description,
			MaxAdults:   room.MaxAdults,
			MaxChildren: room.MaxChildren,
			MaxPax:      room.MaxPax,
		}

		if room.MaxPax < 5 {
			r.MaxOccupancy = &hotelprovidercontent.MaxOccupancy{
				Total:    room.MaxPax,
				Children: room.MaxChildren,
				Adults:   room.MaxAdults,
			}
		}

		if foundImages {

			for _, image := range roomImages {

				roomImage := &hotelprovidercontent.RoomImage{
					Primary: true,
					Caption: "",
					Urls:    []*hotelprovidercontent.RoomImageUrl{},
				}

				roomImage.Urls = append(roomImage.Urls, &hotelprovidercontent.RoomImageUrl{
					ImageUrl: "https://photos.hotelbeds.com/giata/bigger/" + image.Path,
					Size:     "",
				})

				r.Images = append(r.Images, roomImage)
			}

		}

		for _, facility := range room.Facilities {

			if facility.FacilityCode == RoomSizeFacilityCode {

				r.RoomSize = &hotelprovidercontent.RoomSize{
					SquareMeters: float32(facility.Number),
					SquareFeets:  float32(facility.Number) * utils.SquareMetersToSquareFeets,
				}

				continue
			}

			if facility.FacilityGroupCode == RoomFacilityGroupCode {

				key := fmt.Sprintf("%d-%d", facility.FacilityCode, facility.FacilityGroupCode)

				if facility, found := context.Facilities[key]; found {

					r.Amenities = append(r.Amenities, &hotelprovidercontent.Amenity{
						Id:    strconv.Itoa(facility.Code),
						Name:  facility.Description.Content,
						Value: "",
					})

					continue
				}
			}
		}

		//bedsByOrder := map[string]map[int][]*hotelprovidercontent.Bed{}
		beds := []*hotelprovidercontent.Bed{}

		for _, stay := range room.RoomStays {

			//fmt.Println("Stay", *stay)

			//bedsByOrder[stay.Order] = map[int][]*hotelprovidercontent.Bed{}

			for _, facility := range stay.RoomStayFacilities {

				//fmt.Println("Stay Facility", *facility)

				if facility.FacilityGroupCode == RoomFacilityGroupCode {

					key := fmt.Sprintf("%d-%d", facility.FacilityCode, facility.FacilityGroupCode)

					if facilityDict, found := context.Facilities[key]; found {

						r.Amenities = append(r.Amenities, &hotelprovidercontent.Amenity{
							Id:    strconv.Itoa(facilityDict.Code),
							Name:  facilityDict.Description.Content,
							Value: "",
						})
					}

					continue
				}

				if facility.FacilityGroupCode == BedInfoGroupCode {

					key := fmt.Sprintf("%d-%d", facility.FacilityCode, facility.FacilityGroupCode)

					if facilityDict, found := context.Facilities[key]; found {

						//fmt.Println("Stay Facility Bed", *facility, *facilityDict)

						for i := 0; i < facility.Number; i++ {
							//bedsByOrder[stay.Order][stayIndex] = append(bedsByOrder[stay.Order][stayIndex], &hotelprovidercontent.Bed{
							//	Description: facilityDict.Description.Content})

							beds = append(beds, &hotelprovidercontent.Bed{
								Description: facilityDict.Description.Content})
						}
					} else {
						fmt.Println("Not found", facility.FacilityCode)
					}

					continue
				}
			}
		}

		/*
			for _, stays := range bedsByOrder {

				description := ""

				for _, beds := range stays {

					if description != "" && len(beds) > 0 {
						description += " or "
					}

					for i, bed := range beds {

						if i > 0 {
							description += " and "
						}

						description += bed.Description
					}
				}

				if description != "" {
					beds = append(beds, &hotelprovidercontent.Bed{Description: description})
				}
			}*/

		r.Beds = append(r.Beds, beds...)

		rooms.Rooms = append(rooms.Rooms, r)
	}

	//fmt.Println("rooms: ", rooms)

	return rooms
}
