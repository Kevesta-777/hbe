package agencyprofile

type CheckInviteLinkRequest struct {
	Token string `json:"token"`
}

type CheckInviteLinkResponse struct {
	ErrorCode string              `json:"error_code,omitempty"`
	Error     string              `json:"error"`
	Agency    *AcceptInviteAgency `json:"agency,omitempty"`
	Agent     *AcceptInviteAgent  `json:"agent,omitempty"`
}

type AcceptInviteAgency struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type AcceptInviteAgent struct {
	Id        int                 `json:"id"`
	Email     string              `json:"email"`
	FirstName string              `json:"firstname"`
	LastName  string              `json:"lastname"`
	Phone     string              `json:"phone"`
	Agency    *AcceptInviteAgency `json:"agency"`
}
