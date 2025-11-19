package action

import (
	"net/http"
	"roomres/rrcontext"
	"strings"
)

type CountryResolutionResponse struct {
	CountryCode string `json:"countryCode"`
	Resolved    bool   `json:"resolved"`
}

type IpResolutionAction struct {
	Context *rrcontext.Context
}

func NewIpResolutionAction(context *rrcontext.Context) *IpResolutionAction {
	return &IpResolutionAction{
		Context: context,
	}
}

func (m *IpResolutionAction) ResolveCountryByCloudFrontHeader(headers http.Header) *CountryResolutionResponse {

	// testing
	//return &CountryResolutionResponse{CountryCode: "US", Resolved: true}
	//return &CountryResolutionResponse{CountryCode: "IN", Resolved: true}
	//return &CountryResolutionResponse{CountryCode: "AU", Resolved: true}

	if countryCode, ok := headers["Cloudfront-Viewer-Country"]; ok && len(countryCode) > 0 {

		cC := strings.ToUpper(countryCode[0])

		if cC == "AU" || cC == "US" /*|| cC == "IN"*/ {
			return &CountryResolutionResponse{CountryCode: cC, Resolved: true}
		} else {
			return &CountryResolutionResponse{CountryCode: "AU", Resolved: true}
		}
	} else {

		return &CountryResolutionResponse{CountryCode: "", Resolved: false}
	}
}
