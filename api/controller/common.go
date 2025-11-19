package controller

import (
	"roomres/action/auth"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"

	"github.com/dgrijalva/jwt-go"
	"github.com/labstack/echo"
	"github.com/patrickmn/go-cache"
)

func GetRRContext(c echo.Context, authAction *auth.AuthAction) *rrcontext.Context {

	context := &rrcontext.Context{}

	context.LocalCache = c.Get("localCache").(*cache.Cache)
	context.RemoteCacheClient = c.Get("remoteCacheClient").(utils.ICacheProvider)

	context.Profiles = c.Get("profiles").(map[int]*repository.Profile)
	context.LoyaltyTierLevels = c.Get("loyaltyTierLevels").([]*repository.LoyaltyTierLevel)
	context.ProviderCountryGsts = c.Get("providerCountryGsts").([]*repository.ProviderCountryGst)
	context.ProviderInventoryRules = c.Get("providerInventoryRules").([]*repository.ProviderInventoryRule)

	//fmt.Printf("qqqq::  %v \n", context.Profiles)

	context.RepositoryFactory = c.Get("repositoryFactory").(*repository.RepositoryFactory)
	context.RepositoryFactoryLog = c.Get("repositoryFactoryLog").(*repository.RepositoryFactory)
	context.PriceLogTaskQueueManager = c.Get("priceLogTaskQueueManager").(*utils.TaskManager)

	if c.Get("user") != nil {

		token := c.Get("user").(*jwt.Token)
		claims := token.Claims.(jwt.MapClaims)

		userId := int(claims["sub"].(float64))

		if user, found := context.LocalCache.Get(utils.LocalCacheUserKey(userId)); found {
			context.User = user.(*repository.User)
		} else {
			context.User = authAction.GetUser(userId)
			context.LocalCache.Set(utils.LocalCacheUserKey(userId), context.User, utils.ContextCacheDuration)
		}

		if agency, found := context.LocalCache.Get(utils.LocalCacheAgencyKey(context.User.AgencyId)); found {
			context.Agency = agency.(*repository.Agency)
		} else {
			context.Agency = authAction.GetAgency(context.User.AgencyId)
			context.LocalCache.Set(utils.LocalCacheAgencyKey(context.User.AgencyId), context.Agency, utils.ContextCacheDuration)
		}

		context.Profile = context.Profiles[context.Agency.ProfileId]
	} else {
		// AU by default  - it is supposed to be used by PHP internal calls
		// profile information is not supposed to be used in this case by it is required or it is breaking initialization of some classes
		// as they read profile varibles to initialise
		context.Profile = context.Profiles[1]
	}

	//fmt.Printf("qqqq profile:: %d  %v \n", context.Agency.ProfileId, context.Profile)
	//fmt.Printf("qqqq agency:: %v \n", context.Agency)

	context.Log = utils.CreateRootLogScope()

	context.Request = c.Request()

	return context
}

func GetRRContextForced(c echo.Context, authAction *auth.AuthAction, userId int) *rrcontext.Context {

	context := &rrcontext.Context{}

	context.LocalCache = c.Get("localCache").(*cache.Cache)
	context.RemoteCacheClient = c.Get("remoteCacheClient").(utils.ICacheProvider)

	context.Profiles = c.Get("profiles").(map[int]*repository.Profile)
	context.LoyaltyTierLevels = c.Get("loyaltyTierLevels").([]*repository.LoyaltyTierLevel)
	context.ProviderCountryGsts = c.Get("providerCountryGsts").([]*repository.ProviderCountryGst)
	context.ProviderInventoryRules = c.Get("providerInventoryRules").([]*repository.ProviderInventoryRule)

	//fmt.Printf("qqqq::  %v \n", context.Profiles)

	context.RepositoryFactory = c.Get("repositoryFactory").(*repository.RepositoryFactory)
	context.RepositoryFactoryLog = c.Get("repositoryFactoryLog").(*repository.RepositoryFactory)
	context.PriceLogTaskQueueManager = c.Get("priceLogTaskQueueManager").(*utils.TaskManager)

	if user, found := context.LocalCache.Get(utils.LocalCacheUserKey(userId)); found {
		context.User = user.(*repository.User)
	} else {
		context.User = authAction.GetUser(userId)
		context.LocalCache.Set(utils.LocalCacheUserKey(userId), context.User, utils.ContextCacheDuration)
	}

	if agency, found := context.LocalCache.Get(utils.LocalCacheAgencyKey(context.User.AgencyId)); found {
		context.Agency = agency.(*repository.Agency)
	} else {
		context.Agency = authAction.GetAgency(context.User.AgencyId)
		context.LocalCache.Set(utils.LocalCacheAgencyKey(context.User.AgencyId), context.Agency, utils.ContextCacheDuration)
	}

	context.Profile = context.Profiles[context.Agency.ProfileId]

	//fmt.Printf("qqqq profile:: %d  %v \n", context.Agency.ProfileId, context.Profile)
	//fmt.Printf("qqqq agency:: %v \n", context.Agency)

	context.Log = utils.CreateRootLogScope()

	context.Request = c.Request()

	return context
}
