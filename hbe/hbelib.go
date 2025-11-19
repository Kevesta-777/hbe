package hbe

import (
	"fmt"
	"os"
	"roomres/action/crypt"
	hotelprovidercontent2 "roomres/action/hotelprovidercontent"
	strategy2 "roomres/action/strategy"
	"roomres/constants"
	"roomres/hbemodels/commissionprovider"
	"roomres/hbemodels/models"
	"roomres/model/strategy"
	"roomres/providers/agoda"
	"roomres/providers/booking"
	"roomres/providers/ctrip"
	"roomres/providers/derby"
	"roomres/providers/dida"
	"roomres/providers/directsupplier"
	"roomres/providers/dotw"
	"roomres/providers/ean"
	"roomres/providers/getaroom"
	"roomres/providers/gta"
	"roomres/providers/hb"
	"roomres/providers/hoteldo"
	"roomres/providers/jac"
	"roomres/providers/rapid"
	"roomres/providers/restel"
	"roomres/providers/ta"
	"roomres/providers/webbed"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	roomresutils "roomres/utils"
	"strings"
	"time"

	"strconv"

	. "github.com/ahmetb/go-linq"
)

const (
	UnspecifiedProviderEnum = -1
	GtaProviderEnum         = 2
)

type HotelBookingEngine struct {
	Log                                 roomresutils.ILog
	RepositoryFactory                   *repository.RepositoryFactory
	Profiles                            []*repository.Profile
	StrategyAction                      *strategy2.StrategyAction
	HotelProviderContentAction          *hotelprovidercontent2.HotelProviderContentAction
	ProviderActivityLogTaskQueueManager *utils.TaskManager
}

func NewHotelBookingEngine(
	scopeLog roomresutils.ILog,
	repositoryFactory *repository.RepositoryFactory,
	profiles []*repository.Profile,
	strategyAction *strategy2.StrategyAction,
	hotelProviderContentAction *hotelprovidercontent2.HotelProviderContentAction,
	providerActivityLogTaskQueueManager *utils.TaskManager) *HotelBookingEngine {

	return &HotelBookingEngine{
		Log:                                 scopeLog,
		RepositoryFactory:                   repositoryFactory,
		Profiles:                            profiles,
		StrategyAction:                      strategyAction,
		HotelProviderContentAction:          hotelProviderContentAction,
		ProviderActivityLogTaskQueueManager: providerActivityLogTaskQueueManager}
}

func (m *HotelBookingEngine) CreateBookingProvider(providerId, agencyId, userId, strategyGroupId int) models.IHotelBookingProvider {

	if providerId == 0 {
		m.Log.LogEvent(roomresutils.EventTypeError, "CreateBookingProvider", "ProviderId is not specified.")
		return nil
	}

	agencyRepository := m.RepositoryFactory.CreateAgencyRepository()
	agency := agencyRepository.GetBasic(agencyId)

	profile := func() *repository.Profile {
		profile := From(m.Profiles).Where(func(item interface{}) bool {
			return item.(*repository.Profile).Id == agency.ProfileId
		}).First()
		return profile.(*repository.Profile)
	}()
	if profile == nil {
		m.Log.LogEvent(roomresutils.EventTypeError, "CreateBookingProvider", fmt.Sprintf("Profile , AccountId %d NOT FOUND.", agencyId))
		return nil
	}

	return m.GetHotelBookingProvider(providerId, profile, agencyId, userId, agency.AffiliateProfileId, strategyGroupId)
}

func (m *HotelBookingEngine) CreateBookingProviderUsingProfileId(providerId int, profileId int) models.IHotelBookingProvider {

	if providerId == 0 {
		m.Log.LogEvent(roomresutils.EventTypeError, "CreateBookingProvider", "ProviderId is not specified.")
		return nil
	}

	profile := m.RepositoryFactory.CreateProfileRepository().Get(profileId, true)

	if profile == nil {
		m.Log.LogEvent(roomresutils.EventTypeError, "CreateBookingProviderUsingProfileId", fmt.Sprintf("Profile %d NOT FOUND.", profileId))
		return nil
	}

	return m.GetHotelBookingProvider(providerId, profile, 1, 1, 1, 0)
}

func (m *HotelBookingEngine) CreateCommissionProvider(
	profileId,
	providerId,
	affiliateProfileId,
	agencyId,
	userId,
	strategyGroupId int) commissionprovider.ICommissionProvider {

	var commissionProvider commissionprovider.ICommissionProvider = commissionprovider.NewFlexibleCommissionProvider(
		profileId, providerId, affiliateProfileId, agencyId, m.RepositoryFactory)

	if m.StrategyAction == nil {
		return commissionProvider
	}

	var strategyGroup = m.StrategyAction.GetStrategyGroup(&strategy.StrategyGroupRequest{
		StrategyGroupId: strategyGroupId,
		RequestDate:     time.Now().UTC(),
		AgencyId:        agencyId,
		UserId:          userId,
		StrategyTypeId:  repository.StrategyTypeId_Search,
	})

	if strategyGroup != nil {

		commissionProvider.ReloadCommissions()

		commissionProvider = m.StrategyAction.AdjustCommissionProviderByProviderId(providerId, commissionProvider, strategyGroup.MarginRules)
	}

	return commissionProvider
}

