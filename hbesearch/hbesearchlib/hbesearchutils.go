package hbesearchlib

import (
	"fmt"
	"os"
	"roomres/hbemodels/models"
	"roomres/repository"
	"strconv"
	"strings"
)

type HotelProviderMapping struct {
	SystemHotelId    int64
	SupplierHotelIds []string
}

func NewHotelProviderMapping(systemHotelId int64) *HotelProviderMapping {
	return &HotelProviderMapping{SystemHotelId: systemHotelId}
}

type HotelProviderMapper struct {
	ProviderIds           []int
	ProviderIdMappings    []int
	HotelProviderMappings map[string]*HotelProviderMapping
	HbeSearchHotels       string
}

/*func NewHotelProviderMapper() *HotelProviderMapper {
	return &HotelProviderMapper{ProviderIdMappings: ProviderIdMappings, ProviderIds: ProviderIds}
}*/

func NewHotelProviderMapperWithDefaults() *HotelProviderMapper {

	providerIds := []int{}
	hbeSearchHotels := os.Getenv("HBE_SEARCH_HOTELS")
	for _, providerId := range strings.Split(os.Getenv("HBE_SEARCH_PROVIDERS"), "|") {

		id, err := strconv.Atoi(providerId)

		if err != nil {
			panic(err)
		}

		providerIds = append(providerIds, id)
	}

	return &HotelProviderMapper{ProviderIdMappings: ProviderIdMappings, ProviderIds: providerIds, HbeSearchHotels: hbeSearchHotels}
}

func GenerateSystemMappingKey(providerId int, systemHotelId int64) string {
	return GenerateMappingKey(providerId, fmt.Sprintf("%d", systemHotelId))
}

func GenerateMappingKey(providerId int, supplierHotelId string) string {
	return fmt.Sprintf("%d-%s", providerId, supplierHotelId)
}

func (m *HotelProviderMapper) LoadHotelMappings(hotelMappingRepository repository.IHotelMappingRepository) {

	m.HotelProviderMappings = map[string]*HotelProviderMapping{}

	for _, providerId := range m.ProviderIds {

		mappedProviderId := m.ProviderIdMappings[providerId]

		fmt.Printf("requesting provider %d \n", providerId)

		hotelMappings := []*repository.HotelMapping{}

		searchHotelIds := strings.Split(m.HbeSearchHotels, ",")
		if len(m.HbeSearchHotels) == 0 {
			hotelMappings = hotelMappingRepository.ListProviderHotelMapping(mappedProviderId)
		} else {
			hotelMappings = hotelMappingRepository.ListProviderHotelMappingSpecificHotelIds(mappedProviderId, searchHotelIds)
		}

		// hotelMappings := hotelMappingRepository.ListProviderHotelMapping(mappedProviderId)
		fmt.Printf("received provider %d / %d \n", providerId, len(hotelMappings))

		for k, hotelMapping := range hotelMappings {

			if !hotelMapping.IsEnabled {
				continue
			}

			systemKey := GenerateSystemMappingKey(SystemProviderId, hotelMapping.SystemHotelId)

			var hotelProviderMapping *HotelProviderMapping
			var ok bool

			if hotelProviderMapping, ok = m.HotelProviderMappings[systemKey]; !ok {

				hotelProviderMapping = &HotelProviderMapping{
					SystemHotelId:    hotelMapping.SystemHotelId,
					SupplierHotelIds: []string{}}

				for j := 1; j <= MaxProviderId; j++ {
					hotelProviderMapping.SupplierHotelIds = append(
						hotelProviderMapping.SupplierHotelIds, "")
				}

				m.HotelProviderMappings[systemKey] = hotelProviderMapping
			}

			key := GenerateMappingKey(mappedProviderId, hotelMapping.SupplierId)

			hotelProviderMapping.SupplierHotelIds[mappedProviderId-1] = hotelMapping.SupplierId

			m.HotelProviderMappings[key] = hotelProviderMapping

			if k%10000 == 0 {
				fmt.Printf("Provider %d: %d mappings loaded \n", providerId, k)
			}
		}
	}

	fmt.Print("All Mappings have been loaded \n")
}

func (m *HotelProviderMapper) GetMappingsByProviderIdAndSupplierIds(providerId int, supplierHotelIds []string) []*HotelProviderMapping {

	mappings := []*HotelProviderMapping{}

	mappedProviderId := m.ProviderIdMappings[providerId]

	for _, supplierHotelId := range supplierHotelIds {

		key := GenerateMappingKey(mappedProviderId, supplierHotelId)

		if hotelProviderMapping, ok := m.HotelProviderMappings[key]; ok {

			mappings = append(mappings, hotelProviderMapping)
		}
	}

	return mappings
}

func (m *HotelProviderMapper) GetProviderHotelIdsByHotelSystemIds(requestedProviderId int, systemHotelIds []string) []string {

	// currently all system ids are eand ids
	// fmt.Println("EANProviderId, systemHotelIds", EANProviderId, systemHotelIds)
	mappings := m.GetMappingsByProviderIdAndSupplierIds(EANProviderId, systemHotelIds)

	requestedSupplierIds := []string{}

	mappedProviderId := m.ProviderIdMappings[requestedProviderId]
	if mappedProviderId > 0 {
		for _, mapping := range mappings {

			// fmt.Printf(" mappings %v, %d, %d, %d \n", mapping.SupplierHotelIds, len(mapping.SupplierHotelIds), mappedProviderId-1, requestedProviderId)
			var supplierId string = mapping.SupplierHotelIds[mappedProviderId-1]

			if supplierId != "" {
				requestedSupplierIds = append(requestedSupplierIds, supplierId)
			}
		}
	}

	return requestedSupplierIds
}

func (m *HotelProviderMapper) GetHotelSystemIdsByProviderHotelIds(providerId int, supplierIds []string) []string {

	// currently all system ids and EAN ids
	mappings := m.GetMappingsByProviderIdAndSupplierIds(providerId, supplierIds)

	hotelSystemIds := []string{}

	for _, mapping := range mappings {

		var supplierId string = mapping.SupplierHotelIds[EANProviderId-1]

		if supplierId != "" {
			hotelSystemIds = append(hotelSystemIds, supplierId)
		}
	}

	return hotelSystemIds
}

func (m *HotelProviderMapper) GetHotelSystemIdByProviderHotelId(providerId int, supplierId string) (string, bool) {
	systemHotelIds := m.GetHotelSystemIdsByProviderHotelIds(providerId, []string{supplierId})

	if len(systemHotelIds) > 0 {
		return systemHotelIds[0], true
	} else {
		return "", false
	}
}

func IsNetRate(providerId int) bool {
	return !(providerId == EANProviderId || providerId == RapidProviderId || providerId == BookingsProviderId || providerId == HotelCollectProviderId)
}

func SetHotelRate(currentRate *models.Hotel, newRate *models.Hotel) *models.Hotel {

	if currentRate == nil {
		return newRate
	}

	if newRate != nil {

		if currentRate.CheapestRoom == nil || currentRate.CheapestRoom.Rate == nil {
			return newRate
		}

		if newRate.CheapestRoom != nil && newRate.CheapestRoom.Rate != nil {

			currentTotal := currentRate.CheapestRoom.Rate.Total + currentRate.CheapestRoom.Rate.SurchargeTotal
			newTotal := newRate.CheapestRoom.Rate.Total + newRate.CheapestRoom.Rate.SurchargeTotal

			if currentTotal > newTotal {

				return newRate
			} else if currentTotal == newTotal {

				if newRate.ProviderId > currentRate.ProviderId {

					return newRate
				}
			}
		}
	}

	return currentRate
}
