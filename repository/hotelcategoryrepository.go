package repository

type HotelCategory struct {
	Id       int    `gorm:"primary_key;column:id"`
	Code     string `gorm:"column:code"`
	Name     string `gorm:"column:name"`
}

func (m *HotelCategory) TableName() string {
	return "hotelcategory"
}

type HotelCategoryGroup struct {
	Id        int    `gorm:"primary_key;column:id"`
	Name      string `gorm:"column:name"`
	SortIndex int    `gorm:"column:sort_index"`
}

func (m *HotelCategoryGroup) TableName() string {
	return "hotelcategorygroup"
}

type HotelCategoryGroupCategoryCode struct {
	CategoryGroupId int    `gorm:"column:categorygroup_id"`
	CategoryCode    string `gorm:"column:category_code"`
}

type IHotelCategoryRepository interface {
	Save(item *HotelCategory) *HotelCategory
	GetByCode(code string) *HotelCategory

	MapAllGroupByCode() map[string]int

	ListSortedGroups() []*HotelCategoryGroup
}

type HotelCategoryRepository struct {
	BaseRepository
}

func NewHotelCategoryRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *HotelCategoryRepository {

	rep := &HotelCategoryRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *HotelCategoryRepository) Save(item *HotelCategory) *HotelCategory {

	ormDb := m.GetConnection()

	if item.Id > 0 {
		ormDb.Save(item)
	} else {
		ormDb.Create(item)
	}

	return item
}

func (m *HotelCategoryRepository) ListSortedGroups() []*HotelCategoryGroup {

	ormDb := m.GetConnection()

	var items []*HotelCategoryGroup

	ormDb.Order("sort_index").Find(&items)

	return items
}

func (m *HotelCategoryRepository) GetByCode(code string) *HotelCategory {

	ormDb := m.GetConnection()

	var items []*HotelCategory

	ormDb.Where("code = ?", code).Find(&items)

	if len(items) > 0 {
		return items[0]
	}

	return nil
}

func (m *HotelCategoryRepository) MapAllGroupByCode() map[string]int {

	ormDb := m.GetConnection()

	var items []*HotelCategoryGroupCategoryCode

	ormDb.Raw(`
		select hfg_f.categorygroup_id, hf.code as category_code
		from hotelcategorygroup_category hfg_f
			join hotelcategory hf on hfg_f.category_id = hf.id
	`).Find(&items)

	result := map[string]int{}

	for _, item := range items {

		result[item.CategoryCode] = item.CategoryGroupId
	}

	return result
}