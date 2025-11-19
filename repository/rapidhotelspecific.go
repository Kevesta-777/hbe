package repository

import (
	"time"
)

type RapidHotelSpecific struct {
	HotelId                    int64     `json:"hotelId" gorm:"column:rapid_hotel_id"`
	CheckInInstructions        string    `json:"checkInInstructions" gorm:"column:check_in_instructions"`
	SpecialCheckInInstructions string    `json:"specialCheckInInstructions" gorm:"column:special_check_in_instructions"`
	Notes                      string    `json:"notes" gorm:"column:notes"`
	PoliciesText               string    `json:"policyText" gorm:"column:policy_text"`
	FeesText                   string    `json:"feeText" gorm:"column:fee_text"`
	TripadvisorId              int64     `json:"tripadvisorId" gorm:"column:tripadvisor_id"`
	Rating                     float64   `json:"rating" gorm:"column:rating"`
	Counting                   int       `json:"counting" gorm:"column:counting"`
	RatingImageUrl             string    `json:"ratingImageUrl" gorm:"column:rating_image_url"`
	CreatedAt                  time.Time `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt                  time.Time `json:"updatedAt" gorm:"column:updated_at"`
}

func (m *RapidHotelSpecific) TableName() string {
	return "rapidhotelspecific"
}

type IRapidHotelSpecificRepository interface {
	//Save(data *RapidHotelSpecific) error
	//Get(hotelId int64) *RapidHotelSpecific
}

type RapidHotelSpecificRepository struct {
	BaseRepository
}

func NewRapidHotelSpecificRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *RapidHotelSpecificRepository {

	rep := &RapidHotelSpecificRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

/*
func (m *RapidHotelSpecificRepository) Save(data *RapidHotelSpecific) error {

	ormDb := m.GetConnection()
	var temp RapidHotelSpecific
	return ormDb.Where(&RapidHotelSpecific{
		HotelId: data.HotelId,
	}).Assign(data).FirstOrCreate(&temp).Error
}

func (m *RapidHotelSpecificRepository) Get(hotelId int64) *RapidHotelSpecific {
	ormDb := m.GetConnection()

	var result RapidHotelSpecific

	if ormDb.Where("rapid_hotel_id=?", hotelId).First(&result).RecordNotFound() {
		return nil
	} else {
		return &result
	}
}
*/
