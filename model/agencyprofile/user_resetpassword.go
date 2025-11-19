package agencyprofile

type ResetPasswordEmailRequest struct {
	Email             string `json:"email"`
	ReCaptureResponse string `json:"reCaptureResponse"`
}

type ResetPasswordEmailResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

type ResetPasswordRequest struct {
	Token                string `json:"token"`
	Email                string `json:"email"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

type ResetPasswordResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}
