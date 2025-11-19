package hbesearchlib

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"math"
	"roomres/action/hotelprovidercontent"
	strategy2 "roomres/action/strategy"
	"roomres/constants"
	"roomres/hbemodels/commissionprovider"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/model/strategy"
	"roomres/repository"
	roomresutils "roomres/utils"
	"strconv"
	"strings"
	"sync"
	"time"

	uuid "github.com/satori/go.uuid"

	. "github.com/ahmetb/go-linq"
	"github.com/go-errors/errors"
)

const (
	SystemProviderId       int = 0
	EANProviderId          int = 1
	RapidProviderId        int = 18
	BookingsProviderId     int = 17
	EANPKGProviderId       int = 5
	RapidPKGProviderId     int = 19
	HotelCollectProviderId int = 23
	MaxProviderId          int = 29
	//ProviderIdMappings []int = []int{1, 2, 3, -1, 1, 6, 7}
	BinaryCache bool = true
)

var (
	//ProviderIds        []int = []int{1, 6}
	ProviderIdMappings = []int{
		0,  //0
		1,  //1
		2,  //2
		3,  //3
		-1, //4
		-1, //5
		6,  //6
		7,  //7
		8,  //8
		9,  //9
		10, //10
		11, //11
		12, //12
		-1, //13
		14, //14
		15, //15
		-1, //16
		17, //17
		18, //18
		18, //19
		-1, //20
		21, //21
		-1, //22
		18, //23
		-1, //24
		9,  //25
		26, //26
		27, //27
		28, //28
	}

	//SortExceptions map[int]bool = map[int]bool{100001455: true}
	//SortExceptions map[int]bool = map[int]bool{2147483647: true}
	SortExceptions         = map[int]bool{339486: true, 145333: true, 546465: true}
	SortProviderExceptions = map[int]bool{26: true, 28: true}
)

type HbeSearchEngine struct {
	Log                      roomresutils.ILog
	SmartTimeout             int
	CacheExpiration          int
	HbeHostUrl               string
	HbeSignature             string
	ImageServiceUrl          string
	HotelProviderMapper      *HotelProviderMapper
	HotelLocalStore          *HotelLocalStore
	CacheProvider            roomresutils.ICacheProvider
	RepositoryFactory        *repository.RepositoryFactory
	SortingWeights           *SortingWeights
	PriceLogTaskQueueManager *roomresutils.TaskManager

	HotelProviderContentAction *hotelprovidercontent.HotelProviderContentAction
	StrategyAction             *strategy2.StrategyAction

	Agency                          *repository.Agency
	SearchRestrictionRuleRepository *repository.SearchRestrictionRuleRepository
}

func NewHbeSearchEngine(
	sortingWeights *SortingWeights,
	repositoryFactory *repository.RepositoryFactory,
	cacheProvider roomresutils.ICacheProvider,
	hotelProviderMapper *HotelProviderMapper,
	hotelLocalStore *HotelLocalStore,
	scopeLog roomresutils.ILog,
	smartTimeout int,
	cacheExpiration int,
	hbeHostUrl string,
	hbeSignature string,
	imageServiceUrl string,
	priceLogTaskQueueManager *roomresutils.TaskManager,
	hotelProviderContentAction *hotelprovidercontent.HotelProviderContentAction,
	strategyAction *strategy2.StrategyAction,
) *HbeSearchEngine {

	return &HbeSearchEngine{
		SortingWeights:             sortingWeights,
		RepositoryFactory:          repositoryFactory,
		CacheProvider:              cacheProvider,
		HotelProviderMapper:        hotelProviderMapper,
		HotelLocalStore:            hotelLocalStore,
		Log:                        scopeLog,
		SmartTimeout:               smartTimeout,
		CacheExpiration:            cacheExpiration,
		HbeHostUrl:                 hbeHostUrl,
		HbeSignature:               hbeSignature,
		ImageServiceUrl:            imageServiceUrl,
		PriceLogTaskQueueManager:   priceLogTaskQueueManager,
		HotelProviderContentAction: hotelProviderContentAction,
		StrategyAction:             strategyAction,
	}
}

func (m *HbeSearchEngine) PrepareSearchRequestFilter(hotelSearchRequest *models.HotelSearchRequest) {

	autocompleteId, err := strconv.ParseInt(hotelSearchRequest.HotelFilterId, 10, 64)

	if err != nil {
		return
	}

	autocompleteRepository := m.RepositoryFactory.CreateAutocompleteRepository()
	autocomplete := autocompleteRepository.Get(autocompleteId)

	hotelIds := autocomplete.GetHotelIds()

	if len(hotelIds) == 1 {

		hotelId, err := strconv.Atoi(hotelIds[0])

		if err != nil {
			panic(err)
		}

		hotelSearchRequest.SingleHotelFilter = true
		hotelSearchRequest.SingleHotelId = hotelId
	}
}

func (m *HbeSearchEngine) PrepareSearchRequest(
	hotelSearchRequest *models.HotelSearchRequest,
	repositoryFactory *repository.RepositoryFactory) {

	autocompleteRepository := repositoryFactory.CreateAutocompleteRepository()

	autocompleteId, err := strconv.ParseInt(hotelSearchRequest.AutocompleteId, 10, 64)

	if err != nil {
		panic(err)
	}

	autocomplete := autocompleteRepository.Get(autocompleteId)

	if len(hotelSearchRequest.HotelIds) == 0 {
		hotelSearchRequest.HotelIds = autocomplete.GetHotelIds()
	}

	if len(hotelSearchRequest.HotelIds) == 1 {

		hotelId, err := strconv.Atoi(hotelSearchRequest.HotelIds[0])

		if err != nil {
			panic(err)
		}

		if hotelSearchRequest.RecommendationOnly {
			preferedAutocomplete := autocompleteRepository.GetPreferedByHotelId(int64(hotelId))
			hotelSearchRequest.HotelIds = preferedAutocomplete.GetHotelIds()
		}

		hotelSearchRequest.SingleHotelSearch = true
		hotelSearchRequest.SingleHotelId = hotelId

		//m.Log.LogEvent(roomresutils.EventTypeInfo2, fmt.Sprintf("HBE Search - SINGLE HOTEL SEARCH, hotelId %d, region AutocompleteID %d ", hotelId, preferedAutocomplete.Id), "")
	} else {
		hotelSearchRequest.SingleHotelSearch = false

		if hotelSearchRequest.RecommendationOnly {

			hotelSearchRequest.HotelIds = []string{}
		}
	}

}

