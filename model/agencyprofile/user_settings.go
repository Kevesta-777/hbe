package agencyprofile

type UserSettingsRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`
}

type UserSettingsResponse struct {
	UserId   int    `json:"userId"`
	StripePk string `json:"stripePk"`
}
