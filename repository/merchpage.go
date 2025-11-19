package repository

import (
	"fmt"
	"strconv"
	"time"
)

type Merchpage struct {
	Id                int       `gorm:"primary_key;column:id"`
	PageUuid          string    `gorm:"column:page_uuid"`
	AgencyCreatedById int       `gorm:"column:agency_created_by_id"`
	UserCreatedById   int       `gorm:"column:user_created_by_id"`
	PageDetails       string    `gorm:"column:page_details"`
	PageName          string    `gorm:"column:page_name"`
	UpdatedAt         time.Time `gorm:"column:updated_at"`
	CreatedAt         time.Time `gorm:"column:created_at"`
}

type MerchHotel struct {
	Id   int    `gorm:"primary_key;column:id"`
	Name string `gorm:"column:hotel_name"`
}

type MerchHotelWithAddress struct {
	Id      int    `gorm:"primary_key;column:id"`
	Name    string `gorm:"column:hotel_name"`
	Address string `gorm:"column:hotel_address"`
}

func (m *Merchpage) TableName() string {
	return "merchpage"
}

type IMerchpageRepository interface {
	IBaseRepository
	Get(merchpageId int) *Merchpage
	GetByGuid(guid string) *Merchpage
	GetList() []*Merchpage
	SearchMerchHotels(searchString string) []*MerchHotel
	SearchMerchHotelsWithAddress(searchString string) []*MerchHotelWithAddress
	Save(merchPage *Merchpage) *Merchpage
	DeleteMerchpage(id int) (err error)
}

type MerchpageRepository struct {
	BaseRepository
}

func (m *MerchpageRepository) Save(merchpage *Merchpage) *Merchpage {

	ormDb := m.GetConnection()
	currentRecord := m.Get(merchpage.Id)

	if currentRecord == nil {
		ormDb.Create(merchpage)
	} else {
		ormDb.Save(merchpage)
	}

	return merchpage
}

func (m *MerchpageRepository) DeleteMerchpage(id int) (err error) {

	ormDb := m.GetConnection()
	err = ormDb.Where(id).Delete(&Merchpage{}).Error
	return
}

func NewMerchpageRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *MerchpageRepository {

	rep := &MerchpageRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *MerchpageRepository) Get(merchpageId int) *Merchpage {
	ormDb := m.GetConnection()

	var merchpage *Merchpage = &Merchpage{}

	notFound := ormDb.Where(`"id"=?`, merchpageId).First(merchpage).RecordNotFound()

	if notFound {
		return nil
	} else {
		return merchpage
	}
}

func (m *MerchpageRepository) GetByGuid(guid string) *Merchpage {
	ormDb := m.GetConnection()

	var merchpage *Merchpage = &Merchpage{}

	notFound := ormDb.Where(`"page_uuid"=?`, guid).First(merchpage).RecordNotFound()

	if notFound {
		return nil
	} else {
		return merchpage
	}
}

func (m *MerchpageRepository) GetList() []*Merchpage {
	ormDb := m.GetConnection()

	var merchpages []*Merchpage

	ormDb.Find(&merchpages)

	return merchpages
}

func (m *MerchpageRepository) SearchMerchHotels(searchString string) []*MerchHotel {
	ormDb := m.GetConnection()

	var hotels []*MerchHotel

	searchInt, err := strconv.ParseInt(searchString, 10, 32)
	fmt.Println("searchInt:", searchInt)
	if err == nil {
		ormDb.Raw(`
		select distinct activepropertylist."EANHotelID" as id, activepropertylist."Name" as hotel_name
		from activepropertylist
			join hotelprovidermapping hp on cast(activepropertylist."EANHotelID" as varchar(20)) = hp.rr_provider_hotel_id
		        			and hp.provider_id = 1 and hp.status = 1
			join hotelprovidermapping hpb on hp.mapping_id = hpb.mapping_id
		        		    and hpb.provider_id = 18 and hpb.status = 1
		where activepropertylist."EANHotelID" = ?
	`, searchString).Limit(20).Find(&hotels)
	} else {
		ormDb.Raw(`
		select distinct activepropertylist."EANHotelID" as id, activepropertylist."Name" as hotel_name, ts_rank_cd(activepropertylist.search_tsv, q, 32) as rank
		from activepropertylist
			join hotelprovidermapping hp on cast(activepropertylist."EANHotelID" as varchar(20)) = hp.rr_provider_hotel_id
			join hotelprovidermapping hpb on hp.mapping_id = hpb.mapping_id
			join to_tsquery(
					'english',
					regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
				) AS q on activepropertylist.search_tsv @@ q
		where
			hpb.provider_id = 18 and
			hpb.status = 1 and
			hp.provider_id = 1 and
			hp.status = 1
		order by rank
	`, searchString).Limit(20).Find(&hotels)
	}

	return hotels
}

func (m *MerchpageRepository) SearchMerchHotelsWithAddress(searchString string) []*MerchHotelWithAddress {
	ormDb := m.GetConnection()

	var hotels []*MerchHotelWithAddress

	searchInt, err := strconv.ParseInt(searchString, 10, 32)
	fmt.Println("searchInt:", searchInt)
	if err == nil {
		ormDb.Raw(`
		select distinct activepropertylist."EANHotelID" as id, activepropertylist."Name" as hotel_name, activepropertylist."Address1" as hotel_address
		from activepropertylist
			join hotelprovidermapping hp on cast(activepropertylist."EANHotelID" as varchar(20)) = hp.rr_provider_hotel_id
		        			and hp.provider_id = 1 and hp.status = 1
			join hotelprovidermapping hpb on hp.mapping_id = hpb.mapping_id
		        		    and hpb.provider_id = 18 and hpb.status = 1
		where activepropertylist."EANHotelID" = ?
	`, searchString).Limit(20).Find(&hotels)
	} else {
		ormDb.Raw(`
		select distinct activepropertylist."EANHotelID" as id, activepropertylist."Name" as hotel_name, activepropertylist."Address1" as hotel_address, ts_rank_cd(activepropertylist.search_tsv, q, 32) as rank
		from activepropertylist
			join hotelprovidermapping hp on cast(activepropertylist."EANHotelID" as varchar(20)) = hp.rr_provider_hotel_id
			join hotelprovidermapping hpb on hp.mapping_id = hpb.mapping_id
			join to_tsquery(
					'english',
					regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
				) AS q on activepropertylist.search_tsv @@ q
		where
			hpb.provider_id = 18 and
			hpb.status = 1 and
			hp.provider_id = 1 and
			hp.status = 1
		order by rank
	`, searchString).Limit(20).Find(&hotels)
	}

	return hotels
}

/*
func (m *MerchpageRepository) SearchMerchHotels(searchString string) []*MerchHotel {
	ormDb := m.GetConnection()

	var hotels []*MerchHotel
	ormDb.Raw(`select distinct activepropertylist."EANHotelID" as id, activepropertylist."Name" as hotel_name  from activepropertylist
			   join hotelprovidermapping hp
			   on activepropertylist."EANHotelID"::text = hp.provider_hotel_id
			   join hotelprovidermapping hpb
			   on hp.mapping_id = hpb.mapping_id
			   where
			   hpb.provider_id::numeric = 18 and
			   hpb.status = 1 and
			   hp.provider_id::numeric = 1 and
			   hp.status = 1 and
			   "Name" ilike ?`, "%"+searchString+"%").Limit(20).Find(&hotels)

	return hotels
}

*/
