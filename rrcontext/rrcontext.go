package rrcontext

import (
	"net/http"
	"roomres/repository"
	"roomres/utils"
	"strings"
	"time"

	"github.com/patrickmn/go-cache"
)

type Context struct {
	LocalCache             *cache.Cache
	RemoteCacheClient      utils.ICacheProvider
	User                   *repository.User
	Agency                 *repository.Agency
	Profile                *repository.Profile
	Profiles               map[int]*repository.Profile
	LoyaltyTierLevels      []*repository.LoyaltyTierLevel
	ProviderCountryGsts    []*repository.ProviderCountryGst
	ProviderInventoryRules []*repository.ProviderInventoryRule

	Request *http.Request

	RepositoryFactory        *repository.RepositoryFactory
	RepositoryFactoryLog     *repository.RepositoryFactory
	PriceLogTaskQueueManager *utils.TaskManager
	Log                      utils.ILog
}

func (m *Context) GetVariableValueOrEmpty(profileCurrency string, variableEnum int) string {

	return m.GetVariableValueOrDefault(profileCurrency, variableEnum, "")
}

func (m *Context) GetVariableValueOrDefault(profileCurrency string, variableEnum int, defaultValue string) string {

	for _, profile := range m.Profiles {

		if strings.ToUpper(profile.CurrencyCode) == strings.ToUpper(profileCurrency) {

			return profile.GetVariableValueOrDefault(variableEnum, defaultValue)
		}
	}

	return defaultValue
}

func (m *Context) CheckBookingTresholdBookDateString(bookDate string) bool {

	if len(bookDate) < len(utils.LayoutYYYYMMDD) {
		return false
	}

	checkIn, err := time.Parse(utils.LayoutYYYYMMDD, bookDate[:len(utils.LayoutYYYYMMDD)])

	if err != nil {
		return false
	}

	return m.CheckBookingTreshold(checkIn)
}

func (m *Context) CheckBookingTreshold(bookDate time.Time) bool {

	return CheckBookingTreshold(m.Agency, m.User, bookDate)
}

func CheckBookingTreshold(agency *repository.Agency, user *repository.User, bookDate time.Time) bool {

	if agency != nil && user != nil {

		currentTime := utils.GetLocalProfileTime(agency.ProfileId, time.Now().UTC())
		tresholdHours := float64(0)

		if user.BookTreshhold.Valid {
			tresholdHours = float64(user.BookTreshhold.Int64)
		}

		if agency.BookTreshhold.Valid {
			tresholdHours = float64(agency.BookTreshhold.Int64)
		}

		if tresholdHours > 0.0 {
			return bookDate.Sub(currentTime).Hours() >= tresholdHours
		}
	}

	return true
}
