package repository

type HotelId struct {
	Id int `gorm:"column:hotelid"`
}

type IMappingUtilsRepository interface {
	ListCaseAHotelIds() []*HotelId
	ListCaseBHotelIds() []*HotelId
}

type MappingUtilsRepository struct {
	BaseRepository
}

func NewMappingUtilsRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *MappingUtilsRepository {

	rep := &MappingUtilsRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *MappingUtilsRepository) ListCaseAHotelIds() []*HotelId {

	ormDb := m.GetConnection()

	var hotelIds []*HotelId

	ormDb.Raw(`
		select h."EANHotelID" as HotelId
		from activepropertylist h
			left outer join clarifi_propertymapping c_p on 
				cast(h."EANHotelID" as varchar(20)) = c_p."SupplierId" and c_p."ProviderId" = 1 and c_p."IsEnabled"
		where c_p."ClarifiId" is null
	`).Find(&hotelIds)

	return hotelIds
}

func (m *MappingUtilsRepository) ListCaseBHotelIds() []*HotelId {

	ormDb := m.GetConnection()

	var hotelIds []*HotelId

	ormDb.Raw(`
		select distinct h."EANHotelID" as HotelId
		from activepropertylist h
			join ean_allocation e_all on h."EANHotelID" = e_all.eanhotelid
			join clarifi_propertymapping c_p on 
				cast(h."EANHotelID" as varchar(20)) = c_p."SupplierId" and c_p."ProviderId" = 1 and c_p."IsEnabled"
		where
		not exists (
		 select * 
		 from clarifi_propertymapping c_p1
		 where c_p."ClarifiId" = c_p1."ClarifiId" and c_p1."ProviderId" != 1 and c_p1."IsEnabled"
		)
	`).Find(&hotelIds)

	return hotelIds
}
