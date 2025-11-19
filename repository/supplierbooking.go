package repository

import "time"

type SupplierBooking struct {
	Id          int    `json:"id"`
	ProviderId  int    `json:"provider_id"`
	Ref         string `json:"ref"`
	InternalRef string `json:"internal_ref"`

	CheckIn     time.Time `json:"check_in"`
	CheckOut    time.Time `json:"check_out"`
	BookingDate time.Time `json:"booking_date"`

	HotelSupplierRef string `json:"hotel_supplier_ref"`
	HotelName        string `json:"hotel_name"`
	CityName         string `json:"city_name"`

	StatusRaw string `json:"status_raw"`
	Status    int    `json:"status"`

	NoRooms int `json:"no_rooms"`

	Total            float32   `json:"total"`
	Refunded         float32   `json:"refunded"`
	Currency         string    `json:"currency"`
	FreeCancellation string    `json:"freeCancellation"`
	CancelPolicies   string    `json:"cancelPolicies"`
	Detail           string    `json:"-"  gorm:"detail"`
	UpdatedAt        time.Time `json:"updated_at" gorm:"updated_at"`

	ProviderName string `json:"providerName" gorm:"-"`

	BookingId              int `json:"booking_id"`
	ProfileId              int `json:"profile_id"`
	IsError                int `json:"is_error"`
	IsMismatchAmount       int `json:"is_mismatch_amount"`
	IsMismatchCancellation int `json:"is_mismatch_cancellation"`
}

func (m *SupplierBooking) TableName() string {
	return "supplierbookings"
}

type ISupplierBookingRepository interface {
	Get(id int) *SupplierBooking
	GetByReference(providerId int, ref string) *SupplierBooking
	Create(supplierBooking *SupplierBooking) *SupplierBooking
	Update(supplierBooking *SupplierBooking) *SupplierBooking
	Save(supplierBooking *SupplierBooking) *SupplierBooking
	UpdateUnmatchedBookings(providerId int) error
	UpdateIsError(providerId int) error
	UpdateIsMismatchAmount(providerId int) error
	UpdateIsMismatchCancellation(providerId int) error

	UpdateUnmatchedBooking(supplierBookingId int) error
	UpdateIsErrorIndividual(supplierBookingId int) error
	UpdateIsMismatchAmountIndividual(supplierBookingId int) error
	UpdateIsMismatchCancellationIndividual(supplierBookingId int) error
}

type SupplierBookingRepository struct {
	BaseRepository
}

func NewSupplierBookingRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *SupplierBookingRepository {

	rep := &SupplierBookingRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *SupplierBookingRepository) Get(id int) *SupplierBooking {

	ormDb := m.GetConnection()

	var booking *SupplierBooking = &SupplierBooking{}

	notFound := ormDb.Where(id).First(booking).RecordNotFound()

	if notFound {
		return nil
	} else {
		return booking
	}
}

func (m *SupplierBookingRepository) GetByReference(providerId int, ref string) *SupplierBooking {

	ormDb := m.GetConnection()

	var booking *SupplierBooking = &SupplierBooking{}

	notFound := ormDb.Where("ref=? and provider_id=?", ref, providerId).First(booking).RecordNotFound()

	if notFound {
		return nil
	} else {
		return booking
	}
}

func (m *SupplierBookingRepository) Save(item *SupplierBooking) *SupplierBooking {

	ormDb := m.GetConnection()
	item.UpdatedAt = time.Now()
	old := m.GetByReference(item.ProviderId, item.Ref)

	if old == nil {

		ormDb.Create(item)
	} else {
		item.Id = old.Id
		if old.BookingId != 0 {
			item.BookingId = old.BookingId
		}
		ormDb.Save(item)
	}

	return item
}

func (m *SupplierBookingRepository) Create(item *SupplierBooking) *SupplierBooking {

	ormDb := m.GetConnection()

	item.UpdatedAt = time.Now()
	ormDb.Create(item)

	return item
}

func (m *SupplierBookingRepository) Update(item *SupplierBooking) *SupplierBooking {

	ormDb := m.GetConnection()

	item.UpdatedAt = time.Now()
	ormDb.Save(item)

	return item
}

