package unicaapi

import (
	"encoding/json"
	"fmt"
	"roomres/model/unicaapi"
	"roomres/repository"
	"roomres/utils"
	"strconv"
	"strings"
	"time"
)

func (m *UnicaApiContentAction) SaveMappings(providers map[int]*repository.Provider, mappings []*unicaapi.Hotel) {

	for _, mapping := range mappings {

		for _, providerHotel := range mapping.ProviderHotels {

			providerHotelId := providerHotel.ProviderHotelId
			providerName := strings.ToLower(providerHotel.ProviderFamily)

			if providerIds, ok := m.ProviderMap[providerName]; ok {

				for _, providerId := range providerIds {

					contact, _ := json.Marshal(providerHotel.Contact)

					data := &repository.HotelProviderMapping{
						MappingId:       mapping.UnicaId,
						ProviderId:      providerId,
						ProviderHotelId: providerHotelId,

						HotelName:    providerHotel.Name,
						HotelContact: string(contact),

						Status: 1,

						CreatedAt: utils.NullTime{
							Time:  time.Now(),
							Valid: true,
						},
						UpdatedAt: utils.NullTime{
							Time:  time.Now(),
							Valid: true,
						},
						DetailsUpdatedAt: utils.NullTime{
							Time:  time.Now().Add(time.Second*2),
							Valid: true,
						},
					}
					ratingValue, err := strconv.ParseFloat(providerHotel.Rating, 32)
					if err == nil {
						data.HotelRating = float32(ratingValue)
					}

					if providerHotel.ProviderGeocodes != nil {
						data.HotelLat = providerHotel.ProviderGeocodes.Lat
						data.HotelLon = providerHotel.ProviderGeocodes.Long
					} else {
						data.HotelLat = providerHotel.GeoCode.Lat
						data.HotelLon = providerHotel.GeoCode.Long
					}

					if providerHotel.Contact.Address != nil {
						data.HotelAddressLine1 = providerHotel.Contact.Address.Line1
						data.HotelAddressLine2 = providerHotel.Contact.Address.Line2
						data.HotelCountryCode = providerHotel.Contact.Address.CountryCode
						data.HotelCity = providerHotel.Contact.Address.City
						data.HotelCityCode = providerHotel.Contact.Address.Code
						data.HotelStateCode = providerHotel.Contact.Address.StateCode
						data.HotelPostalCode = providerHotel.Contact.Address.PostalCode
						data.HotelDestinationCode = providerHotel.Contact.Address.DestinationCode
					}

					if provider, ok := providers[providerId]; ok {

						data.RRProviderHotelId = utils.ProduceHBEProviderHotelCode(
							provider.HotelCodeTemplate,
							data.ProviderHotelId,
							data.HotelCityCode,
							data.HotelStateCode,
							data.HotelDestinationCode,
							data.HotelCountryCode,
						)
					}

					//fmt.Println("1-", data)

					m.HotelProviderMappingRepository.Save(data)

					//fmt.Println("2-", data)
				}
			}
		}
	}
}

func (m *UnicaApiContentAction) SaveMappingsLight(providers map[int]*repository.Provider, mappings []*unicaapi.Hotel) {

	for _, mapping := range mappings {

		for _, providerHotel := range mapping.ProviderHotels {

			providerHotelId := providerHotel.ProviderHotelId
			providerName := strings.ToLower(providerHotel.ProviderFamily)

			if providerIds, ok := m.ProviderMap[providerName]; ok {

				for _, providerId := range providerIds {

					data := &repository.HotelProviderMappingLight{
						MappingId:       mapping.UnicaId,
						ProviderId:      providerId,
						ProviderHotelId: providerHotelId,

						Status: 1,

						CreatedAt: utils.NullTime{
							Time:  time.Now(),
							Valid: true,
						},
						UpdatedAt: utils.NullTime{
							Time:  time.Now(),
							Valid: true,
						},
					}
					if provider, ok := providers[providerId]; ok {

						data.RRProviderHotelId = utils.ProduceHBEProviderHotelCode(
							provider.HotelCodeTemplate,
							data.ProviderHotelId,
							"",
							"",
							"",
							"",
						)
					}

					m.HotelProviderMappingRepository.SaveLight(data)
				}
			}
		}
	}
}

func (m *UnicaApiContentAction) ProcessNewMappings(providers map[int]*repository.Provider) {
	offset := 0
	limit := 20

	//get last timestamp for new ones
	newTimestamp := m.ActionTimestampRepository.GetLastActionTimestamp(repository.ACTIONID_UNICA_NEW)
	newTime := utils.ZERO_TIME
	if newTimestamp != nil {
		newTime = newTimestamp.LastActionTimestamp.Format("2006-01-02T15:04:05Z")
		offset = newTimestamp.LastActionTimestampOffset
	} else {
		baseTime, _ := time.Parse("2006-01-02T15:04:05Z", utils.ZERO_TIME)
		newTimestamp = &repository.ActionTimestamp{
			ActionId:                  repository.ACTIONID_UNICA_NEW,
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

		hotelDetailsRequests := m.ProduceHotelDetailRequests(resp.Mappings)

		timeC := time.Now().UTC()

		fmt.Println("new hotels details for roomres", len(hotelDetailsRequests))

		hotelDetails := m.SendHotelDetailRequests(hotelDetailsRequests)

		timeD := time.Now().UTC()

		m.SaveMappings(providers, hotelDetails)

		timeE := time.Now().UTC()

		if len(resp.Mappings) == 0 {
			break
		} else {
			offset += len(resp.Mappings)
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