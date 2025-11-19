package model

type UserSaleTier struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type UserSaleTierRequest struct {
	AgencyId       int `json:"agencyId"`
	UserId         int `json:"userId"`
	UserSaleTierId int `json:"userSaleTierId"`
}