func (m *SupplierBookingRepository) UpdateUnmatchedBookings(providerId int) error {
	ormDb := m.GetConnection()
	err := ormDb.Exec(`update supplierbookings
						set   booking_id = bookings.id,
							  profile_id = bookings.profile_id,
							  updated_at = ?
						from  bookings	
						where supplierbookings.provider_id = ?  
						and   (supplierbookings.booking_id is null or booking_id = 0)
						and   bookings.provider_id = supplierbookings.provider_id
						and   supplierbookings.ref = bookings.booking_ref`, time.Now(), providerId)
	return err.Error
}

func (m *SupplierBookingRepository) UpdateUnmatchedBooking(supplierBookingId int) error {
	ormDb := m.GetConnection()
	err := ormDb.Exec(`update supplierbookings
						set   booking_id = bookings.id,
							  profile_id = bookings.profile_id,
							  updated_at = ?
						from  bookings	
						where supplierbookings.id = ?
						and   (supplierbookings.booking_id is null or supplierbookings.booking_id = 0)
						and   bookings.provider_id = supplierbookings.provider_id
						and   supplierbookings.ref = bookings.booking_ref`, time.Now(), supplierBookingId)
	return err.Error
}

func (m *SupplierBookingRepository) UpdateIsError(providerId int) error {

	ormDb := m.GetConnection()
	err := ormDb.Exec(`update supplierbookings
						set is_error = 0,
							updated_at = ?
						from  bookings
						where supplierbookings.provider_id = ? and supplierbookings.booking_id > 0 and is_error = 1
						and   bookings.provider_id = ? 
						and   supplierbookings.booking_id = bookings.id 
						and   (bookings.check_in = supplierbookings.check_in 
							and bookings.check_out = supplierbookings.check_out)`, time.Now(), providerId, providerId)
	if err.Error != nil {
		return err.Error
	}
	err = ormDb.Exec(`update supplierbookings
						set  is_error = 1,
							updated_at = ?
						from	 bookings
					  where  supplierbookings.provider_id = ? and supplierbookings.booking_id > 0 and is_error = 0
						and  bookings.provider_id = ? 
						and   supplierbookings.booking_id = bookings.id 
						and   (bookings.check_in != supplierbookings.check_in 
								or bookings.check_out != supplierbookings.check_out)`, time.Now(), providerId, providerId)
	return err.Error
}

func (m *SupplierBookingRepository) UpdateIsMismatchAmount(providerId int) error {

	ormDb := m.GetConnection()
	err := ormDb.Exec(`update supplierbookings
						set   is_mismatch_amount = 0,
							  updated_at = ?
						from  bookings
						where supplierbookings.provider_id = ? and supplierbookings.booking_id > 0 and is_mismatch_amount = 1
						and   bookings.provider_id = ? 
						and   supplierbookings.booking_id = bookings.id 
						and   (bookings.provider_total = supplierbookings.total)`, time.Now(), providerId, providerId)
	if err.Error != nil {
		return err.Error
	}
	err = ormDb.Exec(`update supplierbookings
					  set    is_mismatch_amount = 1,
							 updated_at = ?
					  from   bookings
					  where  supplierbookings.provider_id = ? and supplierbookings.booking_id > 0 and is_mismatch_amount = 0
						and  bookings.provider_id = ? 
						and  supplierbookings.booking_id = bookings.id 
						and  (bookings.provider_total != supplierbookings.total)`, time.Now(), providerId, providerId)
	return err.Error
}

func (m *SupplierBookingRepository) UpdateIsMismatchCancellation(providerId int) error {

	ormDb := m.GetConnection()
	err := ormDb.Exec(`update supplierbookings
						set is_mismatch_cancellation = 0,
							updated_at = ?
						from bookings
						where supplierbookings.provider_id = ? and supplierbookings.booking_id > 0 and is_mismatch_cancellation = 1
						and  bookings.provider_id = ? 
						and supplierbookings.booking_id = bookings.id 
						and (supplierbookings.free_cancellation = bookings.details->>'freeCancellation')`, time.Now(), providerId, providerId)
	if err.Error != nil {
		return err.Error
	}
	err = ormDb.Exec(`update supplierbookings
						set  is_mismatch_cancellation = 1,
							 updated_at = ?
						from bookings
						where supplierbookings.provider_id = ? and supplierbookings.booking_id > 0 and is_mismatch_cancellation = 0
						and   bookings.provider_id = ? 
						and supplierbookings.booking_id = bookings.id 
						and (supplierbookings.free_cancellation != bookings.details->>'freeCancellation')`, time.Now(), providerId, providerId)
	return err.Error
}

