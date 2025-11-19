package utils

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

type PdfRequest struct {
	Html string `json:"html"`
}

type PdfResponse struct {
	Pdf []byte `json:"pdf"`
	//PdfData []byte `json:"-"`
}

type PdfClient struct {
	Log ILog
}

func NewPdfClient(log ILog) *PdfClient {
	return &PdfClient{Log: log}
}

func (m *PdfClient) HtmlToPdf(request *PdfRequest) (*PdfResponse, error) {

	pdfServerUrl := os.Getenv("PDF_SERVER") + "/htmltopdf" 
	httpClient := NewIntegrationHttp(pdfServerUrl, map[string]string{
		"Content-Type": "application/json",
	})

	requestData, err := json.Marshal(request)

	if err != nil {
		log.Fatal(err)
	}

	responseData, errResponse := httpClient.Send(requestData)

	//m.Log.LogEvent(EventTypeError, "response ", fmt.Sprintf("qqqqq: %s", string(responseData)))

	if errResponse != nil {

		m.Log.LogEvent(EventTypeError, "Html to pdf error", fmt.Sprintf("error response: %s", errResponse.Error()))

		return nil, errResponse
	}

	var pdfResponse PdfResponse

	errResponse = json.Unmarshal(responseData, &pdfResponse)

	if errResponse != nil {
		m.Log.LogEvent(EventTypeError, "Html to pdf deserialisation error", fmt.Sprintf("error response: %s", errResponse.Error()))
	}

	/*
		data, errDecode := base64.StdEncoding.DecodeString(pdfResponse.Pdf)

		if errDecode != nil {
			m.Log.LogEvent(EventTypeError, "Html to pdf decode 64 error", fmt.Sprintf("error response: %s", errDecode.Error()))
		}

		pdfResponse.PdfData = data
	*/

	return &pdfResponse, nil
}
