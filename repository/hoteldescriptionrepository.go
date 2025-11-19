package repository

type HotelDescription struct {
	HotelId             int    `gorm:"primary_key;column:EANHotelID"`
	LanguageCode        string `gorm:"column:LanguageCode"`
	PropertyDescription string `gorm:"column:PropertyDescription"`
}

func (m *HotelDescription) TableName() string {
	return "propertydescriptionlist"
}

type IHotelDescriptionRepository interface {
	Get(hotelId int) *HotelDescription
	Save(description *HotelDescription) *HotelDescription
}

type HotelDescriptionRepository struct {
	BaseRepository
}

func NewHotelDescriptionRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *HotelDescriptionRepository {

	rep := &HotelDescriptionRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *HotelDescriptionRepository) Get(hotelId int) *HotelDescription {

	ormDb := m.GetConnection()

	var description *HotelDescription = &HotelDescription{}

	notFound := ormDb.Where(hotelId).First(description).RecordNotFound()

	if notFound {
		return nil
	} else {
		return description
	}
}

func (m *HotelDescriptionRepository) Save(item *HotelDescription) *HotelDescription {

	ormDb := m.GetConnection()

	if m.Get(item.HotelId) == nil {

		ormDb.Create(item)
	} else {

		ormDb.Save(item)
	}

	return item
}
