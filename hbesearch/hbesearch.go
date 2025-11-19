package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"roomres/action/hotelprovidercontent"
	"roomres/action/pricelog"
	"roomres/action/strategy"
	"roomres/hbemodels/models"
	"roomres/hbesearch/hbesearchlib"
	"roomres/model"
	"roomres/rrcontext"

	//repository "roomres/repository"
	"roomres/repository"
	roomresutils "roomres/utils"
	"time"

	"strconv"

	"github.com/go-errors/errors"
	"github.com/joho/godotenv"
)

var (
	HbeSignature    string
	HbeUrl          string
	HbeSmartTimeout int
	HbeCacheTimeout int
	HbeSearchHotels string
	ImageServiceUrl string

	hotelProviderMapper      *hbesearchlib.HotelProviderMapper
	hotelLocalStore          *hbesearchlib.HotelLocalStore
	cacheFactory             *roomresutils.CacheFactory
	repositoryFactory        *repository.RepositoryFactory
	repositoryFactoryLog     *repository.RepositoryFactory
	sortingWeights           *hbesearchlib.SortingWeights
	priceLogTaskQueueManager *roomresutils.TaskManager

	hotelProviderContentAction *hotelprovidercontent.HotelProviderContentAction
	strategyAction             *strategy.StrategyAction
)

func main() {

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	if len(os.Args) == 0 {
		return
	}

	port := os.Args[1]

	HbeSignature = os.Getenv("HBE_SIGNATURE")
	HbeUrl = os.Getenv("ROOMRES_HBE_ENDPOINT")
	HbeSearchHotels = os.Getenv("HBE_SEARCH_HOTELS")
	ImageServiceUrl = os.Getenv("IMAGE_SERVICE")
	HbeSmartTimeout, err = strconv.Atoi(os.Getenv("HBE_SEARCH_SMARTTIMEOUT"))

	if err != nil {
		log.Fatal("invalid HBE_SEARCH_SMARTTIMEOUT")
	}

	HbeCacheTimeout, err = strconv.Atoi(os.Getenv("HBE_SEARCH_CACHE_TIMEOUT"))

	if err != nil {
		log.Fatal("invalid HBE_SEARCH_CACHE_TIMEOUT")
	}

	Init()

	fmt.Printf("Starting on %s\n", port)

	http.HandleFunc("/search", HandleSearchRequest)

	fmt.Printf("Started on %s\n", port)

	http.ListenAndServe(":"+port, nil)
}

func Init() {

	sortingWeights = hbesearchlib.NewSortingWeightsWithDefaults()

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()
	repositoryFactoryLog = repository.NewRepositoryFactoryByName("LOG")

	cacheFactory = roomresutils.NewCacheFactoryWithDefaults()

	hotelRepository := repositoryFactory.CreateHotelRepository()
	hotelFacilityRepository := repositoryFactory.CreateHotelFacilityRepository()
	hotelCategoryRepository := repositoryFactory.CreateHotelCategoryRepository()
	hotelAccessibilityRepository := repositoryFactory.CreateHotelAccessibilityRepository()

	hotelLocalStore = hbesearchlib.NewHotelLocalStore(HbeSearchHotels)
	hotelLocalStore.Load(hotelRepository, hotelFacilityRepository, hotelCategoryRepository, hotelAccessibilityRepository, HbeSearchHotels)

	hotelmappingRepository := repositoryFactory.CreateHotelMappingRepository()
	hotelProviderMapper = hbesearchlib.NewHotelProviderMapperWithDefaults()
	hotelProviderMapper.LoadHotelMappings(hotelmappingRepository)

	priceLogTaskQueueManager = roomresutils.CreateTaskManager(
		&roomresutils.TaskManagerSettings{
			MaxConcurrentProcessors: 1,
			MaxTaskBufferSize:       10000,
		},
		&pricelog.PricelogTaskPricessorFactory{
			&rrcontext.Context{
				User:                 nil,
				Agency:               nil,
				RepositoryFactory:    repositoryFactory,
				RepositoryFactoryLog: repositoryFactoryLog,
				Log:                  roomresutils.CreateRootLogScope(),
			},
		},
	)

	priceLogTaskQueueManager.StartProcessing()

	hotelProviderContentAction = hotelprovidercontent.NewHotelProviderContentAction(&rrcontext.Context{
		User:                 nil,
		Agency:               nil,
		RepositoryFactory:    repositoryFactory,
		RepositoryFactoryLog: repositoryFactoryLog,
		Log:                  roomresutils.CreateRootLogScope(),
	})

	strategyAction = strategy.NewStrategyAction(&rrcontext.Context{
		User:                 nil,
		Agency:               nil,
		RepositoryFactory:    repositoryFactory,
		RepositoryFactoryLog: repositoryFactoryLog,
		Log:                  roomresutils.CreateRootLogScope(),
	})
}

