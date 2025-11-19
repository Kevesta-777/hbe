package action

import (
	"encoding/json"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"time"
)

type UserEventTrackerAction struct {
	Context                    *rrcontext.Context
	UserEventTrackerRepository repository.IUserEventTrackerRepository
}

func NewUserEventTrackerAction(context *rrcontext.Context) *UserEventTrackerAction {

	return &UserEventTrackerAction{
		Context: context,

		UserEventTrackerRepository: context.RepositoryFactory.CreateUserEventTrackerRepository(),
	}
}

func (m *UserEventTrackerAction) CreateUserEventTracker(userEventTracker *model.UserEventTracker) *model.UserEventTracker {

	request := &repository.UserEventTracker{
		AgencyId:     userEventTracker.AgencyId,
		UserId:       userEventTracker.UserId,
		EventTypeId:  userEventTracker.EventTypeId,
		EventDetails: m.ConvertString(userEventTracker.EventDetails),
		ObjectId:     userEventTracker.EventDetails.AdId,
		CreatedAt:    time.Now().UTC(),
	}
	res := m.UserEventTrackerRepository.Create(request)
	userEventTracker.Id = res.Id

	return userEventTracker
}
func (m *UserEventTrackerAction) ConvertString(userEventTracker *model.UserEventTrackerEventDetail) string {
	str, _ := json.Marshal(userEventTracker)
	return string(str)
}
