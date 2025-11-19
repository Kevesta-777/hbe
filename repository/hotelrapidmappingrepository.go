package repository

type HotelRapidMapping struct {
	HotelId      int `gorm:"column:EANHotelId"`
	RapidHotelId int `gorm:"column:ExpediaHotelId"`
}

func (m *HotelRapidMapping) TableName() string {
	return "eantoexpediaidmapping"
}

type HotelRapidMappingLocal struct {
	HotelRapidMapping

	MappingTableName string `gorm:"-"`
}

func (m *HotelRapidMappingLocal) TableName() string {

	if m.MappingTableName == "" {
		return m.HotelRapidMapping.TableName()
	}

	return m.MappingTableName
}

type IHotelRapidMappingRepository interface {
	ListByHotelId(hotelId int) []*HotelRapidMapping
	ListByRapidId(rapidHotelId int) []*HotelRapidMapping

	ListAll() []*HotelRapidMapping
	ListCustom() []*HotelRapidMapping

	Create(mappings []*HotelRapidMappingLocal)
}

type HotelRapidMappingRepository struct {
	BaseRepository
}

func NewHotelRapidMappingRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *HotelRapidMappingRepository {

	rep := &HotelRapidMappingRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *HotelRapidMappingRepository) ListByHotelId(hotelId int) []*HotelRapidMapping {

	ormDb := m.GetConnection()

	var hotelRapidMappings []*HotelRapidMapping

	ormDb.Where(`"EANHotelId" = ?`, hotelId).Find(&hotelRapidMappings)

	return hotelRapidMappings
}

func (m *HotelRapidMappingRepository) ListByRapidId(rapidHotelId int) []*HotelRapidMapping {

	ormDb := m.GetConnection()

	var hotelRapidMappings []*HotelRapidMapping

	ormDb.Where(`"ExpediaHotelId" = ?`, rapidHotelId).Find(&hotelRapidMappings)

	return hotelRapidMappings
}

func(m *HotelRapidMappingRepository) ListAll() []*HotelRapidMapping {

	ormDb := m.GetConnection()

	var hotelRapidMappings []*HotelRapidMapping

	ormDb.Find(&hotelRapidMappings)

	return hotelRapidMappings
}

func(m *HotelRapidMappingRepository) ListCustom() []*HotelRapidMapping {


	ormDb := m.GetConnection()

	var hotelRapidMappings []*HotelRapidMapping

	ormDb.Raw(`
			select m.* 
			from eantoexpediaidmapping m
				join activepropertylist apl on m."EANHotelId" = apl."EANHotelID"
			where apl."TimeStamp" > '2020-08-26'
	`).Find(&hotelRapidMappings)

	return hotelRapidMappings
}


func (m *HotelRapidMappingRepository) Create(mappings []*HotelRapidMappingLocal) {

	ormDb := m.GetConnection()

	for _, mapping := range mappings {
		ormDb.Create(mapping)
	}
}