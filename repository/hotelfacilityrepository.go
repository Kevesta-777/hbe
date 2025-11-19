package repository

type HotelFacility struct {
	Id       int    `gorm:"primary_key;column:id"`
	Code     string `gorm:"column:code"`
	Name     string `gorm:"column:name"`
	HasValue bool   `gorm:"column:has_value"`
}

func (m *HotelFacility) TableName() string {
	return "hotelfacility"
}

type HotelFacilityGroup struct {
	Id        int    `gorm:"primary_key;column:id"`
	Name      string `gorm:"column:name"`
	SortIndex int    `gorm:"column:sort_index"`
}

func (m *HotelFacilityGroup) TableName() string {
	return "hotelfacilitygroup"
}

type HotelFacilityGroupFacilityCode struct {
	FacilityGroupId int    `gorm:"column:facilitygroup_id"`
	FacilityCode    string `gorm:"column:facility_code"`
}

type IHotelFacilityRepository interface {
	Save(item *HotelFacility) *HotelFacility
	GetByCode(code string) *HotelFacility

	MapAllGroupByCode() map[string]int

	ListSortedGroups() []*HotelFacilityGroup
}

type HotelFacilityRepository struct {
	BaseRepository
}

func NewHotelFacilityRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *HotelFacilityRepository {

	rep := &HotelFacilityRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *HotelFacilityRepository) Save(item *HotelFacility) *HotelFacility {

	ormDb := m.GetConnection()

	if item.Id > 0 {
		ormDb.Save(item)
	} else {
		ormDb.Create(item)
	}

	return item
}

func (m *HotelFacilityRepository) ListSortedGroups() []*HotelFacilityGroup {

	ormDb := m.GetConnection()

	var items []*HotelFacilityGroup

	ormDb.Order("sort_index").Find(&items)

	return items
}

func (m *HotelFacilityRepository) GetByCode(code string) *HotelFacility {

	ormDb := m.GetConnection()

	var items []*HotelFacility

	ormDb.Where("code = ?", code).Find(&items)

	if len(items) > 0 {
		return items[0]
	}

	return nil
}

func (m *HotelFacilityRepository) MapAllGroupByCode() map[string]int {

	ormDb := m.GetConnection()

	var items []*HotelFacilityGroupFacilityCode

	ormDb.Raw(`
		select hfg_f.facilitygroup_id, hf.code as facility_code
		from hotelfacilitygroup_facility hfg_f
			join hotelfacility hf on hfg_f.facility_id = hf.id
	`).Find(&items)

	result := map[string]int{}

	for _, item := range items {

		result[item.FacilityCode] = item.FacilityGroupId
	}

	return result
}