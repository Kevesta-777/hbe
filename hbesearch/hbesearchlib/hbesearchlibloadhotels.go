package hbesearchlib

import (
	"fmt"
	"net/url"
	"roomres/action/hotelprovidercontent"
	"roomres/hbemodels/models"
	"roomres/repository"
	roomresutils "roomres/utils"
	"strconv"
	"strings"
	"time"

	. "github.com/ahmetb/go-linq"
)

func (m *HbeSearchEngine) LoadHotels(hotelSearchItems *models.HotelSearchItems, repositoryFactory *repository.RepositoryFactory) {

	//hotelRepository := repositoryFactory.CreateHotelRepository()

	var hotelIds []int

	From(hotelSearchItems.Items).Select(func(item interface{}) interface{} {
		hotelId, err := strconv.Atoi(item.(*models.HotelSearchItem).SystemHotelId)
		if err != nil {
			panic(err)
		}
		return hotelId
	}).ToSlice(&hotelIds)

	time1 := time.Now()

	//hotels := m.TransformHotelData(hotelRepository.ListFullInfoByHotelIds(hotelIds))
	hotels := m.TransformHotelData(m.HotelProviderContentAction.ListFullInfoByHotelIds(hotelIds, hotelprovidercontent.SearchViewOption))

	time2 := time.Now()

	m.Log.LogEvent(roomresutils.EventTypeInfo2,
		"load hotels ",
		fmt.Sprintf("%.3f", time2.Sub(time1).Seconds()),
	)

	for _, hotelSearchItem := range hotelSearchItems.Items {
		hotelId, err := strconv.Atoi(hotelSearchItem.SystemHotelId)

		if err != nil {

			m.Log.LogEvent(roomresutils.EventTypeError,
				"LoadHotels ",
				fmt.Sprintf("can not parse %s", hotelSearchItem.SystemHotelId),
			)

			return
		}

		if hotel, ok := hotels[hotelId]; ok {

			hotelSearchItem.HotelData = hotel
		} else {

			m.Log.LogEvent(roomresutils.EventTypeError,
				"LoadHotels ",
				fmt.Sprintf("not found %s\n", hotelSearchItem.SystemHotelId),
			)
			return
		}

	}
}

func (m *HbeSearchEngine) TransformHotelData(hotels map[int]*repository.Hotel) map[int]*repository.Hotel {

	for _, hotel := range hotels {

		for j, _ := range hotel.HotelImages {

			hotelImage := hotel.HotelImages[j]

			m.Transform(hotelImage)
		}
	}

	return hotels
}

func (m *HbeSearchEngine) Transform(hotelImage *repository.HotelImage) {

	if strings.Contains(hotelImage.ImageUrl, "?prd=3") {

		m.TransformHBImage(hotelImage)
	}

}

func (m *HbeSearchEngine) TransformHBImage(hotelImage *repository.HotelImage) {

	baseUrl := strings.Split(hotelImage.GetImageUrl(), "?")[0]

	imageServiceUrl := m.ImageServiceUrl

	if imageServiceUrl != "" {

		hotelImage.ImageUrl = imageServiceUrl + "?url=" + url.PathEscape(baseUrl) + "&size=235x235"
		hotelImage.SkipUrlChange = true
	}
}