func (m *HotelBookingEngine) GetHotelBookingProvider(providerId int, profile *repository.Profile, agencyId, userId, affiliateProfileId, strategyGroupId int) models.IHotelBookingProvider {
	var hotelBookingProvider models.IHotelBookingProvider

	commissionProvider := m.CreateCommissionProvider(profile.Id, providerId, affiliateProfileId, agencyId, userId, strategyGroupId)

	cryptAction := crypt.NewCryptAction(&rrcontext.Context{
		User:                 nil,
		Agency:               nil,
		Profile:              m.StrategyAction.Context.Profiles[profile.Id],
		Profiles:             m.StrategyAction.Context.Profiles,
		RepositoryFactory:    m.StrategyAction.Context.RepositoryFactory,
		RepositoryFactoryLog: m.StrategyAction.Context.RepositoryFactoryLog,
		Log:                  m.StrategyAction.Context.Log,
	})

	if providerId == agoda.AgodaProviderId {

		hotelProviderSettings := &models.HotelProviderSettings{
			ProviderId: providerId,
			Metadata:   profile.GetVariableValueOrEmpty(repository.AgodaSettingsEnum),
			//CommissionProvider: commissionprovider.NewFlexibleCommissionProvider(profile.Id, providerId, affiliateProfileId, agencyId, m.RepositoryFactory),
			CommissionProvider:                  commissionProvider,
			RepositoryFactory:                   m.RepositoryFactory,
			ProviderActivityLogTaskQueueManager: m.ProviderActivityLogTaskQueueManager,
		}

		hotelBookingProvider = models.IHotelBookingProvider(agoda.NewHotelBookingProvider(hotelProviderSettings, m.Log))

	} else if providerId == gta.GtaProviderId {

		hotelsPerBatch, err1 := strconv.Atoi(os.Getenv("GTA_HOTELS_PER_BATCH"))
		numberOfThreads, err2 := strconv.Atoi(os.Getenv("GTA_NUMBER_OF_CONCURRENT_REQUESTS"))
		smartTimeout, err3 := strconv.Atoi(os.Getenv("GTA_SMARTTIMEOUT"))

		if err1 != nil || err2 != nil || err3 != nil {
			m.Log.LogEvent(roomresutils.EventTypeError,
				"CreateBookingProvider",
				fmt.Sprintf("wrong %[1]s %[2]s %[3]s", "GTA_HOTELS_PER_BATCH", "GTA_NUMBER_OF_CONCURRENT_REQUESTS", "GTA_SMARTTIMEOUT"),
			)
			return nil
		}

		hotelProviderSettings := &models.HotelProviderSettings{
			ProviderId:                  providerId,
			SiteId:                      profile.GetVariableValueOrEmpty(repository.GtaSiteIdEnum), //os.Getenv("GTA_SITEID"),
			ApiKey:                      profile.GetVariableValueOrEmpty(repository.GtaApiKeyEnum), //os.Getenv("GTA_APIKEY"),
			SearchEndPoint:              os.Getenv("GTA_SEARCH_ENDPOINT"),
			BookingConfirmationEndPoint: os.Getenv("GTA_SEARCH_ENDPOINT"),
			BookingDetailsEndpoint:      os.Getenv("GTA_SEARCH_ENDPOINT"),
			PropertyDetailsEndpoint:     os.Getenv("GTA_SEARCH_ENDPOINT"),

			UserName: profile.GetVariableValueOrEmpty(repository.GtaEmailEnum), //os.Getenv("GTA_EMAIL"),

			ProfileCurrency: profile.GetVariableValueOrEmpty(repository.ProfileCurrencyEnum),
			ProfileCountry:  profile.GetVariableValueOrEmpty(repository.ProfileCountryEnum),

			HotelsPerBatch:  hotelsPerBatch,
			NumberOfThreads: numberOfThreads,
			SmartTimeout:    smartTimeout,
			//CommissionProvider: commissionprovider.NewFlexibleCommissionProvider(profile.Id, providerId, affiliateProfileId, agencyId, m.RepositoryFactory),
			CommissionProvider:                  commissionProvider,
			RepositoryFactory:                   m.RepositoryFactory,
			ProviderActivityLogTaskQueueManager: m.ProviderActivityLogTaskQueueManager,
		}

		hotelBookingProvider = models.IHotelBookingProvider(gta.NewHotelBookingProvider(hotelProviderSettings, m.Log))

	} else if providerId == ean.EanProviderId {

		/*
			hotelsPerBatch, err1 := strconv.Atoi(os.Getenv("EAN_HOTELS_PER_BATCH"))
			numberOfThreads, err2 := strconv.Atoi(os.Getenv("EAN_NUMBER_OF_CONCURRENT_REQUESTS"))
			smartTimeout, err3 := strconv.Atoi(os.Getenv("EAN_SMARTTIMEOUT"))

			if err1 != nil || err2 != nil || err3 != nil {
				m.Log.LogEvent(roomresutils.EventTypeError,
					"CreateBookingProvider",
					fmt.Sprintf("wrong %[1]s %[2]s %[3]s", "EAN_HOTELS_PER_BATCH", "EAN_NUMBER_OF_CONCURRENT_REQUESTS", "EAN_SMARTTIMEOUT"),
				)
				return nil
			}

			hotelProviderSettings := &hbecommon.HotelProviderSettings{
				ProviderId:     providerId,
				SiteId:         profile.GetVariableValueOrEmpty(repository.EanCidEnum),    //os.Getenv("EAN_SITEID"),
				ApiKey:         profile.GetVariableValueOrEmpty(repository.EanApiKeyEnum), //os.Getenv("EAN_APIKEY"),
				SearchEndPoint: os.Getenv("EAN_SEARCH_ENDPOINT"),
				SecretKey:      profile.GetVariableValueOrEmpty(repository.EanSecretKeyEnum), //os.Getenv("EAN_SECRETKEY"),

				ProfileCurrency: profile.GetVariableValueOrEmpty(repository.ProfileCurrencyEnum),
				ProfileCountry:  profile.GetVariableValueOrEmpty(repository.ProfileCountryEnum),

				HotelsPerBatch:     hotelsPerBatch,
				NumberOfThreads:    numberOfThreads,
				SmartTimeout:       smartTimeout,
				CommissionProvider: commissionprovider.NewFlexibleCommissionProvider(1, providerId, agencyId, m.RepositoryFactory),
				RepositoryFactory:  m.RepositoryFactory,
			}

			hotelBookingProvider = hbecommon.IHotelBookingProvider(ean.NewHotelBookingProvider(hotelProviderSettings, m.Log))
		*/

		hotelBookingProvider = models.IHotelBookingProvider(ean.CreateEanHotelBookingProviderUsingDefault(agencyId, profile, m.Log, m.RepositoryFactory))

	} else if providerId == ean.EanPackageProviderId {

		hotelsPerBatch, err1 := strconv.Atoi(os.Getenv("EANPKG_HOTELS_PER_BATCH"))
		numberOfThreads, err2 := strconv.Atoi(os.Getenv("EANPKG_NUMBER_OF_CONCURRENT_REQUESTS"))
		smartTimeout, err3 := strconv.Atoi(os.Getenv("EANPKG_SMARTTIMEOUT"))

		if err1 != nil || err2 != nil || err3 != nil {
			m.Log.LogEvent(roomresutils.EventTypeError,
				"CreateBookingProvider",
				fmt.Sprintf("wrong %[1]s %[2]s %[3]s", "EANPKG_HOTELS_PER_BATCH", "EANPKG_NUMBER_OF_CONCURRENT_REQUESTS", "EANPKG_SMARTTIMEOUT"),
			)
			return nil
		}

		hotelProviderSettings := &models.HotelProviderSettings{
			ProviderId:     providerId,
			SiteId:         profile.GetVariableValueOrEmpty(repository.EanPkgCidEnum),    //os.Getenv("EANPKG_SITEID"),
			ApiKey:         profile.GetVariableValueOrEmpty(repository.EanPkgApiKeyEnum), //os.Getenv("EANPKG_APIKEY"),
			SearchEndPoint: os.Getenv("EANPKG_SEARCH_ENDPOINT"),
			SecretKey:      profile.GetVariableValueOrEmpty(repository.EanPkgSecretKeyEnum), //os.Getenv("EANPKG_SECRETKEY"),

			ProfileCurrency: profile.GetVariableValueOrEmpty(repository.ProfileCurrencyEnum),
			ProfileCountry:  profile.GetVariableValueOrEmpty(repository.ProfileCountryEnum),

			HotelsPerBatch:  hotelsPerBatch,
			NumberOfThreads: numberOfThreads,
			SmartTimeout:    smartTimeout,
			//CommissionProvider: commissionprovider.NewFlexibleCommissionProvider(profile.Id, providerId, affiliateProfileId, agencyId, m.RepositoryFactory),
			CommissionProvider:                  commissionProvider,
			RepositoryFactory:                   m.RepositoryFactory,
			Metadata:                            profile.GetVariableValueOrEmpty(repository.EanPkgSettingsEnum),
			ProviderActivityLogTaskQueueManager: m.ProviderActivityLogTaskQueueManager,
		}

		hotelBookingProvider = models.IHotelBookingProvider(ean.NewHotelBookingProvider(hotelProviderSettings, m.Log))

	} else if providerId == hb.HBProviderId {

		hotelsPerBatch, err1 := strconv.Atoi(os.Getenv("HB_HOTELS_PER_BATCH"))
		numberOfThreads, err2 := strconv.Atoi(os.Getenv("HB_NUMBER_OF_CONCURRENT_REQUESTS"))
		smartTimeout, err3 := strconv.Atoi(os.Getenv("HB_SMARTTIMEOUT"))

		if err1 != nil || err2 != nil || err3 != nil {
			m.Log.LogEvent(roomresutils.EventTypeError,
				"CreateBookingProvider",
				fmt.Sprintf("wrong %[1]s %[2]s %[3]s", "HB_HOTELS_PER_BATCH", "HB_NUMBER_OF_CONCURRENT_REQUESTS", "HB_SMARTTIMEOUT"),
			)
			return nil
		}

		hotelProviderSettings := &models.HotelProviderSettings{
			ProviderId:                  providerId,
			ApiKey:                      profile.GetVariableValueOrEmpty(repository.HbApiKeyEnum),    //os.Getenv("HB_APIKEY"),
			SecretKey:                   profile.GetVariableValueOrEmpty(repository.HbSecretKeyEnum), //os.Getenv("HB_SECRETKEY"),
			SearchEndPoint:              os.Getenv("HB_SEARCH_ENDPOINT"),
			BookingDetailsEndpoint:      os.Getenv("HB_BOOKING_ENDPOINT"),
			BookingConfirmationEndPoint: os.Getenv("HB_BOOKING_ENDPOINT"),
			PropertyDetailsEndpoint:     os.Getenv("HB_HOTELCONTENT_ENDPOINT"),
			CheckRatesEndPoint:          os.Getenv("HB_CHECKRATES_ENDPOINT"),

			ProfileCurrency: profile.GetVariableValueOrEmpty(repository.ProfileCurrencyEnum),
			ProfileCountry:  profile.GetVariableValueOrEmpty(repository.ProfileCountryEnum),

			HotelsPerBatch:  hotelsPerBatch,
			NumberOfThreads: numberOfThreads,
			SmartTimeout:    smartTimeout,
			//CommissionProvider: commissionprovider.NewFlexibleCommissionProvider(profile.Id, providerId, affiliateProfileId, agencyId, m.RepositoryFactory),
			CommissionProvider:                  commissionProvider,
			RepositoryFactory:                   m.RepositoryFactory,
			ProviderActivityLogTaskQueueManager: m.ProviderActivityLogTaskQueueManager,
		}

		hotelBookingProvider = models.IHotelBookingProvider(hb.NewHotelBookingProvider(hotelProviderSettings, m.Log))

	} else if providerId == jac.JacProviderId {

		hotelsPerBatch, err1 := strconv.Atoi(os.Getenv("JAC_HOTELS_PER_BATCH"))
		numberOfThreads, err2 := strconv.Atoi(os.Getenv("JAC_NUMBER_OF_CONCURRENT_REQUESTS"))
		smartTimeout, err3 := strconv.Atoi(os.Getenv("JAC_SMARTTIMEOUT"))

		if err1 != nil || err2 != nil || err3 != nil {
			m.Log.LogEvent(roomresutils.EventTypeError,
				"CreateBookingProvider",
				fmt.Sprintf("wrong %[1]s %[2]s %[3]s", "JAC_HOTELS_PER_BATCH", "JAC_NUMBER_OF_CONCURRENT_REQUESTS", "JAC_SMARTTIMEOUT"),
			)
			return nil
		}

		hotelProviderSettings := &models.HotelProviderSettings{
			ProviderId:                              providerId,
			SiteId:                                  os.Getenv("JAC_SITEID"),
			ApiKey:                                  os.Getenv("JAC_APIKEY"),
			SearchEndPoint:                          os.Getenv("JAC_SEARCH_ENDPOINT"),
			PreBookEndPoint:                         os.Getenv("JAC_PREBOOK_ENDPOINT"),
			BookingConfirmationEndPoint:             os.Getenv("JAC_BOOK_ENDPOINT"),
			BookingCancellationEndPoint:             os.Getenv("JAC_BOOKING_CANCELLATION_ENDPOINT"),
			BookingCancellationConfirmationEndPoint: os.Getenv("JAC_BOOKING_CANCELLATION_CONFIRMATION_ENDPOINT"),
			PropertyDetailsEndpoint:                 os.Getenv("JAC_PROPERTYDETAILS_ENDPOINT"),
			SecretKey:                               profile.GetVariableValueOrEmpty(repository.JacPasswordEnum), //os.Getenv("JAC_EMAIL"),
			UserName:                                profile.GetVariableValueOrEmpty(repository.JacUserNameEnum), //os.Getenv("JAC_SECRETKEY"),

			ProfileCurrency: profile.GetVariableValueOrEmpty(repository.ProfileCurrencyEnum),
			ProfileCountry:  profile.GetVariableValueOrEmpty(repository.ProfileCountryEnum),

			HotelsPerBatch:  hotelsPerBatch,
			NumberOfThreads: numberOfThreads,
			SmartTimeout:    smartTimeout,
			//CommissionProvider: commissionprovider.NewFlexibleCommissionProvider(profile.Id, providerId, affiliateProfileId, agencyId, m.RepositoryFactory),
			CommissionProvider:                  commissionProvider,
			RepositoryFactory:                   m.RepositoryFactory,
			ProviderActivityLogTaskQueueManager: m.ProviderActivityLogTaskQueueManager,
		}

		hotelBookingProvider = models.IHotelBookingProvider(jac.NewHotelBookingProvider(hotelProviderSettings, m.Log))

	} else if providerId == ctrip.CtripProviderId {

		hotelsPerBatch, err1 := strconv.Atoi(os.Getenv("CTRIP_HOTELS_PER_BATCH"))
		numberOfThreads, err2 := strconv.Atoi(os.Getenv("CTRIP_NUMBER_OF_CONCURRENT_REQUESTS"))
		smartTimeout, err3 := strconv.Atoi(os.Getenv("CTRIP_SMARTTIMEOUT"))

		if err1 != nil || err2 != nil || err3 != nil {
			m.Log.LogEvent(roomresutils.EventTypeError,
				"CreateBookingProvider",
				fmt.Sprintf("wrong %[1]s %[2]s %[3]s", "CTRIP_HOTELS_PER_BATCH", "CTRIP_NUMBER_OF_CONCURRENT_REQUESTS", "CTRIP_SMARTTIMEOUT"),
			)
			return nil
		}

		hotelProviderSettings := &models.HotelProviderSettings{
			ProviderId:         providerId,
			UserName:           os.Getenv("CTRIP_ALLIANCEID"),
			SiteId:             os.Getenv("CTRIP_SITEID"),
			ApiKey:             os.Getenv("CTRIP_APIKEY"),
			AuthEndPoint:       os.Getenv("CTRIP_AUTH_ENDPOINT"),
			AuthRefreshEndPont: os.Getenv("CTRIP_AUTH_REFRESH_ENDPOINT"),
			ServiceEndPoint:    os.Getenv("CTRIP_SERVICE_ENDPOINT"),
			Metadata:           os.Getenv("CTRIP_METHODS"),

			ProfileCurrency: profile.GetVariableValueOrEmpty(repository.ProfileCurrencyEnum),
			ProfileCountry:  profile.GetVariableValueOrEmpty(repository.ProfileCountryEnum),

			HotelsPerBatch:  hotelsPerBatch,
			NumberOfThreads: numberOfThreads,
			SmartTimeout:    smartTimeout,
			//CommissionProvider: commissionprovider.NewFlexibleCommissionProvider(profile.Id, providerId, affiliateProfileId, agencyId, m.RepositoryFactory),
			CommissionProvider:                  commissionProvider,
			RepositoryFactory:                   m.RepositoryFactory,
			ProviderActivityLogTaskQueueManager: m.ProviderActivityLogTaskQueueManager,
		}

		hotelBookingProvider = models.IHotelBookingProvider(ctrip.NewHotelBookingProvider(hotelProviderSettings, m.Log))

	} else if providerId == dotw.DotwProviderId {

		hotelsPerBatch, err1 := strconv.Atoi(os.Getenv("DOTW_HOTELS_PER_BATCH"))
		numberOfThreads, err2 := strconv.Atoi(os.Getenv("DOTW_NUMBER_OF_CONCURRENT_REQUESTS"))
		smartTimeout, err3 := strconv.Atoi(os.Getenv("DOTW_SMARTTIMEOUT"))

		if err1 != nil || err2 != nil || err3 != nil {
			m.Log.LogEvent(roomresutils.EventTypeError,
				"CreateBookingProvider",
				fmt.Sprintf("wrong %[1]s %[2]s %[3]s", "DOTW_HOTELS_PER_BATCH", "DOTW_NUMBER_OF_CONCURRENT_REQUESTS", "DOTW_SMARTTIMEOUT"),
			)
			return nil
		}

		hotelProviderSettings := &models.HotelProviderSettings{
			ProviderId: providerId,
			Metadata:   profile.GetVariableValueOrEmpty(repository.DotwSettingsEnum), //os.Getenv("DOTW_SETTINGS"),

			ProfileCurrency: profile.GetVariableValueOrEmpty(repository.ProfileCurrencyEnum),
			ProfileCountry:  profile.GetVariableValueOrEmpty(repository.ProfileCountryEnum),

			HotelsPerBatch:  hotelsPerBatch,
			NumberOfThreads: numberOfThreads,
			SmartTimeout:    smartTimeout,
			//CommissionProvider: commissionprovider.NewFlexibleCommissionProvider(profile.Id, providerId, affiliateProfileId, agencyId, m.RepositoryFactory),
			CommissionProvider:                  commissionProvider,
			RepositoryFactory:                   m.RepositoryFactory,
			ProviderActivityLogTaskQueueManager: m.ProviderActivityLogTaskQueueManager,
		}

		hotelBookingProvider = models.IHotelBookingProvider(dotw.NewHotelBookingProvider(hotelProviderSettings, m.Log))

	} else if providerId == dotw.DotwPromoProviderId {

		hotelsPerBatch, err1 := strconv.Atoi(os.Getenv("DOTW_HOTELS_PER_BATCH"))
		numberOfThreads, err2 := strconv.Atoi(os.Getenv("DOTW_NUMBER_OF_CONCURRENT_REQUESTS"))
		smartTimeout, err3 := strconv.Atoi(os.Getenv("DOTW_SMARTTIMEOUT"))

		if err1 != nil || err2 != nil || err3 != nil {
			m.Log.LogEvent(roomresutils.EventTypeError,
				"CreateBookingProvider",
				fmt.Sprintf("wrong %[1]s %[2]s %[3]s", "DOTW_HOTELS_PER_BATCH", "DOTW_NUMBER_OF_CONCURRENT_REQUESTS", "DOTW_SMARTTIMEOUT"),
			)
			return nil
		}

		hotelProviderSettings := &models.HotelProviderSettings{
			ProviderId: providerId,
			Metadata:   profile.GetVariableValueOrEmpty(repository.DotwPromoSettingsEnum), //os.Getenv("DOTW_SETTINGS"),

			ProfileCurrency: profile.GetVariableValueOrEmpty(repository.ProfileCurrencyEnum),
			ProfileCountry:  profile.GetVariableValueOrEmpty(repository.ProfileCountryEnum),

			HotelsPerBatch:  hotelsPerBatch,
			NumberOfThreads: numberOfThreads,
			SmartTimeout:    smartTimeout,
			//CommissionProvider: commissionprovider.NewFlexibleCommissionProvider(profile.Id, providerId, affiliateProfileId, agencyId, m.RepositoryFactory),
			CommissionProvider:                  commissionProvider,
			RepositoryFactory:                   m.RepositoryFactory,
			ProviderActivityLogTaskQueueManager: m.ProviderActivityLogTaskQueueManager,
		}

		hotelBookingProvider = models.IHotelBookingProvider(dotw.NewHotelBookingProvider(hotelProviderSettings, m.Log))

	} else if providerId == ta.TaProviderId {

		hotelsPerBatch, err1 := strconv.Atoi(os.Getenv("TA_HOTELS_PER_BATCH"))
		numberOfThreads, err2 := strconv.Atoi(os.Getenv("TA_NUMBER_OF_CONCURRENT_REQUESTS"))
		smartTimeout, err3 := strconv.Atoi(os.Getenv("TA_SMARTTIMEOUT"))

		if err1 != nil || err2 != nil || err3 != nil {
			m.Log.LogEvent(roomresutils.EventTypeError,
				"CreateBookingProvider",
				fmt.Sprintf("wrong %[1]s %[2]s %[3]s", "TA_HOTELS_PER_BATCH", "TA_NUMBER_OF_CONCURRENT_REQUESTS", "TA_SMARTTIMEOUT"),
			)
			return nil
		}

		smartTimeout = 5000

		hotelProviderSettings := &models.HotelProviderSettings{
			ProviderId: providerId,
			Metadata:   profile.GetVariableValueOrEmpty(repository.TASettingsEnum), //os.Getenv("DOTW_SETTINGS"),

			ProfileCurrency: profile.GetVariableValueOrEmpty(repository.ProfileCurrencyEnum),
			ProfileCountry:  profile.GetVariableValueOrEmpty(repository.ProfileCountryEnum),

			HotelsPerBatch:  hotelsPerBatch,
			NumberOfThreads: numberOfThreads,
			SmartTimeout:    smartTimeout,
			//CommissionProvider: commissionprovider.NewFlexibleCommissionProvider(profile.Id, providerId, affiliateProfileId, agencyId, m.RepositoryFactory),
			CommissionProvider:                  commissionProvider,
			RepositoryFactory:                   m.RepositoryFactory,
			ProviderActivityLogTaskQueueManager: m.ProviderActivityLogTaskQueueManager,
		}

		hotelBookingProvider = models.IHotelBookingProvider(ta.NewHotelBookingProvider(hotelProviderSettings, m.Log))

	} else if providerId == webbed.WebbedProviderId {

		hotelProviderSettings := &models.HotelProviderSettings{
			ProviderId: providerId,
			Metadata:   profile.GetVariableValueOrEmpty(repository.WebbedSettingsEnum),

			//CommissionProvider: commissionprovider.NewFlexibleCommissionProvider(profile.Id, providerId, affiliateProfileId, agencyId, m.RepositoryFactory),
			CommissionProvider:                  commissionProvider,
			RepositoryFactory:                   m.RepositoryFactory,
			ProviderActivityLogTaskQueueManager: m.ProviderActivityLogTaskQueueManager,
		}

		hotelBookingProvider = models.IHotelBookingProvider(webbed.NewHotelBookingProvider(hotelProviderSettings, m.Log))

	} else if providerId == restel.RestelProviderId {

		hotelProviderSettings := &models.HotelProviderSettings{
			ProviderId: providerId,
			Metadata:   profile.GetVariableValueOrEmpty(repository.RestelSettingsEnum),

			//CommissionProvider: commissionprovider.NewFlexibleCommissionProvider(profile.Id, providerId, affiliateProfileId, agencyId, m.RepositoryFactory),
			CommissionProvider:                  commissionProvider,
			RepositoryFactory:                   m.RepositoryFactory,
			ProviderActivityLogTaskQueueManager: m.ProviderActivityLogTaskQueueManager,
		}

		hotelBookingProvider = models.IHotelBookingProvider(restel.NewHotelBookingProvider(hotelProviderSettings, m.Log))

	} else if providerId == hoteldo.HotelDoProviderId {

		hotelProviderSettings := &models.HotelProviderSettings{
			ProviderId: providerId,
			Metadata:   profile.GetVariableValueOrEmpty(repository.HotelDoSettingsEnum),

			//CommissionProvider: commissionprovider.NewFlexibleCommissionProvider(profile.Id, providerId, affiliateProfileId, agencyId, m.RepositoryFactory),
			CommissionProvider:                  commissionProvider,
			RepositoryFactory:                   m.RepositoryFactory,
			ProviderActivityLogTaskQueueManager: m.ProviderActivityLogTaskQueueManager,
		}

		hotelBookingProvider = models.IHotelBookingProvider(hoteldo.NewHotelBookingProvider(hotelProviderSettings, m.Log))

	} else if providerId == derby.DerbyProviderId {

		hotelProviderSettings := &models.HotelProviderSettings{
			ProviderId: providerId,
			Metadata:   profile.GetVariableValueOrEmpty(repository.DerbySettingsEnum),

			//CommissionProvider: commissionprovider.NewFlexibleCommissionProvider(profile.Id, providerId, affiliateProfileId, agencyId, m.RepositoryFactory),
			CommissionProvider:                  commissionProvider,
			RepositoryFactory:                   m.RepositoryFactory,
			ProviderActivityLogTaskQueueManager: m.ProviderActivityLogTaskQueueManager,
		}

		hotelBookingProvider = models.IHotelBookingProvider(derby.NewHotelBookingProvider(hotelProviderSettings, m.Log))
	} else if providerId == booking.BookingProviderId {

		hotelProviderSettings := &models.HotelProviderSettings{
			ProviderId: providerId,
			Metadata:   profile.GetVariableValueOrEmpty(repository.BookingcomSettingsEnum),

			//CommissionProvider: commissionprovider.NewFlexibleCommissionProvider(profile.Id, providerId, affiliateProfileId, agencyId, m.RepositoryFactory),
			CommissionProvider:                  commissionProvider,
			RepositoryFactory:                   m.RepositoryFactory,
			ProviderActivityLogTaskQueueManager: m.ProviderActivityLogTaskQueueManager,
		}

		hotelBookingProvider = models.IHotelBookingProvider(booking.NewHotelBookingProvider(hotelProviderSettings, m.Log))
	} else if providerId == rapid.RapidOtaProviderId {

		hotelProviderSettings := &models.HotelProviderSettings{
			ProviderId: providerId,
			Metadata:   profile.GetVariableValueOrEmpty(repository.EanrSettingsEnum),
			//CommissionProvider: commissionprovider.NewFlexibleCommissionProvider(profile.Id, providerId, affiliateProfileId, agencyId, m.RepositoryFactory),
			CommissionProvider:                  commissionProvider,
			RepositoryFactory:                   m.RepositoryFactory,
			ProviderActivityLogTaskQueueManager: m.ProviderActivityLogTaskQueueManager,
		}
		hotelBookingProvider = models.IHotelBookingProvider(rapid.NewHotelBookingProvider(hotelProviderSettings, m.Log, cryptAction, m.HotelProviderContentAction))
	} else if providerId == rapid.RapidPkgProviderId {

		hotelProviderSettings := &models.HotelProviderSettings{
			ProviderId: providerId,
			Metadata:   profile.GetVariableValueOrEmpty(repository.RapidSettingsEnum),
			//CommissionProvider: commissionprovider.NewFlexibleCommissionProvider(profile.Id, providerId, affiliateProfileId, agencyId, m.RepositoryFactory),
			CommissionProvider:                  commissionProvider,
			RepositoryFactory:                   m.RepositoryFactory,
			ProviderActivityLogTaskQueueManager: m.ProviderActivityLogTaskQueueManager,
		}
		hotelBookingProvider = models.IHotelBookingProvider(rapid.NewHotelBookingProvider(hotelProviderSettings, m.Log, cryptAction, m.HotelProviderContentAction))
	} else if providerId == getaroom.GetARoomProviderId {

		hotelProviderSettings := &models.HotelProviderSettings{
			ProviderId: providerId,
			Metadata:   profile.GetVariableValueOrEmpty(repository.GetARoomSettingsEnum),
			//CommissionProvider: commissionprovider.NewFlexibleCommissionProvider(profile.Id, providerId, affiliateProfileId, agencyId, m.RepositoryFactory),
			CommissionProvider:                  commissionProvider,
			RepositoryFactory:                   m.RepositoryFactory,
			ProviderActivityLogTaskQueueManager: m.ProviderActivityLogTaskQueueManager,
		}
		hotelBookingProvider = models.IHotelBookingProvider(getaroom.NewHotelBookingProvider(hotelProviderSettings, m.Log))

	} else if providerId == directsupplier.DirectSupplierProviderId {

		hotelProviderSettings := &models.HotelProviderSettings{
			ProviderId:                          providerId,
			Metadata:                            profile.GetVariableValueOrEmpty(repository.DirectSupplierSettingsEnum),
			CommissionProvider:                  commissionprovider.NewFlexibleCommissionProvider(profile.Id, providerId, affiliateProfileId, agencyId, m.RepositoryFactory),
			RepositoryFactory:                   m.RepositoryFactory,
			ProviderActivityLogTaskQueueManager: m.ProviderActivityLogTaskQueueManager,
		}
		hotelBookingProvider = models.IHotelBookingProvider(directsupplier.NewHotelBookingProvider(hotelProviderSettings, m.Log))

	} else if providerId == constants.DSPromo {

		hotelProviderSettings := &models.HotelProviderSettings{
			ProviderId:                          providerId,
			Metadata:                            profile.GetVariableValueOrEmpty(repository.DirectSupplierPromoSettingsEnum),
			CommissionProvider:                  commissionprovider.NewFlexibleCommissionProvider(profile.Id, providerId, affiliateProfileId, agencyId, m.RepositoryFactory),
			RepositoryFactory:                   m.RepositoryFactory,
			ProviderActivityLogTaskQueueManager: m.ProviderActivityLogTaskQueueManager,
		}
		hotelBookingProvider = models.IHotelBookingProvider(directsupplier.NewHotelBookingProvider(hotelProviderSettings, m.Log))

	} else if providerId == rapid.HotelCollectProviderId {

		hotelProviderSettings := &models.HotelProviderSettings{
			ProviderId:                          providerId,
			Metadata:                            profile.GetVariableValueOrEmpty(repository.HotelCollectSettingsEnum),
			CommissionProvider:                  commissionProvider,
			RepositoryFactory:                   m.RepositoryFactory,
			ProviderActivityLogTaskQueueManager: m.ProviderActivityLogTaskQueueManager,
		}
		hotelBookingProvider = models.IHotelBookingProvider(rapid.NewHotelBookingProvider(hotelProviderSettings, m.Log, cryptAction, m.HotelProviderContentAction))
	} else if providerId == dida.DidaProviderId {

		hotelProviderSettings := &models.HotelProviderSettings{
			ProviderId: providerId,
			Metadata:   profile.GetVariableValueOrEmpty(repository.DidaSettingsEnum),
			//CommissionProvider: commissionprovider.NewFlexibleCommissionProvider(profile.Id, providerId, affiliateProfileId, agencyId, m.RepositoryFactory),
			CommissionProvider:                  commissionProvider,
			RepositoryFactory:                   m.RepositoryFactory,
			ProviderActivityLogTaskQueueManager: m.ProviderActivityLogTaskQueueManager,
		}

		hotelBookingProvider = models.IHotelBookingProvider(dida.NewHotelBookingProvider(hotelProviderSettings, m.Log, m.HotelProviderContentAction))

	}

	return hotelBookingProvider
}

