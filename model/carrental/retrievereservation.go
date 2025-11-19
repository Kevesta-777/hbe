package carrental

import (
	"encoding/xml"
)

type CarRentalRetrieveReservationRequest struct {
	XMLName        xml.Name `xml:"VehRetResRQ"`
	Xmlns          string   `xml:"xmlns,attr,omitempty"`
	EchoToken      string   `xml:"EchoToken,attr,omitempty"`
	Version        string   `xml:"Version,attr,omitempty"`
	ReqRespVersion string   `xml:"ReqRespVersion,attr,omitempty"`

	POS             *POS
	VehRetResRQCore *VehRetResRQCore
}

type VehRetResRQCore struct {
	XMLName    xml.Name    `xml:"VehRetResRQCore"`
	UniqueID   *UniqueID   `xml:"UniqueID`
	PersonName *PersonName `xml:"PersonName"`
}

type CarRentalRetrieveReservationResponse struct {
	XMLName    xml.Name     `xml:"Envelope"`
	SoapHeader *SoapHeader  `xml:"Header"`
	SoapBody   *VehRetResRS `xml:"Body>VehRetResRS"`
}

type VehRetResRS struct {
	XMLName        xml.Name `xml:"VehRetResRS"`
	Xmlns          string   `xml:"xmlns,attr"`
	EchoToken      string   `xml:"EchoToken,attr"`
	Version        string   `xml:"Version,attr"`
	ReqRespVersion string   `xml:"ReqRespVersion,attr"`
	TimeStamp      string   `xml:"TimeStamp,attr"`

	VehRetResRSCore *VehRetResRSCore
	VehRetResRSInfo *VehRetResRSInfo
}

type VehRetResRSCore struct {
	XMLName        xml.Name        `xml:"VehRetResRSCore"`
	VehReservation *VehReservation `xml:"VehReservation`
}

type VehRetResRSInfo struct {
	XMLName        xml.Name        `xml:"VehRetResRSInfo"`
	TPA_Extensions *TPA_Extensions `xml:"TPA_Extensions`
}
