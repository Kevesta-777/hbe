package repository

//"github.com/jinzhu/gorm"

type SearchRestrictionRule struct {
	Id                            int    `gorm:"primary_key;column:id"`
	ProviderId                    int    `gorm:"column:provider_id"`
	ProfileId                     int    `gorm:"column:profile_id"`
	Active                        int    `gorm:"column:active"`
	ExcludeDestinationCountryCode string `gorm:"column:excluded_destination_country_code"`
}

func (m *SearchRestrictionRule) TableName() string {
	return "search_restriction_rule"
}

type ISearchRestrictionRuleRepository interface {
	ListByProfileIdProviderId(providerId int, profileId int) []*SearchRestrictionRule
	SearchRestrictionRuleList() []*SearchRestrictionRule
	CreateRule(searchRestrictionRule *SearchRestrictionRule) error
	UpdateRuleStatus(ruleId int, targetStatus int) bool
}

type SearchRestrictionRuleRepository struct {
	BaseRepository
}

func NewSearchRestrictionRuleRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *SearchRestrictionRuleRepository {

	rep := &SearchRestrictionRuleRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *SearchRestrictionRuleRepository) ListByProfileIdProviderId(providerId int, profileId int) []*SearchRestrictionRule {

	ormDb := m.GetConnection()

	var destinations []*SearchRestrictionRule
	ormDb.Raw(`select * 
				FROM 
				search_restriction_rule 
				WHERE profile_id = ? and provider_id = ? and active = 1 order by id`,
		profileId, providerId).Find(&destinations)

	return destinations
}

func (m *SearchRestrictionRuleRepository) SearchRestrictionRuleList() []*SearchRestrictionRule {

	ormDb := m.GetConnection()
	var rules []*SearchRestrictionRule
	ormDb.Raw(`select * 
				FROM 
				search_restriction_rule 
				order by id
				`).Find(&rules)

	return rules
}

func (m *SearchRestrictionRuleRepository) CreateRule(item *SearchRestrictionRule) error {

	ormDb := m.GetConnection()

	return ormDb.Create(item).Error
}

func (m *SearchRestrictionRuleRepository) UpdateRuleStatus(ruleId int, targetStatus int) bool {

	ormDb := m.GetConnection()
	rule := &SearchRestrictionRule{}
	notFound := ormDb.Where(ruleId).First(rule).RecordNotFound()
	if notFound == false {
		rule.Active = targetStatus
		ormDb.Save(rule)
		return true
	}

	return false
}
