package repository

import (
	"encoding/json"
	"log"
)

const (
	AffiliateProfileIdRoomResEnum int = 1
	AffiliateProfileIdBuzzeeEnum  int = 2
)

type AffiliateProfile struct {
	Id      int    `gorm:"primary_key;column:id"`
	Name    string `gorm:"column:name"`
	Details string `gorm:"column:details"`

	AffiliateProfileDetails *AffiliateProfileDetails `gorm:"-"`
}

func (m *AffiliateProfile) TableName() string {
	return "affiliate_profile"
}

func (m *AffiliateProfile) CheckSupplierExclusion(supplierId int) bool {
	return m.AffiliateProfileDetails.CheckSupplierExclusion(supplierId)
}

type AffiliateProfileDetails struct {
	Apt               string `json:"apt"`
	ExcludedSuppliers []int  `json:"excluded_suppliers"`
	IsAffiliate       bool   `json:"affiliate"`
	LogoVoucher       string `json:"logo_voucher"`
	EmailSignature    string `json:"email_signature"`
	EmailPromo        string `json:"email_promo"`

	ProfileContent map[string]*ProfileContentItem `json:"profiles"`
	Styles         *AffiliateProfileStyles        `json:"styles"`
	Content        *AffiliateContent              `json:"content"`

	Settings *AffiliateProfileSettings `json:"settings"`
}

func (m *AffiliateProfileDetails) UseAvatar() bool {

	return m.Settings != nil && m.Settings.UseAvatar
}

func (m *AffiliateProfileDetails) MetaProfile() bool {

	return m.Settings != nil && m.Settings.MetaProfile
}

type AffiliateProfileSettings struct {
	UseAvatar                      bool `json:"use_avatar"`
	MetaProfile                    bool `json:"meta_profile"`
	AgentsSeeOnlyPersonalTemplates bool `json:"agents_see_only_personal_templates"`
}

type AffiliateContent struct {
	Confirmation *AffiliateContentConfirmation `json:"confirmation"`
}

type AffiliateContentConfirmation struct {
	NetRate     string `json:"net_rate"`
	PackageRate string `json:"package_rate"`
}

type AffiliateProfileStyles struct {
	Voucher *VoucherStyles `json:"voucher"`
}

type VoucherStyles struct {
	Apt            string `json:"apt"`
	Title          string `json:"title"`
	Highlight      string `json:"highlight"`
	BookingSummary string `json:"booking_summary"`
}

type ProfileContentItem struct {
	Support *ProfileContentItemSupport `json:"support"`
}

type ProfileContentItemSupport struct {
	SupportEmail     string `json:"support_email"`
	SupportEmailName string `json:"support_email_name"`
}

func (m *AffiliateProfileDetails) CheckSupplierExclusion(supplierId int) bool {

	for _, value := range m.ExcludedSuppliers {
		if value == supplierId {
			return true
		}
	}

	return false
}

type IAffiliateProfileRepository interface {
	List() []*AffiliateProfile
	Get(id int) *AffiliateProfile
}

type AffiliateProfileRepository struct {
	BaseRepository
}

func NewAffiliateProfileRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *AffiliateProfileRepository {

	rep := &AffiliateProfileRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *AffiliateProfileRepository) Encode(affiliateProfile *AffiliateProfile) *AffiliateProfile {

	b, err := json.Marshal(affiliateProfile.AffiliateProfileDetails)
	if err != nil {
		log.Print(err)
	} else {
		affiliateProfile.Details = string(b)
	}

	return affiliateProfile
}

func (m *AffiliateProfileRepository) Decode(affiliateProfile *AffiliateProfile) *AffiliateProfile {

	err := json.Unmarshal([]byte(affiliateProfile.Details), &affiliateProfile.AffiliateProfileDetails)
	if err != nil {
		log.Print(err)
	}

	return affiliateProfile
}

func (m *AffiliateProfileRepository) Get(id int) *AffiliateProfile {

	ormDb := m.GetConnection()

	var affiliateProfile AffiliateProfile

	if ormDb.First(&affiliateProfile, id).RecordNotFound() {
		return nil
	} else {
		m.Decode(&affiliateProfile)
		return &affiliateProfile
	}
}

func (m *AffiliateProfileRepository) List() []*AffiliateProfile {

	ormDb := m.GetConnection()

	var affiliateProfiles []*AffiliateProfile

	ormDb.Find(&affiliateProfiles)

	for _, affiliateProfile := range affiliateProfiles {
		m.Decode(affiliateProfile)
	}

	return affiliateProfiles
}
