package repository

import (
	"time"
)

const (
	StrategyTypeId_Search    int = 1
	StrategyTypeId_HotelPage int = 2
)

type Strategy struct {
	Id        int       `gorm:"primary_key;column:id"`
	Name      string    `gorm:"column:name"`
	Status    int       `gorm:"column:status"`
	TypeId    int       `gorm:"column:type_id"`
	DateFrom  time.Time `gorm:"column:date_from"`
	DateTo    time.Time `gorm:"column:date_to"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (m *Strategy) TableName() string {
	return "strategy"
}

type StrategyGroupUser struct {
	Id              int    `gorm:"primary_key;column:id"`
	StrategyId      int    `gorm:"column:strategy_id"`
	Name            string `gorm:"column:name"`
	MarginRulesJson string `gorm:"column:margin_rules"`
	SearchRulesJson string `gorm:"column:search_rules"`
	ParametersJson  string `gorm:"column:parameters"`
	UserStatus      int    `gorm:"column:group_user_status"`
}

func (m *StrategyGroupUser) TableName() string {
	return "strategygroup"
}

type IStrategyRepository interface {
	SearchStrategyGroupsById(strategyGroupId int) []*StrategyGroupUser
	SearchStrategyGroups(agencyId, userId, strategyTypeId int, strategyDate time.Time) []*StrategyGroupUser
}

type StrategyRepository struct {
	BaseRepository
}

func NewStrategyRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *StrategyRepository {

	rep := &StrategyRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *StrategyRepository) SearchStrategyGroups(agencyId, userId, strategyTypeId int, strategyDate time.Time) []*StrategyGroupUser {

	ormDb := m.GetConnection()

	var results []*StrategyGroupUser

	ormDb.Raw(`
		select sg.*, sg_a_u.status as group_user_status
		from strategygroup sg
			join strategygroup_agency_user sg_a_u on sg.id = sg_a_u.strategygroup_id
			join strategy s on sg.strategy_id = s.id
		where s.status = 1 and sg_a_u.status = 1 and
			s.date_from <= ? and s.date_to >= ? and
			sg_a_u.agency_id = ? and sg_a_u.user_id = ? and s.type_id = ?
	`, strategyDate, strategyDate, agencyId, userId, strategyTypeId).Find(&results)

	return results
}

func (m *StrategyRepository) SearchStrategyGroupsById(strategyGroupId int) []*StrategyGroupUser {

	ormDb := m.GetConnection()

	var results []*StrategyGroupUser

	ormDb.Raw(`
		select sg.*, 1 as group_user_status
		from strategygroup sg
		where sg.id = ?
	`, strategyGroupId).Find(&results)

	return results
}
