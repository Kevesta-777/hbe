package carrental

import (
	"encoding/xml"
)

const (
	CarRentalStandardLanguage string = "en-au"
)

type BaseCarRentalResponse struct {
}

type SoapHeader struct {
	XMLName      xml.Name
	Successfully string `xml:"informationHeader>Successfully"`
}

type SoapBody struct {
	BodyData interface{}
}

type Fault struct {
	FaultCode   string `xml:"faultcode"`
	FaultString string `xml:"faultstring"`
	Detail      string `xml:"detail"`
}

type CarRentalRequest struct {
	XMLName    xml.Name    `xml:"soapenv:Envelope"`
	SoapEnv    string      `xml:"xmlns:soapenv,attr"`
	SoapNs     string      `xml:"xmlns:ns,attr"`
	SoapHeader *SoapHeader `xml:"soapenv:Header,omitempty"`
	SoapBody   *SoapBody   `xml:"soapenv:Body"`
}

type CarRentalResponse struct {
	XMLName    xml.Name    `xml:"Envelope"`
	SoapHeader *SoapHeader `xml:"Header"`
	SoapBody   *SoapBody   `xml:"Body"`
}

type CarRentalSearchRequest struct {
	XMLName        xml.Name `xml:"VehAvailRateRQ"`
	Xmlns          string   `xml:"xmlns,attr"`
	EchoToken      string   `xml:"EchoToken,attr,omitempty"`
	Version        string   `xml:"Version,attr,omitempty"`
	ReqRespVersion string   `xml:"ReqRespVersion,attr,omitempty"`

	POS            *POS
	VehAvailRQCore *VehAvailRQCore
}

type CarRentalSearchResponse struct {
	XMLName    xml.Name        `xml:"Envelope"`
	SoapHeader *SoapHeader     `xml:"Header"`
	SoapBody   *VehAvailRateRS `xml:"Body>VehAvailRateRS"`
}

type VehAvailRateRS struct {
	XMLName        xml.Name `xml:"VehAvailRateRS"`
	Version        string   `xml:"Version,attr"`
	TimeStamp      string   `xml:"TimeStamp,attr"`
	ReqRespVersion string   `xml:"ReqRespVersion,attr"`

	VehAvailRSCore *VehAvailRSCore `xml:"VehAvailRSCore"`
}

type POS struct {
	XMLName xml.Name `xml:"POS"`
	Sources []*Source
}

type VehAvailRQCore struct {
	XMLName                xml.Name       `xml:"VehAvailRQCore"`
	RateQueryType          string         `xml:"RateQueryType,attr"`
	RateQueryParameterType int            `xml:"RateQueryParameterType"`
	VehRentalCore          *VehRentalCore `xml:"VehRentalCore"`
	DriverType             *DriverType    `xml:"DriverType,omitempty"`
	VehPrefs               *VehPrefs      `xml:"VehPrefs,omitempty"`
	VendorPrefs            *VendorPrefs   `xml:"VendorPrefs,omitempty"`
}

type VehPrefs struct {
	VehPref []*VehPref `xml:"VehPref,omitempty"`
}
type VendorPrefs struct {
	VendorPref []*VendorPref `xml:"VendorPref,omitempty"`
}
type VendorPref struct {
	Code string `xml:"Code,attr,omitempty"`
}

type VehAvailRSCore struct {
	XMLName         xml.Name         `xml:"VehAvailRSCore"`
	VehRentalCore   *VehRentalCore   `xml:"VehRentalCore"`
	VehVendorAvails *VehVendorAvails `xml:"VehVendorAvails"`
}

type VehRentalCore struct {
	XMLName        xml.Name        `xml:"VehRentalCore"`
	PickUpDateTime string          `xml:"PickUpDateTime,attr"`
	ReturnDateTime string          `xml:"ReturnDateTime,attr"`
	Quantity       int             `xml:"Quantity,attr,omitempty"`
	Code           string          `xml:"Code,attr,omitempty"`
	PickUpLocation *PickUpLocation `xml:"PickUpLocation"`
	ReturnLocation *ReturnLocation `xml:"ReturnLocation"`
}

