package action

import (
	roomres_action "roomres/action"
	"roomres/action/autocomplete"
	. "roomres/api/model"
	"roomres/api/repository"
	"roomres/rrcontext"

	"github.com/jinzhu/gorm"
	"github.com/labstack/echo"
)

type ActivepropertylistAction struct {
	Context                      echo.Context
	ActivepropertylistRepository *repository.ActivepropertylistRepository
	HotelDetailAction            *roomres_action.HotelDetailAction
	AutocompleteAction           *autocomplete.AutocompleteAction
}

func NewActivepropertylistAction(context echo.Context, rrContext *rrcontext.Context) *ActivepropertylistAction {
	return &ActivepropertylistAction{
		Context:                      context,
		ActivepropertylistRepository: repository.NewActivepropertylistRepository(context.Get("db").(*gorm.DB)),
		HotelDetailAction:            roomres_action.NewHotelDetailAction(rrContext),
		AutocompleteAction:           autocomplete.NewAutocompleteAction(rrContext),
	}
}

func (m *ActivepropertylistAction) GetActivepropertylists(name string, limit int, offset int) (activepropertylists []*Activepropertylist, totalCount int, err error) {

	activepropertylists, err = m.ActivepropertylistRepository.FindActivepropertylists(name, limit, offset)

	if err != nil {
		return
	}
	totalCount, err = m.ActivepropertylistRepository.GetTotalActivepropertylistCount(name)
	return

}

func (m *ActivepropertylistAction) GetActivepropertylist(id int) (*Activepropertylist, error) {

	activepropertylist, err := m.ActivepropertylistRepository.Find(id)

	if err == nil {
		//activepropertylist.TripAdvisorInfo = m.HotelDetailAction.GetTripAdvisorInfo(activepropertylist.EANHotelId)
		activepropertylist.HotelStat = m.HotelDetailAction.GetHotelStat(activepropertylist.EANHotelId)
		activepropertylist.DestinationInfo = m.AutocompleteAction.GetDestinatonsByHotelId(activepropertylist.EANHotelId)
		activepropertylist.HotelProviderStats = m.HotelDetailAction.GetHotelProviderStat(activepropertylist.EANHotelId)
	}

	return activepropertylist, err
}

func (m *ActivepropertylistAction) CreateActivepropertylist(activepropertylist *Activepropertylist) error {
	return m.ActivepropertylistRepository.Create(activepropertylist)
}

func (m *ActivepropertylistAction) UpdateActivepropertylist(activepropertylist *Activepropertylist) error {
	return m.ActivepropertylistRepository.Update(activepropertylist)
}

func (m *ActivepropertylistAction) DeleteActivepropertylist(id int) error {
	return m.ActivepropertylistRepository.Delete(id)
}