func (m *HotelBookingEngine) DecodeSearchRequest(hotelSearchRequest *models.HotelSearchRequest) (*models.HotelSearchRequest, map[string]*repository.ExternalHashTable) {

	usedHashes := map[string]*repository.ExternalHashTable{}

	if models.ApplyRoomRefHash(hotelSearchRequest.ProviderId) {

		externalHashTableRepository := m.RepositoryFactory.CreateExternalHashTableRepository()

		restoredSpecificRoomRefs := []string{}
		for _, specificRoomRef := range hotelSearchRequest.SpecificRoomRefs {

			hashId, err := strconv.ParseInt(specificRoomRef, 10, 64)

			if err != nil {
				panic(err.Error())
			}

			externalHash := externalHashTableRepository.Get(hashId)
			usedHashes[externalHash.HashValue] = externalHash
			restoredSpecificRoomRefs = append(restoredSpecificRoomRefs, externalHash.HashValue)
		}

		hotelSearchRequest.SpecificRoomRefs = restoredSpecificRoomRefs

	}

	return hotelSearchRequest, usedHashes
}

func (m *HotelBookingEngine) EncodeHotelSearchResponse(usedHashes map[string]*repository.ExternalHashTable,
	hotelSearchResponse *models.HotelSearchResponse) *models.HotelSearchResponse {

	externalHashTableRepository := m.RepositoryFactory.CreateExternalHashTableRepository()

	hashCache := map[string]*repository.ExternalHashTable{}

	for _, hotel := range hotelSearchResponse.Hotels {

		for _, roomType := range hotel.RoomTypes {

			var externalHash *repository.ExternalHashTable
			var ok bool

			if externalHash, ok = hashCache[roomType.Ref]; !ok {

				if usedHash, ok1 := usedHashes[roomType.Ref]; ok1 {

					externalHash = usedHash

				} else {

					externalHash = &repository.ExternalHashTable{HashValue: roomType.Ref, CreatedDate: time.Now()}
					externalHashTableRepository.Save(externalHash)
				}

				hashCache[roomType.Ref] = externalHash
			}

			roomType.Ref = fmt.Sprintf("%d", externalHash.HashId)
			roomType.ShortRef = roomType.Ref
		}
	}

	return hotelSearchResponse
}

