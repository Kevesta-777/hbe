package model

type Country struct {
	CountryId   int    `json:"countryid"`
	CountryName string `json:"countryname"`
	CountryCode string `json:"countrycode"`
}