func Close() {
	if err := recover(); err != nil {
		log.Println("panic occurred:", err)
	}

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}
}

func CreateRootLogScope() roomresutils.ILog {
	return roomresutils.CreateRootLogScopeUsingDefaults()
}

func CheckSignature(w http.ResponseWriter, r *http.Request, method string, log roomresutils.ILog) bool {

	if r.Header.Get("Hbe-Signature") != HbeSignature {

		log.LogEvent(roomresutils.EventTypeInfo2,
			"StatusUnauthorized ",
			method,
		)

		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte("401"))

		return false
	}

	return true
}

func HandleSearchRequest(w http.ResponseWriter, r *http.Request) {

	logScope := CreateRootLogScope()
	requestedAt := time.Now().UTC()

	defer func(logScope roomresutils.ILog) {
		if err := recover(); err != nil {

			logScope.LogEvent(roomresutils.EventTypeError,
				"HandleSearchRequest ",
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			http.Error(w, "Internal Server Error", 500)

			return

		}
	}(logScope)

	if !CheckSignature(w, r, "search", logScope) {
		return
	}

	logScope.LogEvent(roomresutils.EventTypeInfo2,
		"search request",
		fmt.Sprintf("%s - %s", r.RemoteAddr, r.Header.Get("X-Forwarded-For")),
	)

	if r.URL.Path != "/search" {
		logScope.LogEvent(roomresutils.EventTypeInfo2,
			"search not found ",
			fmt.Sprintf("%s", r.URL.Path),
		)
	}

	var hotelSearchRequest models.HotelSearchRequest
	if r.Body == nil {
		http.Error(w, "Please send a request body", 400)
		return
	}

	err := json.NewDecoder(r.Body).Decode(&hotelSearchRequest)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	cacheProvider := cacheFactory.CreateCacheProvider()

	//cache level 1
	cacheKeyLevel1 := hotelSearchRequest.GetCacheKeyLevel1()

	logScope.LogEvent(roomresutils.EventTypeInfo2,
		"Level 1 Cache Key",
		fmt.Sprintf("%s", cacheKeyLevel1),
	)

	cacheItem, cacheErr := cacheProvider.Get(cacheKeyLevel1)
	if cacheErr == nil {

		priceLogTaskQueueManager.AddTaskItem(&roomresutils.TaskItem{
			Payload: &model.PricelogPayload{
				ActionTypeId:      model.PricelogPayloadTypeId_SearchCache,
				ActionId:          hotelSearchRequest.ActionId,
				RequestedAt:       requestedAt,
				RequestValue:      hotelSearchRequest,
				ResponseValueData: cacheItem.Value,
			},
		})

		w.Write(cacheItem.Value)

		return
	}

	time1 := time.Now()

	logScope.LogEvent(roomresutils.EventTypeInfo3,
		"search request qqq 1",
		fmt.Sprintf("%v", hotelSearchRequest),
	)

	hotelSearchEngine := hbesearchlib.NewHbeSearchEngine(
		sortingWeights,
		repositoryFactory,
		cacheProvider,
		hotelProviderMapper,
		hotelLocalStore,
		logScope,
		HbeSmartTimeout,
		HbeCacheTimeout,
		HbeUrl,
		HbeSignature,
		ImageServiceUrl,
		priceLogTaskQueueManager,
		hotelProviderContentAction,
		strategyAction,
	)

	logScope.LogEvent(roomresutils.EventTypeInfo2,
		"search request qqq 2",
		fmt.Sprintf("%v", hotelSearchRequest),
	)

	hotelSearchResponse := hotelSearchEngine.Search(&hotelSearchRequest)

	outputBuffer := new(bytes.Buffer)

	json.NewEncoder(outputBuffer).Encode(hotelSearchResponse)

	time2 := time.Now()

	logScope.LogEvent(roomresutils.EventTypeInfo2,
		"search ",
		fmt.Sprintf("%d-%.3f", len(hotelSearchRequest.HotelIds), time2.Sub(time1).Seconds()),
	)

	cacheItem = &roomresutils.CacheItem{Key: cacheKeyLevel1, Value: outputBuffer.Bytes(), Expiration: HbeCacheTimeout}

	go func(logScope roomresutils.ILog) {

		defer func(logScope roomresutils.ILog) {
			if err := recover(); err != nil {

				logScope.LogEvent(roomresutils.EventTypeError,
					"Writing Cache Level 1 ",
					fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
				)

				return
			}
		}(logScope)

		cacheProvider.Set(cacheItem)

	}(logScope)

	w.Write(cacheItem.Value)
}
