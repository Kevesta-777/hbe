package models

import "roomres/repository"

type CarRentalProviderSettings struct {
	ProviderId int
	ApiKey     string
	SecretKey  string

	ProfileCurrency string
	ProfileCountry  string

	ContentApiEndPoint  string
	ActivityApiEndPoint string

	Metadata string

	TransfersPerBatch int
	NumberOfThreads   int
	SmartTimeout      int

	CreditCardInfo     *CreditCardInfo
	CommissionProvider ICommissionProvider
	RepositoryFactory  *repository.RepositoryFactory
}
