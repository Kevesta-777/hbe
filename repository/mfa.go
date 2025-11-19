package repository

import (
	"fmt"
	"math/rand"
	"roomres/utils"
	"time"
)

type Mfa struct {
	UserId      int            `gorm:"primary_key;column:user_id"`
	MfaCode     string         `gorm:"column:mfa_code"`
	GeneratedAt time.Time      `gorm:"column:generated_at"`
	VerifiedAt  utils.NullTime `gorm:"column:verified_at"`
}

func (m *Mfa) TableName() string {
	return "user_mfa"
}

type IMfaRepository interface {
	Search(userId int) []*Mfa
	SaveCode(userId int) *Mfa
	GetByUserId(id int) *Mfa
	ClearMfa(userId int) bool
	CheckMfaVerification(userId int) bool
	UpdateMfa(mfa *Mfa) bool
}

type MfaRepository struct {
	BaseRepository
}

func NewMfaRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *MfaRepository {

	rep := &MfaRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *MfaRepository) Search(userId int) []*Mfa {

	ormDb := m.GetConnection()
	var mfas []*Mfa
	ormDb.Raw(`select * from user_mfa where user_id = ?`,
		userId).Find(&mfas)
	return mfas
}

func (m *MfaRepository) GetByUserId(userId int) *Mfa {

	ormDb := m.GetConnection()
	var mfa *Mfa = &Mfa{}
	notFound := ormDb.Where("user_id=?", userId).First(mfa).RecordNotFound()
	if notFound {
		return nil
	} else {
		return mfa
	}
}

func (m *MfaRepository) UpdateMfa(mfa *Mfa) bool {
	ormDb := m.GetConnection()
	ormDb.Save(mfa)
	return true
}

func (m *MfaRepository) ClearMfa(userId int) bool {
	ormDb := m.GetConnection()
	mfa := m.GetByUserId(userId)
	if mfa != nil {
		mfa.VerifiedAt = utils.NullTime{Valid: false}
		mfa.MfaCode = ""
		ormDb.Save(mfa)
		return true
	} else {
		return false

	}

}

func (m *MfaRepository) CheckMfaVerification(userId int) bool {
	mfa := m.GetByUserId(userId)
	if mfa != nil && mfa.VerifiedAt.Valid {
		return true
	}
	return false
}

func (m *MfaRepository) SaveCode(userId int) *Mfa {

	ormDb := m.GetConnection()
	old := m.GetByUserId(userId)

	rand.Seed(time.Now().UnixNano())
	randomInt64 := rand.Int63()
	last6Digits := randomInt64 % 1000000
	last6DigitsStr := fmt.Sprintf("%06d", last6Digits)

	//fmt.Printf("Last 6 Digits: %s\n", last6DigitsStr)
	var savedResult *Mfa
	if old == nil {
		tempItem := &Mfa{
			UserId:      userId,
			MfaCode:     last6DigitsStr,
			GeneratedAt: time.Now().UTC(),
			VerifiedAt:  utils.NullTime{Valid: false},
		}
		ormDb.Create(tempItem)
		savedResult = tempItem
	} else {

		old.MfaCode = last6DigitsStr
		old.GeneratedAt = time.Now().UTC()
		old.VerifiedAt = utils.NullTime{Valid: false}
		ormDb.Save(old)
		savedResult = old
	}
	return savedResult
}
