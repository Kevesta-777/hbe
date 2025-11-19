package action

import (
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
)

type ProfileAction struct {
	Context           *rrcontext.Context
	ProfileRepository repository.IProfileRepository
}

func NewProfileAction(context *rrcontext.Context) *ProfileAction {
	return &ProfileAction{
		Context:           context,
		ProfileRepository: context.RepositoryFactory.CreateProfileRepository(),
	}
}

func (m *ProfileAction) GetProfileCurrencyCode(profileId int) string {
	return m.Context.Profiles[profileId].CurrencyCode
}

func (m *ProfileAction) GetAllProfiles() []*model.Profile {

	response := m.ProfileRepository.List(true)

	profiles := []*model.Profile{}

	for _, item := range response {
		profile := &model.Profile{
			Id:           item.Id,
			Name:         item.Name,
			CurrencyCode: item.CurrencyCode,
		}
		profiles = append(profiles, profile)
	}

	return profiles
}
