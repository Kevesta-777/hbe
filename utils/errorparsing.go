package utils

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
)

type JsonErrorMsg struct {
	ErrorCode    string `json:"errorCode,omitempty"`
	ErrorMessage string `json:"errorMessage,omitempty"`
}

type XmlErrorMsg struct {
	XMLName       xml.Name `xml:"BookingResponseV3"`
	ErrorMessages []string `xml:"ErrorMessages>ErrorMessage"`
}

func ParsingJsonErrorMsg(rawMsg string) *JsonErrorMsg {

	jsonErrorMsg := &JsonErrorMsg{}

	json.Unmarshal([]byte(rawMsg), &jsonErrorMsg)

	return jsonErrorMsg
}

func ParsingXmlErrorMsg(rawMsg string) *XmlErrorMsg {

	xmlErrorMsg := &XmlErrorMsg{}

	errResponse := xml.Unmarshal([]byte(rawMsg), &xmlErrorMsg)

	if errResponse != nil {
		fmt.Println("xml errResponse", errResponse)
	}

	return xmlErrorMsg
}
