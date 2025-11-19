package ean

import (
	"encoding/json"
	"fmt"
	"os"
	"roomres/hbemodels/commissionprovider"
	"roomres/hbemodels/models"
	"roomres/repository"
	"roomres/utils"
	"strconv"
)

func NewHotelBookingProvider(hotelProviderSettings *models.HotelProviderSettings, logging utils.ILog) *EanClient {

	eanClient := &EanClient{

		Log: logging,

		SearchEndPoint: hotelProviderSettings.SearchEndPoint,

		ProviderId:      hotelProviderSettings.ProviderId,
		UserName:        hotelProviderSettings.UserName,
		SiteId:          hotelProviderSettings.SiteId,
		ApiKey:          hotelProviderSettings.ApiKey,
		SecretKey:       hotelProviderSettings.SecretKey,
		ProfileCurrency: hotelProviderSettings.ProfileCurrency,

		HotelsPerBatch:     hotelProviderSettings.HotelsPerBatch,
		NumberOfThreads:    hotelProviderSettings.NumberOfThreads,
		CommissionProvider: hotelProviderSettings.CommissionProvider,
		RepositoryFactory:  hotelProviderSettings.RepositoryFactory,
	}

	var settings *EanClientSettings

	err := json.Unmarshal([]byte(hotelProviderSettings.Metadata), &settings)

	if err != nil {
		logging.LogEvent(utils.EventTypeError, "EAN settings", fmt.Sprintf("%s", hotelProviderSettings.Metadata))
	}

	eanClient.Settings = settings

	return eanClient
}

func CreateEanHotelBookingProviderUsingDefault(
	agencyId int,
	profile *repository.Profile,
	logProvider utils.ILog,
	repositoryFactory *repository.RepositoryFactory) *EanClient {

	hotelsPerBatch, err1 := strconv.Atoi(os.Getenv("EAN_HOTELS_PER_BATCH"))
	numberOfThreads, err2 := strconv.Atoi(os.Getenv("EAN_NUMBER_OF_CONCURRENT_REQUESTS"))
	smartTimeout, err3 := strconv.Atoi(os.Getenv("EAN_SMARTTIMEOUT"))

	if err1 != nil || err2 != nil || err3 != nil {
		logProvider.LogEvent(utils.EventTypeError,
			"CreateBookingProvider",
			fmt.Sprintf("wrong %[1]s %[2]s %[3]s", "EAN_HOTELS_PER_BATCH", "EAN_NUMBER_OF_CONCURRENT_REQUESTS", "EAN_SMARTTIMEOUT"),
		)
		return nil
	}

	hotelProviderSettings := &models.HotelProviderSettings{
		ProviderId:     EanProviderId,
		SiteId:         profile.GetVariableValueOrEmpty(repository.EanCidEnum),    //os.Getenv("EAN_SITEID"),
		ApiKey:         profile.GetVariableValueOrEmpty(repository.EanApiKeyEnum), //os.Getenv("EAN_APIKEY"),
		SearchEndPoint: os.Getenv("EAN_SEARCH_ENDPOINT"),
		SecretKey:      profile.GetVariableValueOrEmpty(repository.EanSecretKeyEnum), //os.Getenv("EAN_SECRETKEY"),

		ProfileCurrency: profile.GetVariableValueOrEmpty(repository.ProfileCurrencyEnum),
		ProfileCountry:  profile.GetVariableValueOrEmpty(repository.ProfileCountryEnum),

		HotelsPerBatch:     hotelsPerBatch,
		NumberOfThreads:    numberOfThreads,
		SmartTimeout:       smartTimeout,
		CommissionProvider: commissionprovider.NewFlexibleCommissionProvider(1, EanProviderId, 1, agencyId, repositoryFactory),
		RepositoryFactory:  repositoryFactory,
		Metadata:           profile.GetVariableValueOrEmpty(repository.EanSettingsEnum),
	}

	hotelBookingProvider := NewHotelBookingProvider(hotelProviderSettings, logProvider)

	return hotelBookingProvider
}
