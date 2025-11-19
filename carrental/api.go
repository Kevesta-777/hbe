package carrental

import (
	"compress/gzip"
	"encoding/xml"
	"fmt"
	"roomres/model/carrental"
	"roomres/repository"
	roomresutils "roomres/utils"
	"strings"

	"golang.org/x/net/html/charset"
)

const (
	CarRentalProviderId int = 22
)

func (m *CarRentalClient) Search(searchRequest *carrental.CarRentalSearchRequest, driverCountry string) *carrental.CarRentalSearchResponse {
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BaseEndPoint, m.CreateHttpHeaders(m.Settings.SearchAction))

	searchRequest.POS = &carrental.POS{
		Sources: []*carrental.Source{
			{
				ISOCountry:  m.Settings.LangCountry,
				ISOCurrency: m.Settings.Currency,
				RequestorID: &carrental.RequestorID{
					Type:       m.Settings.UserName,
					ID_Context: m.Settings.Password,
				},
			},
			{
				ISOCountry:  driverCountry,
				ISOCurrency: m.Settings.Currency,
			},
		},
	}
	searchRequest.Xmlns = "http://www.opentravel.org/OTA/2003/05"
	fullRequestData := &carrental.CarRentalRequest{
		SoapBody: &carrental.SoapBody{
			BodyData: searchRequest,
		},
		SoapEnv:    "http://schemas.xmlsoap.org/soap/envelope/",
		SoapNs:     "http://www.opentravel.org/OTA/2003/05",
		SoapHeader: &carrental.SoapHeader{},
	}

	xmlStr, _ := xml.Marshal(fullRequestData)

	logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" Search - request data", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, xmlStr))

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          []byte(xmlStr),
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Search - requested data", fmt.Sprintf("%s", xmlStr))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Search - response error", httpResponse.Err.Error())

		return nil
	}

	// logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" Search - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))

	var fullResponse *carrental.CarRentalSearchResponse
	var errResponse error

	if httpResponse.Response.Header.Get("Content-Encoding") == "gzip" {
		gzReader, _ := gzip.NewReader(strings.NewReader(string(httpResponse.ResponseBody)))
		decoder := xml.NewDecoder(gzReader)
		decoder.CharsetReader = charset.NewReaderLabel
		errResponse = decoder.Decode(&fullResponse)
	} else {
		errResponse = xml.Unmarshal(httpResponse.ResponseBody, &fullResponse)
	}

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Search - deserialization", errResponse.Error())
		return nil
	}

	return fullResponse
}

func (m *CarRentalClient) GetRateRule(detailRequest *carrental.CarRentalRateRuleRequest) *carrental.CarRentalRateRuleResponse {
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BaseEndPoint, m.CreateHttpHeaders(m.Settings.RateAction))

	detailRequest.POS = &carrental.POS{
		Sources: []*carrental.Source{
			{
				ISOCountry:  m.Settings.LangCountry,
				ISOCurrency: m.Settings.Currency,
				RequestorID: &carrental.RequestorID{
					Type:       m.Settings.UserName,
					ID_Context: m.Settings.Password,
				},
			},
			{
				ISOCountry:  m.Settings.SourceCountry,
				ISOCurrency: m.Settings.Currency,
			},
		},
	}
	detailRequest.Xmlns = "http://www.opentravel.org/OTA/2003/05"
	fullRequestData := &carrental.CarRentalRequest{
		SoapBody: &carrental.SoapBody{
			BodyData: detailRequest,
		},
		SoapEnv:    "http://schemas.xmlsoap.org/soap/envelope/",
		SoapNs:     "http://www.opentravel.org/OTA/2003/05",
		SoapHeader: &carrental.SoapHeader{},
	}

	xmlStr, _ := xml.Marshal(fullRequestData)

	logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetRateRule - request data", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, xmlStr))
	// m.ProviderlogRepository.CreateLogRecord(CarRentalProviderId, repository.ProviderLogType_PriceCheckRequest, detailRequest.Reference.ID_Context, string(xmlStr))

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          []byte(xmlStr),
		},
	)

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetRateRule - requested data", fmt.Sprintf("%s", xmlStr))

		return nil
	}

	var fullResponse *carrental.CarRentalRateRuleResponse
	var errResponse error
	var plainResponse []byte

	if httpResponse.Response.Header.Get("Content-Encoding") == "gzip" {
		gzReader, _ := gzip.NewReader(strings.NewReader(string(httpResponse.ResponseBody)))
		result := make([]byte, 100000)
		count, _ := gzReader.Read(result)
		plainResponse = result[0:count]
	} else {
		plainResponse = httpResponse.ResponseBody
	}

	errResponse = xml.Unmarshal(plainResponse, &fullResponse)
	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetRateRule - deserialization", fmt.Sprintf("%s", xmlStr))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetRateRule - deserialization", string(plainResponse))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetRateRule - deserialization", errResponse.Error())
		return nil
	}

	return fullResponse
}

