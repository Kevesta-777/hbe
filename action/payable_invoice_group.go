package action

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"strconv"
	"time"
)

type PayableInvoiceGroupAction struct {
	Context                              *rrcontext.Context
	PoaSenderSetting                     *model.PoaSenderSetting
	PayableInvoicePoaRepository          repository.IPayableInvoicePoaRepository
	PayableInvoiceGroupRepository        repository.IPayableInvoiceGroupRepository
	PayableInvoiceGroupBookingRepository repository.IPayableInvoiceGroupBookingRepository
	PayableInvoiceRepository             repository.IPayableInvoiceRepository
	UserRepository                       repository.IUserRepository
	BookingRepository                    repository.IBookingRepository
	RefundRepository                     repository.IRefundRepository
	AgencyRepository                     repository.IAgencyRepository
	ProfileRepository                    repository.IProfileRepository
	AffiliateProfileRepository           repository.IAffiliateProfileRepository

	PdfClient   *utils.PdfClient
	EmailClient *utils.EmailClient
}

func NewPayableInvoiceGroupAction(context *rrcontext.Context) *PayableInvoiceGroupAction {
	profileRepository := context.RepositoryFactory.CreateProfileRepository()

	profileId := 1
	if context.Profile != nil && context.Profile.Id > 0 {
		profileId = context.Profile.Id
	}

	profile := profileRepository.Get(profileId, true)
	poaSenderInfo := profile.Variables[repository.PoaSenderInfoEnum].Value

	in := []byte(poaSenderInfo)
	var raw map[string]string
	if err := json.Unmarshal(in, &raw); err != nil {
		fmt.Println("poa sender info parse error!")
	}

	return &PayableInvoiceGroupAction{
		Context: context,
		PoaSenderSetting: &model.PoaSenderSetting{
			SenderName:  raw["senderName"],
			SenderEmail: raw["senderEmail"],
			CcEmails:    raw["ccEmails"],
		},
		PayableInvoicePoaRepository:          context.RepositoryFactory.CreatePayableInvoicePoaRepository(),
		PayableInvoiceGroupRepository:        context.RepositoryFactory.CreatePayableInvoiceGroupRepository(),
		PayableInvoiceGroupBookingRepository: context.RepositoryFactory.CreatePayableInvoiceGroupBookingRepository(),
		BookingRepository:                    context.RepositoryFactory.CreateBookingRepository(),
		PayableInvoiceRepository:             context.RepositoryFactory.CreatePayableInvoiceRepository(),
		RefundRepository:                     context.RepositoryFactory.CreateRefundRepository(),
		UserRepository:                       context.RepositoryFactory.CreateUserRepository(),
		AgencyRepository:                     context.RepositoryFactory.CreateAgencyRepository(),
		AffiliateProfileRepository:           context.RepositoryFactory.CreateAffiliateProfileRepository(),

		PdfClient:   utils.NewPdfClient(context.Log),
		EmailClient: utils.NewEmailClient(),
	}
}

func (m *PayableInvoiceGroupAction) List(paid bool) []*repository.PayableInvoiceGroup {
	return m.PayableInvoiceGroupRepository.List(paid)
}

func (m *PayableInvoiceGroupAction) PaginatedList(paid bool, limit int64, offset int64) ([]*model.PayableInvoiceGroup, int64) {

	payableInvoiceGroups := []*model.PayableInvoiceGroup{}
	res, total := m.PayableInvoiceGroupRepository.PaginatedList(paid, limit, offset)
	for _, item := range res {
		payableInvoiceGroup := &model.PayableInvoiceGroup{}
		payableInvoiceGroup.Id = item.Id
		payableInvoiceGroup.AgencyId = item.AgencyId
		payableInvoiceGroup.AgencyName = item.AgencyName
		payableInvoiceGroup.TotalAmount = item.TotalAmount
		payableInvoiceGroup.PaidAt = func() string {
			if item.PaidAt.Valid {
				return item.PaidAt.Time.Format(utils.LayoutDD_Month_YYYY)
			}
			return ""
		}()
		payableInvoiceGroup.CreatedAt = item.CreatedAt
		payableInvoiceGroup.ReportAt = item.ReportAt
		payableInvoiceGroups = append(payableInvoiceGroups, payableInvoiceGroup)
	}
	return payableInvoiceGroups, total
}

