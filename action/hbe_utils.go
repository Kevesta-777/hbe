package action

import (
	"net/http"
	"roomres/hbemodels/models"
	"roomres/model"
	"strings"
)

const (
	ProviderIdRestel int = 11
)

func PopulateBaseRequestHeadersInfo(baseRequest *model.BaseRequest, headers http.Header) {

	if baseRequest.IpAddress == "" {
		if ipAddresses, ok := headers["X-Forwarded-For"]; ok && len(ipAddresses) > 0 {

			iPs := strings.Split(ipAddresses[0], ",")

			if len(iPs) > 0 {
				baseRequest.IpAddress = strings.TrimSpace(iPs[0])
			}
		}
	}

	if baseRequest.UserAgent == "" {
		if userAgents, ok := headers["User-Agent"]; ok && len(userAgents) > 0 {
			baseRequest.UserAgent = userAgents[0]
		}
	}
}

func PopulateBaseHbeRequest(baseRequest *model.BaseRequest, baseHbeRequest *models.BaseRequest) {

	baseHbeRequest.IpAddress = baseRequest.IpAddress
	baseHbeRequest.UserAgent = baseRequest.UserAgent
	baseHbeRequest.SessionId = baseRequest.SessionId
}

func AdjustHotelIdToMatchContent(providerId int, mappingSupplierId string) string {

	if providerId == ProviderIdRestel {

		items := strings.Split(mappingSupplierId, "|")

		if len(items) > 0 {
			return items[0]
		}
	}

	return mappingSupplierId
}