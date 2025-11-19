package agencyprofile

type UserViewRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`
}

type UserViewResponse struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	FirstName string `json:"firstname"`
	LastName  string `json:"lastname"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Avatar    string `json:"avatar"`
}