func (m *HbeSearchEngine) Search(hotelSearchRequest *models.HotelSearchRequest) *models.SearchResponse {

	actionId := hotelSearchRequest.ActionId
	requestedAt := time.Now().UTC()

	repositoryFactory := m.RepositoryFactory

	var hotelSearchItems *models.HotelSearchItems

	cacheKeyLevel2 := hotelSearchRequest.GetCacheKeyLevel2()

	if cacheItem, cacheErr := m.CacheProvider.Get(cacheKeyLevel2); cacheErr == nil {

		m.Log.LogEvent(roomresutils.EventTypeInfo2, fmt.Sprintf("HBE Search - Reading Cache LEVEL 2, cache key %s, item size %d ", cacheItem.Key, len(cacheItem.Value)), "")

		if BinaryCache {

			if err := gob.NewDecoder(bytes.NewBuffer(cacheItem.Value)).Decode(&hotelSearchItems); err != nil {
				hotelSearchItems = nil
				m.Log.LogEvent(roomresutils.EventTypeError, fmt.Sprintf("HBE Search - Reading Cache LEVEL 2 Binary serialization, cache key %s, item size %d ", cacheItem.Key, len(cacheItem.Value)), err.Error())
			}

		} else {

			if err := json.NewDecoder(bytes.NewBuffer(cacheItem.Value)).Decode(&hotelSearchItems); err != nil {
				hotelSearchItems = nil
				m.Log.LogEvent(roomresutils.EventTypeError, fmt.Sprintf("HBE Search - Reading Cache LEVEL 2 JSON serialization, cache key %s, item size %d ", cacheItem.Key, len(cacheItem.Value)), err.Error())
			}
		}

	}

	var strategyGroupResponse *strategy.StrategyGroupResponse

	strategyGroupResponse = m.StrategyAction.GetStrategyGroup(&strategy.StrategyGroupRequest{
		StrategyGroupId: hotelSearchRequest.StrategyGroupId,
		RequestDate:     requestedAt,
		AgencyId:        hotelSearchRequest.AgencyId,
		UserId:          hotelSearchRequest.UserId,
		StrategyTypeId:  repository.StrategyTypeId_Search,
	})

	if hotelSearchItems == nil {

		m.PrepareSearchRequest(hotelSearchRequest, repositoryFactory)

		providerRepository := repositoryFactory.CreateProviderRepository()
		agencyRepository := repositoryFactory.CreateAgencyRepository()
		affiliateProfileRepository := repositoryFactory.CreateAffiliateProfileRepository()
		profileRepository := repositoryFactory.CreateProfileRepository()

		agencyChannel := make(chan *repository.Agency)
		affiliateProfileChannel := make(chan *repository.AffiliateProfile)
		providersChannel := make(chan []*repository.Provider)

		go func() {
			agencyChannel <- agencyRepository.Get(hotelSearchRequest.AgencyId)
		}()

		go func() {
			providersChannel <- providerRepository.ListProviders()
		}()

		agency := <-agencyChannel

		m.Agency = agency

		go func() {
			affiliateProfileChannel <- affiliateProfileRepository.Get(agency.AffiliateProfileId)
		}()

		affiliateProfile := <-affiliateProfileChannel
		providers := <-providersChannel

		providersExcludedByDefault := profileRepository.GetVariableOrEmpty(agency.ProfileId, repository.ProvidersExcludedByDefaultEnum)

		searchPreProcessorFactory := NewSearchPreProcessorFactory()

		providerSearchRequests := []*ProviderSearchRequest{}
		closableChannel := roomresutils.NewClosableChannel()

		for _, provider := range providers {

			if provider.GetStatus(agency.ProfileId) != 1 {
				continue
			}

			if affiliateProfile.CheckSupplierExclusion(provider.Id) {
				continue
			}

			if agency.CheckSupplierExclusion(provider.Id, providersExcludedByDefault.Value) {
				continue
			}

			if !hotelSearchRequest.Packaging && (provider.Id == EANPKGProviderId || provider.Id == RapidPKGProviderId) {
				continue
			}

			providerSearchRequest := &ProviderSearchRequest{
				Provider:              provider,
				Agency:                agency,
				OriginalSearchRequest: hotelSearchRequest.Clone(),
				RepositoryFactory:     repositoryFactory,
				SearchPreProcessor:    searchPreProcessorFactory.CreateSearchPreProcessor(provider.Id),
				StrategyGroupResponse: strategyGroupResponse,
			}

			go m.SendSearchRequestChannel(closableChannel, providerSearchRequest)

			providerSearchRequests = append(providerSearchRequests, providerSearchRequest)
		}

		var totalTime time.Duration
		var smartTimeout float64 = float64(m.SmartTimeout) / 1000.00

		providerSearchResponses := []*ProviderSearchResponse{}

		for len(providerSearchResponses) < len(providerSearchRequests) {

			remaining := float64(smartTimeout) - totalTime.Seconds()
			time1 := time.Now()

			select {
			case response := <-closableChannel.Channel:
				// queue responses to log time
				if response == nil {
					providerSearchResponses = append(providerSearchResponses, nil)
				} else {
					providerSearchResponses = append(providerSearchResponses, response.(*ProviderSearchResponse))
				}
			case <-time.After(time.Duration(float64(time.Second) * remaining)):
				break
			}

			time2 := time.Now()
			duration := time2.Sub(time1)

			totalTime = time.Duration(float64(time.Second) * (totalTime.Seconds() + duration.Seconds()))

			if totalTime.Seconds() >= float64(smartTimeout) {
				closableChannel.Close()
				break
			}
		}

		for _, provider := range providers {

			if provider.Status != 1 || providerSearchResponses == nil {
				continue
			}

			found := false
			//fmt.Printf("##############value=%v\n", providerSearchResponses)
			for _, response := range providerSearchResponses {

				if response != nil && response.Provider.Id == provider.Id {

					found = true
					break
				}
			}

			if !found {
				//log suppliers taking longer than smart timeout
			}
		}

		actionId = fmt.Sprintf("%s", uuid.Must(uuid.NewV4()))

		hotelSearchItems = m.ProduceCombinedHotelSearchItems(hotelSearchRequest, providerSearchResponses, repositoryFactory)
		hotelSearchItems.ProfileId = agency.ProfileId
		hotelSearchItems.AffiliateProfileId = agency.AffiliateProfileId
		hotelSearchItems.ActionId = actionId

		m.PriceLogTaskQueueManager.AddTaskItem(&roomresutils.TaskItem{
			Payload: &model.PricelogPayload{
				ActionTypeId:  model.PricelogPayloadTypeId_SearchRaw,
				ActionId:      actionId,
				ProfileId:     agency.ProfileId,
				RequestedAt:   requestedAt,
				RequestValue:  hotelSearchRequest,
				ResponseValue: hotelSearchItems,
			},
		})

		go func(logScope roomresutils.ILog) {

			defer func(logScope roomresutils.ILog) {
				if err := recover(); err != nil {

					logScope.LogEvent(roomresutils.EventTypeError,
						"Writing Cache Level 2 ",
						fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
					)

					return
				}
			}(logScope)

			outputBuffer := new(bytes.Buffer)

			var cacheItem *roomresutils.CacheItem

			time1 := time.Now()

			if BinaryCache {

				if err := gob.NewEncoder(outputBuffer).Encode(hotelSearchItems); err == nil {

					cacheItem = &roomresutils.CacheItem{Key: cacheKeyLevel2, Value: outputBuffer.Bytes(), Expiration: m.CacheExpiration}

					err = m.CacheProvider.Set(cacheItem)

					if err != nil {
						m.Log.LogEvent(roomresutils.EventTypeError, fmt.Sprintf("HBE Search - Writing Cache Binary, cache key %s, item size %d ", cacheItem.Key, len(cacheItem.Value)), err.Error())
					}
				}
			} else {

				if err := json.NewEncoder(outputBuffer).Encode(hotelSearchItems); err == nil {

					cacheItem = &roomresutils.CacheItem{Key: cacheKeyLevel2, Value: outputBuffer.Bytes(), Expiration: m.CacheExpiration}

					err = m.CacheProvider.Set(cacheItem)

					if err != nil {
						m.Log.LogEvent(roomresutils.EventTypeError, fmt.Sprintf("HBE Search - Writing Cache JSON, cache key %s, item size %d ", cacheItem.Key, len(cacheItem.Value)), err.Error())
					}

				}
			}

			time2 := time.Now()

			if cacheItem != nil {
				m.Log.LogEvent(roomresutils.EventTypeInfo2, fmt.Sprintf("HBE Search - Writing Cache time, cache key %s, item size %d, time %.6f", cacheItem.Key, len(cacheItem.Value), time2.Sub(time1).Seconds()), "")
			}

		}(m.Log)
	}

	if hotelSearchItems.ActionId != "" {
		actionId = hotelSearchItems.ActionId
	}

	if actionId == "" {
		actionId = fmt.Sprintf("%s", uuid.Must(uuid.NewV4()))
		hotelSearchItems.ActionId = actionId
	}

	result := m.ProduceCombinedHotelSearchResult(hotelSearchRequest, hotelSearchItems, repositoryFactory, strategyGroupResponse)

	if result.Meta != nil {
		result.Meta.ActionId = actionId
		result.Meta.ProfileId = hotelSearchItems.ProfileId

		if strategyGroupResponse != nil {
			result.Meta.StrategyGroupId = strategyGroupResponse.StrategyGroupId
		}
	}

	m.PriceLogTaskQueueManager.AddTaskItem(&roomresutils.TaskItem{
		Payload: &model.PricelogPayload{
			ActionTypeId:  model.PricelogPayloadTypeId_SearchCache,
			ActionId:      actionId,
			ProfileId:     hotelSearchItems.ProfileId,
			RequestedAt:   requestedAt,
			RequestValue:  hotelSearchRequest,
			ResponseValue: result,
		},
	})
	return result
}