func (m *HotelBookingEngine) SearchRequest(hotelSearchRequest *models.HotelSearchRequest) *models.HotelSearchResponse {

	_, usedHashes := m.DecodeSearchRequest(hotelSearchRequest)

	provider := m.CreateBookingProvider(hotelSearchRequest.ProviderId, hotelSearchRequest.AgencyId, hotelSearchRequest.UserId, hotelSearchRequest.StrategyGroupId)
	//fmt.Println("Search Request", hotelSearchRequest.ProviderId, hotelSearchRequest.AgencyId, provider)

	if provider == nil {
		return &models.HotelSearchResponse{}
	}

	hotelSearchResponse := provider.SearchRequest(hotelSearchRequest)

	if hotelSearchResponse == nil {
		return &models.HotelSearchResponse{}
	}

	los := hotelSearchRequest.GetLos()
	numOfRooms := len(hotelSearchRequest.RequestedRooms)
	models.PopulateHotelTotals(hotelSearchResponse.Hotels, numOfRooms, los)

	if models.ApplyRoomRefHash(hotelSearchRequest.ProviderId) && hotelSearchRequest.Details {
		m.EncodeHotelSearchResponse(usedHashes, hotelSearchResponse)
	}

	return hotelSearchResponse
}

func (m *HotelBookingEngine) DecodeHotelBookingRequest(hotelBookingRequest *models.BookingRequest) *models.BookingRequest {

	if models.ApplyRoomRefHash(hotelBookingRequest.ProviderId) {

		externalHashTableRepository := m.RepositoryFactory.CreateExternalHashTableRepository()

		for _, bookRoom := range hotelBookingRequest.Hotel.Rooms {

			hashId, err := strconv.ParseInt(bookRoom.Ref, 10, 64)

			if err != nil {
				panic(err.Error())
			}

			externalHash := externalHashTableRepository.Get(hashId)

			bookRoom.Ref = externalHash.HashValue
		}

	}

	return hotelBookingRequest
}

