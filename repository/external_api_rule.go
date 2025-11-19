package repository

import (
	"time"
)

type APIRulePermission struct {
	Id          int       `gorm:"column:id"`
	ApiRuleId   int       `gorm:"column:api_rule_id"`
	ApiActionId int       `gorm:"column:api_action_id"`
	CreatedAt   time.Time `gorm:"column:created_at"`
}

const (
	GET_LIST_API_RULE_PERMISSION = `
	select 	arp.* 
	from 	api_rule_permission arp 
		 	join api_rule ar on arp.api_rule_id = ar.id 
	where 	ar.api_agency_id = ?	
	and 	ar.rule_type_id = 3 
	and 	ar.api_user_id = ?
	and 	arp.api_action_id = ?
`
	GET_LIST_API_RULE = `
	select 	* 
	from 	api_rule ar 
	where 	ar.api_agency_id = ? 
	and 	ar.api_user_id = ?
	`
)

func (m *APIRulePermission) TableName() string {
	return "api_rule_permission"
}

type APIRuleAgency struct {
	Id          int       `gorm:"column:id"`
	ApiRuleId   int       `gorm:"column:api_rule_id"`
	ApiAgencyId int       `gorm:"column:agency_id"`
	CreatedAt   time.Time `gorm:"column:created_at"`
}

func (m *APIRuleAgency) TableName() string {
	return "api_rule_agency"
}

type APIRule struct {
	Id            int       `gorm:"column:id"`
	ApiAgencyId   int       `gorm:"column:api_agency_id"`
	ApiUserId     int       `gorm:"column:api_user_id"`
	ApiRuleTypeId int       `gorm:"column:api_rule_type_id"`
	CreatedAt     time.Time `gorm:"column:created_at"`
}

func (m *APIRule) TableName() string {
	return "api_rule"
}

func (m *ExternalAPIRepository) ListPermissions(agencyId, userId, actionId int) []*APIRulePermission {

	ormDb := m.GetConnection()

	var listPermission []*APIRulePermission

	ormDb.Raw(GET_LIST_API_RULE_PERMISSION, agencyId, userId, actionId).Find(&listPermission)

	return listPermission
}

func (m *ExternalAPIRepository) ListAPIRule(agencyId, userId int) []*APIRule {

	ormDb := m.GetConnection()
	var listRule []*APIRule

	ormDb.Raw(GET_LIST_API_RULE, agencyId, userId).Find(&listRule)

	return listRule
}
