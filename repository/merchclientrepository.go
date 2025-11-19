package repository

import (
	"time"
)

type MerchpageClient struct {
	Id          int       `gorm:"primary_key;column:id" json:"id"`
	AgencyId    int       `gorm:"column:agency_id"`
	UserId      int       `gorm:"column:user_id"`
	PageUuid    string    `gorm:"column:page_uuid"`
	MerchPageId int       `gorm:"column:merchpage_id"`
	BookingId   int       `gorm:"column:booking_id"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

func (m *MerchpageClient) TableName() string {
	return "merchpage_client"
}

type IMerchpageClientRepository interface {
	Get(id int) *MerchpageClient
	GetByGuid(guid string) *MerchpageClient
	Save(data *MerchpageClient) *MerchpageClient
}

type MerchpageClientRepository struct {
	BaseRepository
}

func NewMerchpageClientRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *MerchpageClientRepository {

	rep := &MerchpageClientRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *MerchpageClientRepository) Save(data *MerchpageClient) *MerchpageClient {

	ormDb := m.GetConnection()

	if data.Id == 0 {

		ormDb.Create(data)
	} else {

		ormDb.Save(data)
	}

	return data
}

func (m *MerchpageClientRepository) Get(id int) *MerchpageClient {

	ormDb := m.GetConnection()

	var ret *MerchpageClient = &MerchpageClient{}

	notFound := ormDb.Where(id).First(ret).RecordNotFound()

	if notFound {
		return nil
	} else {
		return ret
	}
}

func (m *MerchpageClientRepository) GetByGuid(guid string) *MerchpageClient {

	ormDb := m.GetConnection()

	var ret *MerchpageClient = &MerchpageClient{}

	notFound := ormDb.Where("page_uuid=?", guid).First(ret).RecordNotFound()

	if notFound {
		return nil
	} else {
		return ret
	}
}