func (m *HotelBookingEngine) MakeBooking(hotelBookingRequest *models.BookingRequest) *models.BookingResponse {

	m.DecodeHotelBookingRequest(hotelBookingRequest)

	if strings.Contains(hotelBookingRequest.IdAddress, ":") {
		hotelBookingRequest.IdAddress = strings.Split(hotelBookingRequest.IdAddress, ":")[0]
	}

	provider := m.CreateBookingProvider(hotelBookingRequest.ProviderId, hotelBookingRequest.AgencyId, hotelBookingRequest.UserId, hotelBookingRequest.StrategyGroupId)
	hotelBookingResponse := provider.MakeBooking(hotelBookingRequest)
	return hotelBookingResponse
}

func (m *HotelBookingEngine) CancelBooking(bookingCancelRequest *models.BookingCancelRequest) *models.BookingCancelResponse {

	if bookingCancelRequest.ProviderId == 1 {
		bookingCancelRequest.ProviderId = 18
	}

	if bookingCancelRequest.ProviderId == 5 {
		bookingCancelRequest.ProviderId = 19
	}

	provider := m.CreateBookingProvider(bookingCancelRequest.ProviderId, bookingCancelRequest.AgencyId, bookingCancelRequest.UserId, 0)

	bookingCancelResponse := provider.CancelBooking(bookingCancelRequest)

	return bookingCancelResponse
}

