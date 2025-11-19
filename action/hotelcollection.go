package action

import (
	"roomres/repository"
	"roomres/rrcontext"
)

type HotelCollectionAction struct {
	Context   *rrcontext.Context

	HotelCollectionRepository repository.IHotelCollectionRepository
}

func NewHotelCollectionAction(context *rrcontext.Context) *HotelCollectionAction {
	return &HotelCollectionAction{
		Context:         context,

		HotelCollectionRepository: context.RepositoryFactory.CreateHotelCollectionRepository(),
	}
}