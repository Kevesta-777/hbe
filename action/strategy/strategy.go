package strategy

import (
	"fmt"
	"roomres/hbemodels/commissionprovider"
	"roomres/model/strategy"
	"roomres/rrcontext"
	"strconv"
	"strings"
	"time"

	"roomres/repository"
)

type StrategyAction struct {
	Context *rrcontext.Context

	StrategyRepository repository.IStrategyRepository
}

func NewStrategyAction(context *rrcontext.Context) *StrategyAction {

	return &StrategyAction{
		Context: context,

		StrategyRepository: context.RepositoryFactory.CreateStrategyRepository(),
	}
}

func (m *StrategyAction) GetHotelPageUrlPart(strategyGroupIdRequest, agencyId, userId int) (strategyGroupId int, hotelPageUrl string) {

	const (
		defaultHotelPageUrl = "hotelpage"
	)

	var response = m.GetStrategyGroup(&strategy.StrategyGroupRequest{
		StrategyGroupId: strategyGroupIdRequest,
		RequestDate:     time.Now(),
		AgencyId:        agencyId,
		UserId:          userId,
		StrategyTypeId:  repository.StrategyTypeId_HotelPage,
	})

	if response == nil || response.Parameters == nil || response.Parameters.HotelPage == nil || response.Parameters.HotelPage.PageUrlPart == "" {
		return 0, defaultHotelPageUrl
	}

	return response.StrategyGroupId, response.Parameters.HotelPage.PageUrlPart
}

func (m *StrategyAction) GetFirstStrategyParameterGroup(actualGroupIds string, request *strategy.StrategyGroupRequest) *strategy.StrategyGroupResponse {

	strategyGroupIds := strings.Split(actualGroupIds, "-")

	for _, strategyGroupId := range strategyGroupIds {

		id, err := strconv.Atoi(strategyGroupId)

		if err != nil {
			continue
		}

		request.StrategyGroupId = id

		response := m.GetStrategyGroup(request)

		if response == nil || response.Parameters == nil || !response.Parameters.CheckParametersPresent() {
			continue
		}

		return response
	}

	return nil
}

func (m *StrategyAction) GetStrategyGroup(request *strategy.StrategyGroupRequest) *strategy.StrategyGroupResponse {

	var strategyGroupUser *repository.StrategyGroupUser

	if request.StrategyGroupId > 0 {

		strategyGroups := m.StrategyRepository.SearchStrategyGroupsById(request.StrategyGroupId)

		if len(strategyGroups) > 0 {
			strategyGroupUser = strategyGroups[0]
		}

	} else {

		strategyGroups := m.StrategyRepository.SearchStrategyGroups(request.AgencyId, request.UserId, request.StrategyTypeId, request.RequestDate)

		if len(strategyGroups) == 0 {
			strategyGroups = m.StrategyRepository.SearchStrategyGroups(request.AgencyId, 0, request.StrategyTypeId, request.RequestDate)
		}

		if len(strategyGroups) > 0 {
			strategyGroupUser = strategyGroups[0]

			if strategyGroupUser.UserStatus == 0 {
				strategyGroupUser = nil
			}
		}
	}

	if strategyGroupUser == nil {
		return nil
	}

	strategyGroupUserDb, err := strategy.NewStrategyGroupUserDb(strategyGroupUser)

	if err != nil {
		fmt.Println("strategy.NewstrategyGroupUserDb", err)
		return nil
	}

	return &strategy.StrategyGroupResponse{
		StrategyGroupId: strategyGroupUserDb.StrategyGroupUser.Id,
		MarginRules:     strategyGroupUserDb.MarginRules,
		SearchRules:     strategyGroupUserDb.SearchRules,
		Parameters:      strategyGroupUserDb.Parameters,
	}
}

func (m *StrategyAction) AdjustCommissionProviderByProviderId(
	providerId int,
	commissionProvider commissionprovider.ICommissionProvider,
	marginRules *strategy.StrategyGroupMarginRules) commissionprovider.ICommissionProvider {

	return m.AdjustCommissionProvider(commissionProvider, marginRules.FindRule(providerId))
}

func (m *StrategyAction) AdjustCommissionProvider(
	commissionProvider commissionprovider.ICommissionProvider,
	marginRule *strategy.StrategyGroupMarginRule) commissionprovider.ICommissionProvider {

	if marginRule != nil {
		commissionProvider.AdjustBaseMargin(marginRule.BaseMarginVarPp)
	}

	return commissionProvider
}
