package repository

type Parentregion struct {
	RegionId         int64  `gorm:"column:RegionID"`
	RegionType       string `gorm:"column:RegionType"`
	RegionName       string `gorm:"column:RegionName"`
	ParentRegionId   int64  `gorm:"column:ParentRegionID"`
	ParentRegionName string `gorm:"column:ParentRegionName"`
	City             string `gorm:"column:City"`
	Country          string `gorm:"column:Country"`
	State            string `gorm:"column:State"`
}

func (m *Parentregion) TableName() string {
	return "parentregionlist"
}

type IParentregionRepository interface {
	ListParentregionWithoutHotels(regionType, parentRegionType []string) []*Parentregion
}

type ParentregionRepository struct {
	BaseRepository
}

func NewParentregionRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *ParentregionRepository {

	rep := &ParentregionRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *ParentregionRepository) ListParentregionWithoutHotels(regionTypes, parentRegionTypes []string) []*Parentregion {

	ormDb := m.GetConnection()

	var parentRegions []*Parentregion

	ormDb.Table("parentregionlist").Select(`parentregionlist.*, EXTRACT_ADDRESS_PART_EXT(parentregionlist."RegionNameLong",'City') as "City", EXTRACT_ADDRESS_PART(parentregionlist."RegionNameLong",'Country') as "Country", EXTRACT_ADDRESS_PART(parentregionlist."RegionNameLong",'StateProvince') AS "State"`).
		Where(`parentregionlist."RegionType" in (?) and parentregionlist."ParentRegionType" in (?) /*and parentregionlist."RegionName" like '%Strip%'*/ and
		  not exists(
		        select *
		        from regioneanhotelidmapping
		        where "RegionID" = parentregionlist."RegionID"
		      )
		`, regionTypes, parentRegionTypes).
		Find(&parentRegions)

	return parentRegions
}