func (m *HbeSearchEngine) ProduceCombinedHotelSearchItems(
	hotelSearchRequest *models.HotelSearchRequest,
	providerSearchResponses []*ProviderSearchResponse,
	repositoryFactory *repository.RepositoryFactory) *models.HotelSearchItems {

	los := hotelSearchRequest.GetLos()
	hotelSearchItems := map[string]*models.HotelSearchItem{}

	listHotelSearchItems := &models.HotelSearchItems{Items: []*models.HotelSearchItem{}}

	//var dotwLog bytes.Buffer
	//dotwLog.WriteString("\n BBBB Provider = 9  ")

	for _, providerSearchResponse := range providerSearchResponses {

		if providerSearchResponse != nil && providerSearchResponse.SearchResponse != nil {

			isNet := IsNetRate(providerSearchResponse.Provider.Id)
			isPayAtHotel := IsPayAtHotelRate(providerSearchResponse.Provider.Id)

			for _, hotel := range providerSearchResponse.SearchResponse.Hotels {

				if hotel.CheapestRoom == nil || hotel.CheapestRoom.Rate == nil {
					continue
				}

				hotel.ProviderId = providerSearchResponse.Provider.Id

				var hotelSearchItem *models.HotelSearchItem
				var ok bool

				if hotelSearchItem, ok = hotelSearchItems[hotel.HotelId]; !ok {

					hotelSearchItem = &models.HotelSearchItem{SystemHotelId: hotel.HotelId, Los: los}
					hotelSearchItems[hotelSearchItem.SystemHotelId] = hotelSearchItem

					listHotelSearchItems.Items = append(listHotelSearchItems.Items, hotelSearchItem)
				}

				/*if hotel.HotelId == "86737" || hotel.HotelId == "141150" {

					dotwLog.WriteString("[")
					dotwLog.WriteString(hotel.HotelId)
					dotwLog.WriteString(", ")
					dotwLog.WriteString(fmt.Sprintf("%.5f", hotel.CheapestRoom.Rate.Total))
					dotwLog.WriteString("]")
				}*/

				if isNet {
					hotelSearchItem.Net = append(hotelSearchItem.Net, hotel)

					if hotel.ProviderId == EANPKGProviderId || hotel.ProviderId == RapidPKGProviderId {
						//hotelSearchItem.Pkg = hotel
						hotelSearchItem.Pkg = SetHotelRate(hotelSearchItem.Pkg, hotel)
					}
				} else {
					if isPayAtHotel {
						hotelSearchItem.PayAtHotel = hotel
					} else {
						hotelSearchItem.Ota = hotel
					}
				}
			}
		}
	}

	/*dotwLog.WriteString("\n")
	fmt.Printf(dotwLog.String())*/

	return listHotelSearchItems
}

func (m *HbeSearchEngine) ProduceCombinedHotelSearchResult(
	hotelSearchRequest *models.HotelSearchRequest,
	listHotelSearchItems *models.HotelSearchItems,
	repositoryFactory *repository.RepositoryFactory,
	strategyGroupResponse *strategy.StrategyGroupResponse) *models.SearchResponse {

	time1 := time.Now()
	profileId := listHotelSearchItems.ProfileId
	affiliateProfileId := listHotelSearchItems.AffiliateProfileId

	priceCategories := models.GetPriceCategories(profileId)

	var wgSearchRequestFilterPrep sync.WaitGroup
	wgSearchRequestFilterPrep.Add(1)
	go func() {
		defer wgSearchRequestFilterPrep.Done()
		m.PrepareSearchRequestFilter(hotelSearchRequest)
	}()

	m.Log.LogEvent(roomresutils.EventTypeInfo2,
		"checkpoint [ START ] ",
		fmt.Sprintf("%d", len(listHotelSearchItems.Items)),
	)

	listHotelSearchItems = m.PrepareSort(profileId, affiliateProfileId, hotelSearchRequest, listHotelSearchItems, strategyGroupResponse)

	m.Log.LogEvent(roomresutils.EventTypeInfo2,
		"checkpoint [ PREPARE SORT ] ",
		fmt.Sprintf("%d", len(listHotelSearchItems.Items)),
	)

	listHotelSearchItems = m.FilterByPriceCategories(hotelSearchRequest, listHotelSearchItems, priceCategories)

	m.Log.LogEvent(roomresutils.EventTypeInfo2,
		"checkpoint [ FILTER BY PRICE CATEGORIES ] ",
		fmt.Sprintf("%d", len(listHotelSearchItems.Items)),
	)

	listHotelSearchItems = m.Filter(hotelSearchRequest, listHotelSearchItems)

	m.Log.LogEvent(roomresutils.EventTypeInfo2,
		"checkpoint [ FILTER ] ",
		fmt.Sprintf("%d", len(listHotelSearchItems.Items)),
	)

	listHotelSearchItems = m.FilterByDestinationAndFacilities(hotelSearchRequest, listHotelSearchItems)

	m.Log.LogEvent(roomresutils.EventTypeInfo2,
		"checkpoint [ FILTER BY DESTINATION AND FACILITIES ] ",
		fmt.Sprintf("%d", len(listHotelSearchItems.Items)),
	)

	listHotelSearchItems = m.SortHotels(hotelSearchRequest.SortType, listHotelSearchItems)

	numberOfAvailableHotels := len(listHotelSearchItems.Items)

	m.Log.LogEvent(roomresutils.EventTypeInfo2,
		"checkpoint [ SORT ] ",
		fmt.Sprintf("%d", len(listHotelSearchItems.Items)),
	)

	listHotelSearchItems = m.SortHotelsWithoutOta(hotelSearchRequest.SortType, listHotelSearchItems)

	numberOfAvailableHotels = len(listHotelSearchItems.Items)

	m.Log.LogEvent(roomresutils.EventTypeInfo2,
		"checkpoint [ SORT - NO OTA ] ",
		fmt.Sprintf("%d", len(listHotelSearchItems.Items)),
	)

	wgSearchRequestFilterPrep.Wait()
	if hotelSearchRequest.SingleHotelSearch || hotelSearchRequest.SingleHotelFilter {

		listHotelSearchItems = m.PrepareSingleHotelPage(hotelSearchRequest.SingleHotelId,
			hotelSearchRequest.RecommendationOnly,
			listHotelSearchItems)
		numberOfAvailableHotels = len(listHotelSearchItems.Items)
	} else {
		listHotelSearchItems = m.PageHotels(hotelSearchRequest.PageIndex, hotelSearchRequest.PageSize, listHotelSearchItems)
	}

	m.LoadHotels(listHotelSearchItems, repositoryFactory)

	autocompleteId, _ := strconv.Atoi(hotelSearchRequest.AutocompleteId)

	if m.Agency != nil && m.Agency.IsLoyaltyActive() {

		m.CalculateLoyalty(&model.EarningContext{
			ProfileId:          profileId,
			AffiliateProfileId: affiliateProfileId,
			AgencyId:           hotelSearchRequest.AgencyId,
			UserId:             hotelSearchRequest.UserId,
			ProviderId:         constants.RapidOta,
			ContextDate:        roomresutils.GetLocalCompanyTime(time.Now()),
		},
			autocompleteId,
			listHotelSearchItems,
		)
	}

	m.Log.LogEvent(roomresutils.EventTypeInfo2,
		"checkpoint [ ENRICHMENT ] ",
		fmt.Sprintf("%d", len(listHotelSearchItems.Items)),
	)

	searchResponse := &models.SearchResponse{}

	MapHotelSearchItemsToSearchResponse(hotelSearchRequest.PriceCategories, len(hotelSearchRequest.RequestedRooms), listHotelSearchItems, searchResponse)

	searchResponse.Meta.TotalHotels = numberOfAvailableHotels
	searchResponse.Meta.AvailableHotels = numberOfAvailableHotels
	searchResponse.Meta.PriceCategories = priceCategories

	time2 := time.Now()

	m.Log.LogEvent(roomresutils.EventTypeInfo2,
		"result preparation ",
		fmt.Sprintf("%.3f", time2.Sub(time1).Seconds()),
	)

	return searchResponse
}

