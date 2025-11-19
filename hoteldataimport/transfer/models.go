package transfer

type Transfer_Destination struct {
	Id       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Code     string `json:"code"`
	TypeCode string `json:"typecode" gorm:"column:type_code"`
	GeoCodes string `json:"geocodes" gorm:"column:geo_codes"`
}

type Destinations struct {
	Destinations []*Destination `json:"destinations"`
}

type Destination struct {
	DestinationType  string             `json:"destinationtype"`
	DestinationName  string             `json:"destinationname"`
	DestinationCodes []*DestinationCode `json:"destinationcodes"`
}

type DestinationCode struct {
	DestinationTypeCode string `json:"destinationtypecode"`
	DestinationCode     string `json:"destinationcode"`
}
