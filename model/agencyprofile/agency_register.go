package agencyprofile

import "roomres/utils"

// MARKET SPECIFIC LOGIC
type AgencyRegisterAURequest struct {
	FirstName            string `json:"firstName"`
	LastName             string `json:"lastName"`
	Email                string `json:"email"`
	Phone                string `json:"phone"`
	AgencyName           string `json:"agencyName"`
	State                string `json:"state"`
	CountryCode          string `json:"countryCode"`
	NearCity             string `json:"nearCity"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"passwordConfirmation"`
	UserRoleId           int    `json:"userRoleId"`
	MarketingChannelId   int    `json:"marketingChannelId"`
	AgencyBuyingGroupId  int    `json:"agencyBuyingGroupId"`
	AgencyTypeId         int    `json:"agencyTypeId"`
	Accept               string `json:"accept"`
}

type AgencyRegisterUSRequest struct {
	FirstName            string `json:"firstName"`
	LastName             string `json:"lastName"`
	Email                string `json:"email"`
	Phone                string `json:"phone"`
	AgencyName           string `json:"agencyName"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"passwordConfirmation"`
	Accept               string `json:"accept"`
	AcceptTax            string `json:"acceptTax"`

	Address1            string `json:"address1"`
	AgencyTradeName     string `json:"agencyTradeName"`
	CompanyName         string `json:"companyName"`
	GroupName           string `json:"groupName"`
	IataCode            string `json:"iataCode"`
	JobTitle            string `json:"jobTitle"`
	PostCode            string `json:"postCode"`
	RegisteredCompanyNo string `json:"registeredCompanyNo"`
	State               string `json:"state"`
	Suburb              string `json:"suburb"`
	Terms               string `json:"terms"`
	Website             string `json:"website"`
}

type AgencyRegisterNZRequest struct {
	FirstName            string `json:"firstName"`
	LastName             string `json:"lastName"`
	Email                string `json:"email"`
	Phone                string `json:"phone"`
	AgencyName           string `json:"agencyName"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"passwordConfirmation"`
	Accept               string `json:"accept"`
	AcceptTax            string `json:"acceptTax"`

	Address1            string `json:"address1"`
	AgencyTradeName     string `json:"agencyTradeName"`
	CompanyName         string `json:"companyName"`
	GroupName           string `json:"groupName"`
	IataCode            string `json:"iataCode"`
	JobTitle            string `json:"jobTitle"`
	PostCode            string `json:"postCode"`
	RegisteredCompanyNo string `json:"registeredCompanyNo"`
	State               string `json:"state"`
	Suburb              string `json:"suburb"`
	Terms               string `json:"terms"`
	Website             string `json:"website"`
}
type AgencyRegisterINRequest struct {
	FirstName            string `json:"firstName"`
	LastName             string `json:"lastName"`
	Email                string `json:"email"`
	Phone                string `json:"phone"`
	AgencyName           string `json:"agencyName"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"passwordConfirmation"`
	Accept               string `json:"accept"`
	AcceptTax            string `json:"acceptTax"`

	Address1            string `json:"address1"`
	AgencyTradeName     string `json:"agencyTradeName"`
	CompanyName         string `json:"companyName"`
	GroupName           string `json:"groupName"`
	IataCode            string `json:"iataCode"`
	JobTitle            string `json:"jobTitle"`
	PostCode            string `json:"postCode"`
	RegisteredCompanyNo string `json:"registeredCompanyNo"`
	State               string `json:"state"`
	Suburb              string `json:"suburb"`
	Terms               string `json:"terms"`
	Website             string `json:"website"`
}

/*
accept_tax: ""
address1: "fgnfnrn"
agencyName: "erhrthrthrthr"
agency_phone: ""
agency_trade_name: "fgnfghnghnghn"
	bank_account_no: ""
	bank_address: ""
	bank_country: "US"
	bank_name: ""
	bank_postcode: ""
	bank_state: ""
	bank_suburb: ""
	bank_swift: ""
company_name: "fnrnrtnrtn"
email: "marenkin@mail.ru"
firstname: "ergergerhgrh"
group_name: "dfvdfbfgb"
iata_code: "345345"
job_title: "rhrthrthrth"
lastname: "rthrthrth"
	llc_required: false
		local_association_no: ""
	other_required: false
password: "Qwerty1"
password_confirmation: "Qwerty1"
	payment_method: "Wire Transfer"
phone: "45657567567"
postcode: "45345"
registered_company_no: "fgnfgnfgn"
state: "AL"
suburb: "dfbdgegerg"
terms: ""
w9_address: ""
w9_business_name: ""
w9_country: "US"
w9_ein: ""
w9_exempt_fatca_code: ""
w9_exempt_payee_code: ""
w9_name: ""
w9_postcode: ""
w9_ssn: ""
w9_state: ""
w9_suburb: ""
w9_tax_class: ""
w9_tax_class_llc: ""
w9_tax_other: ""
website: "dfbdfb"
*/

type AgencyRegisterResponse struct {
	utils.ResponseApi
}

func NewAgencyRegisterResponse(errorMessage string) *AgencyRegisterResponse {

	response := &AgencyRegisterResponse{}

	if errorMessage != "" {
		response.Error = &utils.ResponseApiError{Message: errorMessage}
	}

	return response
}

type RegisterDataResponse struct {
	UserRoles      []*RoleOption          `json:"userRoles"`
	Countries      []*CountryOption       `json:"countries"`
	States         []*StateOption         `json:"states"`
	MarketChannels []*MarketChannelOption `json:"marketChannels"`
	BuyingGroups   []*AgencyBuyingOption  `json:"buyingGroups"`
	AgencyTypes    []*AgencyTypeOption    `json:"agencyTypes"`
}

type CountryOption struct {
	Id          int    `json:"value"`
	CountryCode string `json:"countryCode"`
	CountryName string `json:"text"`
}

type StateOption struct {
	Id          int    `json:"value"`
	CountryCode string `json:"countryCode"`
	StateCode   string `json:"text"`
}

type RoleOption struct {
	Id       int    `json:"value"`
	RoleName string `json:"text"`
}

type MarketChannelOption struct {
	Id          int    `json:"value"`
	ChannelName string `json:"text"`
}

type AgencyBuyingOption struct {
	Id        int    `json:"value"`
	GroupName string `json:"text"`
}

type AgencyTypeOption struct {
	Id         int    `json:"value"`
	AgencyType string `json:"text"`
}