type VehVendorAvails struct {
	XMLName        xml.Name          `xml:"VehVendorAvails"`
	VehVendorAvail []*VehVendorAvail `xml:"VehVendorAvail"`
}

type VehVendorAvail struct {
	XMLName   xml.Name    `xml:"VehVendorAvail"`
	VehAvails []*VehAvail `xml:"VehAvails>VehAvail"`
}

type VehAvail struct {
	XMLName        xml.Name        `xml:"VehAvail"`
	VehAvailCore   *VehAvailCore   `xml:"VehAvailCore"`
	VehAvailInfo   *VehAvailInfo   `xml:"VehAvailInfo"`
	AdvanceBooking *AdvanceBooking `xml:"AdvanceBooking"`
}

type VehAvailCore struct {
	XMLName         xml.Name         `xml:"VehAvailCore"`
	Status          string           `xml:"Status,attr"`
	Vehicle         *Vehicle         `xml:"Vehicle"`
	RentalRate      *RentalRate      `xml:"RentalRate"`
	TotalCharge     *TotalCharge     `xml:"TotalCharge"`
	Fees            *Fees            `xml:"Fees"`
	Reference       *Reference       `xml:"Reference"`
	Vendor          *Vendor          `xml:"Vendor"`
	VendorLocation  *VendorLocation  `xml:"VendorLocation"`
	DropOffLocation *DropOffLocation `xml:"DropOffLocation"`
}

type VehAvailInfo struct {
	XMLName         xml.Name          `xml:"VehAvailInfo"`
	PricedCoverages []*PricedCoverage `xml:"PricedCoverages>PricedCoverage"`
	PaymentRules    *PaymentRules     `xml:"PaymentRules"`
	TPA_Extensions  *TPA_Extensions   `xml:"TPA_Extensions"`
}

type PricedCoverages struct {
	XMLName        xml.Name          `xml:"PricedCoverages"`
	PricedCoverage []*PricedCoverage `xml:"PricedCoverage"`
}

type PaymentRules struct {
	PaymentRule []*PaymentRule `xml:"PaymentRule"`
}
type PaymentRule struct {
	PaymentType int    `xml:"PaymentType,attr"`
	Value       string `xml:",chardata"`
}

type TPA_Extensions struct {
	TermsConditions       *RefUrl                `xml:"TermsConditions"`
	ProductInformation    *RefUrl                `xml:"ProductInformation"`
	SupplierLogo          *RefUrl                `xml:"SupplierLogo"`
	RateInformation       *RateInformation       `xml:"RateInformation"`
	AccountingInformation *AccountingInformation `xml:"AccountingInformation"`
	CoverageDetails       *CoverageDetails       `xml:"CoverageDetails"`
	Position              *Position              `xml:"Position"`
	Vendor                *Vendor                `xml:"Vendor,omitempty"`
}

type RefUrl struct {
	Url  string `xml:"url,attr"`
	Temp string `xml:"temp,attr"`
}

type Position struct {
	Latitude  string `xml:"Latitude,attr"`
	Longitude string `xml:"Longitude,attr"`
}
type RateInformation struct {
	PriceType     int `xml:"PriceType,attr"`
	BusinessModel int `xml:"BusinessModel,attr"`
}

type AccountingInformation struct {
	IATA         string `xml:"IATA-No.,omitempty"`
	AvNo         string `xml:"AV.No.,omitempty"`
	BuNo         string `xml:"BU.No.,omitempty"`
	RateCode     string `xml:"Ratecode,omitempty"`
	AccountingNo string `xml:"AccountingNo,omitempty"`
}

type CoverageDetails struct {
	MetaItem *MetaItem `xml:"Metadata>Item"`
}

type MetaItem struct {
	Url string `xml:"value,attr"`
}

type PricedCoverage struct {
	Coverage *Coverage `xml:"Coverage"`
	Charge   *Charge   `xml:"Charge"`
}

type Coverage struct {
	CoverageType    string            `xml:"CoverageType,attr"`
	Code            string            `xml:"Code,attr"`
	CoverageDetails []*CoverageDetail `xml:"Details"`
}