func (m *HotelBookingEngine) CancelBookingConfirm(bookingCancelConfirmationRequest *models.BookingCancelConfirmationRequest) *models.BookingCancelConfirmationResponse {

	provider := m.CreateBookingProvider(bookingCancelConfirmationRequest.ProviderId, bookingCancelConfirmationRequest.AgencyId, bookingCancelConfirmationRequest.UserId, 0)

	bookingCancelConfirmationResponse := provider.CancelBookingConfirm(bookingCancelConfirmationRequest)

	return bookingCancelConfirmationResponse
}

func (m *HotelBookingEngine) SendSpecialRequest(specialRequestRequest *models.BookingSpecialRequestRequest) *models.BookingSpecialRequestResponse {

	provider := m.CreateBookingProvider(specialRequestRequest.ProviderId, specialRequestRequest.AgencyId, specialRequestRequest.UserId, 0)

	specialRequestResponse := provider.SendSpecialRequest(specialRequestRequest)

	return specialRequestResponse
}

func (m *HotelBookingEngine) DecodeGetRoomCxlRequest(roomCxlRequest *models.RoomCxlRequest) *models.RoomCxlRequest {

	if models.ApplyRoomRefHash(roomCxlRequest.ProviderId) {

		externalHashTableRepository := m.RepositoryFactory.CreateExternalHashTableRepository()

		hashId, err := strconv.ParseInt(roomCxlRequest.RoomRef, 10, 64)

		if err != nil {
			panic(err.Error())
		}

		externalHash := externalHashTableRepository.Get(hashId)

		roomCxlRequest.RoomRef = externalHash.HashValue

	}

	return roomCxlRequest
}

