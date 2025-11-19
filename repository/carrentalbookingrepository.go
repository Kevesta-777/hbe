package repository

import (
	"database/sql"
	"fmt"
	"roomres/utils"
	"time"
)

const (
	CarRentalBookingStatusNew                 int = 0
	CarRentalBookingStatusConfirmed           int = 5
	CarRentalBookingStatusFailed              int = 7
	CarRentalBookingStatusCancelled           int = 10
	CarRentalBookingStatusRequestCancellation int = 12
	CarRentalBookingStatusItineraryDeleted    int = 101
)

type CarRentalBooking struct {
	Id       int `gorm:"primary_key;column:id" json:"id"`
	AgencyId int `gorm:"column:agency_id"`
	UserId   int `gorm:"column:user_id"`
	Status   int `gorm:"column:status" json:"status"`

	//general
	BookingReference string    `gorm:"column:booking_reference" json:"bookingreference"`
	OrderReference   string    `gorm:"column:order_reference" json:"orderreference"`
	NoCarRentals     int       `gorm:"column:no_carrentals" json:"nocarrentals"`
	DateEntered      time.Time `gorm:"column:date_entered" json:"dateentered"`
	PdfVoucher       string    `gorm:"column:pdf_voucher" json:"pdf_voucher"`
	HtmlVoucher      string    `gorm:"column:html_voucher" json:"html_voucher"`
	Agency           string    `gorm:"column:agency" json:"agency"`

	From time.Time `gorm:"column:from" json:"from"`
	To   time.Time `gorm:"column:to" json:"to"`

	//contact
	Email     string `gorm:"column:email" json:"email"`
	Title     string `gorm:"column:title" json:"title"`
	Firstname string `gorm:"column:firstname" json:"firstname"`
	Lastname  string `gorm:"column:lastname" json:"lastname"`
	Telephone string `gorm:"column:telephone" json:"telephone"`

	//pricing
	SalePrice         float32 `gorm:"column:sale_price" json:"saleprice"`
	ProviderTotal     float32 `gorm:"-" json:"-"`
	CommissionPayout  float32 `gorm:"-" json:"-"`
	CommissionCompany float32 `gorm:"-" json:"-"`
	Currency          string  `gorm:"column:currency" json:"currency"`
	NetPrice          float32 `gorm:"column:net_price" json:"netprice"`
	TotalPrice        float32 `gorm:"column:total_price" json:"totalprice"`
	TransactionFee    float32 `gorm:"column:transaction_fee" json:"transactionfee"`

	ItineraryId   int       `gorm:"column:itinerary_id"`
	ItineraryCode string    `gorm:"column:itinerary_code"`
	CancelledAt   time.Time `gorm:"column:cancelled_at"`

	PaidAt     utils.NullTime `gorm:"-" json:"-"`
	PaymentRef string         `gorm:"-" json:"-"`

	PaymentType string `gorm:"column:payment_type" json:"paymenttype"`

	PaymentTypeBooking string  `gorm:"-" json:"-"`
	CcProvider         string  `gorm:"-" json:"-"`
	PaidByPoints       float32 `gorm:"-" json:"-"`

	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`

	ProfileId          int `gorm:"column:profile_id"`
	AffiliateProfileId int `gorm:"column:affiliate_profile_id"`
	ProductType        int `gorm:"-"`

	ProfileCurrency string `gorm:"-" json:"productType"`

	DetailsJson   string      `gorm:"column:details" json:"-"`
	CarRentals    interface{} `gorm:"-" json:"carrentals"`
	CancelPolicy  string      `gorm:"-" json:"cancelpolicy"`
	ProductTypeId int         `gorm:"column:product_type_id" json:"productTypeId"`

	GstType  int     `gorm:"-" json:"-"`
	GstValue float32 `gorm:"-" json:"-"`

	OriginalBookingId sql.NullInt64 `gorm:"-" json:"-"`

	DisplayGstMessage bool   `gorm:"-" json:"displayGstMessage"`
	GstMessage        string `gorm:"-" json:"gstMessage"`
}

func (m *CarRentalBooking) TableName() string {
	return "bookings"
}

func (m *CarRentalBooking) GetStartDate() time.Time {
	return m.From.AddDate(0, 0, -1)
}

func (m *CarRentalBooking) IsConfirmed() bool {

	return m.Status == BookingStatusConfirmed || m.Status == BookingStatusItineraryDeferred
}

func (m *CarRentalBooking) IsHeld() bool {

	return m.Status == BookingStatusItineraryHold
}

func (m *CarRentalBooking) ShowGst() bool {

	return m.ProfileId == 1
}

type ICarRentalBookingRepository interface {
	Get(bookingId int) *CarRentalBooking
	GetByBookingReference(bookingReference string) *CarRentalBooking
	Save(booking *CarRentalBooking) *CarRentalBooking
	ListByItineraryId(itineraryId int, statuses []int) []*CarRentalBooking

	GenerateCancellationPolicyText(tripTime time.Time) string
	GetHoldBooking(profileId int, cancelDeadline string) bool
}

type CarRentalBookingRepository struct {
	BaseRepository
}

func NewCarRentalBookingRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *CarRentalBookingRepository {

	rep := &CarRentalBookingRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *CarRentalBookingRepository) Save(carrentalBooking *CarRentalBooking) *CarRentalBooking {

	ormDb := m.GetConnection()

	bookingRepository := m.RepositoryFactory.CreateBookingRepository()

	t := ormDb.Begin()

	bookingRepository.SetActiveTransaction(t)
	carrentalBooking.ProductTypeId = 3
	if carrentalBooking.Id == 0 {

		ormDb.Create(carrentalBooking)

		booking := MapCarRentalBookingToBooking(carrentalBooking, nil)

		bookingRepository.Save(booking)

	} else {

		booking := bookingRepository.Get(carrentalBooking.Id)

		booking = MapCarRentalBookingToBooking(carrentalBooking, booking)

		ormDb.Save(carrentalBooking)

		bookingRepository.Save(booking)
	}

	t.Commit()

	return carrentalBooking
}

func (m *CarRentalBookingRepository) GenerateCancellationPolicyText(tripTime time.Time) string {

	cxlDeadline := tripTime.AddDate(0, 0, -4)

	return fmt.Sprintf("FREE Cancellation till %s", cxlDeadline.Format(utils.LayoutDD_Month_YYYY_HH_MM))
}

func (m *CarRentalBookingRepository) GenerateCancelDeadline(tripTime time.Time) time.Time {

	return tripTime.AddDate(0, 0, -4)
}

func (m *CarRentalBookingRepository) GetHoldBooking(profileId int, cancelDeadline string) bool {

	localProfileTime := utils.GetLocalProfileTime(profileId, time.Now().UTC())

	cancelTime := utils.ConvertISOStringToDate(cancelDeadline)

	if utils.GetDiffOfTwoTime(localProfileTime, cancelTime) < 0 {
		return false
	} else {
		return true
	}
}

func (m *CarRentalBookingRepository) PopulateBookingDetails(carrentalBooking *CarRentalBooking) *CarRentalBooking {

	bookingRepository := m.RepositoryFactory.CreateBookingRepository()

	booking := bookingRepository.Get(carrentalBooking.Id)

	return MapBookingToCarRentalBooking(booking, carrentalBooking)
}

func (m *CarRentalBookingRepository) Get(bookingId int) *CarRentalBooking {

	ormDb := m.GetConnection()

	var booking *CarRentalBooking = &CarRentalBooking{}

	notFound := ormDb.Where(bookingId).First(booking).RecordNotFound()

	if notFound {
		return nil
	} else {
		return m.PopulateBookingDetails(booking)
	}
}

func (m *CarRentalBookingRepository) GetByBookingReference(bookingReference string) *CarRentalBooking {

	ormDb := m.GetConnection()

	var booking *CarRentalBooking = &CarRentalBooking{}

	notFound := ormDb.Where("booking_reference=?", bookingReference).First(booking).RecordNotFound()

	if notFound {
		return nil
	} else {
		return m.PopulateBookingDetails(booking)
	}
}

func (m *CarRentalBookingRepository) ListByItineraryId(itineraryId int, statuses []int) []*CarRentalBooking {

	ormDb := m.GetConnection()

	var bookings []*CarRentalBooking

	ormDb.Where(`itinerary_id = ? and status in (?)`, itineraryId, statuses).Find(&bookings)

	for i := range bookings {
		bookings[i] = m.PopulateBookingDetails(bookings[i])
	}

	return bookings
}