func (m *PayableInvoiceGroupAction) Filter(request *model.PoaInvoiceFilterRequest) ([]*model.PayableInvoiceGroup, int64) {

	payableInvoiceGroups := []*model.PayableInvoiceGroup{}
	paid := request.Paid
	limit := request.PageSize

	startDate := utils.ConvertLocalToUTC(profileIdForUTC, request.StartDate)
	endDate := utils.ConvertLocalToUTC(profileIdForUTC, request.EndDate)
	offset := request.Offset
	agencyId := request.AgencyId
	poaDateId := request.PoaDateId
	searchType := request.SearchType

	res, total := m.PayableInvoiceGroupRepository.Filter(paid, int64(limit), int64(offset), startDate, endDate, agencyId, poaDateId, searchType)
	for _, item := range res {
		payableInvoiceGroup := &model.PayableInvoiceGroup{}
		payableInvoiceGroup.Id = item.Id
		payableInvoiceGroup.AgencyId = item.AgencyId
		payableInvoiceGroup.AgencyName = item.AgencyName
		payableInvoiceGroup.TotalAmount = item.TotalAmount
		payableInvoiceGroup.PoaDateValue = item.PoaDateValue
		payableInvoiceGroup.PaidAt = func() string {
			if item.PaidAt.Valid {
				return item.PaidAt.Time.Format(utils.LayoutDD_Month_YYYY)
			}
			return ""
		}()
		payableInvoiceGroup.CreatedAt = item.CreatedAt
		payableInvoiceGroup.ReportAt = item.ReportAt
		payableInvoiceGroups = append(payableInvoiceGroups, payableInvoiceGroup)
	}
	return payableInvoiceGroups, total
}

func (m *PayableInvoiceGroupAction) SetPaid(payableInvoiceId int, paid bool) *repository.PayableInvoiceGroup {
	return m.PayableInvoiceGroupRepository.SetPaid(payableInvoiceId, paid)
}

func ConvertFloat32ToString(s float32) string {
	return fmt.Sprintf("%.2f", s)
}
func ConvertIntToString(s int) string {
	return strconv.Itoa(s)
}

func (m *PayableInvoiceGroupAction) GetRefundInvoice(completedAt time.Time, agencyId int) []*repository.PayableInvoiceGroupBookingView {
	invoiceList := m.PayableInvoiceGroupBookingRepository.GetRefundInvoice(agencyId, completedAt)
	return invoiceList
}

func (m *PayableInvoiceGroupAction) ReportByGroupId(payableInvoiceGroupId int) ([]byte, error) {

	payableInvoiceGroup := m.PayableInvoiceGroupRepository.Get(payableInvoiceGroupId)

	invoiceAgency := m.AgencyRepository.Get(payableInvoiceGroup.AgencyId)

	// completedAt, _ := time.Parse("2006-01-02", "2021-01-31")
	//refundInvoices := m.GetRefundInvoice(payableInvoiceGroup.ReportAt, payableInvoiceGroup.AgencyId)

	// fmt.Printf("returning.... invoice...%d\n", len(refundInvoices))

	invoiceList := m.PayableInvoiceGroupBookingRepository.GetByGroupId(payableInvoiceGroupId)

	//finalInvoiceList := append(invoiceList, refundInvoices...)
	finalInvoiceList := invoiceList

	fileName := fmt.Sprintf("%d_%s_%s_invoices.csv", payableInvoiceGroup.AgencyId, payableInvoiceGroup.AgencyName, payableInvoiceGroup.ReportAt.Format(utils.LayoutYYYYMMDD))

	file, err := os.Create(fileName)
	defer file.Close()
	if err != nil {
		log.Fatalln("failed to open file", err)
	}
	w := csv.NewWriter(file)
	defer w.Flush()
	header := []string{"Invoice Number", "Invoice Date", "Due Date", "Description", "Hotel Name", "Booking ID", "Customer", "Agent", "Quantity", "UnitAmount", "AccountCode", "TaxType"}

	if invoiceAgency.SettingsGuestSellPrice() {
		header = append(header, "Guest Price")
	}

	if err := w.Write(header); err != nil {
		log.Fatalln("error writing record to file", err)
	}
	// Using Write
	for _, record := range finalInvoiceList {
		invoiceNumber := fmt.Sprintf("%s Room-Res Booking - %s", record.AgencyName, time.Now().Format("2006-01-02"))
		invoiceDate := fmt.Sprintf("%s", time.Now().Format("2006-01-02"))
		// taxType:= record.GstType == 1 ? "GST on Income" :"GST Free Income"
		taxType := utils.GeneratePOAGstMessage(record.GstType)
		dueDate := fmt.Sprintf("%s", (time.Now().AddDate(0, 0, 14)).Format("2006-01-02"))
		//fmt.Println("record from invoice list---->", record)
		row := []string{invoiceNumber, invoiceDate, dueDate, "Description", record.HotelName, ConvertIntToString(record.BookingId), record.CustomerName, record.AgencyName, "1", ConvertFloat32ToString(record.Amount), "730", taxType}

		if invoiceAgency.SettingsGuestSellPrice() {
			row = append(row, utils.FormatMoneyStd(record.GuestTotalPrice))
		}

		if err := w.Write(row); err != nil {
			log.Fatalln("error writing record to file", err)
		}
	}
	w.Flush()
	content, err := ioutil.ReadFile(fileName)
	if err != nil {
		fmt.Println(("file read error"))
		panic(err)
	}
	//fmt.Println("read file")
	//fmt.Println(string(content))
	return content, err
}

