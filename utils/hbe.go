package utils

import "roomres/constants"

func IsFuzzyBookingRef(providerId int) bool {
	return providerId == constants.DOTW || providerId == constants.DOTWPromo
}
