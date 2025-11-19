package hotelprovidercontent

import (
	"fmt"
	utils2 "roomres/action/utils"
	"roomres/hbemodels/models"
	"roomres/model/hotelprovidercontent"
	"roomres/repository"
	"strconv"
	"sync"
)

const (
	SearchViewOption   = 1
	DetailedViewOption = 2
)

func (m *HotelProviderContentAction) GetFullInfo(hotelId int) *repository.Hotel {

	var hotels = m.ListFullInfoByHotelIds([]int{hotelId}, DetailedViewOption)

	if hotels == nil || len(hotels) == 0 {

		fmt.Printf("%s %d \n", " no db content -", hotelId)

		return nil
	}

	return hotels[hotelId]
}

func (m *HotelProviderContentAction) ListFullInfoByHotelIds(hotelIds []int, option int) map[int]*repository.Hotel {

	indexedHotels := map[int]*repository.Hotel{}

	var mapHotels map[int]*repository.Hotel
	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		mapHotels = m.HotelRepository.MapByHotelIds(hotelIds)
		wg.Done()
	}()

	rapidIds := m.MapRapidSupplierIdByHotelId(hotelIds)

	contentItems := func() map[string]*hotelprovidercontent.WebsiteHotelContent {

		ids := []string{}
		for _, s := range rapidIds {
			ids = append(ids, s)
		}

		return m.ListWebsiteContent(ProviderIdRapid, ids)
	}()

	wg.Wait()

	var notFoundIds []int

	for hotelId, rapidId := range rapidIds {

		if content, ok := contentItems[rapidId]; ok {

			var hotel = m.ProduceFullHotelFromContent(hotelId, content, option)

			if hotel == nil {
				fmt.Printf("%s %d \n", " failed content -", hotelId)
				notFoundIds = append(notFoundIds, hotelId)
				continue
			}

			if mapHotel, ok := mapHotels[hotelId]; ok {

				mapHotel.HotelAttributes = hotel.HotelAttributes
				mapHotel.HotelImages = hotel.HotelImages
				mapHotel.GuestRating = hotel.GuestRating

				indexedHotels[hotelId] = mapHotel
			} else {

				indexedHotels[hotelId] = hotel
			}

			continue
		}

		fmt.Printf("%s %d \n", " not found content -", hotelId)
		notFoundIds = append(notFoundIds, hotelId)
	}

	for _, hotelId := range hotelIds {
		if _, ok := rapidIds[hotelId]; !ok {
			notFoundIds = append(notFoundIds, hotelId)
		}
	}

	if len(notFoundIds) > 0 {

		var wg sync.WaitGroup
		wg.Add(1)

		var contentItems map[string]*hotelprovidercontent.WebsiteHotelContent

		go func() {

			ids := []string{}
			for _, id := range notFoundIds {
				ids = append(ids, strconv.Itoa(id))
			}

			contentItems = m.ListWebsiteContent(models.EAN, ids)

			wg.Done()
		}()

		//hotels := m.HotelRepository.ListFullInfoByHotelIds(notFoundIds)
		hotels := m.HotelRepository.ListFullInfoByHotelIds_NoImagesNoAttr(notFoundIds)

		wg.Wait()

		for hotelId, hotel := range hotels {

			if content, ok := contentItems[strconv.Itoa(hotelId)]; ok {

				var hotelFromContent = m.ProduceFullHotelFromContent(hotelId, content, option)

				if hotelFromContent == nil {
					fmt.Printf("%s %d \n", " failed content second -", hotelId)
				} else {

					indexedHotels[hotelId] = hotelFromContent

					continue
				}
			}

			indexedHotels[hotelId] = hotel
		}
	}

	return indexedHotels
}

func (m *HotelProviderContentAction) ListFullInfoByHotelIds_including_hotel_name(hotelIds []int, option int) map[int]*repository.Hotel {

	indexedHotels := map[int]*repository.Hotel{}

	rapidIds := m.MapRapidSupplierIdByHotelId(hotelIds)

	contentItems := func() map[string]*hotelprovidercontent.WebsiteHotelContent {

		ids := []string{}
		for _, s := range rapidIds {
			ids = append(ids, s)
		}

		return m.ListWebsiteContent(ProviderIdRapid, ids)
	}()

	var notFoundIds []int

	for hotelId, rapidId := range rapidIds {

		if content, ok := contentItems[rapidId]; ok {

			var hotel = m.ProduceFullHotelFromContent(hotelId, content, option)

			if hotel == nil {
				fmt.Printf("%s %d \n", " failed content -", hotelId)
				notFoundIds = append(notFoundIds, hotelId)
				continue
			}

			indexedHotels[hotelId] = hotel
			continue
		}

		fmt.Printf("%s %d \n", " not found content -", hotelId)
		notFoundIds = append(notFoundIds, hotelId)
	}

	for _, hotelId := range hotelIds {
		if _, ok := rapidIds[hotelId]; !ok {
			notFoundIds = append(notFoundIds, hotelId)
		}
	}

	if len(notFoundIds) > 0 {
		//hotels := m.HotelRepository.ListFullInfoByHotelIds(notFoundIds)
		hotels := m.HotelRepository.ListFullInfoByHotelIds_NoImagesNoAttr(notFoundIds)
		for hotelId, hotel := range hotels {
			indexedHotels[hotelId] = hotel
		}
	}

	return indexedHotels
}