func (m *CarRentalClient) Reservation(confirmRequest *carrental.CarRentalReservationRequest, bookingId int) *carrental.CarRentalReservationResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BaseEndPoint, m.CreateHttpHeaders(m.Settings.ReservationAction))

	confirmRequest.POS = &carrental.POS{
		Sources: []*carrental.Source{
			{
				ISOCountry:  m.Settings.LangCountry,
				ISOCurrency: m.Settings.Currency,
				RequestorID: &carrental.RequestorID{
					Type:       m.Settings.UserName,
					ID_Context: m.Settings.Password,
				},
			},
		},
	}
	confirmRequest.Xmlns = "http://www.opentravel.org/OTA/2003/05"
	fullRequestData := &carrental.CarRentalRequest{
		SoapBody: &carrental.SoapBody{
			BodyData: confirmRequest,
		},
		SoapEnv:    "http://schemas.xmlsoap.org/soap/envelope/",
		SoapNs:     "http://www.opentravel.org/OTA/2003/05",
		SoapHeader: &carrental.SoapHeader{},
	}

	xmlStr, _ := xml.Marshal(fullRequestData)

	logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" Reservation - request data", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, xmlStr))
	m.ProviderlogRepository.CreateLogRecord(CarRentalProviderId, repository.ProviderLogType_BookingMakeRequest, fmt.Sprintf("%d", bookingId), string(xmlStr))

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          []byte(xmlStr),
		},
	)

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Reservation - requested data", string(xmlStr))
		return nil
	}

	var fullResponse *carrental.CarRentalReservationResponse
	var errResponse error
	var plainResponse []byte

	if httpResponse.Response.Header.Get("Content-Encoding") == "gzip" {
		gzReader, _ := gzip.NewReader(strings.NewReader(string(httpResponse.ResponseBody)))
		result := make([]byte, 100000)
		count, _ := gzReader.Read(result)
		plainResponse = result[0:count]
	} else {
		plainResponse = httpResponse.ResponseBody
	}

	m.ProviderlogRepository.CreateLogRecord(CarRentalProviderId, repository.ProviderLogType_BookingMakeResponse, fmt.Sprintf("%d", bookingId), string(plainResponse))
	errResponse = xml.Unmarshal(plainResponse, &fullResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Reservation - deserialization", string(xmlStr))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Reservation - deserialization", string(plainResponse))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Reservation - deserialization", errResponse.Error())
		return nil
	}

	return fullResponse
}

