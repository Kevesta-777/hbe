package carrental

import (
	"encoding/xml"
	"time"
)

type CarRentalReservationRequest struct {
	XMLName xml.Name `xml:"VehResRQ"`
	Version string   `xml:"Version,attr,omitempty"`
	Xmlns   string   `xml:"xmlns,attr,omitempty"`

	POS          *POS
	VehResRQCore *VehResRQCore
}

type VehResRQCore struct {
	XMLName           xml.Name            `xml:"VehResRQCore"`
	UniqueID          *UniqueID           `xml:"UniqueID"`
	Customer          *Customer           `xml:"Customer"`
	VehPref           *VehPref            `xml:"VehPref"`
	SpecialEquipPrefs []*SpecialEquipPref `xml:"SpecialEquipPrefs>SpecialEquipPref"`
}

type CarRentalReservationResponse struct {
	XMLName    xml.Name    `xml:"Envelope"`
	SoapHeader *SoapHeader `xml:"Header"`
	SoapBody   *VehResRS   `xml:"Body>VehResRS"`
}

type VehResRS struct {
	XMLName   xml.Name  `xml:"VehResRS"`
	Version   string    `xml:"Version,attr"`
	TimeStamp time.Time `xml:"TimeStamp,attr"`

	VehResRSInfo *VehResRSInfo
	VehResRSCore *VehResRSCore
}

type VehResRSCore struct {
	XMLName           xml.Name        `xml:"VehResRSCore"`
	ReservationStatus string          `xml:"ReservationStatus,attr"`
	VehReservation    *VehReservation `xml:"VehReservation"`
}

type VehResRSInfo struct {
	XMLName        xml.Name        `xml:"VehResRSInfo"`
	TPA_Extensions *TPA_Extensions `xml:"TPA_Extensions"`
}

type UniqueID struct {
	XMLName    xml.Name `xml:"UniqueID"`
	ID         string   `xml:"ID,attr,omitempty"`
	Type       string   `xml:"Type,attr,omitempty"`
	ID_Context string   `xml:"ID_Context,attr,omitempty"`
}

type Customer struct {
	XMLName    xml.Name    `xml:"Customer"`
	Primary    *Primary    `xml:"Primary"`
	Additional *Additional `xml:"Additional,omitempty"`
}

type Primary struct {
	XMLName            xml.Name            `xml:"Primary"`
	Gender             string              `xml:"Gender,attr,omitempty"`
	BirthDate          string              `xml:"BirthDate,attr,omitempty"`
	Language           string              `xml:"Language,attr,omitempty"`
	PersonName         *PersonName         `xml:"PersonName"`
	Telephone          *Telephone          `xml:"Telephone"`
	Email              string              `xml:"Email"`
	Address            *Address            `xml:"Address"`
	CitizenCountryName *CitizenCountryName `xml:"CitizenCountryName"`
	PaymentForm        *PaymentForm        `xml:"PaymentForm"`
}

type Additional struct {
	XMLName    xml.Name    `xml:"Additional"`
	BirthDate  string      `xml:"BirthDate,attr,omitempty"`
	PersonName *PersonName `xml:"PersonName"`
}

type PaymentForm struct {
	XMLName xml.Name `xml:"PaymentForm"`
	Voucher *Voucher `xml:"Voucher"`
}

type Voucher struct {
	XMLName            xml.Name `xml:"Voucher"`
	SupplierIdentifier string   `xml:"SupplierIdentifier,attr"`
	Identifier         string   `xml:"Identifier,attr"`
	ValueType          string   `xml:"ValueType,attr"`
}

type PersonName struct {
	XMLName   xml.Name `xml:"PersonName"`
	GivenName string   `xml:"GivenName,omitempty"`
	Surname   string   `xml:"Surname,omitempty"`
}

type Telephone struct {
	XMLName       xml.Name `xml:"Telephone"`
	PhoneTechType string   `xml:"PhoneTechType,attr"`
	PhoneNumber   string   `xml:"PhoneNumber,attr"`
}

type Address struct {
	XMLName     xml.Name   `xml:"Address"`
	StreetNmbr  string     `xml:"StreetNmbr"`
	CityName    string     `xml:"CityName"`
	PostalCode  string     `xml:"PostalCode"`
	AddressLine string     `xml:"AddressLine"`
	StateProv   *StateProv `xml:"StateProv"`
	CountryName string     `xml:"CountryName"`
	// CountryNameCode string `xml:"CountryName>Code,attr"`
}

type StateProv struct {
	StateCode string `xml:"StateCode,attr"`
}

type CitizenCountryName struct {
	XMLName xml.Name `xml:"CitizenCountryName"`
	Code    string   `xml:"Code,attr"`
}

type VehPref struct {
	XMLName  xml.Name  `xml:"VehPref"`
	Code     string    `xml:"Code,attr,omitempty"`
	VehClass *VehClass `xml:"VehClass,omitempty"`
}

type VehReservation struct {
	XMLName           xml.Name        `xml:"VehReservation"`
	ReservationStatus string          `xml:"ReservationStatus,attr,omitempty"`
	Customer          *Customer       `xml:"Customer"`
	VehSegmentCore    *VehSegmentCore `xml:"VehSegmentCore"`
	VehSegmentInfo    *VehSegmentInfo `xml:"VehSegmentInfo"`
}
type VehSegmentCore struct {
	ConfIDs       []*ConfID      `xml:"ConfID"`
	Vendor        *Vendor        `xml:"Vendor"`
	VehRentalCore *VehRentalCore `xml:"VehRentalCore"`
	Vehicle       *Vehicle       `xml:"Vehicle"`
	RentalRate    *RentalRate    `xml:"RentalRate"`
	Fees          *Fees          `xml:"Fees"`
	TotalCharge   *TotalCharge   `xml:"TotalCharge"`
}
type VehSegmentInfo struct {
	PaymentRules    *PaymentRules    `xml:"PaymentRules"`
	PricedCoverages *PricedCoverages `xml:"PricedCoverages"`
}
type ConfID struct {
	XMLName    xml.Name `xml:"ConfID"`
	Type       string   `xml:"Type,attr"`
	ID_Context string   `xml:"ID_Context,attr"`
	ID         string   `xml:"ID,attr"`
}
type SpecialEquipPref struct {
	XMLName   xml.Name `xml:"SpecialEquipPref"`
	EquipType int      `xml:"EquipType,attr"`
	Quantity  int      `xml:"Quantity,attr"`
}
