package unicaapi

import (
	"fmt"
	"roomres/model/unicaapi"
	"roomres/repository"
	"roomres/utils"
	"strings"
	"time"
)

func (m *UnicaApiContentAction) DeleteMappings(providers map[int]*repository.Provider, mappings []*unicaapi.Hotel) {

	for _, mapping := range mappings {

		for _, providerHotel := range mapping.ProviderHotels {

			providerHotelId := providerHotel.ProviderHotelId
			providerName := strings.ToLower(providerHotel.ProviderFamily)

			if providerIds, ok := m.ProviderMap[providerName]; ok {

				for _, providerId := range providerIds {

					mappingId := mapping.UnicaId
					providerId := providerId
					providerHotelId := providerHotelId
					disableTime := time.Now().UTC()

					m.HotelProviderMappingRepository.Disable(mappingId, providerId, providerHotelId, disableTime)
				}
			}
		}
	}
}

func (m *UnicaApiContentAction) ProcessDeleteMappings(providers map[int]*repository.Provider) {
	offset := 0
	limit := 100

	//get last timestamp for new ones
	newTimestamp := m.ActionTimestampRepository.GetLastActionTimestamp(repository.ACTIONID_UNICA_DELETE)
	newTime := utils.ZERO_TIME
	if newTimestamp != nil {
		newTime = newTimestamp.LastActionTimestamp.Format("2006-01-02T15:04:05Z")
		offset = newTimestamp.LastActionTimestampOffset
	} else {
		baseTime, _ := time.Parse("2006-01-02T15:04:05Z", utils.ZERO_TIME)
		newTimestamp = &repository.ActionTimestamp{
			ActionId:                  repository.ACTIONID_UNICA_DELETE,
			LastActionTimestamp:       baseTime,
			LastActionTimestampOffset: repository.ACTION_TIMESTAMP_ZERO_OFFSET,
		}
		m.ActionTimestampRepository.Save(newTimestamp)
	}

	//search new hotels first
	counterTimeNewHotels := 0.0
	counterTimeDetailsHotels := 0.0
	counterTimeSaveMappings := 0.0
	counterTimeTotal := 0.0

	for true {

		timeA := time.Now().UTC()

		//get all hotels from last timestamp
		err, resp := m.UnicaApiClientAction.GetDeletedHotels(&unicaapi.GeneralHotelsRequest{
			Offset:             offset,
			Limit:              limit,
			LastUpdateDateTime: newTime,
		})

		timeB := time.Now().UTC()

		if err != nil {
			fmt.Println("UnicaApiClientAction.GetDeletedHotels ", err)
			break
		}

		fmt.Println("deleted hotels from unica", len(resp.Mappings), offset, limit)

		//hotelDetailsRequests := m.ProduceHotelDetailRequests(resp.Mappings)

		timeC := time.Now().UTC()

		//fmt.Println("new hotels details for roomres", len(hotelDetailsRequests))

		hotelDetails := m.ProduceMappingsLight(resp.Mappings)

		timeD := time.Now().UTC()

		m.DeleteMappings(providers, hotelDetails)

		timeE := time.Now().UTC()

		if len(resp.Mappings) == 0 {
			break
		} else {
			offset += len(resp.Mappings)
			fmt.Println(resp.Mappings[0])
			newTimestamp.LastActionTimestampOffset = offset
			m.ActionTimestampRepository.Save(newTimestamp)
		}

		counterTimeNewHotels += timeB.Sub(timeA).Seconds()
		counterTimeDetailsHotels += timeD.Sub(timeC).Seconds()
		counterTimeSaveMappings += timeE.Sub(timeD).Seconds()
		counterTimeTotal += timeE.Sub(timeA).Seconds()

		fmt.Println(counterTimeTotal, counterTimeNewHotels+counterTimeDetailsHotels+counterTimeSaveMappings,
			counterTimeNewHotels, counterTimeDetailsHotels, counterTimeSaveMappings)
	}

	//save new timestamp
	newTimestamp.LastActionTimestamp = time.Now().UTC()
	newTimestamp.LastActionTimestampOffset = repository.ACTION_TIMESTAMP_ZERO_OFFSET
	m.ActionTimestampRepository.Save(newTimestamp)
}
