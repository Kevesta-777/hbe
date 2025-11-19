package action

import (
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"time"
)

type CommissionAction struct {
	Context              *rrcontext.Context
	CommissionRepository repository.ICommissionRepository
}

func NewCommissionAction(context *rrcontext.Context) *CommissionAction {

	return &CommissionAction{
		Context: context,

		CommissionRepository: context.RepositoryFactory.CreateCommissionRepository(),
	}
}

func (m *CommissionAction) GetCommissions(searchRequest *model.CommissionSearch) ([]*model.Commission, int, error) {

	commissions := []*model.Commission{}
	var providerId, profileId, agencyId, affiliateProfileId int
	limit := searchRequest.Limit
	offset := searchRequest.Offset
	filterList := searchRequest.FilterList
	if filterList != nil {
		providerId = filterList.ProviderId
		agencyId = filterList.AgencyId
		profileId = filterList.ProfileId
		affiliateProfileId = filterList.AffiliateProfileId
	}

	res, total, err := m.CommissionRepository.List(limit, offset, profileId, providerId, agencyId, affiliateProfileId)
	for _, item := range res {
		commission := &model.Commission{}

		commission.ProviderId = item.ProviderId
		commission.ProfileId = item.ProfileId
		commission.AffiliateProfileId = item.AffiliateProfileId
		commission.CountryCode = item.CountryCode
		commission.AgencyId = item.AgencyId
		commission.BaseMargin = item.BaseMargin
		commission.UserMargin = item.UserMargin
		commission.UserShare = item.UserShare
		commission.RRShare = item.RRShare

		commission.Agencyname = item.Agencyname
		commission.Providername = item.Providername
		commission.AffilateProfile = item.AffilateProfile

		commissions = append(commissions, commission)
	}

	return commissions, total, err
}

func (m *CommissionAction) GetCommission(searchRequest *model.Commission) *model.Commission {

	res := m.CommissionRepository.Get(searchRequest.ProfileId, searchRequest.ProviderId, searchRequest.AgencyId, searchRequest.AffiliateProfileId)

	commission := &model.Commission{}

	commission.ProviderId = res.ProviderId
	commission.ProfileId = res.ProfileId
	commission.AffiliateProfileId = res.AffiliateProfileId
	commission.CountryCode = res.CountryCode
	commission.AgencyId = res.AgencyId
	commission.BaseMargin = res.BaseMargin
	commission.UserMargin = res.UserMargin
	commission.UserShare = res.UserShare
	commission.RRShare = res.RRShare
	commission.Agencyname = res.Agencyname
	commission.Providername = res.Providername
	commission.AffilateProfile = res.AffilateProfile

	return commission
}

func (m *CommissionAction) CreateCommission(commission *model.Commission) *model.Commission {

	request := &repository.CommissionForWrite{
		ProviderId:         commission.ProviderId,
		ProfileId:          commission.ProfileId,
		AffiliateProfileId: commission.AffiliateProfileId,
		CountryCode:        commission.CountryCode,
		AgencyId:           commission.AgencyId,
		BaseMargin:         commission.BaseMargin,
		UserMargin:         commission.UserMargin,
		UserShare:          commission.UserShare,
		RRShare:            commission.RRShare,
		CreatedAt:          time.Now().UTC(),
		UpdatedAt:          time.Now().UTC(),
	}
	res := m.CommissionRepository.Create(request)

	commission1 := &model.Commission{}
	commission1.ProviderId = res.ProviderId
	commission1.ProfileId = res.ProfileId
	commission1.AffiliateProfileId = res.AffiliateProfileId
	commission1.CountryCode = res.CountryCode
	commission1.AgencyId = res.AgencyId
	commission1.BaseMargin = res.BaseMargin
	commission1.UserMargin = res.UserMargin
	commission1.UserShare = res.UserShare
	commission1.RRShare = res.RRShare
	commission1.Agencyname = res.Agencyname
	commission1.Providername = res.Providername
	commission1.AffilateProfile = res.AffilateProfile

	return commission1
}

func (m *CommissionAction) UpdateCommission(commission *model.Commission) *model.Commission {

	request := &repository.CommissionForWrite{
		ProviderId:         commission.ProviderId,
		ProfileId:          commission.ProfileId,
		AffiliateProfileId: commission.AffiliateProfileId,
		CountryCode:        commission.CountryCode,
		AgencyId:           commission.AgencyId,
		BaseMargin:         commission.BaseMargin,
		UserMargin:         commission.UserMargin,
		UserShare:          commission.UserShare,
		RRShare:            commission.RRShare,
		CreatedAt:          time.Now().UTC(),
		UpdatedAt:          time.Now().UTC(),
	}

	res := m.CommissionRepository.Update(request)

	commission.ProviderId = res.ProviderId
	commission.ProfileId = res.ProfileId
	commission.AffiliateProfileId = res.AffiliateProfileId
	commission.CountryCode = res.CountryCode
	commission.AgencyId = res.AgencyId
	commission.BaseMargin = res.BaseMargin
	commission.UserMargin = res.UserMargin
	commission.UserShare = res.UserShare
	commission.RRShare = res.RRShare
	commission.Agencyname = res.Agencyname
	commission.Providername = res.Providername
	commission.AffilateProfile = res.AffilateProfile

	return commission
}
