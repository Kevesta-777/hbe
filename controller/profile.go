package controller

import (
	"roomres/action"
	"roomres/model"
	"roomres/rrcontext"
)

type ProfileController struct {
	Context *rrcontext.Context

	ProfileAction *action.ProfileAction
}

func NewProfileController(context *rrcontext.Context) *ProfileController {
	return &ProfileController{
		Context:       context,
		ProfileAction: action.NewProfileAction(context),
	}
}

func (m *ProfileController) GetAllProfiles() []*model.Profile {

	return m.ProfileAction.GetAllProfiles()
}
