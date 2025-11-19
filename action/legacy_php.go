package action

import (
	"fmt"
	"roomres/action/email"
	"roomres/model/php"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"strings"
)

type LegacyPhpAction struct {
	Context *rrcontext.Context

	UserRepository          repository.IUserRepository
	PasswordResetRepository repository.IPasswordResetRepository
	EmailAction             *email.EmailAction
	TroovoAction            *TroovoAction
}

func NewLegacyPhpAction(context *rrcontext.Context) *LegacyPhpAction {

	return &LegacyPhpAction{
		Context: context,

		UserRepository:          context.RepositoryFactory.CreateUserRepository(),
		PasswordResetRepository: context.RepositoryFactory.CreatePasswordResetRepository(),

		EmailAction:  email.NewEmailAction(context),
		TroovoAction: NewTroovoAction(context),
	}
}

func (m *LegacyPhpAction) SendBookingConfirmation(request *php.BookingConfirmationRequest) *php.BookingConfirmationResponse {

	fmt.Println("SendBookingConfirmation -- ", request)

	m.EmailAction.SendAgentConfirmation(request.BookingId, 0, 0)
	m.EmailAction.SendAdminConfirmation(request.BookingId, 0, "", "")
	m.TroovoAction.SendBooking(request.BookingId)

	return &php.BookingConfirmationResponse{}
}

func (m *LegacyPhpAction) SendAgencyRegistration(request *php.AgencyRegistrationEmailRequest) *php.AgencyRegistrationEmailResponse {

	fmt.Println("SendAgencyRegistration -- ", request)
	m.EmailAction.SendAgencyRegistration(request.UserId)

	fmt.Println("SendAgencyRegistrationAdmin -- ", request)
	m.EmailAction.SendAgencyRegistrationAdmin(request.UserId)

	return &php.AgencyRegistrationEmailResponse{}
}

func (m *LegacyPhpAction) SendAgentInvite(request *php.AgentInviteEmailRequest) *php.AgentInviteEmailResponse {

	fmt.Println("SendAgentInvite -- ", request)
	m.EmailAction.SendAgentInvite(request.UserId)

	return &php.AgentInviteEmailResponse{}
}

func (m *LegacyPhpAction) SendPasswordReset(request *php.AgentPasswordResetEmailRequest) *php.AgentPasswordResetResponse {

	fmt.Println("SendPasswordReset -- ", request)

	goodEmail := strings.TrimSpace(strings.ToLower(request.Email))

	users := m.UserRepository.ListByUserName(goodEmail)

	if len(users) == 0 {
		return &php.AgentPasswordResetResponse{ResultCode: php.AgentPasswordResetCode_NOEMAIL}
	}

	passwordReset := &repository.PasswordReset{
		Email:     goodEmail,
		Token:     m.UserRepository.GenerateInviteToken(),
		CreatedAt: utils.GetCurrentLocalCompanyTime(), /*time.Now().UTC()*/
	}

	err := m.PasswordResetRepository.InsertOrUpdate(passwordReset)

	if err != nil {
		fmt.Println("SendPasswordReset -- PasswordResetRepository.InsertOrUpdate ", err)
		return &php.AgentPasswordResetResponse{ResultCode: php.AgentPasswordResetCode_FAILED}
	}

	err = m.EmailAction.SendPasswordReset(request.IsFrontEnd, passwordReset)

	if err != nil {
		return &php.AgentPasswordResetResponse{ResultCode: php.AgentPasswordResetCode_FAILED}
	}

	fmt.Println("SendPasswordReset -- ", users[0])

	return &php.AgentPasswordResetResponse{ResultCode: php.AgentPasswordResetCode_SUCCESS}
}
