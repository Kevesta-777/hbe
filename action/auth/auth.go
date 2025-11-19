package auth

import (
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"sync"
)

type AuthAction struct {
	Context           *rrcontext.Context
	MfaRepository     repository.IMfaRepository
	AgencyRepository  repository.IAgencyRepository
	UserRepository    repository.IUserRepository
	ProfileRepository repository.IProfileRepository
}

func NewAuthAction(context *rrcontext.Context) *AuthAction {

	return &AuthAction{
		Context:           context,
		AgencyRepository:  context.RepositoryFactory.CreateAgencyRepository(),
		UserRepository:    context.RepositoryFactory.CreateUserRepository(),
		ProfileRepository: context.RepositoryFactory.CreateProfileRepository(),
		MfaRepository:     context.RepositoryFactory.CreateMfaRepository(),
	}
}

func (m *AuthAction) GetUser(userId int) *repository.User {
	return m.UserRepository.Get(userId)
}

func (m *AuthAction) SettingsCheckMfa(agencyId int) bool {
	agency := m.AgencyRepository.Get(agencyId)
	return agency.SettingsCheckMfa()
}

func (m *AuthAction) GetAgency(agencyId int) *repository.Agency {

	agency := m.AgencyRepository.Get(agencyId)
	agency.AgencySettingsParams = m.AgencyRepository.GetSettings(agencyId)

	return agency
}

func (m *AuthAction) CheckMfaVerification(userId int) bool {

	result := m.MfaRepository.CheckMfaVerification(userId)
	return result
}

func (m *AuthAction) GetAgencyBasic(agencyId int) *repository.AgencyBasic {
	return m.AgencyRepository.GetBasic(agencyId)
}

func (m *AuthAction) GetProfile(profileId int) *repository.Profile {
	return m.ProfileRepository.Get(profileId, true)
}

func (m *AuthAction) GetUserAndAgency(userId, agencyId int) (user *repository.User, agency *repository.Agency) {

	var wg sync.WaitGroup

	wg.Add(2)

	go func() {

		defer wg.Done()

		user = m.UserRepository.Get(userId)
	}()

	go func() {

		defer wg.Done()

		agency = m.AgencyRepository.Get(agencyId)
	}()

	wg.Wait()

	return
}

func (m *AuthAction) GeneratePasswordHash(password string) (string, error) {
	return utils.BcryptPasswordHashDefault(password)
}
