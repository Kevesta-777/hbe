package repository

import (
	"database/sql"
	"fmt"
	"roomres/utils"
	"time"
)

const (
	TransferBookingStatusNew                 int = 0
	TransferBookingStatusConfirmed           int = 5
	TransferBookingStatusFailed              int = 7
	TransferBookingStatusCancelled           int = 10
	TransferBookingStatusRequestCancellation int = 12
	TransferBookingStatusItineraryDeleted    int = 101
)

type TransferBooking struct {
	Id       int `gorm:"primary_key;column:id" json:"id"`
	AgencyId int `gorm:"column:agency_id"`
	UserId   int `gorm:"column:user_id"`
	Status   int `gorm:"column:status" json:"status"`
	HotelId  int `gorm:"column:hotel_id"`

	ProductTypeId int `gorm:"column:product_type_id" json:"productTypeId"`

	//general
	BookingReference string    `gorm:"column:booking_reference" json:"bookingreference"`
	OrderReference   string    `gorm:"column:order_reference" json:"orderreference"`
	NoTransfers      int       `gorm:"column:no_transfers" json:"notransfers"`
	DateEntered      time.Time `gorm:"column:date_entered" json:"dateentered"`
	PdfVoucher       string    `gorm:"column:pdf_voucher" json:"pdf_voucher"`
	HtmlVoucher      string    `gorm:"column:html_voucher" json:"html_voucher"`
	Agency           string    `gorm:"column:agency" json:"agency"`
	Clerk            string    `gorm:"column:clerk" json:"clerk"`

	//contact
	Email           string  `gorm:"column:email" json:"email"`
	Title           string  `gorm:"column:title" json:"title"`
	Firstname       string  `gorm:"column:firstname" json:"firstname"`
	Lastname        string  `gorm:"column:lastname" json:"lastname"`
	Telephone       string  `gorm:"column:telephone" json:"telephone"`
	AgentBookingFee float32 `gorm:"-" json:"agentBookingFee"`
	//pricing
	SalePrice         float32 `gorm:"column:sale_price" json:"saleprice"`
	ProviderTotal     float32 `gorm:"-" json:"-"`
	CommissionPayout  float32 `gorm:"-" json:"-"`
	CommissionCompany float32 `gorm:"-" json:"-"`
	Currency          string  `gorm:"column:currency" json:"currency"`
	NetPrice          float32 `gorm:"column:net_price" json:"netprice"`
	TotalPrice        float32 `gorm:"column:total_price" json:"totalprice"`
	GuestTotalPrice   float32 `gorm:"-" json:"guestTotalPrice"`
	TransactionFee    float32 `gorm:"column:transaction_fee" json:"transactionfee"`
	CarbonOffset      float32 `gorm:"column:carbon_offset" json:"carbonoffset"`
	OptionalExtras    float32 `gorm:"column:option_extras" json:"optionalextras"`
	CreditAmount      float32 `gorm:"column:credit_amount" json:"creditamount"`
	// TransfersStr   string    `gorm:"column:transfers" json:"-"`
	ItineraryId   int       `gorm:"column:itinerary_id"`
	ItineraryCode string    `gorm:"column:itinerary_code"`
	PickupOneway  time.Time `gorm:"column:pickup_oneway" json:"pickupOneway"`
	CancelledAt   time.Time `gorm:"column:cancelled_at"`

	PaidAt     utils.NullTime `gorm:"-" json:"-"`
	PaymentRef string         `gorm:"-" json:"-"`

	PaymentType string `gorm:"column:payment_type" json:"paymenttype"`

	PaymentTypeBooking string  `gorm:"-" json:"-"`
	CcProvider         string  `gorm:"-" json:"-"`
	PaidByPoints       float32 `gorm:"-" json:"-"`
	PointsEarned       float32 `gorm:"-" json:"-"`

	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`

	ProfileId          int `gorm:"column:profile_id"`
	AffiliateProfileId int `gorm:"column:affiliate_profile_id"`

	ProfileCurrency string `gorm:"-"`

	DetailsJson  string      `gorm:"column:details" json:"-"`
	Transfers    interface{} `gorm:"-" json:"transfers"`
	CancelPolicy string      `gorm:"-" json:"cancelpolicy"`

	GstType  int     `gorm:"-" json:"-"`
	GstValue float32 `gorm:"-" json:"-"`

	OriginalBookingId sql.NullInt64 `gorm:"-" json:"-"`

	DisplayGstMessage bool   `gorm:"-" json:"displayGstMessage"`
	GstMessage        string `gorm:"-" json:"gstMessage"`

	TemplatePricing interface{}    `gorm:"-" json:"templatePricing"`
	PayByDate       utils.NullTime `gorm:"column:pay_by_date"`
	ProviderId      int            `gorm:"-"`
}

func (m *TransferBooking) TableName() string {
	return "transfer_bookings"
}

func (m *TransferBooking) GetStartDate() time.Time {
	return m.PickupOneway.AddDate(0, 0, -1)
}

func (m *TransferBooking) GetCheckIn() time.Time {
	return utils.AdjustDateYMD(m.PickupOneway)
}

func (m *TransferBooking) IsConfirmed() bool {

	return m.Status == BookingStatusConfirmed || m.Status == BookingStatusItineraryDeferred
}

func (m *TransferBooking) IsHeld() bool {

	return m.Status == BookingStatusItineraryHold
}

func (m *TransferBooking) ShowGst() bool {

	return m.ProfileId == 1
}

func (m *TransferBooking) GetProductType() int {

	return ProductTypeIdTransfer
}

type ITransferBookingRepository interface {
	Get(bookingId int) *TransferBooking
	GetByBookingReference(bookingReference string) *TransferBooking
	Save(booking *TransferBooking) *TransferBooking
	ListByItineraryId(itineraryId int, statuses []int) []*TransferBooking

	GenerateCancellationPolicyText(tripTime time.Time) string
}

type TransferBookingRepository struct {
	BaseRepository
}

func NewTransferBookingRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *TransferBookingRepository {

	rep := &TransferBookingRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *TransferBookingRepository) Save(transferBooking *TransferBooking) *TransferBooking {

	ormDb := m.GetConnection()

	bookingRepository := m.RepositoryFactory.CreateBookingRepository()

	t := ormDb.Begin()

	bookingRepository.SetActiveTransaction(t)

	if transferBooking.Id == 0 {

		ormDb.Create(transferBooking)

		booking := MapTransferBookingToBooking(transferBooking, nil)

		bookingRepository.Save(booking)

	} else {

		booking := bookingRepository.Get(transferBooking.Id)

		booking = MapTransferBookingToBooking(transferBooking, booking)

		ormDb.Save(transferBooking)

		bookingRepository.Save(booking)
	}

	t.Commit()

	return transferBooking
}

func (m *TransferBookingRepository) GenerateCancellationPolicyText(tripTime time.Time) string {

	timeNow := time.Now()
	cxlDeadline := m.GenerateCancelDeadline(tripTime)
	if timeNow.After(cxlDeadline) {
		return fmt.Sprintf("This is non-refundable booking.")
	}

	return fmt.Sprintf("FREE Cancellation till %s", cxlDeadline.Format(utils.LayoutDD_Month_YYYY_HH_MM))
}

func (m *TransferBookingRepository) GenerateCancelDeadline(tripTime time.Time) time.Time {

	return tripTime.AddDate(0, 0, -4)
}

func (m *TransferBookingRepository) PopulateBookingDetails(transferBooking *TransferBooking) *TransferBooking {

	bookingRepository := m.RepositoryFactory.CreateBookingRepository()

	booking := bookingRepository.Get(transferBooking.Id)

	return MapBookingToTranferBooking(booking, transferBooking)
}

func (m *TransferBookingRepository) Get(bookingId int) *TransferBooking {

	ormDb := m.GetConnection()

	var booking *TransferBooking = &TransferBooking{}

	notFound := ormDb.Where(bookingId).First(booking).RecordNotFound()

	if notFound {
		return nil
	} else {
		return m.PopulateBookingDetails(booking)
	}
}

func (m *TransferBookingRepository) GetByBookingReference(bookingReference string) *TransferBooking {

	ormDb := m.GetConnection()

	var booking *TransferBooking = &TransferBooking{}

	notFound := ormDb.Where("booking_reference=?", bookingReference).First(booking).RecordNotFound()

	if notFound {
		return nil
	} else {
		return m.PopulateBookingDetails(booking)
	}
}

func (m *TransferBookingRepository) ListByItineraryId(itineraryId int, statuses []int) []*TransferBooking {

	ormDb := m.GetConnection()

	var bookings []*TransferBooking

	//ormDb.Where(`itinerary_id = ? and status in (?)`, itineraryId, statuses).Find(&bookings)
	ormDb.Raw(`
		select bt.*
		from transfer_bookings bt
			join bookings b on bt.id = b.id
		where b.itinerary_id = ? and b.status in (?)
	`, itineraryId, statuses).Find(&bookings)

	for i := range bookings {
		bookings[i] = m.PopulateBookingDetails(bookings[i])
	}

	return bookings
}