func (m *HotelBookingEngine) GetRoomCxl(roomCxlRequest *models.RoomCxlRequest) *models.RoomCxlResponse {

	m.DecodeGetRoomCxlRequest(roomCxlRequest)

	provider := m.CreateBookingProvider(roomCxlRequest.ProviderId, roomCxlRequest.AgencyId, roomCxlRequest.UserId, 0)

	roomCxlResponse := provider.GetRoomCxl(roomCxlRequest)

	return roomCxlResponse
}

func (m *HotelBookingEngine) GetBookingInfo(request *models.BookingInfoRequest) *models.BookingInfoResponse {

	provider := m.CreateBookingProvider(request.ProviderId, request.AgencyId, request.UserId, 0)

	response := provider.GetBookingInfo(request)

	return response
}

func (m *HotelBookingEngine) FindBookingInfo(request *models.FindBookingInfoRequest) *models.BookingInfoResponse {

	provider := m.CreateBookingProvider(request.ProviderId, request.AgencyId, request.UserId, 0)

	response := provider.FindBookingInfo(request)

	return response
}

func (m *HotelBookingEngine) ListBookingReport(request *models.BookingReportRequest) *models.BookingReportResponse {

	provider := m.CreateBookingProvider(request.ProviderId, request.AgencyId, request.UserId, 0)

	response := provider.ListBookingReport(request)

	return response
}
