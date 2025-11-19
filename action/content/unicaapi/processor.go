package unicaapi

import (
	"encoding/json"
	"fmt"
	"roomres/model/unicaapi"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"strconv"
	"strings"
	"time"
)

type UnicaApiContentAction struct {
	Context                        *rrcontext.Context
	HotelProviderMappingRepository repository.IHotelProviderMappingRepository
	ActionTimestampRepository      repository.IActionTimestampRepository
	UnicaApiClientAction           *UnicaApiClientAction
	ProviderRepository             repository.IProviderRepository
	BookingRepository              repository.IBookingRepository
	CommonRepository               repository.ICommonRepository
	VerificationBookingRepository  repository.IVerificationBookingRepository
	ProviderMap                    map[string][]int
}

func NewUnicaApiContentAction(context *rrcontext.Context) *UnicaApiContentAction {

	return &UnicaApiContentAction{
		Context: context,

		UnicaApiClientAction:           NewUnicaApiClientAction(context),
		HotelProviderMappingRepository: context.RepositoryFactory.CreateHotelProviderMappingRepository(),
		ActionTimestampRepository:      context.RepositoryFactory.CreateActionTimestampRepository(),
		ProviderRepository:             context.RepositoryFactory.CreateProviderRepository(),
		BookingRepository:              context.RepositoryFactory.CreateBookingRepository(),
		CommonRepository:               context.RepositoryFactory.CreateCommonRepository(),
		VerificationBookingRepository:  context.RepositoryFactory.CreateVerificationBookingRepository(),
		ProviderMap: map[string][]int{
			"ean": {18, 19},
			//"gta":         {2},
			"hotelbeds": {3},
			//"mikinet":        {4},
			//"ean-package":    {5},
			"agoda": {6},
			//"jac":            {7},
			//"ctrip":          {8},
			"dotw":           {9},
			"teamamerica":    {10},
			"restel":         {11},
			"hoteldo":        {12},
			"fitruums":       {14},
			"traveljunction": {15},
			//"bookingcom":     {17},
			//"eanv3":       18,
		},
	}
}

func (m *UnicaApiContentAction) Process() {
	fmt.Println("Start processing...")
	providers := m.ProviderRepository.Map()

	//m.ProcessNewMappings(providers)

	//m.ProcessNewMappingsLight(providers)
	//m.ProcessUpdateMappingsLight(providers)
	//m.ProcessDeleteMappings(providers)
	m.ProcessDetailsUpdates(providers)

	//5;4;"";"2021-03-19 05:41:04.769051";902753

	// m.ProcessUpdatedHotels(providers)

	// m.ProcessDeletedHotels(providers)
	fmt.Println("End process")
}

