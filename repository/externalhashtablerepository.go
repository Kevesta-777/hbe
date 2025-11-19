package repository

import (
	"time"

	//"github.com/jinzhu/gorm"
)

type ExternalHashTable struct {
	HashId      int64     `gorm:"primary_key;column:hashid"`
	HashValue   string    `gorm:"column:hashvalue"`
	CreatedDate time.Time `gorm:"column:createddate"`
}

func (m *ExternalHashTable) TableName() string {
	return "externalhashtable"
}

type IExternalHashTableRepository interface {
	Get(hashId int64) *ExternalHashTable
	List(hashIds []int64) []*ExternalHashTable
	Map(hashIds []int64) map[int64]*ExternalHashTable
	Save(externalHashTable *ExternalHashTable)
}

type ExternalHashTableRepository struct {
	BaseRepository
}

func NewExternalHashTableRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *ExternalHashTableRepository {

	rep := &ExternalHashTableRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *ExternalHashTableRepository) Get(id int64) *ExternalHashTable {

	ormDb := m.GetConnection()

	var externalHashTable *ExternalHashTable = &ExternalHashTable{}

	notFound := ormDb.Where("HashId=?", id).First(externalHashTable).RecordNotFound()

	//defer ormDb.Close()

	if notFound {
		return nil
	} else {
		return externalHashTable
	}
}

func (m *ExternalHashTableRepository) List(hashIds []int64) []*ExternalHashTable {

	ormDb := m.GetConnection()

	var externalHashes []*ExternalHashTable

	ormDb.Where("HashId in (?)", hashIds).Find(&externalHashes)

	return externalHashes
}

func (m *ExternalHashTableRepository) Map(hashIds []int64) map[int64]*ExternalHashTable {

	externalHashesMap := map[int64]*ExternalHashTable{}

	externalHashes := m.List(hashIds)

	for _, externalHash := range externalHashes {

		externalHashesMap[externalHash.HashId] = externalHash
	}

	return externalHashesMap
}


func (m *ExternalHashTableRepository) Save(externalHashTable *ExternalHashTable) {

	ormDb := m.GetConnection()

	current := m.Get(externalHashTable.HashId)

	if current == nil {
		ormDb.Create(externalHashTable)

		if ormDb.Error != nil {
			panic(ormDb.Error.Error())
		}
	} else {
		ormDb.Save(externalHashTable)

		if ormDb.Error != nil {
			panic(ormDb.Error.Error())
		}
	}

	//defer ormDb.Close()
}
