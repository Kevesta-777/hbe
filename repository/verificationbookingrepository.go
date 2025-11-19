package repository

import (
	"time"
)

type VerifiedBooking struct {
	Id               int       `gorm:"column:id"`
	UnicaId          int       `gorm:"column:unica_id"`
	BookingRef       string    `gorm:"column:booking_ref"`
	ProviderId       int       `gorm:"column:provider_id"`
	ProviderHotelId  string    `gorm:"column:provider_hotel_id"`
	CheckIn          time.Time `gorm:"column:check_in"`
	CheckOut         time.Time `gorm:"column:check_out"`
	IsCorrectMapping bool      `gorm:"column:is_correct_mapping"`
	RrVerified       bool      `gorm:"column:rr_verified"`
	Comment          string    `gorm:"column:comment"`
	CreatedAt        time.Time `gorm:"column:created_at"`
}

type VerifiedBookingForRead struct {
	Id               int       `gorm:"column:id"`
	UnicaId          int       `gorm:"column:unica_id"`
	BookingRef       string    `gorm:"column:booking_ref"`
	ProviderId       int       `gorm:"column:provider_id"`
	ProviderHotelId  string    `gorm:"column:provider_hotel_id"`
	CheckIn          time.Time `gorm:"column:check_in"`
	CheckOut         time.Time `gorm:"column:check_out"`
	IsCorrectMapping bool      `gorm:"column:is_correct_mapping"`
	RrVerified       bool      `gorm:"column:rr_verified"`
	Comment          string    `gorm:"column:comment"`
	Status           int       `gorm:"column:status"`
	CreatedAt        time.Time `gorm:"column:created_at"`
	ProviderName     string    `gorm:"column:providername"`
	BookingId        int       `gorm:"column:booking_id"`
}

func (m *VerifiedBooking) TableName() string {
	return "verification_booking"
}

type VerifiedFile struct {
	Id        int       `gorm:"column:id"`
	Filename  string    `gorm:"column:file_name"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (m *VerifiedFile) TableName() string {
	return "verification_file"
}

type IVerificationBookingRepository interface {
	List(limit, offset int, rrVerified bool) ([]*VerifiedBookingForRead, int, error)
	Get(id int) *VerifiedBookingForRead
	Create(verificationbooking *VerifiedBooking) *VerifiedBookingForRead
	Update(verificationbooking *VerifiedBooking) *VerifiedBookingForRead
	SaveVerifiedBooking(verificationBooking *VerifiedBooking) *VerifiedBooking
	SaveVerifiedFile(verificationBooking *VerifiedFile) *VerifiedFile
	IsExistVerifiedFile(fileName string) bool
}

type VerificationBookingRepository struct {
	BaseRepository
}

func NewVerificationBookingRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *VerificationBookingRepository {

	rep := &VerificationBookingRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *VerificationBookingRepository) List(limit, offset int, rrVerified bool) ([]*VerifiedBookingForRead, int, error) {

	db := m.GetConnection()

	var verificationbookings []*VerifiedBookingForRead

	var count SingleCounter
	var err error

	db.Raw(`
	select count(*) as counter
	from verification_booking
	where rr_verified = ?
	`, rrVerified).Find(&count)

	err = db.Limit(limit).Offset(offset).Order("verification_booking.check_in").Raw(`
		select verification_booking.*, providers.name as providername, bookings.id as booking_id, bookings.status as status
		from verification_booking
		left join providers on verification_booking.provider_id = providers.id
		left outer join bookings on verification_booking.booking_ref = bookings.booking_ref
		where rr_verified = ?
		`, rrVerified).Find(&verificationbookings).Error

	return verificationbookings, count.Counter, err
}

func (m *VerificationBookingRepository) Get(id int) *VerifiedBookingForRead {
	db := m.GetConnection()

	verificationbooking := &VerifiedBookingForRead{}
	notFound := db.Raw(`
	select verification_booking.*, providers.name as providername, bookings.id as booking_id
	from verification_booking
	left join providers on verification_booking.provider_id = providers.id
	left outer join bookings on verification_booking.booking_ref = bookings.booking_ref
	where verification_booking.id = ?
	`, id).Scan(verificationbooking).RecordNotFound()

	if notFound {
		return nil
	} else {
		return verificationbooking
	}
}

func (m *VerificationBookingRepository) Create(verificationbooking *VerifiedBooking) *VerifiedBookingForRead {

	ormDb := m.GetConnection()

	cb := &VerifiedBooking{
		UnicaId:          verificationbooking.UnicaId,
		BookingRef:       verificationbooking.BookingRef,
		ProviderId:       verificationbooking.ProviderId,
		ProviderHotelId:  verificationbooking.ProviderHotelId,
		CheckIn:          verificationbooking.CheckIn,
		CheckOut:         verificationbooking.CheckOut,
		IsCorrectMapping: verificationbooking.IsCorrectMapping,
		RrVerified:       verificationbooking.RrVerified,
		Comment:          verificationbooking.Comment,
		CreatedAt:        verificationbooking.CreatedAt,
	}

	ormDb.Model(VerifiedBooking{}).Create(&cb)

	new_verificationbooking := m.Get(cb.Id)
	return new_verificationbooking
}

func (m *VerificationBookingRepository) Update(verificationbooking *VerifiedBooking) *VerifiedBookingForRead {

	ormDb := m.GetConnection()

	cb := &VerifiedBooking{
		Id:               verificationbooking.Id,
		UnicaId:          verificationbooking.UnicaId,
		BookingRef:       verificationbooking.BookingRef,
		ProviderId:       verificationbooking.ProviderId,
		ProviderHotelId:  verificationbooking.ProviderHotelId,
		CheckIn:          verificationbooking.CheckIn,
		CheckOut:         verificationbooking.CheckOut,
		IsCorrectMapping: verificationbooking.IsCorrectMapping,
		RrVerified:       verificationbooking.RrVerified,
		Comment:          verificationbooking.Comment,
		CreatedAt:        verificationbooking.CreatedAt,
	}

	ormDb.Model(VerifiedBooking{}).Save(&cb)

	return m.Get(cb.Id)
}

func (m *VerificationBookingRepository) SaveVerifiedBooking(verificationBooking *VerifiedBooking) *VerifiedBooking {

	ormDb := m.GetConnection()

	if verificationBooking.Id == 0 {

		ormDb.Create(verificationBooking)
	} else {

		ormDb.Save(verificationBooking)
	}

	return verificationBooking
}

func (m *VerificationBookingRepository) SaveVerifiedFile(verificationFile *VerifiedFile) *VerifiedFile {

	ormDb := m.GetConnection()

	if verificationFile.Id == 0 {

		ormDb.Create(verificationFile)
	} else {

		ormDb.Save(verificationFile)
	}

	return verificationFile
}

func (m *VerificationBookingRepository) IsExistVerifiedFile(fileName string) bool {

	ormDb := m.GetConnection()

	verifiedFile := &VerifiedFile{}
	notFound := ormDb.Raw(`
	select *
	from verification_file
	where file_name = ?
	`, fileName).Scan(verifiedFile).RecordNotFound()

	if !notFound {
		return true
	}

	return false
}
