package geo

import (
	repository "roomres/repository"
	roomresutils "roomres/utils"
)

type ResolutionRequest struct {
	IpAddress string `json:"ipAddress"`
}

type ResolutionResponse struct {
	Resolved    bool   `json:"resolved"`
	CountryCode string `json:"countryCode"`
}

type GeoResolutionApi struct {
	LogScope roomresutils.ILog

	RepositoryFactory *repository.RepositoryFactory
}

func NewGeoResolutionApi(
	logScope roomresutils.ILog,
	repositoryFactory *repository.RepositoryFactory) *GeoResolutionApi {
	return &GeoResolutionApi{RepositoryFactory: repositoryFactory, LogScope: logScope}
}

func (m *GeoResolutionApi) Resolve(request *ResolutionRequest) *ResolutionResponse {

	response := &ResolutionResponse{Resolved: false}

	if request.IpAddress == "1.0.0.1" {
		response.Resolved = true
		response.CountryCode = "US"
	} else {
		response.Resolved = false
		response.CountryCode = "AU"
	}

	return response
}