func (m *PayableInvoiceGroupAction) GetByGroupId(payableInvoiceGroupId int) []*repository.PayableInvoiceGroupBookingView {
	return m.PayableInvoiceGroupBookingRepository.GetByGroupId(payableInvoiceGroupId)
}

func (m *PayableInvoiceGroupAction) PreparePOAInvoiceGroup(agencyId int, invoiceBy time.Time) {

	bookings := m.BookingRepository.ListBookingsForInvoice(agencyId, repository.PaymentTypePoa, invoiceBy)
	refunds := m.RefundRepository.ListRefundsForInvoice(agencyId, repository.PaymentTypePoa, invoiceBy)
	var poaDate = m.PayableInvoicePoaRepository.GetByReportDate(invoiceBy.Add(time.Hour * 12))

	if poaDate == nil || (len(bookings) == 0 && len(refunds) == 0) {
		return
	}

	payableInvoiceGroup := &repository.PayableInvoiceGroup{
		AgencyId:        agencyId,
		TotalAmount:     0.0,
		ReportAt:        invoiceBy,
		PoaDateId:       poaDate.Id,
		CreatedAt:       time.Now().UTC(),
		PayableInvoices: []*repository.PayableInvoice{},
	}

	for _, booking := range bookings {
		payableInvoiceGroup.TotalAmount += booking.Total - booking.PaidByPoints

		payableInvoice := &repository.PayableInvoice{}
		payableInvoice.BookingId = booking.BookingId
		payableInvoice.Amount = booking.Total - booking.PaidByPoints

		payableInvoiceGroup.PayableInvoices = append(payableInvoiceGroup.PayableInvoices, payableInvoice)
	}

	for _, refund := range refunds {
		payableInvoiceGroup.TotalAmount -= refund.Amount

		payableInvoice := &repository.PayableInvoice{}
		payableInvoice.BookingId = refund.BookingId
		payableInvoice.Amount = -refund.Amount

		payableInvoiceGroup.PayableInvoices = append(payableInvoiceGroup.PayableInvoices, payableInvoice)
	}

	m.PayableInvoiceGroupRepository.SaveGroupAndInvoices(payableInvoiceGroup)
}

func (m *PayableInvoiceGroupAction) GetInvoiceList(payableInvoiceGroupId int) ([]*repository.PayableInvoiceGroupBookingView, string) {

	payableInvoiceGroup := m.PayableInvoiceGroupRepository.Get(payableInvoiceGroupId)
	fileName := fmt.Sprintf("%d_%s_%s_invoices.csv", payableInvoiceGroup.AgencyId, payableInvoiceGroup.AgencyName, payableInvoiceGroup.ReportAt.Format(utils.LayoutYYYYMMDD))
	invoiceList := m.PayableInvoiceGroupBookingRepository.GetByGroupId(payableInvoiceGroupId)
	return invoiceList, fileName

}

/*
func (m *PayableInvoiceGroupAction) CreatePayableInvoiceGroup(agencyId int) bool {

	bookings := m.BookingRepository.ListByAgencyIdAndPaymentType(agencyId, "poa")
	cnt := 0
	var createdInvoiceGroup *repository.PayableInvoiceGroup
	total := float32(0.0)
	for _, booking := range bookings {
		payableInvoices := m.PayableInvoiceRepository.GetByBookingId(booking.BookingId)
		if len(payableInvoices) > 0 {
			cnt += 1
		} else {
			payableInvoice := &repository.PayableInvoice{}
			payableInvoice.BookingId = booking.BookingId
			payableInvoice.Amount = booking.Total
			m.PayableInvoiceRepository.Save(payableInvoice)
		}
		total += booking.Total
	}

	if cnt == 0 {

		existingPaybleInvoiceGroups := m.PayableInvoiceGroupRepository.GetByAgencyId(agencyId)
		if len(existingPaybleInvoiceGroups) == 0 {
			payableInvoiceGroup := &repository.PayableInvoiceGroup{}
			payableInvoiceGroup.AgencyId = agencyId
			payableInvoiceGroup.TotalAmount = total
			payableInvoiceGroup.ReportAt = time.Now()
			createdInvoiceGroup = m.PayableInvoiceGroupRepository.Save(payableInvoiceGroup)
		}
		// create invoice-group -> invoice  relation
		for _, booking := range bookings {
			payableInvoices := m.PayableInvoiceRepository.GetByBookingId(booking.BookingId)
			for _, payableInvoice := range payableInvoices {
				payableInvoiceGroupBooking := &repository.PayableInvoiceGroupBooking{}
				payableInvoiceGroupBooking.PayableInvoiceID = payableInvoice.Id
				payableInvoiceGroupBooking.PayableInvoiceGroupID = createdInvoiceGroup.Id
				m.PayableInvoiceGroupBookingRepository.Save(payableInvoiceGroupBooking)
			}
		}
		fmt.Println("booking.bookingId------>6")
	}

	return true
}

*/