func (m *HbeSearchEngine) Filter(hotelSearchRequest *models.HotelSearchRequest, hotelSearchItems *models.HotelSearchItems) *models.HotelSearchItems {

	filteredHotelSearchItems := []*models.HotelSearchItem{}

	for _, hotelSearchItem := range hotelSearchItems.Items {

		includeByStarRating := true

		if len(hotelSearchRequest.StarRatings) > 0 {
			includeByStarRating = false

			starRating := hotelSearchItem.HotelBasicInfo.StarRating

			for _, filterStarRating := range hotelSearchRequest.StarRatings {

				if starRating >= filterStarRating && starRating <= (filterStarRating+0.5) {
					includeByStarRating = true
					break
				}
			}
		}

		if includeByStarRating {

			if hotelSearchRequest.MaxPrice == 0 ||
				(hotelSearchItem.LowestPrice >= hotelSearchRequest.MinPrice && hotelSearchItem.LowestPrice <= hotelSearchRequest.MaxPrice) ||
				(hotelSearchItem.HighestPrice >= hotelSearchRequest.MinPrice && hotelSearchItem.HighestPrice <= hotelSearchRequest.MaxPrice) {

				filteredHotelSearchItems = append(filteredHotelSearchItems, hotelSearchItem)
			}
		}
	}

	return &models.HotelSearchItems{Items: filteredHotelSearchItems}
}

/*
func (m *HbeSearchEngine) MapPriceCategories(priceCategories *models.PriceCategories, hotelSearchItem *models.HotelSearchItem) {
	for _, priceCategory := range priceCategories.PriceCategoryItems {
		pricePerNight := hotelSearchItem.LowestPrice
		if pricePerNight >= float32(priceCategory.From) && pricePerNight <= float32(priceCategory.To) {
			priceCategory.ItemsCount++
		}
	}
}

*/

func (m *HbeSearchEngine) FilterByPriceCategories(hotelSearchRequest *models.HotelSearchRequest, hotelSearchItems *models.HotelSearchItems, priceCategories *models.PriceCategories) *models.HotelSearchItems {

	filteredHotelSearchItems := []*models.HotelSearchItem{}

	// Reset ItemsCount for all price categories
	for _, pc := range priceCategories.PriceCategoryItems {
		pc.ItemsCount = 0
	}

	// Update ItemsCount and filter hotel search items
	for _, hotelSearchItem := range hotelSearchItems.Items {
		lowestPrice := hotelSearchItem.LowestPrice / float32(hotelSearchItem.Los)
		for _, priceCategory := range priceCategories.PriceCategoryItems {
			if lowestPrice >= float32(priceCategory.From) && lowestPrice <= float32(priceCategory.To) {
				priceCategory.ItemsCount++
				break
			}
		}

		if hotelSearchRequest.PriceCategories == nil || len(hotelSearchRequest.PriceCategories.PriceCategoryItems) == 0 {
			// Include all hotel search items if no price categories specified
			filteredHotelSearchItems = append(filteredHotelSearchItems, hotelSearchItem)
		} else {
			for _, priceCategory := range hotelSearchRequest.PriceCategories.PriceCategoryItems {
				if lowestPrice >= float32(priceCategory.From) && lowestPrice <= float32(priceCategory.To) {
					// Include hotel search item if it falls within any specified price category
					filteredHotelSearchItems = append(filteredHotelSearchItems, hotelSearchItem)
					break
				}
			}
		}
	}

	return &models.HotelSearchItems{Items: filteredHotelSearchItems}
}

func (m *HbeSearchEngine) PrepareSingleHotelPage(singleHotelSearchId int, recommendationOnly bool, hotelSearchItems *models.HotelSearchItems) *models.HotelSearchItems {

	singleHotelSearchIdStr := strconv.Itoa(singleHotelSearchId)

	singleHotel := From(hotelSearchItems.Items).Where(func(item interface{}) bool {
		return item.(*models.HotelSearchItem).SystemHotelId == singleHotelSearchIdStr
	}).First()

	var singleHotelBasicInfo *models.HotelBasicInfo

	numRecommendedHotels := 8
	if singleHotel == nil {
		numRecommendedHotels = 9

		var ok bool
		singleHotelBasicInfo, ok = m.HotelLocalStore.Items[singleHotelSearchId]

		if !ok {
			m.Log.LogEvent(roomresutils.EventTypeError,
				"PrepareSingleHotelPage ",
				fmt.Sprintf("Hotel Not found %d", singleHotelSearchId),
			)
		}
	} else {

		singleHotelBasicInfo = singleHotel.(*models.HotelSearchItem).HotelBasicInfo
	}

	var recommendedHotels []*models.HotelSearchItem

	From(hotelSearchItems.Items).Where(func(item interface{}) bool {

		hotelSearchItem := item.(*models.HotelSearchItem)

		if hotelSearchItem.SystemHotelId == singleHotelSearchIdStr {
			return false
		}

		if singleHotel != nil {

			if singleHotelBasicInfo.StarRating <= hotelSearchItem.HotelBasicInfo.StarRating {
				return true
			} else {
				return false
			}

		} else {
			return true
		}

	}).Take(numRecommendedHotels).
		Select(func(item interface{}) interface{} {
			hotelSearchItem := item.(*models.HotelSearchItem)
			hotelSearchItem.IsRecommendation = true
			return hotelSearchItem
		}).ToSlice(&recommendedHotels)

	if singleHotel != nil && !recommendationOnly {

		hotelSearchItem := singleHotel.(*models.HotelSearchItem)
		hotelSearchItem.IsRecommendation = false
		hotelSearchItem.IsSingleHotel = true

		recommendedHotels = append(recommendedHotels, hotelSearchItem)
	}

	return &models.HotelSearchItems{Items: recommendedHotels}
}

