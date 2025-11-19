package unicaapi

import (
	"fmt"
	"roomres/model/unicaapi"
	"roomres/repository"
	"roomres/utils"
	"time"
)

func (m *UnicaApiContentAction) ProduceMappingsLight(newMappings []*unicaapi.Mappings) []*unicaapi.Hotel {

	mappings := []*unicaapi.Hotel{}

	for _, newMapping := range newMappings {

		mapping := &unicaapi.Hotel{UnicaId: newMapping.UnicaId, ProviderHotels: []*unicaapi.ProviderHotel{}}

		for _, hotel := range newMapping.ProviderHotels {

			mapping.ProviderHotels = append(mapping.ProviderHotels, &unicaapi.ProviderHotel{
				UnicaId:          newMapping.UnicaId,
				ProviderHotelId:  hotel.ProviderHotelId,
				ProviderFamily:   hotel.ProviderFamily,
			})
		}

		mappings = append(mappings, mapping)
	}

	return mappings
}

func (m *UnicaApiContentAction) ProcessNewMappingsLight(providers map[int]*repository.Provider) {
	offset := 0
	limit := 100

	//get last timestamp for new ones
	newTimestamp := m.ActionTimestampRepository.GetLastActionTimestamp(repository.ACTIONID_UNICA_NEW_LIGHT)
	newTime := utils.ZERO_TIME
	if newTimestamp != nil {
		newTime = newTimestamp.LastActionTimestamp.Format("2006-01-02T15:04:05Z")
		offset = newTimestamp.LastActionTimestampOffset
	} else {
		baseTime, _ := time.Parse("2006-01-02T15:04:05Z", utils.ZERO_TIME)
		newTimestamp = &repository.ActionTimestamp{
			ActionId:                  repository.ACTIONID_UNICA_NEW_LIGHT,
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
		err, resp := m.UnicaApiClientAction.GetNewHotels(&unicaapi.GeneralHotelsRequest{
			Offset:             offset,
			Limit:              limit,
			LastUpdateDateTime: newTime,
		})

		timeB := time.Now().UTC()

		if err != nil {
			fmt.Println("UnicaApiClientAction.GetNewHotels ", err)
			break
		}

		fmt.Println("new hotels from unica", len(resp.Mappings), offset, limit)

		//hotelDetailsRequests := m.ProduceHotelDetailRequests(resp.Mappings)

		timeC := time.Now().UTC()

		//fmt.Println("new hotels details for roomres", len(hotelDetailsRequests))

		hotelDetails := m.ProduceMappingsLight(resp.Mappings)

		timeD := time.Now().UTC()

		m.SaveMappingsLight(providers, hotelDetails)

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
