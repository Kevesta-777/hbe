package loyalty

import "roomres/utils"

func (m *LoyaltyAction) GenerateCommissionMessage(providerId int, earningRate float32, loyaltyPoints float32, commission float32) string {

	if m.Context.Agency != nil && m.Context.Agency.SettingsEarningInsteadOfCommission(providerId) {

		return "Earn " + utils.ConvertFloat32ToString_1(earningRate) + "% Rewards on this Rate"
	}

	return "$" + utils.ConvertFloat32ToString_2points(commission) + " commission"
}

func (m *LoyaltyAction) GenerateCommissionMessageForBooking(providerId int, earningRate float32, loyaltyPoints float32, commission float32) string {

	if m.Context.Agency != nil && m.Context.Agency.SettingsEarningInsteadOfCommission(providerId) {

		return ""
	}

	return utils.ConvertFloat32ToString_2points(commission)
}