func (m *HbeSearchEngine) PageHotels(pageIndex, pageSize int, hotelSearchItems *models.HotelSearchItems) *models.HotelSearchItems {

	var firstHotelIndex int = pageIndex * pageSize
	var lastHotelIndex int = int(math.Min(float64((pageIndex+1)*pageSize), float64(len(hotelSearchItems.Items))))

	if firstHotelIndex > lastHotelIndex {
		firstHotelIndex = lastHotelIndex
	}

	return &models.HotelSearchItems{Items: hotelSearchItems.Items[firstHotelIndex:lastHotelIndex]}
}

func (m *HbeSearchEngine) SortHotels(sortType string, hotelSearchItems *models.HotelSearchItems) *models.HotelSearchItems {

	q := From(hotelSearchItems.Items).Where(func(item interface{}) bool {
		return item.(*models.HotelSearchItem).SelectedNet != nil ||
			item.(*models.HotelSearchItem).Ota != nil ||
			item.(*models.HotelSearchItem).PayAtHotel != nil
	}).Select(func(item interface{}) interface{} {

		hotelSearchItem := item.(*models.HotelSearchItem)

		if hotelSearchItem.SelectedNet != nil {

			if sortProviderException, ok := SortProviderExceptions[hotelSearchItem.SelectedNet.ProviderId]; ok {

				if sortProviderException {
					hotelSearchItem.SortingIndex = math.MaxFloat32
				} else {
					hotelSearchItem.SortingIndex = -math.MaxFloat32
				}

				return hotelSearchItem
			}
		}

		if sortException, ok := SortExceptions[hotelSearchItem.HotelBasicInfo.HotelId]; ok {

			if sortException {
				hotelSearchItem.SortingIndex = math.MaxFloat32
			} else {
				hotelSearchItem.SortingIndex = -math.MaxFloat32
			}

		}

		return hotelSearchItem
	})

	var qOrdered OrderedQuery

	switch strings.ToLower(sortType) {
	case "low-to-high":
		qOrdered = q.OrderBy(func(item interface{}) interface{} {
			return item.(*models.HotelSearchItem).LowestPrice
		})
	case "high-to-low":
		qOrdered = q.OrderByDescending(func(item interface{}) interface{} {
			return item.(*models.HotelSearchItem).LowestPrice
		})
	default:
		qOrdered = q.OrderByDescending(func(item interface{}) interface{} {
			return item.(*models.HotelSearchItem).SortingIndex
		})
	}

	sortedHotelSearchItems := &models.HotelSearchItems{Items: []*models.HotelSearchItem{}}

	qOrdered.ToSlice(&sortedHotelSearchItems.Items)

	return sortedHotelSearchItems
}

func (m *HbeSearchEngine) SortHotelsWithoutOta_old(sortType string, hotelSearchItems *models.HotelSearchItems) *models.HotelSearchItems {

	if strings.ToLower(sortType) == "low-to-high" || strings.ToLower(sortType) == "high-to-low" {
		return hotelSearchItems
	}

	var withOta, withoutOta, onlyOta []*models.HotelSearchItem

	From(hotelSearchItems.Items).Where(func(item interface{}) bool {
		return item.(*models.HotelSearchItem).Net != nil && item.(*models.HotelSearchItem).Ota != nil
	}).ToSlice(&withOta)

	From(hotelSearchItems.Items).Where(func(item interface{}) bool {
		return item.(*models.HotelSearchItem).Net != nil && item.(*models.HotelSearchItem).Ota == nil
	}).OrderBy(func(item interface{}) interface{} {

		hotelSearchItem := item.(*models.HotelSearchItem)

		if hotelSearchItem.HotelBasicInfo.StarRating >= 4.0 {
			return hotelSearchItem.LowestPrice
		} else {
			return hotelSearchItem.LowestPrice * 10000.0
		}
	}).ToSlice(&withoutOta)

	From(hotelSearchItems.Items).Where(func(item interface{}) bool {
		return item.(*models.HotelSearchItem).Net == nil && item.(*models.HotelSearchItem).Ota != nil
	}).OrderBy(func(item interface{}) interface{} {

		hotelSearchItem := item.(*models.HotelSearchItem)

		if hotelSearchItem.HotelBasicInfo.StarRating >= 4.0 {
			return hotelSearchItem.LowestPrice
		} else {
			return hotelSearchItem.LowestPrice * 10000.0
		}
	}).ToSlice(&onlyOta)

	sortedHotelSearchItems := &models.HotelSearchItems{Items: append(append(withOta, withoutOta...), onlyOta...)}

	return sortedHotelSearchItems
}

func (m *HbeSearchEngine) SortHotelsWithoutOta(sortType string, hotelSearchItems *models.HotelSearchItems) *models.HotelSearchItems {

	if strings.ToLower(sortType) == "low-to-high" || strings.ToLower(sortType) == "high-to-low" {
		return hotelSearchItems
	}

	var withOta, withoutOta, onlyOta []*models.HotelSearchItem

	From(hotelSearchItems.Items).Where(func(item interface{}) bool {
		return (item.(*models.HotelSearchItem).SelectedNet != nil || item.(*models.HotelSearchItem).PayAtHotel != nil) && item.(*models.HotelSearchItem).Ota != nil
	}).ToSlice(&withOta)

	From(hotelSearchItems.Items).Where(func(item interface{}) bool {
		return (item.(*models.HotelSearchItem).SelectedNet != nil || item.(*models.HotelSearchItem).PayAtHotel != nil) && item.(*models.HotelSearchItem).Ota == nil
	}).Select(func(item interface{}) interface{} {

		hotelSearchItem := item.(*models.HotelSearchItem)

		if hotelSearchItem.SelectedNet != nil {

			if sortProviderException, ok := SortProviderExceptions[hotelSearchItem.SelectedNet.ProviderId]; ok {

				if sortProviderException {
					hotelSearchItem.NetChannelVariation = math.MaxFloat32
				} else {
					hotelSearchItem.NetChannelVariation = -math.MaxFloat32
				}

				return hotelSearchItem
			}
		}

		if sortException, ok := SortExceptions[hotelSearchItem.HotelBasicInfo.HotelId]; ok {

			if sortException {
				hotelSearchItem.NetChannelVariation = math.MaxFloat32
			} else {
				hotelSearchItem.NetChannelVariation = -math.MaxFloat32
			}

		} else {

			minNetRate, maxNetRate := hotelSearchItem.GetMinMaxNetRate()

			if len(hotelSearchItem.Net) > 0 && maxNetRate > 0.0 && minNetRate > 0.0 {
				variation := maxNetRate - minNetRate

				hotelSearchItem.NetChannelVariation = variation / maxNetRate

				if hotelSearchItem.HotelBasicInfo.StarRating >= 4.0 {
					hotelSearchItem.NetChannelVariation += 1000000.0
				}
			}

		}

		return hotelSearchItem

	}).OrderByDescending(func(item interface{}) interface{} {

		hotelSearchItem := item.(*models.HotelSearchItem)

		return hotelSearchItem.NetChannelVariation

	}).ToSlice(&withoutOta)

	From(hotelSearchItems.Items).Where(func(item interface{}) bool {
		return item.(*models.HotelSearchItem).SelectedNet == nil && item.(*models.HotelSearchItem).Ota != nil && item.(*models.HotelSearchItem).PayAtHotel == nil
	}).OrderBy(func(item interface{}) interface{} {

		hotelSearchItem := item.(*models.HotelSearchItem)

		if hotelSearchItem.HotelBasicInfo.StarRating >= 4.0 {
			return hotelSearchItem.LowestPrice
		} else {
			return hotelSearchItem.LowestPrice * 10000.0
		}
	}).ToSlice(&onlyOta)

	m.Log.LogEvent(roomresutils.EventTypeInfo2,
		"checkpoint [ SortHotelsWithoutOta ] ",
		fmt.Sprintf("withOta - %d", len(withOta)),
	)
	m.Log.LogEvent(roomresutils.EventTypeInfo2,
		"checkpoint [ SortHotelsWithoutOta ] ",
		fmt.Sprintf("withoutOta - %d", len(withoutOta)),
	)
	m.Log.LogEvent(roomresutils.EventTypeInfo2,
		"checkpoint [ SortHotelsWithoutOta ] ",
		fmt.Sprintf("onlyOta - %d", len(onlyOta)),
	)

	mergedHotels := m.MergeWithOtaAndWithoutOta(withOta, withoutOta)
	m.Log.LogEvent(roomresutils.EventTypeInfo2,
		"checkpoint [ SortHotelsWithoutOta ] ",
		fmt.Sprintf("mergedHotels - %d", len(mergedHotels)),
	)

	sortedHotelSearchItems := &models.HotelSearchItems{Items: append(mergedHotels, onlyOta...)}
	m.Log.LogEvent(roomresutils.EventTypeInfo2,
		"checkpoint [ SortHotelsWithoutOta ] ",
		fmt.Sprintf("sortedHotelSearchItems - %d", sortedHotelSearchItems.Items),
	)

	return sortedHotelSearchItems
}

