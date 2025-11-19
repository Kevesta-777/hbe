package commissionprovider

import (
	repository "roomres/repository"
)

const (
	DefaultAgencyId           = 0
	DefaultAffiliateProfileId = 1
	AgodaProviderEnum         = 6
)

type ICommissionProvider interface {
	ReloadCommissions()
	CalculateSellRate(netRate float32) float32
	CalculateCommission(commission float32) float32

	AdjustBaseMargin(pPoints float32)
}

type CommissionProvider struct {
	ProviderId int
}

func NewCommissionProvider(providerId int) *CommissionProvider {
	return &CommissionProvider{ProviderId: providerId}
}

func (m *CommissionProvider) ReloadCommissions() {
}

func (m *CommissionProvider) CalculateSellRate(netRate float32) float32 {

	if m.ProviderId == AgodaProviderEnum {
		return netRate * (1 + 0.0417)
	}

	return netRate
}

func (m *CommissionProvider) CalculateCommission(commission float32) float32 {
	return commission * 0.34
}

func (m *CommissionProvider) AdjustBaseMargin(pPoints float32) {
}

type FlexibleCommissionProvider struct {
	RepositoryFactory *repository.RepositoryFactory

	Commission *repository.Commission

	ProfileId          int
	ProviderId         int
	AffiliateProfileId int
	AgencyId           int
}

func NewFlexibleCommissionProvider(
	profileId int,
	providerId int,
	affiliateProfileId int,
	agencyId int,
	repositoryFactory *repository.RepositoryFactory,
) *FlexibleCommissionProvider {

	return &FlexibleCommissionProvider{
		ProfileId:          profileId,
		ProviderId:         providerId,
		AffiliateProfileId: affiliateProfileId,
		AgencyId:           agencyId,
		RepositoryFactory:  repositoryFactory,
	}
}

func (m *FlexibleCommissionProvider) ReloadCommissions() {

	commissionRepository := m.RepositoryFactory.CreateCommissionRepository()

	commissions := commissionRepository.ListByProfileAndProviderAndAffiliateProfileAndAgency(m.ProfileId, m.ProviderId, m.AffiliateProfileId, m.AgencyId)

	if len(commissions) == 0 && m.AgencyId != DefaultAgencyId {
		commissions = commissionRepository.ListByProfileAndProviderAndAffiliateProfileAndAgency(m.ProfileId, m.ProviderId, m.AffiliateProfileId, DefaultAgencyId)
	}

	// it is impossible to have this as every affiliate profile must have a default settings
	// but just in case - use Room-Res profile ( 1 ) settings
	if len(commissions) == 0 && !(m.AffiliateProfileId == DefaultAffiliateProfileId && m.AgencyId == DefaultAgencyId) {
		commissions = commissionRepository.ListByProfileAndProviderAndAffiliateProfileAndAgency(m.ProfileId, m.ProviderId, DefaultAffiliateProfileId, DefaultAgencyId)
	}

	if len(commissions) > 0 {

		m.Commission = commissions[0]
	}
}

func (m *FlexibleCommissionProvider) CalculateSellRate(netRate float32) float32 {

	if m.Commission == nil ||
		m.Commission.ProviderId != m.ProviderId ||
		(m.Commission.AffiliateProfileId != m.AffiliateProfileId && m.Commission.AffiliateProfileId != DefaultAffiliateProfileId) ||
		(m.Commission.AgencyId != m.AgencyId && m.Commission.AgencyId != DefaultAgencyId) {

		m.ReloadCommissions()
	}

	return netRate * (1 + m.Commission.BaseMargin) * (1 + m.Commission.UserMargin)
}

func (m *FlexibleCommissionProvider) CalculateCompanyMargin(netRate float32) float32 {
	return netRate * m.Commission.BaseMargin
}

func (m *FlexibleCommissionProvider) CalculateUserMargin(netRate float32) float32 {

	sellRate := m.CalculateSellRate(netRate)
	companyMargin := m.CalculateCompanyMargin(netRate)

	return sellRate - netRate - companyMargin
}

func (m *FlexibleCommissionProvider) CalculateCommission(commission float32) float32 {
	return commission * m.Commission.UserShare
}

func (m *FlexibleCommissionProvider) CalculateCompanyCommission(commission float32) float32 {
	return commission * m.Commission.RRShare
}

func (m *FlexibleCommissionProvider) AdjustBaseMargin(pPoints float32) {
	m.Commission.BaseMargin += pPoints
}