func (m *HotelProviderContentAction) GetRapidSupplierIdByHotelId(hotelId int) string {

	hotelMappingsIndexed := m.MapRapidSupplierIdByHotelId([]int{hotelId})

	if len(hotelMappingsIndexed) == 0 {

		fmt.Printf("%s %d \n", " no mappings -", hotelId)
		return ""
	}

	return hotelMappingsIndexed[hotelId]
}

func (m *HotelProviderContentAction) MapRapidSupplierIdByHotelId(hotelIds []int) map[int]string {

	var hotelIdStr []string

	for _, hotelId := range hotelIds {
		hotelIdStr = append(hotelIdStr, strconv.Itoa(hotelId))
	}

	hotelMappings := m.HotelMappingRepository.ListHotelMappingByProviderAndPrimaryProviderIdWithPrimarySupplierId(
		utils2.GetProviderIdForMapping(ProviderIdRapid), models.EAN, hotelIdStr,
	)

	rapidMappings := map[int]string{}

	for _, mapping := range hotelMappings {

		hotelId, _ := strconv.Atoi(mapping.PrimarySupplierId)

		if _, ok := rapidMappings[hotelId]; !ok {
			rapidMappings[hotelId] = mapping.SupplierId
		}
	}

	return rapidMappings
}

func (m *HotelProviderContentAction) ProduceFullHotelFromContent(hotelId int, content *hotelprovidercontent.WebsiteHotelContent, option int) *repository.Hotel {

	if content == nil {
		return nil
	}

	hotel := &repository.Hotel{HotelId: hotelId}

	hotel.Name = content.Name
	hotel.StarRating = float32(content.StarRating)
	hotel.Lat = float32(content.Lat)
	hotel.Lon = float32(content.Lon)

	if content.Address != nil {
		hotel.City = content.Address.City
		hotel.State = content.Address.State
		hotel.PostalCode = content.Address.PostalCode
		hotel.Country = content.Address.Country
		hotel.Address1 = content.Address.Line1
		hotel.Address2 = content.Address.Line2
		hotel.FullAddressFromContent = content.Address.FullAddress
	}

	if content.GuestRating != nil {
		hotel.GuestRating = &repository.GuestRating{
			Count:                 content.GuestRating.Count,
			RecommendationPercent: content.GuestRating.RecommendationPercent,
			OverallRating:         content.GuestRating.OverallRating,
			Items: func() []*repository.GuestRatingItem {

				items := []*repository.GuestRatingItem{}

				if content.GuestRating.Items != nil {
					for _, ratingItem := range content.GuestRating.Items {
						item := &repository.GuestRatingItem{
							Name:          ratingItem.Name,
							Rating:        ratingItem.Rating,
							RatingPresent: true, //ratingItem.RatingPresent,
						}
						items = append(items, item)
					}
				}

				return items
			}(),
		}
	}

	if content.Images != nil {

		for _, image := range content.Images {

			item := &repository.HotelImage{
				HotelId:       hotelId,
				Caption:       image.Caption,
				ThumbnailUrl:  image.ThumbnailUrl,
				DefaultImage:  image.Primary,
				SkipUrlChange: false,
			}

			if option == SearchViewOption {
				item.ImageUrl = image.SearchUrl
			} else {
				item.ImageUrl = image.DetailUrl
			}

			hotel.HotelImages = append(hotel.HotelImages, item)
		}
	}

	if content.Amenities != nil {

		for _, amenity := range content.Amenities {

			hotel.HotelAttributes = append(hotel.HotelAttributes, &repository.HotelAttribute{
				HotelId: hotelId,
				AttributeId: func() int {
					id, _ := strconv.Atoi(amenity.Id)
					return id
				}(),
				AttributeDesc: amenity.Name,
				Type:          "",
				SubType:       "",
			})
		}
	}

	return hotel
}
