package repository

const (
	EanHotelIdStart int = 100000000
)

type EanAllocation struct {
	EanHotelId int   `gorm:"primary_key;column:eanhotelid"`
	ClarifiId  int64 `gorm:"column:clarifiid"`
}

func (m *EanAllocation) TableName() string {
	return "ean_allocation"
}

type IEanAllocationRepository interface {
	AllocateNewEan(systemHotelId int64) *EanAllocation
	Save(item *EanAllocation) *EanAllocation
	Get(eanHotelId int) *EanAllocation
}

type EanAllocationRepository struct {
	BaseRepository
}

func NewEanAllocationRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *EanAllocationRepository {

	rep := &EanAllocationRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *EanAllocationRepository) AllocateNewEan(systemHotelId int64) *EanAllocation {

	ormDb := m.GetConnection()

	tx := ormDb.Begin()

	var latestEanAllocation EanAllocation

	err := tx.Raw(`select a.EanHotelId, a.ClarifiId from ean_allocation as a 
	where a.EanHotelId in (select max(b.EanHotelId) from ean_allocation as b)`).
		Scan(&latestEanAllocation)

	if err.Error != nil {

		latestEanAllocation.EanHotelId = EanHotelIdStart
		latestEanAllocation.ClarifiId = systemHotelId
	} else {

		latestEanAllocation.EanHotelId++
		latestEanAllocation.ClarifiId = systemHotelId
	}

	ormDb.Create(&latestEanAllocation)

	tx.Commit()

	return &latestEanAllocation
}

func (m *EanAllocationRepository) Save(item *EanAllocation) *EanAllocation {

	ormDb := m.GetConnection()

	if m.Get(item.EanHotelId) == nil {
		ormDb.Create(item)
	} else {
		ormDb.Save(item)
	}

	return item
}

func (m *EanAllocationRepository) Get(eanHotelId int) *EanAllocation {

	ormDb := m.GetConnection()

	var item *EanAllocation = &EanAllocation{}

	notFound := ormDb.Where(eanHotelId).First(item).RecordNotFound()

	if notFound {
		return nil
	} else {
		return item
	}
}
