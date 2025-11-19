package utils

import "strings"

var (
	EUCountryCodes = []string{"AT", "BE", "BG", "HR", "CY", "CZ", "DK", "EE", "FI", "FR", "DE", "GR", "HU", "IE", "IT", "LV", "LT", "LU", "MT", "NL", "PL", "PT", "RO", "SK", "SI", "ES", "SE", "GB"}
	UAECountryCode = "AE"
)

func IsEU(countryCode string) bool {

	countryCodeU := strings.ToUpper(countryCode)

	for _, v := range EUCountryCodes {

		if v == countryCodeU {
			return true
		}
	}

	return false
}

func IsUAE(countryCode string) bool {

	if strings.ToLower(countryCode) == UAECountryCode {
		return true
	}

	return false
}

