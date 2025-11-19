package repository

import (
	"fmt"
	"roomres/utils"
	"time"
)

type AgencyInviteCode struct {
	Id        int            `gorm:"primary_key;column:id"`
	AgencyId  int            `gorm:"column:agency_id"`
	Code      string         `gorm:"column:code"`
	CreatedAt time.Time      `gorm:"column:created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at"`
	DeletedAt utils.NullTime `gorm:"column:deleted_at"`
}

func (m *AgencyInviteCode) TableName() string {
	return "agency_invite_codes"
}

type IAgencyInviteCodeRepository interface {
	Create(item *AgencyInviteCode) error
	Update(item *AgencyInviteCode) error
	ListEnabledByAgency(agencyId int) []*AgencyInviteCode
	ListByCode(code string) []*AgencyInviteCode
	RegenerateInviteCode(item *AgencyInviteCode) error
}

type AgencyInviteCodeRepository struct {
	BaseRepository
}

func NewAgencyInviteCodeRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *AgencyInviteCodeRepository {

	rep := &AgencyInviteCodeRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *AgencyInviteCodeRepository) Create(item *AgencyInviteCode) error {

	ormDb := m.GetConnection()

	return ormDb.Create(item).Error
}

func (m *AgencyInviteCodeRepository) Update(item *AgencyInviteCode) error {

	ormDb := m.GetConnection()

	return ormDb.Save(item).Error
}

func (m *AgencyInviteCodeRepository) ListEnabledByAgency(agencyId int) []*AgencyInviteCode {

	ormDb := m.GetConnection()

	var items []*AgencyInviteCode

	ormDb.Where(`agency_id = ? and deleted_at is null`, agencyId).Find(&items)

	return items
}

func (m *AgencyInviteCodeRepository) RegenerateInviteCode(item *AgencyInviteCode) error {

	ormDb := m.GetConnection()

	trn := ormDb.Begin()

	err := trn.Exec("update agency_invite_codes set deleted_at = now() where agency_id = ? and deleted_at is null", item.AgencyId)

	if err.Error != nil {
		fmt.Println("RegenerateInviteCode -> ", err.Error)
		trn.Rollback()
		return err.Error
	}

	err = trn.Create(item)

	if err.Error != nil {
		fmt.Println("RegenerateInviteCode -> ", err.Error)
		trn.Rollback()
		return err.Error
	}

	return trn.Commit().Error
}

func (m *AgencyInviteCodeRepository) ListByCode(code string) []*AgencyInviteCode {

	ormDb := m.GetConnection()

	var items []*AgencyInviteCode

	ormDb.Where(`code = ?`, code).Find(&items)

	return items
}
