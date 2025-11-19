package action

import (
	"roomres/action/loyalty"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"sync"
)

type DashboardAction struct {
	Context *rrcontext.Context

	LoyaltyAction *loyalty.LoyaltyAction

	DashboardRepository    repository.IDashboardRepository
	ContentblockRepository repository.IContentblockRepository
}

func NewDashboardAction(context *rrcontext.Context) *DashboardAction {

	return &DashboardAction{
		Context: context,

		LoyaltyAction: loyalty.NewLoyaltyAction(context),

		DashboardRepository:    context.RepositoryFactory.CreateDashboardRepository(),
		ContentblockRepository: context.RepositoryFactory.CreateContentblockRepository(),
	}
}

func (m *DashboardAction) GetDashboardInfo(request *model.DashboardRequest) *model.DashboardResponse {

	response := &model.DashboardResponse{}

	var wg sync.WaitGroup

	wg.Add(2)

	go func() {

		defer wg.Done()
		defer utils.RecoverPanicError()()

		response.ItinerariesHeld = m.DashboardRepository.CountItineraries(request.AgencyId, request.UserId, []int{repository.ItineraryStatusHold})
		//response.ItinerariesQuote = m.DashboardRepository.CountItineraries(request.AgencyId, request.UserId, []int{repository.ItineraryStatusCreated})
	}()

	go func() {

		defer wg.Done()
		defer utils.RecoverPanicError()()

		response.LoyaltyInfo = m.LoyaltyAction.GetUserLoyaltyInfo(
			&model.LoyaltyInfoRequest{
				AgencyId: request.AgencyId,
				UserId:   request.UserId,
			})
	}()

	wg.Wait()

	return response

}