func (m *HbeSearchEngine) MergeWithOtaAndWithoutOta(
	withOta []*models.HotelSearchItem,
	withoutOta []*models.HotelSearchItem) []*models.HotelSearchItem {

	/*
		for i, item := range withoutOta {

			minNetRate, maxNetRate := item.GetMinMaxNetRate()

			m.Log.LogEvent(roomresutils.EventTypeInfo2,
				"WITHOUT OTA : ",
				fmt.Sprintf("%d / %v / variation %.5f / min %.5f / max %.5f",
					i,
					item,
					item.NetChannelVariation,
					minNetRate,
					maxNetRate),
			)
		}
	*/

	merge := []*models.HotelSearchItem{}

	k := 0

	for i, _ := range withOta {

		if k < len(withoutOta) && withoutOta[k].NetChannelVariation > 0.0 {

			if withoutOta[k].NetChannelVariation < math.MaxFloat32 {
				merge = append(merge, withOta[i])

				currentNonOtaRate := float32(k) / float32(i+1)

				startFrom := i > 0 /* to start from second */

				// disable
				if false && startFrom && currentNonOtaRate <= 0.2 {
					merge = append(merge, withoutOta[k])
					k++

					/*
						m.Log.LogEvent(roomresutils.EventTypeInfo2,
							"MERGED NET : ",
							fmt.Sprintf("%d %.5f",
								i,
								currentNonOtaRate),
						)
					*/
				}

			} else {

				merge = append(merge, withoutOta[k])
				k++

				merge = append(merge, withOta[i])

				/*
					m.Log.LogEvent(roomresutils.EventTypeInfo2,
						"MERGED EXCEPTION NET : ",
						fmt.Sprintf("%d %.5f",
							i,
							withOta[i]),
					)
				*/
			}
		} else {
			merge = append(merge, withOta[i])
		}
	}

	for i := k; i < len(withoutOta); i++ {

		merge = append(merge, withoutOta[i])
	}

	return merge
}

func (m *HbeSearchEngine) PrepareSort(
	profileId, affiliateProfileId int,
	hotelSearchRequest *models.HotelSearchRequest,
	hotelSearchItems *models.HotelSearchItems,
	strategyGroupResponse *strategy.StrategyGroupResponse) *models.HotelSearchItems {

	var wg sync.WaitGroup

	for i := 0; i < len(hotelSearchItems.Items); i++ {

		hotelSearchItem := hotelSearchItems.Items[i]

		if hotelSearchItem.SystemHotelId == "" {
			continue
		}

		wg.Add(1)

		go func() {

			defer func(logScope roomresutils.ILog) {

				defer wg.Done()

				if err := recover(); err != nil {

					logScope.LogEvent(roomresutils.EventTypeError,
						"Preparing Sort",
						fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
					)

					return
				}
			}(m.Log)

			hotelId, err := strconv.Atoi(hotelSearchItem.SystemHotelId)
			if err != nil {
				panic(err)
			}

			var ok bool
			hotelSearchItem.HotelBasicInfo, ok = m.HotelLocalStore.Items[hotelId]

			if !ok {
				m.Log.LogEvent(roomresutils.EventTypeError,
					"PrepareSort ",
					fmt.Sprintf("Hotel Not found %d", hotelId),
				)
			}

			selectedNet := From(hotelSearchItem.Net).OrderBy(func(item interface{}) interface{} {

				hotel := item.(*models.Hotel)
				rate := hotel.CheapestRoom.Rate

				total := rate.Total + rate.SurchargeTotal

				if total == 0 {
					return float64(math.MaxFloat32)
				} else {

					// to make RapidPKG priority in case if rapid rate is the same as EAN PKG
					if hotel.ProviderId == models.RapidPKG {
						total -= 0.5
					}

					return float64(total)
				}
			}).First()

			if selectedNet != nil {
				hotelSearchItem.SelectedNet = selectedNet.(*models.Hotel)
			}

			if hotelSearchItem.Ota != nil {
				hotelSearchItem.TripAdvisorRating = hotelSearchItem.Ota.TripAdvisorRating
			}

			var otaRate, otaProfit, netRate, pkgRate, payAtHotelRate float32 = 0, 0, 0, 0, 0

			if hotelSearchItem.Ota != nil && hotelSearchItem.Ota.CheapestRoom != nil &&
				hotelSearchItem.Ota.CheapestRoom.Rate.Total != 0 {
				otaRate = hotelSearchItem.Ota.CheapestRoom.Rate.Total +
					hotelSearchItem.Ota.CheapestRoom.Rate.SurchargeTotal
			}

			if hotelSearchItem.Ota != nil && hotelSearchItem.Ota.CheapestRoom != nil &&
				hotelSearchItem.Ota.CheapestRoom.Rate.GrossProfitOnline != 0 {
				otaProfit = hotelSearchItem.Ota.CheapestRoom.Rate.GrossProfitOnline
			}

			if hotelSearchItem.SelectedNet != nil && hotelSearchItem.SelectedNet.CheapestRoom != nil &&
				hotelSearchItem.SelectedNet.CheapestRoom.Rate.Total != 0 {
				netRate = hotelSearchItem.SelectedNet.CheapestRoom.Rate.Total +
					hotelSearchItem.SelectedNet.CheapestRoom.Rate.SurchargeTotal
			}

			if hotelSearchItem.Pkg != nil && hotelSearchItem.Pkg.CheapestRoom != nil &&
				hotelSearchItem.Pkg.CheapestRoom.Rate.Total != 0 {
				pkgRate = hotelSearchItem.Pkg.CheapestRoom.Rate.Total +
					hotelSearchItem.Pkg.CheapestRoom.Rate.SurchargeTotal
			}
			if hotelSearchItem.PayAtHotel != nil && hotelSearchItem.PayAtHotel.CheapestRoom != nil &&
				hotelSearchItem.PayAtHotel.CheapestRoom.Rate.Total != 0 {
				payAtHotelRate = hotelSearchItem.PayAtHotel.CheapestRoom.Rate.Total +
					hotelSearchItem.PayAtHotel.CheapestRoom.Rate.SurchargeTotal
			}

			if otaRate > 0 && netRate > 0 {

				hotelSearchItem.NetOtaRateDiff = (otaRate - netRate)
				hotelSearchItem.NetOtaRateDiffPercentage = hotelSearchItem.NetOtaRateDiff / otaRate

				if otaProfit > 0 {

					hotelSearchItem.NetOtaCommissionDiff = (otaRate - netRate) - otaProfit
					hotelSearchItem.NetOtaCommissionDiffPercentage = hotelSearchItem.NetOtaCommissionDiff / otaRate
				}

				if hotelSearchItem.NetOtaRateDiffPercentage > 0.55 {
					hotelSearchItem.NetOtaRateDiff = 0.0
					hotelSearchItem.NetOtaRateDiffPercentage = 0.0
					hotelSearchItem.NetOtaCommissionDiff = 0.0
					hotelSearchItem.NetOtaCommissionDiffPercentage = 0.0
				}
			}

			if netRate > 0 && pkgRate > 0 {

				hotelSearchItem.NetPkgRateDiffPercentage = (pkgRate - netRate) / pkgRate
			}

			hotelSearchItem.LowestPrice = math.MaxFloat32

			if otaRate > 0 {
				hotelSearchItem.LowestPrice = otaRate
			}

			if payAtHotelRate > 0 && payAtHotelRate < hotelSearchItem.LowestPrice {
				hotelSearchItem.LowestPrice = payAtHotelRate
			}

			if netRate > 0 && netRate < hotelSearchItem.LowestPrice {
				hotelSearchItem.LowestPrice = netRate
			}

			hotelSearchItem.HighestPrice = 0

			if otaRate > 0 {
				hotelSearchItem.HighestPrice = otaRate
			}
			if payAtHotelRate > 0 && payAtHotelRate > hotelSearchItem.HighestPrice {
				hotelSearchItem.HighestPrice = payAtHotelRate
			}

			if netRate > 0 && netRate > hotelSearchItem.HighestPrice {
				hotelSearchItem.HighestPrice = netRate
			}

			if otaRate > 0 && netRate > 0 {
				hotelSearchItem.SortingIndex = m.ProduceSortingIndex(profileId, affiliateProfileId, hotelSearchItem)
			} else {
				hotelSearchItem.SortingIndex = -math.MaxFloat32
			}

		}()
	}

	wg.Wait()

	validHotelSearchItems := &models.HotelSearchItems{Items: []*models.HotelSearchItem{}}

	for _, hotelSearchItem := range hotelSearchItems.Items {
		if hotelSearchItem.HotelBasicInfo != nil /*&& hotelSearchItem.HotelData != nil*/ {
			validHotelSearchItems.Items = append(validHotelSearchItems.Items, hotelSearchItem)
		}
	}

	m.ScaleKPIs(validHotelSearchItems)
	m.RecalculateSI(profileId, affiliateProfileId, validHotelSearchItems)

	m.ApplySearchRules(profileId, affiliateProfileId, hotelSearchRequest, validHotelSearchItems, strategyGroupResponse)

	m.PrintSortingLog(profileId, affiliateProfileId, validHotelSearchItems)

	return validHotelSearchItems
}

