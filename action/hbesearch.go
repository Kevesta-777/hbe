package action

import (
	"roomres/action/strategy"
	"roomres/hbemodels"
	"roomres/hbemodels/models"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"time"

	. "github.com/ahmetb/go-linq"
)

type PriceInfo struct {
	HotelId   int
	HotelName string

	OnlineRate         float32
	NetRate            float32
	MinimumSellingRate float32
	Commission         float32

	OnlineRoom *models.RoomType
}

type HbeSearchAction struct {
	Context         *rrcontext.Context
	HbeClient       *hbemodels.HbeClient
	HbeSearchClient *hbemodels.HbeSearchClient

	StrategyAction *strategy.StrategyAction

	HotelMappingRepository repository.IHotelMappingRepository
	AutocompleteRepository repository.IAutocompleteRepository
	HotelRepository        repository.IHotelRepository
}

func NewHbeSearchAction(context *rrcontext.Context) *HbeSearchAction {
	return &HbeSearchAction{
		Context:         context,
		HbeClient:       hbemodels.NewHbeClientWithDefaults(context),
		HbeSearchClient: hbemodels.NewHbeSearchClientWithDefaults(context),

		StrategyAction: strategy.NewStrategyAction(context),

		HotelMappingRepository: context.RepositoryFactory.CreateHotelMappingRepository(),
		AutocompleteRepository: context.RepositoryFactory.CreateAutocompleteRepository(),
		HotelRepository:        context.RepositoryFactory.CreateHotelRepository(),
	}
}

func (m *HbeSearchAction) GeneratePricingInformation(agencyId int, providerId int, autocompleteId int64, checkIn time.Time, checkOut time.Time) []*PriceInfo {

	combinedMappings := map[int64]*PriceInfo{}

	onlineResults, onlineMappings := m.GenerateSearch(agencyId, 1, autocompleteId, checkIn, checkOut)
	m.GeneratePricings(1, combinedMappings, onlineMappings, onlineResults)

	netResults, netMappings := m.GenerateSearch(agencyId, providerId, autocompleteId, checkIn, checkOut)
	m.GeneratePricings(providerId, combinedMappings, netMappings, netResults)

	systemIds := []int64{}
	for id, _ := range combinedMappings {
		systemIds = append(systemIds, id)
	}

	hotelIds, hotelIdsMap := m.HotelMappingRepository.ListHotelIdBySystemId(systemIds)

	hotels := m.HotelRepository.ListByHotelIds(hotelIds)

	items := []*PriceInfo{}

	for _, hotel := range hotels {

		if item, ok := combinedMappings[hotelIdsMap[hotel.HotelId]]; ok {

			item.HotelId = hotel.HotelId
			item.HotelName = hotel.Name

			items = append(items, item)
		}
	}

	return items
}

func (m *HbeSearchAction) GeneratePricings(providerId int, combinedMappings map[int64]*PriceInfo, mappings []*repository.HotelMapping, hbeResult *models.HotelSearchResponse) {

	localIndex := map[string]*repository.HotelMapping{}

	for _, mapping := range mappings {
		localIndex[mapping.SupplierId] = mapping
	}

	for _, hotel := range hbeResult.Hotels {

		if hotel.CheapestRoom == nil || hotel.CheapestRoom.Rate == nil {
			continue
		}

		if mapping, ok := localIndex[hotel.HotelId]; ok {

			var (
				ok   bool
				comb *PriceInfo
			)

			if comb, ok = combinedMappings[mapping.SystemHotelId]; !ok {

				comb = &PriceInfo{}
				combinedMappings[mapping.SystemHotelId] = comb
			}

			if providerId == 1 {

				comb.Commission = hotel.CheapestRoom.Rate.GrossProfitOnline
				comb.OnlineRate = hotel.CheapestRoom.Rate.CommissionableTotal + hotel.CheapestRoom.Rate.SurchargeTotal

				comb.OnlineRoom = hotel.CheapestRoom
			} else {

				comb.NetRate = hotel.CheapestRoom.Rate.Total + hotel.CheapestRoom.Rate.SurchargeTotal
				comb.MinimumSellingRate = hotel.CheapestRoom.Rate.MinimumSellingTotal
			}
		}
	}
}

func (m *HbeSearchAction) GenerateSearch(agencyId int, providerId int, autocompleteId int64, checkIn time.Time, checkOut time.Time) (*models.HotelSearchResponse, []*repository.HotelMapping) {

	autocomplete := m.AutocompleteRepository.Get(autocompleteId)

	hotelMappings := m.HotelMappingRepository.ListHotelMappingByProviderAndPrimaryProviderId(providerId, 1, autocomplete.GetHotelIds())

	var supplierHotelIds []string

	From(hotelMappings).Select(func(arg1 interface{}) interface{} {
		return arg1.(*repository.HotelMapping).SupplierId
	}).ToSlice(&supplierHotelIds)

	hbeSearchRequest := m.GenerateHbeRequest(agencyId, providerId, checkIn, checkOut, supplierHotelIds)

	response := m.HbeClient.SearchRequest(hbeSearchRequest)

	return response, hotelMappings
}

func (m *HbeSearchAction) GenerateHbeRequest(agencyId int, providerId int, checkIn time.Time, checkOut time.Time, supplierHotelIds []string) *models.HotelSearchRequest {

	request := &models.HotelSearchRequest{}

	request.AgencyId = agencyId

	request.ProviderId = providerId
	request.CheckIn = checkIn.Format(utils.LayoutYYYYMMDD)
	request.CheckOut = checkOut.Format(utils.LayoutYYYYMMDD)
	request.HotelIds = supplierHotelIds

	roomRequest := &models.RoomRequest{

		Adults:   2,
		Children: 0,
		Cots:     0,
	}

	request.RequestedRooms = append(request.RequestedRooms, roomRequest)

	return request
}