func (m *CarRentalClient) RetrieveReservation(retrieveRequest *carrental.CarRentalRetrieveReservationRequest) *carrental.CarRentalRetrieveReservationResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BaseEndPoint, m.CreateHttpHeaders(m.Settings.RetrieveReservationAction))

	retrieveRequest.POS = &carrental.POS{
		Sources: []*carrental.Source{
			{
				ISOCountry:  m.Settings.LangCountry,
				ISOCurrency: m.Settings.Currency,
				RequestorID: &carrental.RequestorID{
					Type:       m.Settings.UserName,
					ID_Context: m.Settings.Password,
				},
			},
			{
				ISOCountry: m.Settings.SourceCountry,
			},
		},
	}
	fullRequestData := &carrental.CarRentalRequest{
		SoapBody: &carrental.SoapBody{
			BodyData: retrieveRequest,
		},
		SoapEnv:    "http://schemas.xmlsoap.org/soap/envelope/",
		SoapNs:     "http://www.opentravel.org/OTA/2003/05",
		SoapHeader: &carrental.SoapHeader{},
	}

	xmlStr, _ := xml.Marshal(fullRequestData)

	logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" RetrieveReservation - request data", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, xmlStr))

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          []byte(xmlStr),
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" RetrieveReservation - requested data", fmt.Sprintf("%s", xmlStr))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" RetrieveReservation - response error", httpResponse.Err.Error())

		return nil
	}

	var fullResponse *carrental.CarRentalRetrieveReservationResponse
	var errResponse error
	var plainResponse []byte = httpResponse.ResponseBody
	if httpResponse.Response.Header.Get("Content-Encoding") == "gzip" {
		gzReader, _ := gzip.NewReader(strings.NewReader(string(httpResponse.ResponseBody)))
		decoder := xml.NewDecoder(gzReader)
		decoder.CharsetReader = charset.NewReaderLabel
		errResponse = decoder.Decode(&fullResponse)
	} else {
		errResponse = xml.Unmarshal(plainResponse, &fullResponse)
	}

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" RetrieveReservation - deserialization", fmt.Sprintf("%s", xmlStr))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" RetrieveReservation - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" RetrieveReservation - deserialization", errResponse.Error())
		return nil
	}
	// gzReader, _ := gzip.NewReader(strings.NewReader(string(httpResponse.ResponseBody)))
	// decoder := xml.NewDecoder(gzReader)
	// decoder.CharsetReader = charset.NewReaderLabel
	// errResponse := decoder.Decode(&fullResponse)

	// if errResponse != nil {
	// 	logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" RetrieveReservation - deserialization", fmt.Sprintf("%s", xmlStr))
	// 	logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" RetrieveReservation - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
	// 	logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" RetrieveReservation - deserialization", errResponse.Error())
	// 	return nil
	// }

	return fullResponse
}

func (m *CarRentalClient) Cancel(cancelRequest *carrental.CarRentalCancelReservationRequest, bookingId int) *carrental.CarRentalCancelReservationResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BaseEndPoint, m.CreateHttpHeaders(m.Settings.CancelAction))

	cancelRequest.POS = &carrental.POS{
		Sources: []*carrental.Source{
			{
				ISOCountry:  m.Settings.LangCountry,
				ISOCurrency: m.Settings.Currency,
				RequestorID: &carrental.RequestorID{
					Type:       m.Settings.UserName,
					ID_Context: m.Settings.Password,
				},
			},
			{
				ISOCountry: m.Settings.SourceCountry,
			},
		},
	}
	cancelRequest.Xmlns = "http://www.opentravel.org/OTA/2003/05"

	fullRequestData := &carrental.CarRentalRequest{
		SoapBody: &carrental.SoapBody{
			BodyData: cancelRequest,
		},
		SoapEnv:    "http://schemas.xmlsoap.org/soap/envelope/",
		SoapNs:     "http://www.opentravel.org/OTA/2003/05",
		SoapHeader: &carrental.SoapHeader{},
	}

	xmlStr, _ := xml.Marshal(fullRequestData)

	logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" Cancel - request data", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, xmlStr))
	m.ProviderlogRepository.CreateLogRecord(CarRentalProviderId, repository.ProviderLogType_BookingCancelRequest, fmt.Sprintf("%d", bookingId), string(xmlStr))

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          []byte(xmlStr),
		},
	)

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Cancel - requested data", fmt.Sprintf("%s", xmlStr))

		return nil
	}

	var fullResponse *carrental.CarRentalCancelReservationResponse
	var errResponse error
	var plainResponse []byte

	if httpResponse.Response.Header.Get("Content-Encoding") == "gzip" {
		gzReader, _ := gzip.NewReader(strings.NewReader(string(httpResponse.ResponseBody)))
		result := make([]byte, 100000)
		count, _ := gzReader.Read(result)
		plainResponse = result[0:count]
	} else {
		plainResponse = httpResponse.ResponseBody
	}

	m.ProviderlogRepository.CreateLogRecord(CarRentalProviderId, repository.ProviderLogType_BookingCancelResponse, fmt.Sprintf("%d", bookingId), string(plainResponse))
	errResponse = xml.Unmarshal(plainResponse, &fullResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Cancel - deserialization", fmt.Sprintf("%s", xmlStr))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Cancel - deserialization", string(plainResponse))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Cancel - deserialization", errResponse.Error())
		return nil
	}

	return fullResponse
}