func (m *HbeSearchEngine) RecalculateSI(profileId, affiliateProfileId int, items *models.HotelSearchItems) {

	for _, item := range items.Items {
		item.SortingIndex = m.ProduceSortingIndex(profileId, affiliateProfileId, item)
	}
}

func (m *HbeSearchEngine) ScaleKPIs(items *models.HotelSearchItems) {

	if len(items.Items) == 0 {
		return
	}

	firstItem := items.Items[0]

	ta := firstItem.TripAdvisorRating
	netota_c := firstItem.NetOtaCommissionDiff
	netota_cp := firstItem.NetOtaCommissionDiffPercentage
	netota_d := firstItem.NetOtaRateDiff
	netota_dp := firstItem.NetOtaRateDiffPercentage
	pkgnet_dp := firstItem.NetPkgRateDiffPercentage

	for i := 1; i < len(items.Items); i++ {

		item := items.Items[i]

		if item.TripAdvisorRating > ta {
			ta = item.TripAdvisorRating
		}

		if item.NetOtaCommissionDiff > netota_c {
			netota_c = item.NetOtaCommissionDiff
		}

		if item.NetOtaCommissionDiffPercentage > netota_cp {
			netota_cp = item.NetOtaCommissionDiffPercentage
		}

		if item.NetOtaRateDiff > netota_d {
			netota_d = item.NetOtaRateDiff
		}

		if item.NetOtaRateDiffPercentage > netota_dp {
			netota_dp = item.NetOtaRateDiffPercentage
		}

		if item.NetPkgRateDiffPercentage > pkgnet_dp {
			pkgnet_dp = item.NetPkgRateDiffPercentage
		}
	}

	for _, item := range items.Items {
		if ta > 0 {
			item.TripAdvisorRating = item.TripAdvisorRating / ta
		}
		if netota_c > 0 {
			item.NetOtaCommissionDiff = item.NetOtaCommissionDiff / netota_c
		}
		if netota_cp > 0 {
			item.NetOtaCommissionDiffPercentage = item.NetOtaCommissionDiffPercentage / netota_cp
		}
		if netota_d > 0 {
			item.NetOtaRateDiff = item.NetOtaRateDiff / netota_d
		}
		if netota_dp > 0 {
			item.NetOtaRateDiffPercentage = item.NetOtaRateDiffPercentage / netota_dp
		}
		if pkgnet_dp > 0 {
			item.NetPkgRateDiffPercentage = item.NetPkgRateDiffPercentage / pkgnet_dp
		}
	}
}

func (m *HbeSearchEngine) PrintSortingLog(profileId, affiliateProfileId int, items *models.HotelSearchItems) {

	//return

	var sortingLog bytes.Buffer

	sortingLog.WriteString("SORTING LOG: [")

	profileSortingWeight := m.SortingWeights.GetItemUseDefaultRoomRes(profileId, affiliateProfileId)

	sortingLog.WriteString(fmt.Sprintf("hotelid, rating, si, ta, ta, netota-c, netota-c, netota-p, netota-p, netota-r, netota-r, netota-rp, netota-rp, netpkg-p, netpkg-p \n"))

	for _, item := range items.Items {

		sortingLog.WriteString(fmt.Sprintf("%d,%.2f,%.5f,%.5f,%.5f,%.5f,%.5f,%.5f,%.5f,%.5f,%.5f,%.5f,%.5f,%.5f,%.5f \n",
			item.HotelBasicInfo.HotelId,
			item.HotelBasicInfo.StarRating,
			item.SortingIndex,
			item.TripAdvisorRating,
			profileSortingWeight.TripAdvisorRating,
			item.NetOtaCommissionDiff,
			profileSortingWeight.NetOtaCommissionDiff,
			item.NetOtaCommissionDiffPercentage,
			profileSortingWeight.NetOtaCommissionDiffPercentage,
			item.NetOtaRateDiff,
			profileSortingWeight.NetOtaRateDiff,
			item.NetOtaRateDiffPercentage,
			profileSortingWeight.NetOtaRateDiffPercentage,
			item.NetPkgRateDiffPercentage,
			profileSortingWeight.NetPkgRateDiffPercentage,
		))
	}

	sortingLog.WriteString("]\n")

	m.Log.LogEvent(roomresutils.EventTypeInfo2,
		"SORTING ",
		sortingLog.String(),
	)
}

