package model

type Provider struct {
	Id   int    `json:"id"`
	Name string `json:"name"`

	Status   int `json:"status"`
	UsStatus int `json:"us_status"`
	InStatus int `json:"in_status"`
	NzStatus int `json:"nz_status"`
}
