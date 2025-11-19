package repository

import (
	"bytes"
	"fmt"
	"time"
)

type Commission struct {
	ProviderId         int     `gorm:"column:provider_id"`
	ProfileId          int     `gorm:"column:profile_id"`
	AffiliateProfileId int     `gorm:"column:affiliate_profile_id"`
	CountryCode        string  `gorm:"column:country_code"`
	AgencyId           int     `gorm:"column:agency_id"`
	BaseMargin         float32 `gorm:"column:base_margin"`
	UserMargin         float32 `gorm:"column:user_margin"`
	UserShare          float32 `gorm:"column:user_share"`
	RRShare            float32 `gorm:"column:rr_share"`

	Profilename     string `gorm:"column:profilename"`
	Agencyname      string `gorm:"column:agencyname"`
	Providername    string `gorm:"column:providername"`
	AffilateProfile string `gorm:"column:affilateprofile"`
}

type CommissionForWrite struct {
	ProviderId         int       `gorm:"column:provider_id"`
	ProfileId          int       `gorm:"column:profile_id"`
	AffiliateProfileId int       `gorm:"column:affiliate_profile_id"`
	CountryCode        string    `gorm:"column:country_code"`
	AgencyId           int       `gorm:"column:agency_id"`
	BaseMargin         float32   `gorm:"column:base_margin"`
	UserMargin         float32   `gorm:"column:user_margin"`
	UserShare          float32   `gorm:"column:user_share"`
	RRShare            float32   `gorm:"column:rr_share"`
	CreatedAt          time.Time `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt          time.Time `json:"updatedAt" gorm:"column:updated_at"`
}

func (m *Commission) TableName() string {
	return "commissions"
}

func (m *CommissionForWrite) TableName() string {
	return "commissions"
}

type ICommissionRepository interface {
	ListByProfileAndProviderAndAgency(profileId int, providerId int, agencyId int) []*Commission
	ListByProfileAndProviderAndAffiliateProfileAndAgency(profileId, providerId, affiliateProfileId, agencyId int) []*Commission
	List(limit, offset, profileId, providerId, agencyId, affiliateProfileId int) ([]*Commission, int, error)
	Get(profileId, providerId, agencyId, affiliateProfileId int) *Commission
	Create(commission *CommissionForWrite) *Commission
	Update(commission *CommissionForWrite) *Commission
}

type CommissionRepository struct {
	BaseRepository
}

func NewCommissionRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *CommissionRepository {

	rep := &CommissionRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *CommissionRepository) List(limit, offset, profileId, providerId, agencyId, affiliateProfileId int) ([]*Commission, int, error) {
	count := 0
	db := m.GetConnection()

	var commissions []*Commission
	query := &bytes.Buffer{}

	res := db.Model(&Commission{})
	res = res.Select(`commissions.*, agencies.name as agencyname, providers.name as providername, affiliate_profile.name as affilateprofile`).
		Joins(`left join agencies on agencies.id = commissions.agency_id left join providers on providers.id = commissions.provider_id left join affiliate_profile on affiliate_profile.id = commissions.affiliate_profile_id`)

	whereStr := ""
	var args []interface{}

	if profileId > 0 {
		query.WriteString("commissions.profile_id = ?")
		args = append(args, profileId)
	} else {
		query.WriteString("1=1")
	}

	if providerId > 0 {
		query.WriteString(" and ")
		query.WriteString("commissions.provider_id = ?")
		args = append(args, providerId)
	}

	if agencyId == -1 {
		query.WriteString(" and ")
		query.WriteString("commissions.agency_id != 0")
	} else {
		query.WriteString(" and ")
		query.WriteString("commissions.agency_id = ?")
		args = append(args, agencyId)
	}

	if affiliateProfileId > 0 {
		query.WriteString(" and ")
		query.WriteString("commissions.affiliate_profile_id = ?")
		args = append(args, affiliateProfileId)
	}

	whereStr = fmt.Sprintf("%s", query.String())

	err := res.Where(whereStr, args...).Count(&count).Error
	if err == nil {
		if count > 0 {
			err = res.Order("commissions.provider_id ASC").Limit(limit).Offset(offset).Where(whereStr, args...).Find(&commissions).Error
		} else {
			return nil, 0, err
		}
	}

	return commissions, count, err
}

func (m *CommissionRepository) Get(profileId, providerId, agencyId, affiliateProfileId int) *Commission {
	ormDb := m.GetConnection()

	commission := &Commission{}

	notFound := ormDb.Raw(`
	select cs.*, agencies.name as agencyname, providers.name as providername, affiliate_profile.name as affilateprofile
	from commissions cs
		left join agencies on agencies.id = cs.agency_id
		left join providers on providers.id = cs.provider_id
		left join affiliate_profile on affiliate_profile.id = cs.affiliate_profile_id
	where cs.provider_id = ? and cs.profile_id = ? and cs.agency_id = ? and cs.affiliate_profile_id = ?
		`, providerId, profileId, agencyId, affiliateProfileId).Scan(commission).RecordNotFound()

	if notFound {
		return nil
	} else {
		return commission
	}
}

func (m *CommissionRepository) Create(commission *CommissionForWrite) *Commission {

	ormDb := m.GetConnection()

	profileId := commission.ProfileId
	providerId := commission.ProviderId
	agencyId := commission.AgencyId
	affiliateProfileId := commission.AffiliateProfileId
	countryCode := commission.CountryCode

	notFound := ormDb.Where(`profile_id = ? and provider_id = ? and agency_id = ? and affiliate_profile_id = ? and country_code = ?`, profileId, providerId, agencyId, affiliateProfileId, countryCode).First(commission).RecordNotFound()

	if notFound {
		ormDb.Model(CommissionForWrite{}).Create(&commission)
	} else {
		ormDb.Model(CommissionForWrite{}).Where("profile_id = ? and provider_id = ? and agency_id = ? and affiliate_profile_id = ? and country_code = ?", profileId, providerId, agencyId, affiliateProfileId, countryCode).Update(&commission)
	}

	newCommission := m.Get(commission.ProfileId, commission.ProviderId, commission.AgencyId, commission.AffiliateProfileId)
	return newCommission
}

func (m *CommissionRepository) Update(commission *CommissionForWrite) *Commission {

	ormDb := m.GetConnection()

	profileId := commission.ProfileId
	providerId := commission.ProviderId
	agencyId := commission.AgencyId
	affiliateProfileId := commission.AffiliateProfileId
	countryCode := commission.CountryCode
	baseMargin := commission.BaseMargin
	userMargin := commission.UserMargin
	userShare := commission.UserShare
	rrShare := commission.RRShare

	ormDb.Model(CommissionForWrite{}).Where("profile_id = ? and provider_id = ? and agency_id = ? and affiliate_profile_id = ? and country_code = ?", profileId, providerId, agencyId, affiliateProfileId, countryCode).Updates(CommissionForWrite{BaseMargin: baseMargin, UserMargin: userMargin, UserShare: userShare, RRShare: rrShare})

	newCommission := m.Get(profileId, providerId, agencyId, affiliateProfileId)

	return newCommission
}

func (m *CommissionRepository) ListByProfileAndProviderAndAgency(profileId int, providerId int, agencyId int) []*Commission {

	ormDb := m.GetConnection()

	var commissions []*Commission

	ormDb.Where(
		"profile_id=? and provider_id=? and agency_id=?",
		profileId,
		providerId,
		agencyId,
	).Find(&commissions)

	return commissions
}

func (m *CommissionRepository) ListByProfileAndProviderAndAffiliateProfileAndAgency(profileId, providerId, affiliateProfileId, agencyId int) []*Commission {

	ormDb := m.GetConnection()

	var commissions []*Commission

	ormDb.Where(
		"profile_id=? and provider_id=? and affiliate_profile_id=? and agency_id=?",
		profileId,
		providerId,
		affiliateProfileId,
		agencyId,
	).Find(&commissions)

	return commissions
}
