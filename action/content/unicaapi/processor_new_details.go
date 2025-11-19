package unicaapi

import (
	"fmt"
	"roomres/hbemodels/models"
	"roomres/model/unicaapi"
	"roomres/repository"
	"strings"
	"time"

	"github.com/go-errors/errors"
)

type HotelDetailsRequest struct {
	ProviderFamily string
	UnicaIds       []int64
}

func (m *UnicaApiContentAction) ProcessDetailsUpdates(providers map[int]*repository.Provider) {

	limit := 100
	providerIdsToUpdate := []int{models.Restel, models.TeamAmerica, models.DOTW, models.DOTWPromo}

	//search new hotels first
	counterTimeNewHotels := 0.0
	counterTimeDetailsHotels := 0.0
	counterTimeSaveMappings := 0.0
	counterTimeTotal := 0.0

	for {

		timeA := time.Now().UTC()

		mappingsToUpdate := m.HotelProviderMappingRepository.ListDetailedUpdates(providerIdsToUpdate, limit)

		if len(mappingsToUpdate) == 0 {
			break
		}

		timeB := time.Now().UTC()

		hotelDetailsRequests := m.ProduceHotelDetailsRequestsFromMappings(mappingsToUpdate, providers)

		for _, request := range hotelDetailsRequests {

			fmt.Println("request ", len(request.UnicaIds))
		}

		timeC := time.Now().UTC()

		//hotelDetails := m.SendHotelDetailRequestsSingleCall(hotelDetailsRequests)
		hotelDetails := m.SendHotelDetailRequests(hotelDetailsRequests)

		fmt.Println("response ", len(hotelDetails))

		timeD := time.Now().UTC()

		m.SaveMappings(providers, hotelDetails)

		timeE := time.Now().UTC()

		counterTimeNewHotels += timeB.Sub(timeA).Seconds()
		counterTimeDetailsHotels += timeD.Sub(timeC).Seconds()
		counterTimeSaveMappings += timeE.Sub(timeD).Seconds()
		counterTimeTotal += timeE.Sub(timeA).Seconds()

		fmt.Println(len(mappingsToUpdate), counterTimeTotal, counterTimeNewHotels+counterTimeDetailsHotels+counterTimeSaveMappings,
			counterTimeNewHotels, counterTimeDetailsHotels, counterTimeSaveMappings)
	}
}

func (m *UnicaApiContentAction) ProduceHotelDetailRequests(newMappings []*unicaapi.Mappings) []*HotelDetailsRequest {

	itemsMap := map[string]*HotelDetailsRequest{}

	for _, mapping := range newMappings {

		for _, hotel := range mapping.ProviderHotels {

			if _, ok := m.ProviderMap[strings.ToLower(hotel.ProviderFamily)]; !ok {
				break
			}

			if _, ok := itemsMap[hotel.ProviderFamily]; !ok {
				itemsMap[hotel.ProviderFamily] = &HotelDetailsRequest{
					ProviderFamily: hotel.ProviderFamily,
					UnicaIds:       []int64{},
				}
			}

			itemsMap[hotel.ProviderFamily].UnicaIds = append(itemsMap[hotel.ProviderFamily].UnicaIds, mapping.UnicaId)
		}
	}

	items := []*HotelDetailsRequest{}

	for _, item := range itemsMap {
		items = append(items, item)
	}

	return items
}

func (m *UnicaApiContentAction) ProduceHotelDetailsRequestsFromMappings(
	mappings []*repository.HotelProviderMapping,
	providers map[int]*repository.Provider) []*HotelDetailsRequest {

	itemsMap := map[int]*HotelDetailsRequest{}

	for _, mapping := range mappings {

		if _, ok := itemsMap[mapping.ProviderId]; !ok {
			itemsMap[mapping.ProviderId] = &HotelDetailsRequest{
				ProviderFamily: providers[mapping.ProviderId].MappingProviderName.String,
				UnicaIds:       []int64{},
			}
		}

		itemsMap[mapping.ProviderId].UnicaIds = append(itemsMap[mapping.ProviderId].UnicaIds, mapping.MappingId)
	}

	items := []*HotelDetailsRequest{}

	for _, item := range itemsMap {
		items = append(items, item)

		//fmt.Println("items",item)
	}

	return items
}

func (m *UnicaApiContentAction) SendHotelDetailRequests(requests []*HotelDetailsRequest) []*unicaapi.Hotel {

	items := []*unicaapi.Hotel{}

	if len(requests) == 0 {
		return items
	}

	ch := make(chan []*unicaapi.Hotel)

	for _, request := range requests {

		go func(hotelDetailsRequestData *HotelDetailsRequest) {

			defer func() {

				if err := recover(); err != nil {

					fmt.Println("recovered error", errors.Wrap(err, 2).ErrorStack())

					ch <- []*unicaapi.Hotel{}

					return
				}
			}()

			requestApi := &unicaapi.GetHotelContentRequest{
				UnicaIds:            hotelDetailsRequestData.UnicaIds,
				OpinionatedContent:  false,
				AllProvidersContent: false,
				ProviderPreferences: []string{hotelDetailsRequestData.ProviderFamily},
			}

			err, result := m.UnicaApiClientAction.GetHotelContent(requestApi)

			if err != nil {
				fmt.Println("error", err)

				ch <- []*unicaapi.Hotel{}

			} else {

				if result != nil && result.Hotels != nil {

					fmt.Println("Retreived ", hotelDetailsRequestData.ProviderFamily, len(result.Hotels))

					ch <- result.Hotels

					fmt.Println("push to chanel ", hotelDetailsRequestData.ProviderFamily)
				} else {
					fmt.Println("Empty ", hotelDetailsRequestData.ProviderFamily)
					ch <- []*unicaapi.Hotel{}
				}
			}

		}(request)

	}

	var counter = 0
	for hotels := range ch {

		items = append(items, hotels...)

		fmt.Println("channel read ", len(hotels))

		counter++

		if counter == len(requests) {
			close(ch)
			break
		}
	}

	return items
}

func (m *UnicaApiContentAction) SendHotelDetailRequestsSingleCall(requests []*HotelDetailsRequest) []*unicaapi.Hotel {

	items := []*unicaapi.Hotel{}

	if len(requests) == 0 {
		return items
	}

	for _, request := range requests {

		func(hotelDetailsRequestData *HotelDetailsRequest) {

			requestApi := &unicaapi.GetHotelContentRequest{
				UnicaIds:            hotelDetailsRequestData.UnicaIds,
				OpinionatedContent:  false,
				AllProvidersContent: false,
				ProviderPreferences: []string{hotelDetailsRequestData.ProviderFamily},
			}

			err, result := m.UnicaApiClientAction.GetHotelContent(requestApi)

			if err != nil {
				fmt.Println("error", err)

			} else {

				if result != nil && result.Hotels != nil {

					fmt.Println("Retreived ", request.ProviderFamily, len(result.Hotels))

					items = append(items, result.Hotels...)
				}
			}

		}(request)

	}

	return items
}
