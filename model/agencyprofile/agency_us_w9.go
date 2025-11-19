package agencyprofile

import "roomres/repository"

/*
type W9 struct {
	Name            string `json:"name,omitempty"`
	BusinessName    string `json:"business_name,omitempty"`
	TaxClass        string `json:"tax_class,omitempty"`
	TaxClassLlc     string `json:"tax_class_llc,omitempty"`
	RequiredTxt     string `json:"required_txt,omitempty"`
	TaxOther        string `json:"tax_other,omitempty"`
	ExemptPayeeCode string `json:"exempt_payee_code,omitempty"`
	ExemptFatcaCode string `json:"exempt_fatca_code,omitempty"`
	Address         string `json:"address,omitempty"`
	Suburb          string `json:"suburb,omitempty"`
	PostCode        string `json:"postcode,omitempty"`
	Country         string `json:"country,omitempty"`
	Ssn             string `json:"ssn,omitempty"`
	Ein             string `json:"ein,omitempty"`
}

*/

type AgencyW9GetRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`
}

type AgencyW9GetResponse struct {
	repository.W9
}

type AgencyW9UpdateRequest struct {
	repository.W9
	AgencyId  int    `json:"agencyId"`
	UserId    int    `json:"userId"`
	Accept    string `json:"accept,omitempty"`
	AcceptTax string `json:"accept_tax,omitempty"`
}

type AgencyW9UpdateResponse struct {
}

/*
name
business_name
tax_class
tax_class_llc
required_txt
tax_other
required_txt
exempt_payee_code
exempt_fatca_code
address
suburb
postcode
country
ssn
ein
accept
accept_tax
*/
