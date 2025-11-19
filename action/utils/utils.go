package utils

import (
	"roomres/hbemodels/models"
	"roomres/repository"
)

func GetProviderIdForMapping(providerId int) int {

	if providerId == 5 {
		return 1
	}

	if providerId == 19 || providerId == 23 {
		return 18
	}

	if providerId == 25 {
		return 9
	}

	return providerId
}

func GetPaymentReference(agency *repository.Agency, providerId int, paymentReference string) string {

	if IsCreditPayment(agency, providerId) {
		return repository.CreditPaymentReference
	}

	return paymentReference
}

func IsCreditPayment(agency *repository.Agency, providerId int) bool {

	return agency.SettingsDSNOPayment() && providerId == models.DirectSupplier
}
