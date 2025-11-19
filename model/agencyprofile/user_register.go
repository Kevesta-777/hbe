package agencyprofile

type UserRegisterRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	Email     string `json:"email"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Phone     string `json:"phone"`
}

type UserRegisterResponse struct {
	ErrorMessage string
}

type UserRegistration struct {
	AgencyId  int
	FirstName string
	LastName  string
	Email     string
	Phone     string

	HashedPassword string

	Registered          bool
	ActivationEmailSent bool

	AgentStatus     int
	Id              int
	DifferentAgency string
	Status          int
	ImportRowId     int
}