func (m *HbeSearchEngine) ProduceSortingIndex(profileId, affiliateProfileId int, hotelSearchItem *models.HotelSearchItem) float32 {

	//fmt.Printf("SortingWeights :  %v %d %d \n", *m.SortingWeights, profileId, affiliateProfileId)

	profileSortingWeight := m.SortingWeights.GetItemUseDefaultRoomRes(profileId, affiliateProfileId)

	return hotelSearchItem.TripAdvisorRating*profileSortingWeight.TripAdvisorRating +
		hotelSearchItem.NetOtaCommissionDiff*profileSortingWeight.NetOtaCommissionDiff +
		hotelSearchItem.NetOtaCommissionDiffPercentage*profileSortingWeight.NetOtaCommissionDiffPercentage +
		hotelSearchItem.NetOtaRateDiff*profileSortingWeight.NetOtaRateDiff +
		hotelSearchItem.NetOtaRateDiffPercentage*profileSortingWeight.NetOtaRateDiffPercentage +
		hotelSearchItem.NetPkgRateDiffPercentage*profileSortingWeight.NetPkgRateDiffPercentage
}

type ProviderSearchRequest struct {
	Agency                *repository.Agency
	Provider              *repository.Provider
	OriginalSearchRequest *models.HotelSearchRequest
	RepositoryFactory     *repository.RepositoryFactory
	SearchPreProcessor    ISearchPreProcessor
	StrategyGroupResponse *strategy.StrategyGroupResponse
}

type ProviderSearchResponse struct {
	Provider       *repository.Provider
	SearchResponse *models.HotelSearchResponse
}

func (m *HbeSearchEngine) SendSearchRequestChannel(closableChannel *roomresutils.ClosableChannel, providerSearchRequest *ProviderSearchRequest) {

	defer func() {
		if err := recover(); err != nil {

			m.Log.LogEvent(roomresutils.EventTypeError,
				providerSearchRequest.Provider.Name+" SendProviderSearchRequest ",
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	time1 := time.Now()

	searchProfileId := providerSearchRequest.Agency.ProfileId
	searchProviderId := providerSearchRequest.Provider.Id
	ruleRepository := m.RepositoryFactory.CreateSearchRestrictionRuleRepository()

	rules := ruleRepository.ListByProfileIdProviderId(searchProviderId, searchProfileId)

	if len(rules) == 0 {
		rules = ruleRepository.ListByProfileIdProviderId(0, searchProfileId)
	}

	// m.searchrule
	//m.Log.LogEvent(roomresutils.EventTypeInfo2, fmt.Sprintf("HBE Search - ORIGINAL HOTELS, providerId %d , hotelIds: %v", providerSearchRequest.Provider.Id, providerSearchRequest.OriginalSearchRequest.HotelIds), "")
	providerSearchRequest.OriginalSearchRequest.ProviderId = providerSearchRequest.Provider.Id
	if len(rules) > 0 {
		ids := providerSearchRequest.OriginalSearchRequest.HotelIds
		includeIds := []string{}
		for _, id := range ids {
			hotelId, _ := strconv.Atoi(id)
			singleHotel := m.HotelLocalStore.Items[hotelId]
			if len(rules) > 0 && singleHotel != nil {
				rule := rules[0]
				if singleHotel.CountryCode != rule.ExcludeDestinationCountryCode {
					includeIds = append(includeIds, strconv.Itoa(hotelId))
				}
			}
		}
		providerSearchRequest.OriginalSearchRequest.HotelIds = includeIds
	}
	providerSearchRequest.OriginalSearchRequest.HotelIds =
		m.HotelProviderMapper.
			GetProviderHotelIdsByHotelSystemIds(providerSearchRequest.Provider.Id,
				providerSearchRequest.OriginalSearchRequest.HotelIds)

	//m.Log.LogEvent(roomresutils.EventTypeInfo2, fmt.Sprintf("HBE Search - REQUESTED HOTELS, providerId %d , hotelIds: %v", providerSearchRequest.OriginalSearchRequest.ProviderId, providerSearchRequest.OriginalSearchRequest.HotelIds), "")

	var commissionProvider commissionprovider.ICommissionProvider
	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		commissionProvider = commissionprovider.ICommissionProvider(commissionprovider.NewFlexibleCommissionProvider(
			providerSearchRequest.Agency.ProfileId,
			providerSearchRequest.OriginalSearchRequest.ProviderId,
			providerSearchRequest.Agency.AffiliateProfileId,
			providerSearchRequest.OriginalSearchRequest.AgencyId,
			m.RepositoryFactory))
		commissionProvider.ReloadCommissions()

		if providerSearchRequest.StrategyGroupResponse != nil {

			m.StrategyAction.AdjustCommissionProviderByProviderId(
				providerSearchRequest.OriginalSearchRequest.ProviderId,
				commissionProvider,
				providerSearchRequest.StrategyGroupResponse.MarginRules,
			)
		}

		wg.Done()
	}()

	providerSearchResponse := m.ProviderSearchRequest(providerSearchRequest)

	fmt.Println("providerSearchResponse.SearchResponse", providerSearchResponse.SearchResponse, len(providerSearchResponse.SearchResponse.Hotels))
	providerSearchRequest.SearchPreProcessor.Process(providerSearchResponse.SearchResponse)

	wg.Wait()

	if providerSearchResponse.SearchResponse != nil {

		ApplyCommission(providerSearchRequest.OriginalSearchRequest,
			providerSearchResponse.SearchResponse,
			commissionProvider)

		for _, hotel := range providerSearchResponse.SearchResponse.Hotels {

			systemHotelId, ok := m.HotelProviderMapper.GetHotelSystemIdByProviderHotelId(
				providerSearchRequest.Provider.Id, PostProcessProviderHotelId(providerSearchRequest.Provider.Id, hotel.HotelId))

			if ok {
				hotel.HotelId = systemHotelId
			} else {
				hotel.HotelId = ""
			}
		}
	}

	time2 := time.Now()

	m.Log.LogEvent(roomresutils.EventTypeInfo2,
		"CHANEL CALL ",
		fmt.Sprintf("%d: %.3f", providerSearchRequest.OriginalSearchRequest.ProviderId, time2.Sub(time1).Seconds()),
	)

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- providerSearchResponse
	})
}

func (m *HbeSearchEngine) ProviderSearchRequest(providerSearchRequest *ProviderSearchRequest) *ProviderSearchResponse {

	providerSearchResponse := &ProviderSearchResponse{
		Provider: providerSearchRequest.Provider,
	}

	searchResponse := m.SendSearchRequest(providerSearchRequest.OriginalSearchRequest)
	providerSearchResponse.SearchResponse = searchResponse

	return providerSearchResponse

}

func (m *HbeSearchEngine) SendSearchRequest(searchRequest *models.HotelSearchRequest) *models.HotelSearchResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.HbeHostUrl, map[string]string{
		"Hbe-Signature": m.HbeSignature,
	})

	requestData, err := json.Marshal(searchRequest)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "HBE Search - serialization", fmt.Sprintf("%v", searchRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "HBE Search - serialization", err.Error())
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "HBE Search - request data", fmt.Sprintf("%s", requestData))
	}

	responseData, errResponse := httpClient.Send(requestData)

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "HBE Search - request data", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "HBE Search - request", fmt.Sprintf("%v", searchRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "HBE Search - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "HBE Search - request", errResponse.Error())
	}

	var searchResponse *models.HotelSearchResponse

	errResponse = json.Unmarshal(responseData, &searchResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "HBE Search - deserialization", fmt.Sprintf("%v", searchRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "HBE Search - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "HBE Search - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(roomresutils.EventTypeError, "HBE Search - deserialization", errResponse.Error())
	}

	return searchResponse
}