func (m *UnicaApiContentAction) ProcessNewHotels(providers map[int]*repository.Provider) {
	offset := 0
	limit := 1000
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
		return
	}

	//search new hotels first
	for true {
		hotelIds := []int64{}
		//get all hotels from last timestamp
		err, resp := m.UnicaApiClientAction.GetNewHotels(&unicaapi.GeneralHotelsRequest{
			Offset:             offset,
			Limit:              limit,
			LastUpdateDateTime: newTime,
		})

		if err != nil {
			fmt.Println("error", err)
			m.ActionTimestampRepository.Save(newTimestamp)
			return
		} else {
			fmt.Println("new hotels from unica", len(resp.Mappings), offset, limit)
			for _, hotel := range resp.Mappings {
				unicaId := hotel.UnicaId
				for _, providerHotel := range hotel.ProviderHotels {
					providerName := strings.ToLower(providerHotel.ProviderFamily)

					if _, ok := m.ProviderMap[providerName]; ok {
						hotelIds = append(hotelIds, unicaId)
						break
					}
				}
			}

			fmt.Println("new hotels for roomres", len(hotelIds))
			for i := 0; i < len(hotelIds); i += 10 {
				startId := i
				endId := i + 10
				if endId > len(hotelIds) {
					endId = len(hotelIds)
				}

				requestIds := []int64{}
				for j := startId; j < endId; j++ {
					requestIds = append(requestIds, hotelIds[j])
				}

				request := &unicaapi.GetHotelContentRequest{
					UnicaIds:            requestIds,
					OpinionatedContent:  false,
					AllProvidersContent: true,
					ProviderPreferences: nil,
				}

				err, result := m.UnicaApiClientAction.GetHotelContent(request)
				if err != nil {
					fmt.Println("error", err)

					//save last success offset
					m.ActionTimestampRepository.Save(newTimestamp)
					return
				} else {
					hotels := result.Hotels
					for _, hotel := range hotels {
						unicaId := hotel.UnicaId
						for _, providerHotel := range hotel.ProviderHotels {
							providerHotelId := providerHotel.ProviderHotelId
							providerName := strings.ToLower(providerHotel.ProviderFamily)

							//fmt.Println("Provider", providerName, providerHotelId)

							if providerIds, ok := m.ProviderMap[providerName]; ok {

								for _, providerId := range providerIds {

									contact, _ := json.Marshal(providerHotel.Contact)

									data := &repository.HotelProviderMapping{
										MappingId:       unicaId,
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

									err = m.HotelProviderMappingRepository.Save(data)
									if err != nil {
										fmt.Println("error", err, data)
										m.ActionTimestampRepository.Save(newTimestamp)
										return
									}

									newTimestamp.LastActionTimestampOffset++

								}
							}
						}
					}
				}
			}

			if len(resp.Mappings) == 0 {
				break
			} else {
				offset += len(resp.Mappings)
				m.ActionTimestampRepository.Save(newTimestamp)
			}
		}
	}

	//save new timestamp
	newTimestamp.LastActionTimestamp = time.Now().UTC()
	newTimestamp.LastActionTimestampOffset = repository.ACTION_TIMESTAMP_ZERO_OFFSET
	m.ActionTimestampRepository.Save(newTimestamp)
}

