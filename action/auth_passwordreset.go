package action

import (
	"fmt"
	"gopkg.in/ezzarghili/recaptcha-go.v4"
	"roomres/model/agencyprofile"
	"roomres/model/php"
	"roomres/utils"
	"strings"
	"time"
)

const (
	RecaptchaSecret = "6LevllcUAAAAAOgEZTLZk9B5mrp00US6ing49143"
)

var (
	PasswordExpirationDuration time.Duration = time.Hour * 24 * 1 //14 // 2 weeks
)

func (m *AuthAction) ResetPasswordEmail(request *agencyprofile.ResetPasswordEmailRequest) *agencyprofile.ResetPasswordEmailResponse {

	captcha, _ := recaptcha.NewReCAPTCHA(RecaptchaSecret, recaptcha.V2, 30*time.Second)

	err := captcha.Verify(request.ReCaptureResponse)

	if err != nil {
		return &agencyprofile.ResetPasswordEmailResponse{Error: "Password Reset is not allowed."}
	}

	response := m.LegacyPhpAction.SendPasswordReset(&php.AgentPasswordResetEmailRequest{Email: request.Email, IsFrontEnd: 1})

	if response.ResultCode == 1 {
		return &agencyprofile.ResetPasswordEmailResponse{Success: true}
	}

	return &agencyprofile.ResetPasswordEmailResponse{Error: "We cannot find an account with that email address."}
}

func (m *AuthAction) ResetPassword(request *agencyprofile.ResetPasswordRequest) *agencyprofile.ResetPasswordResponse {

	request.Email = strings.TrimSpace(strings.ToLower(request.Email))

	if request.Token == "" {
		return &agencyprofile.ResetPasswordResponse{
			Error: "Password Reset Token is missing.",
		}
	}

	if request.Password != request.PasswordConfirmation {
		return &agencyprofile.ResetPasswordResponse{
			Error: "Password and Password Confirmation do not match.",
		}
	}

	if !utils.ValidatePassword(request.Password) {
		return &agencyprofile.ResetPasswordResponse{
			Error: utils.PasswordErrorMessage,
		}
	}

	passwordResets := m.PasswordResetRepository.ListByToken(request.Token)

	if len(passwordResets) == 0 ||
		time.Now().UTC().Sub(passwordResets[0].CreatedAt) > PasswordExpirationDuration ||
		passwordResets[0].Email != request.Email {

		return &agencyprofile.ResetPasswordResponse{
			Error: "Your password reset link is either invalid or expired. Please request for your password to be reset again.",
		}
	}

	users := m.UserRepository.ListByUserName(request.Email)

	if len(users) == 0 {

		return &agencyprofile.ResetPasswordResponse{
			Error: "Your password reset link is either invalid or expired. Please request for your password to be reset again.",
		}
	}

	user := users[0]

	newPasswordHash, err := utils.BcryptPasswordHashDefault(request.Password)

	if err == nil {
		user.Password = newPasswordHash
	} else {
		fmt.Println("ResetPassword -> utils.BcryptPasswordHashDefault", err)

		return &agencyprofile.ResetPasswordResponse{
			Error: "Unable to reset your Password.",
		}
	}

	err = m.UserRepository.UpdatePassword(user)

	if err != nil {
		return &agencyprofile.ResetPasswordResponse{
			Error: "Unable to reset your Password.",
		}
	}

	m.PasswordResetRepository.Delete(passwordResets[0])

	return &agencyprofile.ResetPasswordResponse{Success: true}
}
