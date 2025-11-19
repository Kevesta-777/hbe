package agencyprofile

type AgencyViewRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`
}

type AgencyViewResponse struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	Agency *AgencyView `json:"agency"`
}

type AgencyView struct {
	Id       int    `json:"id"`
	Name     string `json:"name"`
	Address1 string `json:"address1"`
	Suburb   string `json:"suburb"`
	Country  string `json:"country"`
	PostCode string `json:"postcode"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	Bio      string `json:"bio"`
	Logo     string `json:"logo"`
}
