package repository

import (
	"fmt"
	"time"
)

type DestinationImage struct {
	Id                  int       `gorm:"primary_key;column:id"`
	CountryCode         string    `gorm:"column:country_code,omitempty"`
	CityName            string    `gorm:"column:city_name,omitempty"`
	DestinationImageUrl string    `gorm:"column:destination_image_url"`
	CreatedAt           time.Time `gorm:"column:created_at"`
}

func (m *DestinationImage) TableName() string {
	return "destination_image"
}

type IDestinationImageRepository interface {
	Get(country string, city string, hotelImage string, hotelId int) *DestinationImage
	ListByHotelId(country string, hotelId int) []*DestinationImage
}

type DestinationImageRepository struct {
	BaseRepository
}

func NewDestinationImageRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *DestinationImageRepository {

	rep := &DestinationImageRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *DestinationImageRepository) Get(country string, city string, hotelImage string, hotelId int) *DestinationImage {
	fmt.Println("country string, city", country, city, hotelImage)
	ormDb := m.GetConnection()

	var ret DestinationImage

	recordNotFound := true
	if city == "" {
		if country != "" {
			destImagesByHotelId := m.ListByHotelId(country, hotelId)
			if destImagesByHotelId != nil && len(destImagesByHotelId) > 0 {
				return destImagesByHotelId[0]
			}

			recordNotFound = ormDb.Where("country_code = ? and city_name is null", country).First(&ret).RecordNotFound()
		}
	} else {
		recordNotFound = ormDb.Where("country_code = ? and city_name like ?", country, city+"%").Order("city_name").First(&ret).RecordNotFound()
		if recordNotFound {
			destImagesByHotelId := m.ListByHotelId(country, hotelId)
			if destImagesByHotelId != nil && len(destImagesByHotelId) > 0 {
				return destImagesByHotelId[0]
			}

			if hotelImage != "" {
				return &DestinationImage{
					DestinationImageUrl: hotelImage,
				}
			}
			recordNotFound = ormDb.Where("country_code = ? and city_name is null", country).First(&ret).RecordNotFound()
		}
	}

	if recordNotFound {
		ormDb.Where("country_code is null and city_name is null").First(&ret).RecordNotFound()
		return &ret
	} else {
		return &ret
	}
}

func (m DestinationImageRepository) ListByHotelId(country string, hotelId int) []*DestinationImage {

	ormDb := m.GetConnection()

	var destinationImages []*DestinationImage

	if hotelId == 0 {
		return []*DestinationImage{}
	}

	ormDb.Raw(
		`
				select di.*
				from destination_image di
					join
					(
						select distinct lcase(a."Destination") as destination_name
						from autocomplete a
							join 
							(
								select distinct "RegionID" as region_id
								from regioneanhotelidmapping 
								where "EANHotelID" = ? 
							) r on a."RegionID" = r.region_id
					) d on di.city_name like d.destination_name || '%'
				where di.country_code = ?
				order by di.level_index desc, di.city_name
		`, hotelId, country,
	).Find(&destinationImages)

	return destinationImages
}
