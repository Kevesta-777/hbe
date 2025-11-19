package model

type ExternalAPIAuthRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ExternalAPIAuthResponse struct {
	GenericResponse
	Token      string                 `json:"token,omitempty"`
	Error      *ExternalAPIAuthError  `json:"error,omitempty"`
	AuthAgency *ExternalAPIAuthAgency `json:"agency,omitempty"`
}

type ExternalAPIAuthAgency struct {
	Id                 int    `json:"id"`
	Email              string `json:"email"`
	Name               string `json:"name"`
	Phone              string `json:"phone"`
	Address            string `json:"address"`
	Address1           string `json:"address1"`
	Address2           string `json:"address2"`
	AffiliateProfileId int    `json:"affiliate_profile_id"`
	AgencySettings     int    `json:"agency_settings"`
	Bio                string `json:"bio"`
	Country            string `json:"country"`
	EnableInvite       bool   `json:"enableInvite"`
	InviteLink         string `json:"inviteLink"`
	Logo               string `json:"logo"`
	Postcode           string `json:"postcode"`
	ProfileId          int    `json:"profile_id"`
	State              string `json:"state"`
	Suburb             string `json:"suburb"`
}

type ExternalAPIAuthError struct {
	Status     int    `json:"status"`
	StatusText string `json:"statusText"`
}
