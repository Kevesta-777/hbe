package agencyprofile

type UserUpdateRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	FirstName            string `json:"firstname"`
	LastName             string `json:"lastname"`
	Email                string `json:"email"`
	Phone                string `json:"phone"`
	Avatar               string `json:"avatar"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

type UserUpdateResponse struct {

}
