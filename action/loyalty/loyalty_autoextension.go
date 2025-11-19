package loyalty

func (m *LoyaltyAction) AutoExtension() {

	m.LoyaltyEarningRepository.AutoExtension()
}