func (m *SupplierBookingRepository) UpdateIsErrorIndividual(supplierBookingId int) error {

	ormDb := m.GetConnection()
	err := ormDb.Exec(`update supplierbookings
						set is_error = 0,
							updated_at = ?
						from  bookings
						where supplierbookings.id = ? and supplierbookings.booking_id > 0 and is_error = 1
						and   bookings.provider_id = supplierbookings.provider_id 
						and   supplierbookings.booking_id = bookings.id 
						and   (bookings.check_in = supplierbookings.check_in 
							and bookings.check_out = supplierbookings.check_out)`, time.Now(), supplierBookingId)
	if err.Error != nil {
		return err.Error
	}
	err = ormDb.Exec(`update supplierbookings
						set  is_error = 1,
							 updated_at = ?
					   from	 bookings
					  where  supplierbookings.id = ? and supplierbookings.booking_id > 0 and is_error = 0
						and  bookings.provider_id = supplierbookings.provider_id 
						and   supplierbookings.booking_id = bookings.id 
						and   (bookings.check_in != supplierbookings.check_in 
								or bookings.check_out != supplierbookings.check_out)`, time.Now(), supplierBookingId)
	return err.Error
}

func (m *SupplierBookingRepository) UpdateIsMismatchAmountIndividual(supplierBookingId int) error {

	ormDb := m.GetConnection()
	err := ormDb.Exec(`update supplierbookings
						set   is_mismatch_amount = 0,
						      updated_at = ?
						from  bookings
						where supplierbookings.id = ? and supplierbookings.booking_id > 0 and is_mismatch_amount = 1
						and   bookings.provider_id = supplierbookings.provider_id
						and   supplierbookings.booking_id = bookings.id 
						and   (bookings.provider_total = supplierbookings.total)`, time.Now(), supplierBookingId)
	if err.Error != nil {
		return err.Error
	}
	err = ormDb.Exec(`update supplierbookings
					  set    is_mismatch_amount = 1,
					         updated_at = ?
					  from   bookings
					  where  supplierbookings.id = ? and supplierbookings.booking_id > 0 and is_mismatch_amount = 0
						and  bookings.provider_id = supplierbookings.provider_id
						and  supplierbookings.booking_id = bookings.id 
						and  (bookings.provider_total != supplierbookings.total)`, time.Now(), supplierBookingId)
	return err.Error
}

func (m *SupplierBookingRepository) UpdateIsMismatchCancellationIndividual(supplierBookingId int) error {

	ormDb := m.GetConnection()
	err := ormDb.Exec(`update supplierbookings
						set is_mismatch_cancellation = 0
							updated_at = ?
						from bookings
						where supplierbookings.id = ? and supplierbookings.booking_id > 0 and is_mismatch_cancellation = 1
						and  bookings.provider_id = supplierbookings.provider_id
						and supplierbookings.booking_id = bookings.id 
						and (supplierbookings.free_cancellation = bookings.details->>'freeCancellation')`, time.Now(), supplierBookingId)
	if err.Error != nil {
		return err.Error
	}
	err = ormDb.Exec(`update supplierbookings
						set  is_mismatch_cancellation = 1,
							 updated_at = ?
						from bookings
						where supplierbookings.id = ? and supplierbookings.booking_id > 0 and is_mismatch_cancellation = 0
						and   bookings.provider_id = supplierbookings.provider_id
						and supplierbookings.booking_id = bookings.id 
						and (supplierbookings.free_cancellation != bookings.details->>'freeCancellation')`, time.Now(), supplierBookingId)
	return err.Error
}
