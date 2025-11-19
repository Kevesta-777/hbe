package action

import (
	"fmt"
	"roomres/model/hotelcollection"
	"roomres/repository"
	"time"
)

func (m *HotelCollectionAction) PopulateSearchInfo() {

	indexedHotels := map[int]*hotelcollection.SearchInfo{}

	var populateConfirmedBookings = func(searchInfoStatsDb *repository.SearchInfoStats, searchInfoStats *hotelcollection.SearchInfoStats) {

		searchInfoStats.NumTimesBooked = searchInfoStatsDb.NumTimesBooked
		searchInfoStats.Revenue = searchInfoStatsDb.Revenue
		searchInfoStats.NumAgentsBooked = searchInfoStatsDb.NumAgentsBooked
		searchInfoStats.NumTimesDraftConfirmed = searchInfoStatsDb.NumTimesDraft
	}

	m.PopulateSearchInfoBookings(
		indexedHotels,
		m.HotelCollectionRepository.ListSearchInfoStatsBookingConfirmed(),
		populateConfirmedBookings)

	var populateAllBookings = func(searchInfoStatsDb *repository.SearchInfoStats, searchInfoStats *hotelcollection.SearchInfoStats) {

		searchInfoStats.NumTimesDraftAll = searchInfoStatsDb.NumTimesDraft
	}

	m.PopulateSearchInfoBookings(
		indexedHotels,
		m.HotelCollectionRepository.ListSearchInfoStatsBookingAll(),
		populateAllBookings)


	m.SaveSearchInfo(indexedHotels)
}

func (m *HotelCollectionAction) SaveSearchInfo(indexedHotels map[int]*hotelcollection.SearchInfo) {

	counter := 0
	for hotelId, item := range indexedHotels {

		var hotelCollection = m.HotelCollectionRepository.Get(hotelId)

		if hotelCollection == nil {
			hotelCollection = &repository.HotelCollection{
				HotelId: hotelId,
			}
		}

		hotelCollectionDb, _ := hotelcollection.NewHotelCollectionDb(hotelCollection)

		hotelCollectionDb.SearchInfo = item
		hotelCollectionDb.Serialize()

		hotelCollectionDb.HotelCollection.UpdatedAt = time.Now().UTC()

		m.HotelCollectionRepository.Save(hotelCollectionDb.HotelCollection)

		counter ++
		if counter %100 == 0 {
			fmt.Println("SaveSearchInfo", counter)
		}
	}
}

func (m *HotelCollectionAction) PopulateSearchInfoBookings(
	indexedHotels map[int]*hotelcollection.SearchInfo,
	searchInfoStatsDb []*repository.SearchInfoStats,
	populateFunc func(searchInfoStatsDb *repository.SearchInfoStats, searchInfoStats *hotelcollection.SearchInfoStats)) {

	for _, item := range searchInfoStatsDb {

		if _, ok := indexedHotels[item.HotelId]; !ok {

			indexedHotels[item.HotelId] = &hotelcollection.SearchInfo{
				Container: &hotelcollection.SearchInfoContainer{
					StatsItems: []*hotelcollection.SearchInfoStats{},
				},
			}
		}

		searchInfo := indexedHotels[item.HotelId]

		var searchInfoStats = searchInfo.Container.Find(item.ProfileId)

		if searchInfoStats == nil {
			searchInfoStats = &hotelcollection.SearchInfoStats{ProfileId: item.ProfileId}
			searchInfo.Container.StatsItems = append(searchInfo.Container.StatsItems, searchInfoStats)
		}

		populateFunc(item, searchInfoStats)
	}

}
