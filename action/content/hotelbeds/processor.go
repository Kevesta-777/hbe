package hotelbeds

import (
	"fmt"
	"roomres/model/hotelbeds"
	"roomres/repository"
	"roomres/rrcontext"
)

const (
	BatchSize int = 50
	RoomTypesBatchSize int = 500
)

type HotelbedsContentAction struct {
	Context *rrcontext.Context

	HotelProviderContentRepository repository.IHotelProviderContentRepository
	HotelbedsClientAction *HotelbedsClientAction
}

func NewHotelbedsContentAction(context *rrcontext.Context) *HotelbedsContentAction {

	return &HotelbedsContentAction{
		Context: context,

		HotelbedsClientAction: NewHotelbedsClientAction(context),
		HotelProviderContentRepository: context.RepositoryFactory.CreateHotelProviderContentRepository(),
	}
}


func (m *HotelbedsContentAction) LoadContext() *hotelbeds.Context {

	context := &hotelbeds.Context{}

	context.Facilities = m.MapFacilities()

	fmt.Println("Facilities loaded!")

	context.RoomTypes = m.MapRoomTypes()

	fmt.Println("RoomTypes loaded!")

	return context
}