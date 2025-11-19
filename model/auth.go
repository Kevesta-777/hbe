package model

type AuthRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Id            int         `json:"id"`
	Activated     string      `json:"activated"`
	Avatar        string      `json:"avatar"`
	Created_at    string      `json:"created_at"`
	Currency      string      `json:"currency"`
	Email         string      `json:"email"`
	UserName      string      `json:"userName"`
	Firstname     string      `json:"firstname"`
	Lastname      string      `json:"lastname"`
	InviteSent    string      `json:"invite_sent"`
	InviteSource  string      `json:"invite_source"`
	InviteToken   string      `json:"invite_token"`
	IsAdmin       bool        `json:"isAdmin"`
	Phone         string      `json:"phone"`
	Role          string      `json:"role"`
	RoleDisplay   string      `json:"roleDisplay"`
	Status        int         `json:"status"`
	StatusDisplay string      `json:"statusDisplay"`
	Timezone      string      `json:"timezone"`
	Token         string      `json:"token"`
	AuthAgency    *AuthAgency `json:"agency"`
	Error         *AuthError  `json:"error,omitempty"`
	AgentSettings int         `json:"agentSettings"`

	PasswordExpired bool `json:"passwordExpired"`
}

type AuthAgency struct {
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

type AuthError struct {
	Status     int    `json:"status"`
	StatusText string `json:"statusText"`
}
