package utils

import (
	"fmt"
)

type ProxyClient struct {
	BaseUrl string
	Log     ILog
}

func NewProxyClient(baseUrl string, log ILog) *ProxyClient {

	return &ProxyClient{

		BaseUrl: baseUrl,
		Log:     log,
	}
}

func (m *ProxyClient) Post(headers map[string]string, urlExtension string, body []byte) (response []byte, err error) {

	logScope := m.Log.StartLogScope(LogScopeRef{})

	httpClient := NewIntegrationHttp(
		m.BaseUrl+func() string {
			if urlExtension != "" {
				return fmt.Sprintf("/%s", urlExtension)
			}
			return ""
		}(),
		headers)

	/*if logScope.AllowLogging(EventTypeInfo3) {

		logScope.LogEvent(EventTypeInfo3,
			"Proxy Request - request data", fmt.Sprintf("%s %s", m.BaseUrl+" "+urlExtension, body))
	}*/

	responseData, errResponse := httpClient.Send(body)

	/*if logScope.AllowLogging(EventTypeInfo3) {

		logScope.LogEvent(EventTypeInfo3, "Proxy Request - response data", fmt.Sprintf("%s", responseData))
	}*/

	if errResponse != nil {
		logScope.LogEvent(EventTypeError, "Proxy Request - request", fmt.Sprintf("%s %s", m.BaseUrl+" "+urlExtension, body))
		logScope.LogEvent(EventTypeError, "Proxy Request - request", errResponse.Error())
	}

	err = errResponse
	response = responseData

	return
}
