package model

type User struct {
	Id       int    `json:"id"`
	AgencyId int    `json:"agencyId"`
	FullName string `json:"fullName"`
}

type PermissionRequest struct {
	UserId      int   `json:"id"`
	Permissions []int `json:"permissions"`
}

type Permission struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type AgentSearchRequest struct {
	Id int `json:"id"`
}

type UserDetail struct {
	Id                   int           `json:"id"`
	UserName             string        `json:"userName"`
	FirstName            string        `json:"firstName"`
	LastName             string        `json:"lastName"`
	Email                string        `json:"email"`
	Phone                string        `json:"phone"`
	AllowUserPermissions bool          `json:"allowUserPermissions"`
	Permissions          []int         `json:"permissions"`
	AllPermissions       []*Permission `json:"allPermissions"`
}

type UserSearchRequest struct {
	AgencyId int `json:"agencyId"`
}

type UpdateDupRequest struct {
	UserId   int `json:"userId"`
	AgencyId int `json:"agencyId"`
}

type UpdateEmailRequest struct {
	UserId   int    `json:"userId"`
	AgencyId int    `json:"agencyId"`
	Email    string `json:"email"`
	MfaCode  string `json:"mfaCode"`
}

type UpdatePasswordRequest struct {
	UserId      int    `json:"userId"`
	AgencyId    int    `json:"agencyId"`
	NewPassword string `json:"newPassword"`
	MfaCode     string `json:"mfaCode"`
}

type EmailMfaActionRequest struct {
	UserId   int    `json:"userId"`
	AgencyId int    `json:"agencyId"`
	Email    string `json:"email"`
	MfaCode  string `json:"mfaCode"`
}

type UserSearchResponse struct {
	Users []*User `json:"users"`
}

type UserMatrixRequest struct {
	ProfileId int `json:"profileId"`
	Status    int `json:"status"`
}

type UserMatrixResponse struct {
	Cell1 *CellObject `json:"cell1"`
	Cell2 *CellObject `json:"cell2"`
	Cell3 *CellObject `json:"cell3"`
	Cell4 *CellObject `json:"cell4"`
	Cell5 *CellObject `json:"cell5"`
	Cell6 *CellObject `json:"cell6"`
	Cell7 *CellObject `json:"cell7"`
	Cell8 *CellObject `json:"cell8"`
	Cell9 *CellObject `json:"cell9"`
}

type CellObject struct {
	NumAgents int `json:"numAgents"`
}