func (m *UnicaApiContentAction) ProcessUpdatedHotels(providers map[int]*repository.Provider) {
	offset := 0
	limit := 1000
	//get last timestamp for new ones
	newTimestamp := m.ActionTimestampRepository.GetLastActionTimestamp(repository.ACTIONID_UNICA_UPDATE)
	newTime := utils.ZERO_TIME
	if newTimestamp != nil {
		newTime = newTimestamp.LastActionTimestamp.Format("2006-01-02T15:04:05Z")
		offset = newTimestamp.LastActionTimestampOffset
	} else {
		baseTime, _ := time.Parse("2006-01-02T15:04:05Z", utils.ZERO_TIME)
		newTimestamp = &repository.ActionTimestamp{
			ActionId:                  repository.ACTIONID_UNICA_UPDATE,
			LastActionTimestamp:       baseTime,
			LastActionTimestampOffset: repository.ACTION_TIMESTAMP_ZERO_OFFSET,
		}
		m.ActionTimestampRepository.Save(newTimestamp)
		return
	}

	//search new hotels first
	for true {
		hotelIds := []int64{}
		//get all hotels from last timestamp
		err, resp := m.UnicaApiClientAction.GetUpdatedHotels(&unicaapi.GeneralHotelsRequest{
			Offset:             offset,
			Limit:              limit,
			LastUpdateDateTime: newTime,
		})

		if err != nil {
			fmt.Println("error", err)
			m.ActionTimestampRepository.Save(newTimestamp)
			return
		} else {
			fmt.Println("updated hotels from unica", len(resp.Mappings), offset, limit)
			for _, hotel := range resp.Mappings {
				unicaId := hotel.UnicaId
				for _, providerHotel := range hotel.ProviderHotels {
					providerName := strings.ToLower(providerHotel.ProviderFamily)

					if _, ok := m.ProviderMap[providerName]; ok {
						hotelIds = append(hotelIds, unicaId)
						break
					}
				}
			}

			fmt.Println("updated hotels for roomres", len(hotelIds))
			for i := 0; i < len(hotelIds); i += 10 {
				startId := i
				endId := i + 10
				if endId > len(hotelIds) {
					endId = len(hotelIds)
				}

				requestIds := []int64{}
				for j := startId; j < endId; j++ {
					requestIds = append(requestIds, hotelIds[j])
				}

				request := &unicaapi.GetHotelContentRequest{
					UnicaIds:            requestIds,
					OpinionatedContent:  false,
					AllProvidersContent: true,
					ProviderPreferences: nil,
				}

				err, result := m.UnicaApiClientAction.GetHotelContent(request)
				if err != nil {
					fmt.Println("error", err)

					//save last success offset
					m.ActionTimestampRepository.Save(newTimestamp)
					return
				} else {
					hotels := result.Hotels
					for _, hotel := range hotels {
						unicaId := hotel.UnicaId
						for _, providerHotel := range hotel.ProviderHotels {
							providerHotelId := providerHotel.ProviderHotelId
							providerName := strings.ToLower(providerHotel.ProviderFamily)

							//fmt.Println("Provider", providerName, providerHotelId)

							if providerIds, ok := m.ProviderMap[providerName]; ok {

								for _, providerId := range providerIds {

									contact, _ := json.Marshal(providerHotel.Contact)

									data := &repository.HotelProviderMapping{
										MappingId:       unicaId,
										ProviderId:      providerId,
										ProviderHotelId: providerHotelId,

										HotelName:    providerHotel.Name,
										HotelContact: string(contact),

										Status: 1,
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

									err = m.HotelProviderMappingRepository.Save(data)
									if err != nil {
										fmt.Println("error", err, data)
										m.ActionTimestampRepository.Save(newTimestamp)
										return
									}

									newTimestamp.LastActionTimestampOffset++

								}
							}
						}
					}
				}
			}

			if len(resp.Mappings) == 0 {
				break
			} else {
				offset += len(resp.Mappings)
				m.ActionTimestampRepository.Save(newTimestamp)
			}
		}
	}

	//save new timestamp
	newTimestamp.LastActionTimestamp = time.Now().UTC()
	newTimestamp.LastActionTimestampOffset = repository.ACTION_TIMESTAMP_ZERO_OFFSET
	m.ActionTimestampRepository.Save(newTimestamp)
}

func (m *UnicaApiContentAction) ProcessDeletedHotels(providers map[int]*repository.Provider) {
	offset := 0
	limit := 1000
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
		return
	}

	//search new hotels first
	for true {
		//get all hotels from last timestamp
		err, resp := m.UnicaApiClientAction.GetDeletedHotels(&unicaapi.GeneralHotelsRequest{
			Offset:             offset,
			Limit:              limit,
			LastUpdateDateTime: newTime,
		})

		if err != nil {
			fmt.Println("error", err)
			m.ActionTimestampRepository.Save(newTimestamp)
			return
		} else {
			for _, hotel := range resp.Mappings {
				unicaId := hotel.UnicaId
				for _, providerHotel := range hotel.ProviderHotels {
					providerHotelId := providerHotel.ProviderHotelId
					providerName := strings.ToLower(providerHotel.ProviderFamily)

					if providerId, ok := m.ProviderMap[providerName]; ok {

						for _, providerId := range providerId {

							old := m.HotelProviderMappingRepository.Get(unicaId, providerId, providerHotelId)

							if old != nil {
								old.Status = 0
								m.HotelProviderMappingRepository.Save(old)
							}
						}
					}
				}
			}

			if len(resp.Mappings) == 0 {
				break
			} else {
				offset += len(resp.Mappings)
				newTimestamp.LastActionTimestampOffset += len(resp.Mappings)
				m.ActionTimestampRepository.Save(newTimestamp)
			}
		}
	}

	//save new timestamp
	newTimestamp.LastActionTimestamp = time.Now().UTC()
	newTimestamp.LastActionTimestampOffset = repository.ACTION_TIMESTAMP_ZERO_OFFSET
	m.ActionTimestampRepository.Save(newTimestamp)
}
