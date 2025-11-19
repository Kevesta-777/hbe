package carrental

import (
	"encoding/xml"
)

type CarRentalRateRuleRequest struct {
	XMLName        xml.Name `xml:"VehRateRuleRQ"`
	Xmlns          string   `xml:"xmlns,attr,omitempty"`
	EchoToken      string   `xml:"EchoToken,attr,omitempty"`
	Version        string   `xml:"Version,attr,omitempty"`
	ReqRespVersion string   `xml:"ReqRespVersion,attr,omitempty"`

	POS       *POS
	Reference *Reference
}

type Reference struct {
	XMLName    xml.Name `xml:"Reference"`
	ID_Context string   `xml:"ID_Context,attr"`
	Type       string   `xml:"Type,attr"`
}

type CarRentalRateRuleResponse struct {
	XMLName    xml.Name       `xml:"Envelope"`
	SoapHeader *SoapHeader    `xml:"Header"`
	SoapBody   *VehRateRuleRS `xml:"Body>VehRateRuleRS"`
}

type VehRateRuleRS struct {
	XMLName        xml.Name `xml:"VehRateRuleRS"`
	EchoToken      string   `xml:"EchoToken,attr,omitempty"`
	Version        string   `xml:"Version,attr,omitempty"`
	ReqRespVersion string   `xml:"ReqRespVersion,attr,omitempty"`
	Target         string   `xml:"Target,attr,omitempty"`

	VehRentalCore   *VehRentalCore     `xml:"VehRentalCore"`
	Vehicle         *Vehicle           `xml:"Vehicle"`
	RentalRate      *RentalRate        `xml:"RentalRate"`
	TotalCharge     *TotalCharge       `xml:"TotalCharge"`
	RateRules       *RateRules         `xml:"RateRules"`
	Fees            *Fees              `xml:"Fees"`
	PricedCoverages []*PricedCoverage  `xml:"PricedCoverages>PricedCoverage"`
	PricedEquips    []*PricedEquip     `xml:"PricedEquips>PricedEquip"`
	LocationDetails []*LocationDetails `xml:"LocationDetails"`
	VendorMessages  *VendorMessages    `xml:"VendorMessages"`
	TPA_Extensions  *TPA_Extensions    `xml:"TPA_Extensions"`
}

type RateRules struct {
	XMLName      xml.Name      `xml:"RateRules"`
	PaymentRules *PaymentRules `xml:"PaymentRules"`
}

type LocationDetails struct {
	XMLName              xml.Name        `xml:"LocationDetails"`
	AtAirport            bool            `xml:"AtAirport,attr"`
	Code                 string          `xml:"Code,attr"`
	Name                 string          `xml:"Name,attr"`
	CodeContext          string          `xml:"CodeContext,attr"`
	ExtendedLocationCode string          `xml:"ExtendedLocationCode,attr"`
	Address              *Address        `xml:"Address"`
	Telephone            []*Telephone    `xml:"Telephone"`
	AdditionalInfo       *AdditionalInfo `xml:"AdditionalInfo"`
}

type VendorMessages struct {
	XMLName       xml.Name         `xml:"VendorMessages"`
	VendorMessage []*VendorMessage `xml:"VendorMessage"`
}

type VendorMessage struct {
	XMLName    xml.Name    `xml:"VendorMessage"`
	Title      string      `xml:"Title,attr"`
	InfoType   int         `xml:"InfoType,attr"`
	SubSection *SubSection `xml:"SubSection"`
}
type SubSection struct {
	XMLName   xml.Name   `xml:"SubSection"`
	Paragraph *Paragraph `xml:"Paragraph"`
}

type Paragraph struct {
	Language string `xml:"Language,attr"`
	Text     string `xml:"Text"`
}

type AdditionalInfo struct {
	XMLName xml.Name `xml:"AdditionalInfo"`
	// ParkLocation       string              `xml:"ParkLocation>Location,attr"`
	OperationSchedules *OperationSchedules `xml:"OperationSchedules"`
	TPA_Extensions     *TPA_Extensions     `xml:"TPA_Extensions"`
}

type OperationSchedules struct {
	XMLName           xml.Name             `xml:"OperationSchedules"`
	OperationSchedule []*OperationSchedule `xml:"OperationSchedule"`
}

type OperationSchedule struct {
	XMLName       xml.Name         `xml:"OperationSchedule"`
	OperationTime []*OperationTime `xml:"OperationTimes>OperationTime"`
}
type OperationTime struct {
	XMLName xml.Name `xml:"OperationTime"`
	Start   string   `xml:"Start,attr"`
	End     string   `xml:"End,attr"`
	Mon     bool     `xml:"Mon,attr"`
	Tue     bool     `xml:"Tue,attr"`
	Weds    bool     `xml:"Weds,attr"`
	Thur    bool     `xml:"Thur,attr"`
	Fri     bool     `xml:"Fri,attr"`
	Sat     bool     `xml:"Sat,attr"`
	Sun     bool     `xml:"Sun,attr"`
}

type PricedEquip struct {
	Equipment *Equipment `xml:"Equipment"`
	Charge    *Charge    `xml:"Charge"`
}

type Equipment struct {
	EquipType   int    `xml:"EquipType,attr"`
	Description string `xml:"Description"`
}
