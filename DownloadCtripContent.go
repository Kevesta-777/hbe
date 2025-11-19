package main

import (
	"roomres/hbemodels/models"
	repository "roomres/repository"
	roomresutils "roomres/utils"
	"time"

	//"github.com/go-errors/errors"
	"fmt"
	"log"
	"os"
	ctrip "roomres/providers/ctrip"
	"strconv"

	"github.com/joho/godotenv"
)

var (
	repositoryFactory *repository.RepositoryFactory
	logScope          roomresutils.ILog
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()
	logScope = CreateRootLogScope()

	hotelProviderSettings := &models.HotelProviderSettings{
		ProviderId:         ctrip.CtripProviderId,
		UserName:           os.Getenv("CTRIP_ALLIANCEID"),
		SiteId:             os.Getenv("CTRIP_SITEID"),
		ApiKey:             os.Getenv("CTRIP_APIKEY"),
		AuthEndPoint:       os.Getenv("CTRIP_AUTH_ENDPOINT"),
		AuthRefreshEndPont: os.Getenv("CTRIP_AUTH_REFRESH_ENDPOINT"),
		ServiceEndPoint:    os.Getenv("CTRIP_SERVICE_ENDPOINT"),
		Metadata:           os.Getenv("CTRIP_METHODS"),

		HotelsPerBatch:     0,
		NumberOfThreads:    0,
		SmartTimeout:       0,
		CommissionProvider: nil,
		RepositoryFactory:  repositoryFactory,
	}

	hotelBookingProvider := ctrip.NewHotelBookingProvider(hotelProviderSettings, logScope)

	DownloadHotelContent(hotelBookingProvider)

}

func DownloadHotelContent(client *ctrip.CtripClient) {

	mappingRepository := repositoryFactory.CreateHotelMappingRepository()

	hotelMappings := mappingRepository.ListProviderHotelMapping(1000)

	for i, hotelMapping := range hotelMappings {

		supplierId, _ := ctrip.ExtractCtripHotelId(hotelMapping.SupplierId)

		hotelId, err := strconv.ParseInt(supplierId, 10, 64)

		if err != nil {
			log.Fatal(err)
		}

		response := func() *ctrip.HotelInfoResponse {

			defer func() {
				if err := recover(); err != nil {

					time.Sleep(time.Duration(time.Second * 60))

					return
				}
			}()

			return client.GetHotelInfoByHotelId(hotelId, []string{"HotelStaticInfo.GeoInfo"})
		}()

		if response != nil && response.HotelStaticInfo != nil && response.HotelStaticInfo.GeoInfo != nil && response.HotelStaticInfo.GeoInfo.City != nil {
			fmt.Printf("\n%d,%d,%s", i, hotelId, response.HotelStaticInfo.GeoInfo.City.Code)
		} else {
			fmt.Printf("\n%d,%d,%s", i, hotelId, "")
		}

	}

	fmt.Print("\n")
}

func CreateRootLogScope() roomresutils.ILog {
	return roomresutils.NewLog(
		roomresutils.LogSettings{
			AllowErrors:    true,
			AllowWarnings:  true,
			MaxAllowedInfo: GetMaxAllowedLogInfo(),
		},
		[]roomresutils.ILogProvider{roomresutils.NewConsoleLogProvider()}).StartLogScope(roomresutils.LogScopeRef{})
}

func GetMaxAllowedLogInfo() roomresutils.EventType {

	var eventType roomresutils.EventType = roomresutils.EventTypeInfo1

	logInfoLevel, _ := strconv.Atoi(os.Getenv("LOG_INFO_LEVEL"))

	if logInfoLevel == 1 {
		eventType = roomresutils.EventTypeInfo1
	} else if logInfoLevel == 2 {
		eventType = roomresutils.EventTypeInfo2
	} else if logInfoLevel == 3 {
		eventType = roomresutils.EventTypeInfo3
	}

	return eventType
}
