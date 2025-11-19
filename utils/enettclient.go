package utils

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
)

type EnettSettings struct {
	RoomResEcn      string `json:"ENETT_ROOMRES_ECN"`
	DebitUrl        string `json:"debitUrl"`
	EnettKey        string `json:"ENETT_KEY"`
	EnettIntegrator string `json:"ENETT_INTEGRATOR"`
	EnettVersion    string `json:"ENETT_VERSION"`
	EnettSource     string `json:"ENETT_SOURCE"`
}

type EnettClient struct {
	Log ILog

	EnettSettings *EnettSettings
}

func NewEnettClient(enettSettingsJson string, log ILog) *EnettClient {

	var enettSettings EnettSettings

	err := json.Unmarshal([]byte(enettSettingsJson), &enettSettings)

	if err != nil {
		panic(err)
	}

	return &EnettClient{EnettSettings: &enettSettings, Log: log}
}

type EnettDebitRequest struct {
	TransId       string
	PrimaryRef    string
	SecondaryRef  string
	PassengerName string
	DepartureDate string
	Notes         string
	Amount        float32
	Currency      string
	PaymentDate   string
	AgentId       string
	Payer         string
}

func (m *EnettDebitRequest) GenerateParams(basicParams [][]string) string {

	params := [][]string{}

	params = append(params, basicParams...)

	params = append(params,

		[][]string{
			[]string{"transID", m.TransId},
			[]string{"primaryRef", m.PrimaryRef},
			[]string{"secondaryRef", m.SecondaryRef},
			[]string{"passengerName", m.PassengerName},
			[]string{"departureDate", m.DepartureDate},
			[]string{"notes", m.Notes},
			[]string{"amount", fmt.Sprintf("%.2f", m.Amount)},
			[]string{"currency", m.Currency},
			[]string{"paymentDate", m.PaymentDate},
			[]string{"agentID", m.AgentId},
			[]string{"payer", m.Payer},
		}...,
	)

	return GenerateUrlParams(params)
}

type EnettDebitResponse struct {
	XMLName xml.Name `xml:"ResponseMessage"`

	Successful            bool   `xml:"successful"`
	TransactionId         string `xml:"transactionID"`
	AuthorisationDateTime string `xml:"authorisationDateTime"`

	ErrorCode    string `xml:"errorCode"`
	ErrorMessage string `xml:"errorMessage"`
}

func (m *EnettClient) GenerateCommonParams() [][]string {

	params := [][]string{
		[]string{"ECN", m.EnettSettings.RoomResEcn},
		[]string{"integrator", m.EnettSettings.EnettIntegrator},
		[]string{"version", m.EnettSettings.EnettVersion},
		[]string{"source", m.EnettSettings.EnettSource},
		[]string{"integratorKey", m.EnettSettings.EnettKey},
	}

	return params
}

func (m *EnettClient) ProcessDebitRequest(debitRequest *EnettDebitRequest) *EnettDebitResponse {

	httpClient := NewIntegrationHttp(m.EnettSettings.DebitUrl, map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	})

	urlParams := debitRequest.GenerateParams(m.GenerateCommonParams())

	m.Log.LogEvent(EventTypeInfo1, "eNettClient", fmt.Sprintf("Debit Request: %s %s", m.EnettSettings.DebitUrl, urlParams))

	responseData, errResponse := httpClient.Send([]byte(urlParams))

	if errResponse != nil {

		m.Log.LogEvent(EventTypeError, "eNettClient", fmt.Sprintf("Debit Response Error: %s %s %s", m.EnettSettings.DebitUrl, urlParams, errResponse.Error()))

		return nil
	}

	m.Log.LogEvent(EventTypeInfo1, "eNettClient", fmt.Sprintf("Debit Response: %s", string(responseData)))

	var enettDebitResponse *EnettDebitResponse

	errResponse = xml.Unmarshal(responseData, &enettDebitResponse)

	if errResponse != nil {
		m.Log.LogEvent(EventTypeError, "eNettClient", fmt.Sprintf("Debit Response deserialization error: %s", errResponse.Error()))
	}

	return enettDebitResponse
}

func (m *EnettClient) ProcessDebitRequestDoNothing(debitRequest *EnettDebitRequest) *EnettDebitResponse {

	enettDebitResponse := &EnettDebitResponse{
		Successful:            true,
		TransactionId:         "Bank Transfer", //debitRequest.TransId,
		AuthorisationDateTime: "",
		ErrorCode:             "",
		ErrorMessage:          "",
	}

	return enettDebitResponse
}
