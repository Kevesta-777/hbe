package action

import (
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
)

type TierReportAction struct {
	Context               *rrcontext.Context
	LoyaltyTierRepository repository.ILoyaltyTierRepository
}

func NewTierReportAction(context *rrcontext.Context) *TierReportAction {
	return &TierReportAction{
		Context:               context,
		LoyaltyTierRepository: context.RepositoryFactory.CreateLoyaltyTierRepository(),
	}
}

func (m *TierReportAction) SearchReport(searchItem *model.TierReportSearch) ([]*model.TierReport, error) {

	tempResults := []*repository.LoyaltyTierReport{}
	if searchItem.AgentId == 0 {
		tempResults = m.LoyaltyTierRepository.ListTierReportByDefault()

	} else {
		tempResults = m.LoyaltyTierRepository.ListTierReportByUserId(searchItem.AgentId)
	}

	reports := []*model.TierReport{}
	for _, data := range tempResults {

		newData := &model.TierReport{
			AgentId:                       data.AgentId,
			AgentEmail:                    data.AgentEmail,
			AgencyId:                      data.AgencyId,
			ProfileId:                     data.ProfileId,
			PreviousMembershipYearBooking: data.PreviousMembershipYearBookings,
			CurrentMembershipYearBooking:  data.CurrentMembershipYearBookings,
			PromotionStatus:               utils.LoyaltyStatus(data.PromotionStatus),
			ActualStatus:                  utils.LoyaltyStatus(data.ActualStatus),
			BehaviourStatus:               utils.LoyaltyStatus(data.BehaviourStatus),
			CurrentLiveStatus:             utils.LoyaltyStatus(data.CurrentLiveStatus),
		}
		reports = append(reports, newData)
	}

	return reports, nil
}
