package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"roomres/action"
	"roomres/action/auth"
	"roomres/action/pricelog"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"strconv"
	"time"

	"roomres/api/config"
	"roomres/api/controller"
	"roomres/api/db"

	"github.com/go-errors/errors"
	"github.com/joho/godotenv"
	"github.com/labstack/echo"
	"github.com/labstack/echo/middleware"
	"github.com/patrickmn/go-cache"
)

var (
	localCache               *cache.Cache
	repositoryFactory        *repository.RepositoryFactory
	repositoryFactoryLog     *repository.RepositoryFactory
	authAction               *auth.AuthAction
	priceLogTaskQueueManager *utils.TaskManager
	cacheFactory             *utils.CacheFactory
	remoteCacheClient        utils.ICacheProvider

	profiles               map[int]*repository.Profile
	loyaltyTierLevels      []*repository.LoyaltyTierLevel
	providerCountryGsts    []*repository.ProviderCountryGst
	providerInventoryRules []*repository.ProviderInventoryRule

	tickers       []*time.Ticker
	tickerActions []func()
)

func main() {

	defer Close()

	// Load configuration
	conf := config.LoadConfiguration("./config/config.json")

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Init()

	app := echo.New()
	appDB := db.New(conf)

	//app.Debug = true

	// Routing setup
	controller.InitAdminRouter(app, conf.Auth.JWTTokenKey, authAction)

	defer appDB.Close()

	// Wrap db pointer into echo.context as a middleware
	app.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(context echo.Context) error {
			context.Set("db", appDB)
			context.Set("profiles", profiles)
			context.Set("loyaltyTierLevels", loyaltyTierLevels)
			context.Set("providerCountryGsts", providerCountryGsts)
			context.Set("providerInventoryRules", providerInventoryRules)
			context.Set("repositoryFactory", repositoryFactory)
			context.Set("repositoryFactoryLog", repositoryFactoryLog)
			context.Set("authAction", authAction)
			context.Set("localCache", localCache)
			context.Set("cacheFactory", cacheFactory)
			context.Set("remoteCacheClient", remoteCacheClient)
			context.Set("priceLogTaskQueueManager", priceLogTaskQueueManager)
			return next(context)
		}
	})

	app.Use(middleware.Logger())
	app.Use(middleware.Recover())
	//app.Use(middleware.CORS())
	app.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{
			"https://www.room-res.com",
			"https://room-res.com",
			"https://www.staging-internal.room-res.com",
			"https://staging-internal.room-res.com",
			"http://localhost:3000",                 // dev website
			"https://d3qbdqu9brz06w.cloudfront.net", // admin UI staging
			"https://d1aeus120fl663.cloudfront.net", // admin ui live
			"http://localhost:8000",                 // dev admin ui
		},
		AllowMethods: []string{http.MethodGet, http.MethodHead, http.MethodPut, http.MethodPatch, http.MethodPost, http.MethodDelete, http.MethodOptions},
	}))

	// launch
	app.Logger.Fatal(app.Start(":" + conf.Server.Port))
}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}
}

func Init() {

	localCache = cache.New(5*time.Minute, 10*time.Minute)

	cacheFactory = utils.NewCacheFactoryWithDefaults()
	remoteCacheClient = cacheFactory.CreateCacheProvider()

	if remoteCacheClient == nil {
		fmt.Println("App Init remoteCacheClient is nil")
	}

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()
	repositoryFactoryLog = repository.NewRepositoryFactoryByName("LOG")

	allProfiles := repositoryFactory.CreateProfileRepository().List(true)

	profiles = map[int]*repository.Profile{}
	for _, profile := range allProfiles {
		profiles[profile.Id] = profile
	}

	loyaltyTierLevels = repositoryFactory.CreateLoyaltyTierLevelRepository().List()

	providerCountryGsts = repositoryFactory.CreateProviderCountryGstRepository().List()

	providerInventoryRules = repositoryFactory.CreateProviderInventoryRuleRepository().List()

	priceLogTaskQueueManager = utils.CreateTaskManager(
		&utils.TaskManagerSettings{
			MaxConcurrentProcessors: 1,
			MaxTaskBufferSize:       100000,
		},
		&pricelog.PricelogTaskPricessorFactory{
			&rrcontext.Context{
				User:                 nil,
				Agency:               nil,
				RepositoryFactory:    repositoryFactory,
				RepositoryFactoryLog: repositoryFactoryLog,
				Log:                  utils.CreateRootLogScope(),
			},
		},
	)

	priceLogTaskQueueManager.StartProcessing()

	authAction = auth.NewAuthAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               nil,
	})

	tickerMinutes, err := strconv.Atoi(os.Getenv("TICKER_MINUTES"))

	if err != nil {
		tickerMinutes = 60
	}

	tickers = append(tickers, time.NewTicker(time.Duration(tickerMinutes)*time.Minute))
	tickerActions = append(tickerActions, func() {

		logScope := utils.CreateRootLogScope()

		defer func(logScope utils.ILog) {
			if err := recover(); err != nil {

				logScope.LogEvent(utils.EventTypeError,
					"itineraryTickerAction ",
					fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
				)

				return
			}
		}(logScope)

		itineraryTickerAction := action.NewItineraryTickerAction(&rrcontext.Context{

			User:   nil,
			Agency: nil,

			Profiles: profiles,
			Profile:  profiles[1],

			Request: nil,

			RepositoryFactory: repositoryFactory,
			Log:               utils.CreateRootLogScope(),
		})

		itineraryTickerAction.ProcessItineraries()

		itineraryTickerAction.ProcessHeldItineraries()
	})

	for i, ticker := range tickers {

		go func() {

			for t := range ticker.C {

				fmt.Println("Tick at", t)

				tickerActions[i]()

				if err := recover(); err != nil {

					fmt.Printf("Ticker Error %s", fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()))
				}
			}
		}()
	}

}
