package repository

type HotelAccessibilityGroup struct {
	Id        int    `gorm:"primary_key;column:id"`
	Name      string `gorm:"column:name"`
	SortIndex int    `gorm:"column:sort_index"`
}

func (m *HotelAccessibilityGroup) TableName() string {
	return "hotelaccessibilitygroup"
}

type HotelAccessibilityGroupFacilityCode struct {
	AccessibilityGroupId int    `gorm:"column:accessibilitygroup_id"`
	FacilityCode         string `gorm:"column:facility_code"`
}

type IHotelAccessibilityRepository interface {
	MapAllGroupByCode() map[string]int
	ListSortedGroups() []*HotelAccessibilityGroup
}

type HotelAccessibilityRepository struct {
	BaseRepository
}

func NewHotelAccessibilityRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *HotelAccessibilityRepository {

	rep := &HotelAccessibilityRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *HotelAccessibilityRepository) ListSortedGroups() []*HotelAccessibilityGroup {

	ormDb := m.GetConnection()

	var items []*HotelAccessibilityGroup

	ormDb.Order("sort_index").Find(&items)

	return items
}

func (m *HotelAccessibilityRepository) MapAllGroupByCode() map[string]int {

	ormDb := m.GetConnection()

	var items []*HotelAccessibilityGroupFacilityCode

	ormDb.Raw(`
		select hfg_a.accessibilitygroup_id, hf.code as facility_code
		from hotelaccessibilitygroup_facility hfg_a
			join hotelfacility hf on hfg_a.facility_id = hf.id
	`).Find(&items)

	result := map[string]int{}

	for _, item := range items {

		result[item.FacilityCode] = item.AccessibilityGroupId
	}

	return result
}
