package action

import (
	"os"
	"roomres/action/auth"
	"roomres/action/autocomplete"
	"roomres/action/email"
	"roomres/action/margin"
	"roomres/holidaytaxis"
	"roomres/rrcontext"
	"roomres/utils"
	"time"

	"roomres/repository"
)

type MfaAction struct {
	Context                   *rrcontext.Context
	MfaRepository             repository.IMfaRepository
	TransferRepository        repository.ITransferRepository
	TransferBookingRepository repository.ITransferBookingRepository
	CountryRepository         repository.ICountryRepository
	AirportRepository         repository.IAirportRepository
	HolidayTaxClient          *holidaytaxis.HolidayTaxClient
	AuthAction                *auth.AuthAction
	EmailAction               *email.EmailAction
	MarginAction              *margin.MarginAction
	EventAction               *EventAction
	AutocompleteAction        *autocomplete.AutocompleteAction
}

func NewMfaAction(context *rrcontext.Context) *MfaAction {

	return &MfaAction{
		Context:       context,
		EmailAction:   email.NewEmailAction(context),
		MfaRepository: context.RepositoryFactory.CreateMfaRepository(),
	}
}

func (m *MfaAction) SendCode() bool {

	userId := m.Context.User.Id
	res := m.MfaRepository.SaveCode(userId)
	emailFrom := &utils.EmailAddress{
		Email: os.Getenv("ROOMRES_AU_SUPPORT_EMAIL"),
	}
	m.EmailAction.SendMfaEmail(emailFrom, res.MfaCode, userId)
	if res != nil {
		return true
	} else {
		return false
	}
}

func (m *MfaAction) SendMfaActionCode() bool {

	userId := m.Context.User.Id
	res := m.MfaRepository.SaveCode(userId)
	emailFrom := &utils.EmailAddress{
		Email: os.Getenv("ROOMRES_AU_SUPPORT_EMAIL"),
	}
	m.EmailAction.SendMfaActionEmail(emailFrom, res.MfaCode, "action", userId)
	if res != nil {
		return true
	} else {
		return false
	}
}

func (m *MfaAction) SubmitCode(code string) bool {

	userId := m.Context.User.Id
	mfa := m.MfaRepository.GetByUserId(userId)
	if mfa != nil {
		if mfa.MfaCode == code {
			currentTime := time.Now().UTC()
			duration := currentTime.Sub(mfa.GeneratedAt)
			minutes := duration.Minutes()
			if minutes < 30 {
				mfa.VerifiedAt = utils.NullTime{Valid: true, Time: time.Now().UTC()}
				// m.MfaRepository.ClearMfa(userId)
				m.MfaRepository.UpdateMfa(mfa)
				return true
			}
		}
	}
	return false
}
