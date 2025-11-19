package margin

import (
	strategy2 "roomres/action/strategy"
	commissionprovider "roomres/hbemodels/commissionprovider"
	"roomres/hbemodels/models"
	"roomres/model/strategy"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"time"
)

type MarginAction struct {
	Context *rrcontext.Context

	StrategyAction *strategy2.StrategyAction
}

func NewMarginAction(context *rrcontext.Context) *MarginAction {

	return &MarginAction{
		Context: context,

		StrategyAction: strategy2.NewStrategyAction(context),
	}
}

type MarginInput struct {
	ProfileId          int
	ProviderId         int
	AffiliateProfileId int
	AgencyId           int
	UserId             int
	StrategyGroupId    int

	ProviderCost      float32
	GrossProfitOnline float32
}

type MarginOutput struct {
	ProviderCost      float32
	GrossProfitOnline float32

	SellRate          float32
	Commission        float32
	CommissionPayout  float32
	CommissionCompany float32
}

func (m *MarginAction) CalculateMargins(marginInput *MarginInput) (marginOutput *MarginOutput) {

	flexibleCommissionProvider := commissionprovider.NewFlexibleCommissionProvider(
		marginInput.ProfileId,
		marginInput.ProviderId,
		marginInput.AffiliateProfileId,
		marginInput.AgencyId,
		m.Context.RepositoryFactory,
	)
	flexibleCommissionProvider.ReloadCommissions()

	var strategyGroup = m.StrategyAction.GetStrategyGroup(&strategy.StrategyGroupRequest{
		StrategyGroupId: marginInput.StrategyGroupId,
		RequestDate:     time.Now().UTC(),
		AgencyId:        marginInput.AgencyId,
		UserId:          marginInput.UserId,
		StrategyTypeId:  repository.StrategyTypeId_Search,
	})

	if strategyGroup != nil {

		m.StrategyAction.AdjustCommissionProviderByProviderId(marginInput.ProviderId, flexibleCommissionProvider, strategyGroup.MarginRules)
	}

	if marginInput.ProviderId == models.EAN || marginInput.ProviderId == models.RapidOTA || marginInput.ProviderId == models.HotelCollect {

		marginOutput = &MarginOutput{
			ProviderCost:      marginInput.ProviderCost,
			GrossProfitOnline: marginInput.GrossProfitOnline,

			SellRate:          marginInput.ProviderCost,
			Commission:        marginInput.GrossProfitOnline,
			CommissionPayout:  utils.Round(flexibleCommissionProvider.CalculateCommission(marginInput.GrossProfitOnline), 0.05),
			CommissionCompany: utils.Round(flexibleCommissionProvider.CalculateCompanyCommission(marginInput.GrossProfitOnline), 0.05),
		}

	} else if marginInput.ProviderId == models.EANPKG || marginInput.ProviderId == models.RapidPKG {

		marginOutput = &MarginOutput{
			ProviderCost:      marginInput.ProviderCost,
			GrossProfitOnline: marginInput.GrossProfitOnline,

			SellRate:          utils.Round(flexibleCommissionProvider.CalculateSellRate(marginInput.ProviderCost), 0.05),
			Commission:        marginInput.GrossProfitOnline,
			CommissionPayout:  utils.Round(flexibleCommissionProvider.CalculateUserMargin(marginInput.ProviderCost), 0.05),
			CommissionCompany: utils.Round(flexibleCommissionProvider.CalculateCompanyCommission(marginInput.GrossProfitOnline), 0.05),
		}
	} else {

		marginOutput = &MarginOutput{
			ProviderCost:      marginInput.ProviderCost,
			GrossProfitOnline: marginInput.GrossProfitOnline,

			SellRate:          utils.Round(flexibleCommissionProvider.CalculateSellRate(marginInput.ProviderCost), 0.05),
			Commission:        marginInput.GrossProfitOnline,
			CommissionPayout:  utils.Round(flexibleCommissionProvider.CalculateUserMargin(marginInput.ProviderCost), 0.05),
			CommissionCompany: utils.Round(flexibleCommissionProvider.CalculateCompanyMargin(marginInput.ProviderCost), 0.05),
		}
	}

	return
}
