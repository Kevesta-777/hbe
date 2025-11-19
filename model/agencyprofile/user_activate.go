package agencyprofile

import "roomres/model"

type UserActiveAccountRequest struct {
	InviteToken          string `json:"invite_token"`
	InviteSource         string `json:"invite_source"`
	AgencyId             int    `json:"agency_id"`
	IsAgentInvite        int    `json:"is_agent_invite"`
	FirstName            string `json:"firstname"`
	LastName             string `json:"lastname"`
	Email                string `json:"email"`
	Phone                string `json:"phone"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

type UserActiveAccountResponse struct {
	model.AuthResponse

	Error string `json:"error,omitempty"`
}