type CoverageDetail struct {
	Charge   *Charge         `xml:"Charge"`
	Coverage *CoverageSimple `xml:"Coverage"`
}

type CoverageSimple struct {
	CoverageType string `xml:"CoverageType,attr"`
}

type Charge struct {
	Amount                float32        `xml:"Amount,attr"`
	IncludedInRate        bool           `xml:"IncludedInRate,attr"`
	CurrencyCode          string         `xml:"CurrencyCode,attr"`
	TaxInclusive          bool           `xml:"TaxInclusive,attr"`
	Description           string         `xml:"Description,attr"`
	GuaranteedInd         bool           `xml:"GuaranteedInd,attr"`
	IncludedInEstTotalInd bool           `xml:"IncludedInEstTotalInd,attr"`
	Calculations          []*Calculation `xml:"Calculation"`
}
type Calculation struct {
	UnitCharge float32 `xml:"UnitCharge,attr"`
	UnitName   string  `xml:"UnitName,attr"`
	Quantity   int     `xml:"Quantity,attr"`
}

type AdvanceBooking struct {
	XMLName       xml.Name `xml:"AdvanceBooking"`
	RulesApplyInd string   `xml:"RulesApplyInd,attr"`
}

type PickUpLocation struct {
	XMLName      xml.Name `xml:"PickUpLocation"`
	LocationCode string   `xml:"LocationCode,attr"`
	CodeContext  string   `xml:"CodeContext,attr"`
	Value        string   `xml:",chardata"`
}

type ReturnLocation struct {
	XMLName      xml.Name `xml:"ReturnLocation"`
	LocationCode string   `xml:"LocationCode,attr"`
	CodeContext  string   `xml:"CodeContext,attr"`
	Value        string   `xml:",chardata"`
}

type DriverType struct {
	XMLName xml.Name `xml:"DriverType"`
	Age     int      `xml:"Age,attr"`
}

type Source struct {
	XMLName     xml.Name     `xml:"Source"`
	ISOCountry  string       `xml:"ISOCountry,attr"`
	ISOCurrency string       `xml:"ISOCurrency,attr,omitempty"`
	RequestorID *RequestorID `xml:"RequestorID,omitempty"`
}

type RequestorID struct {
	XMLName    xml.Name `xml:"RequestorID"`
	Type       string   `xml:"Type,attr"`
	ID_Context string   `xml:"ID_Context,attr"`
}

type Vehicle struct {
	XMLName           xml.Name      `xml:"Vehicle"`
	AirConditionInd   bool          `xml:"AirConditionInd,attr"`
	TransmissionType  string        `xml:"TransmissionType,attr"`
	FuelType          string        `xml:"FuelType,attr"`
	DriveType         string        `xml:"DriveType,attr"`
	PassengerQuantity int           `xml:"PassengerQuantity,attr"`
	BaggageQuantity   int           `xml:"BaggageQuantity,attr"`
	VendorCarType     string        `xml:"VendorCarType,attr"`
	Code              string        `xml:"Code,attr"`
	CodeContext       string        `xml:"CodeContext,attr"`
	VehType           *VehType      `xml:"VehType"`
	VehClass          *VehClass     `xml:"VehClass"`
	VehMakeModel      *VehMakeModel `xml:"VehMakeModel"`
	PictureURL        string        `xml:"PictureURL"`
}

type RentalRate struct {
	XMLName          xml.Name          `xml:"RentalRate"`
	RateDistance     *RateDistance     `xml:"RateDistance"`
	VehicleCharges   *VehicleCharges   `xml:"VehicleCharges"`
	RateQualifier    *RateQualifier    `xml:"RateQualifier"`
	RateRestrictions *RateRestrictions `xml:"RateRestrictions"`
}

type TotalCharge struct {
	XMLName              xml.Name `xml:"TotalCharge"`
	CurrencyCode         string   `xml:"CurrencyCode,attr"`
	EstimatedTotalAmount float32  `xml:"EstimatedTotalAmount,attr"`
	RateConvertInd       bool     `xml:"RateConvertInd,attr"`
}

type Fees struct {
	XMLName xml.Name `xml:"Fees"`
	Fee     []*Fee   `xml:"Fee"`
}

