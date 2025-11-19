package model

type RequestAgencyLogos struct {
	Id    int      `json:"id"`
	Logos []string `json:"logos"`
}

type RequestAgencyLogo struct {
	Id         int    `json:"id"`
	AgencyLogo string `json:"agency_logo"`
}

type ResponseAgencyLogos struct {
	Id    int    `json:"id"`
	Logos string `json:"logos"`
}
