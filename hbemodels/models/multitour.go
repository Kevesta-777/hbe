package models

import "roomres/repository"

type BokunProviderSettings struct {
	ProviderId      int
	AccessKey       string
	SecretKey       string
	ApiEndPoint     string
	Language        string
	Currency        string
	NumberOfThreads int
	SmartTimeout    int

	CommissionProvider ICommissionProvider
	RepositoryFactory  *repository.RepositoryFactory
}