type Fee struct {
	XMLName               xml.Name `xml:"Fee"`
	CurrencyCode          string   `xml:"CurrencyCode,attr"`
	Amount                float32  `xml:"Amount,attr"`
	TaxInclusive          bool     `xml:"TaxInclusive,attr"`
	Description           string   `xml:"Description,attr"`
	IncludedInRate        bool     `xml:"IncludedInRate,attr"`
	IncludedInEstTotalInd bool     `xml:"IncludedInEstTotalInd,attr"`
}

type Vendor struct {
	XMLName          xml.Name `xml:"Vendor"`
	TravelSector     string   `xml:"TravelSector,attr"`
	CompanyShortName string   `xml:"CompanyShortName,attr"`
	Code             string   `xml:"Code,attr"`
	CodeContext      string   `xml:"CodeContext,attr"`
	Value            string   `xml:",chardata"`
}

type VendorLocation struct {
	XMLName              xml.Name `xml:"VendorLocation"`
	LocationCode         string   `xml:"LocationCode,attr"`
	CodeContext          string   `xml:"CodeContext,attr"`
	ExtendedLocationCode string   `xml:"ExtendedLocationCode,attr"`
	CounterLocation      string   `xml:"CounterLocation,attr"`
	Name                 string   `xml:"Name,attr"`
	Value                string   `xml:",chardata"`
}

type DropOffLocation struct {
	XMLName              xml.Name `xml:"DropOffLocation"`
	LocationCode         string   `xml:"LocationCode,attr"`
	CodeContext          string   `xml:"CodeContext,attr"`
	ExtendedLocationCode string   `xml:"ExtendedLocationCode,attr"`
	CounterLocation      string   `xml:"CounterLocation,attr"`
	Name                 string   `xml:"Name,attr"`
	Value                string   `xml:",chardata"`
}

type VehType struct {
	XMLName         xml.Name `xml:"VehType"`
	VehicleCategory int      `xml:"VehicleCategory,attr"`
	DoorCount       int      `xml:"DoorCount,attr"`
}

type VehClass struct {
	XMLName xml.Name `xml:"VehClass"`
	Size    int      `xml:"Size,attr"`
}

type VehMakeModel struct {
	XMLName xml.Name `xml:"VehMakeModel"`
	Name    string   `xml:"Name,attr"`
	Code    string   `xml:"Code,attr"`
}

type RateDistance struct {
	XMLName      xml.Name `xml:"RateDistance"`
	Unlimited    bool     `xml:"Unlimited,attr"`
	DistUnitName string   `xml:"DistUnitName,attr"`
}

type VehicleCharges struct {
	XMLName       xml.Name         `xml:"VehicleCharges"`
	VehicleCharge []*VehicleCharge `xml:"VehicleCharge"`
}
type VehicleCharge struct {
	XMLName               xml.Name     `xml:"VehicleCharge"`
	CurrencyCode          string       `xml:"CurrencyCode,attr"`
	Amount                float32      `xml:"Amount,attr"`
	TaxInclusive          bool         `xml:"TaxInclusive,attr"`
	Purpose               string       `xml:"Purpose,attr"`
	RateConvertInd        bool         `xml:"RateConvertInd,attr"`
	Description           string       `xml:"Description,attr"`
	IncludedInEstTotalInd bool         `xml:"IncludedInEstTotalInd,attr"`
	Calculation           *Calculation `xml:"Calculation"`
	// CalculationQuantity   int      `xml:"Calculation>Quantity,attr,omitempty"`
}

type RateQualifier struct {
	XMLName      xml.Name     `xml:"RateQualifier"`
	VendorRateID string       `xml:"VendorRateID,attr"`
	RateComment  *RateComment `xml:"RateComments>RateComment"`
}
type RateComment struct {
	XMLName xml.Name `xml:"RateComment"`
	Name    string   `xml:"Name,attr"`
}
type RateRestrictions struct {
	XMLName      xml.Name `xml:"RateRestrictions"`
	MinimumAge   int      `xml:"MinimumAge"`
	MaximumAge   int      `xml:"MaximumAge"`
	NoShowFeeInd bool     `xml:"NoShowFeeInd"`
}
