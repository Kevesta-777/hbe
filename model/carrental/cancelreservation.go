package carrental

import (
	"encoding/xml"
)

type CarRentalCancelReservationRequest struct {
	XMLName        xml.Name `xml:"VehCancelResRQ"`
	Xmlns          string   `xml:"xmlns,attr,omitempty"`
	EchoToken      string   `xml:"EchoToken,attr,omitempty"`
	Version        string   `xml:"Version,attr,omitempty"`
	ReqRespVersion string   `xml:"ReqRespVersion,attr,omitempty"`

	POS             *POS
	VehCancelRQCore *VehCancelRQCore
}

type VehCancelRQCore struct {
	XMLName    xml.Name    `xml:"VehCancelRQCore"`
	CancelType string      `xml:"CancelType,attr`
	UniqueID   *UniqueID   `xml:"UniqueID"`
	PersonName *PersonName `xml:"PersonName"`
}

type CarRentalCancelReservationResponse struct {
	XMLName    xml.Name        `xml:"Envelope"`
	SoapHeader *SoapHeader     `xml:"Header"`
	SoapBody   *VehCancelResRS `xml:"Body>VehCancelResRS"`
}

type VehCancelResRS struct {
	XMLName         xml.Name         `xml:"VehCancelResRS"`
	VehCancelRSCore *VehCancelRSCore `xml:"VehCancelRSCore"`
	VehCancelRSInfo *VehCancelRSInfo `xml:"VehCancelRSInfo,omitempty"`
	Errors          *Errors          `xml:"Errors,omitempty"`
}

type Errors struct {
	Error *Error `xml:"Error"`
}

type Error struct {
	Type string `xml:"Type,attr"`
	Code string `xml:"Code,attr"`
	Text string `xml:",chardata"`
}
type VehCancelRSCore struct {
	XMLName      xml.Name     `xml:"VehCancelRSCore"`
	CancelStatus string       `xml:"CancelStatus,attr"`
	CancelRules  *CancelRules `xml:"CancelRules,omitempty"`
	UniqueID     *UniqueID    `xml:"UniqueID"`
}
type VehCancelRSInfo struct {
	XMLName        xml.Name        `xml:"VehCancelRSInfo"`
	VehReservation *VehReservation `xml:"VehReservation"`
}
type CancelRules struct {
	XMLName    xml.Name    `xml:"CancelRules"`
	CancelRule *CancelRule `xml:"CancelRule"`
}
type CancelRule struct {
	XMLName xml.Name `xml:"CancelRule"`
	Amount  float32  `xml:"Amount,attr"`
}
