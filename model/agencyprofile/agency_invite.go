package agencyprofile

type AgencyInviteInfoRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`
}

type AgencyInviteInfoResponse struct {
	EnableInvite bool   `json:"enableInvite"`
	InviteLink   string `json:"inviteLink"`
}

type AgencyInviteLinkRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`
}

type AgencyInviteLinkResponse struct {
	InviteLink string `json:"inviteLink"`
}
