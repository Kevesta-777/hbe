package action

import (
	"fmt"
	"strconv"
	"time"

	// . "roomres/model"
	"roomres/model/loyalty"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"

	"github.com/xuri/excelize/v2"
)

type ExcelReportAction struct {
	Context *rrcontext.Context

	BookingRepository             repository.IBookingRepository
	BookingItineraryRepository    repository.IBookingItineraryRepository
	UserRepository                repository.IUserRepository
	AgencyRepository              repository.IAgencyRepository
	ProfileRepository             repository.IProfileRepository
	AffiliateProfileRepository    repository.IAffiliateProfileRepository
	ProviderRepository            repository.IProviderRepository
	HotelRepository               repository.IHotelRepository
	TransferBookingRepository     repository.ITransferBookingRepository
	SupplierPerformanceRepository repository.ISupplierPerformanceRepository
	ExcelReportRepository         repository.IExcelReportRepository
}

func NewExcelReportAction(context *rrcontext.Context) *ExcelReportAction {
	return &ExcelReportAction{
		Context: context,

		BookingRepository:             context.RepositoryFactory.CreateBookingRepository(),
		BookingItineraryRepository:    context.RepositoryFactory.CreateBookingItineraryRepository(),
		UserRepository:                context.RepositoryFactory.CreateUserRepository(),
		AgencyRepository:              context.RepositoryFactory.CreateAgencyRepository(),
		ProfileRepository:             context.RepositoryFactory.CreateProfileRepository(),
		AffiliateProfileRepository:    context.RepositoryFactory.CreateAffiliateProfileRepository(),
		ProviderRepository:            context.RepositoryFactory.CreateProviderRepository(),
		HotelRepository:               context.RepositoryFactory.CreateHotelRepository(),
		TransferBookingRepository:     context.RepositoryFactory.CreateTransferBookingRepository(),
		SupplierPerformanceRepository: context.RepositoryFactory.CreateSupplierPerformanceRepository(),
		ExcelReportRepository:         context.RepositoryFactory.CreateExcelReportRepository(),
	}
}

func (m *ExcelReportAction) CreateSalesReport(name string, searchItem *repository.SalesReportRequest) (error, []byte) {

	results, err := m.ExcelReportRepository.ExecuteSalesReport(searchItem)
	if err != nil {
		return err, []byte{}
	}

	reportFile := excelize.NewFile()
	// Create a new sheet.
	reportFile.NewSheet("Sheet1")
	// header
	colIdx := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z"}

	reportFile.SetCellValue("Sheet1", "A1", "ProviderName")
	reportFile.SetCellValue("Sheet1", "B1", "Bookings")
	reportFile.SetCellValue("Sheet1", "C1", "RR Revenue (AUD)")
	reportFile.SetCellValue("Sheet1", "D1", "Avg Rev/Booking (AUD)")
	reportFile.SetCellValue("Sheet1", "E1", "Room Nights")
	reportFile.SetCellValue("Sheet1", "F1", "Our Cost (AUD)")
	reportFile.SetCellValue("Sheet1", "G1", "Total Commission (EAN)")
	reportFile.SetCellValue("Sheet1", "H1", "Agent Commission")
	reportFile.SetCellValue("Sheet1", "I1", "RR Commission")
	reportFile.SetCellValue("Sheet1", "J1", "RR Profit (AUD)")
	reportFile.SetCellValue("Sheet1", "K1", "Points Earned")
	colName := ""
	// values
	for idxRow, resultRow := range results {
		for idxCol := 0; idxCol < len(resultRow)-1; idxCol++ {
			res_int, err := strconv.Atoi(resultRow[idxCol])
			if err != nil {
				res_float, err := strconv.ParseFloat(resultRow[idxCol], 64)
				if err == nil { // float
					colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
					reportFile.SetCellFloat("Sheet1", colName, res_float, 2, 32)

				} else { // string
					if resultRow[idxCol] == "null" {
						resultRow[idxCol] = ""
					}
					colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
					reportFile.SetCellValue("Sheet1", colName, resultRow[idxCol])
				}
			} else { // int
				colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
				reportFile.SetCellInt("Sheet1", colName, res_int)

			}
		}
	}
	buffer, _ := reportFile.WriteToBuffer()

	return nil, buffer.Bytes()
}

func (m *ExcelReportAction) CreateBookingReport(name string, searchItem *repository.BookingReportRequest) (error, []byte) {

	results, err := m.ExcelReportRepository.ExecuteBookingReport(searchItem)
	if err != nil {
		return err, []byte{}
	}

	reportFile := excelize.NewFile()
	// Create a new sheet.
	reportFile.NewSheet("Sheet1")
	// header
	colIdx := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z"}

	reportFile.SetCellValue("Sheet1", "A1", "BookingID")
	reportFile.SetCellValue("Sheet1", "B1", "ItineraryCode")
	reportFile.SetCellValue("Sheet1", "C1", "Agency")
	reportFile.SetCellValue("Sheet1", "D1", "Provider")
	reportFile.SetCellValue("Sheet1", "E1", "Hotel")
	reportFile.SetCellValue("Sheet1", "F1", "CheckIn")
	reportFile.SetCellValue("Sheet1", "G1", "CheckOut")
	reportFile.SetCellValue("Sheet1", "H1", "Reference")
	reportFile.SetCellValue("Sheet1", "I1", "RoomType")
	reportFile.SetCellValue("Sheet1", "J1", "UserName")
	reportFile.SetCellValue("Sheet1", "K1", "Status")
	reportFile.SetCellValue("Sheet1", "L1", "Total")

	colName := ""
	// values
	for idxRow, resultRow := range results {
		for idxCol := 0; idxCol < len(resultRow); idxCol++ {

			if idxCol == len(resultRow)-2 {
				colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
				reportFile.SetCellValue("Sheet1", colName, getStatusName(resultRow[idxCol]))
			} else {
				res_int, err := strconv.Atoi(resultRow[idxCol])
				if err != nil {
					res_float, err := strconv.ParseFloat(resultRow[idxCol], 64)
					if err == nil { // float
						colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
						reportFile.SetCellFloat("Sheet1", colName, res_float, 2, 32)

					} else { // string
						if resultRow[idxCol] == "null" {
							resultRow[idxCol] = ""
						}
						colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
						reportFile.SetCellValue("Sheet1", colName, resultRow[idxCol])
					}
				} else { // int
					colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
					reportFile.SetCellInt("Sheet1", colName, res_int)

				}
			}
		}
	}

	buffer, _ := reportFile.WriteToBuffer()

	return nil, buffer.Bytes()
}

func (m *ExcelReportAction) CreatePaymentReport(name string, searchItem *repository.BookingReportRequest) (error, []byte) {
	results, err := m.ExcelReportRepository.ExecutePaymentReport(searchItem)
	if err != nil {
		return err, []byte{}
	}

	reportFile := excelize.NewFile()
	// Create a new sheet.
	reportFile.NewSheet("Sheet1")
	// header
	colIdx := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z"}

	reportFile.SetCellValue("Sheet1", "A1", "BookingID")
	reportFile.SetCellValue("Sheet1", "B1", "Customer Name")
	reportFile.SetCellValue("Sheet1", "C1", "Hotel")
	reportFile.SetCellValue("Sheet1", "D1", "Amount Paid")
	reportFile.SetCellValue("Sheet1", "E1", "Card Type")
	reportFile.SetCellValue("Sheet1", "F1", "Last 4 Digits")

	// values
	for idx, resultRow := range results {
		colNameA := fmt.Sprintf("%s%d", colIdx[0], idx+2)
		colNameB := fmt.Sprintf("%s%d", colIdx[1], idx+2)
		colNameC := fmt.Sprintf("%s%d", colIdx[2], idx+2)
		colNameD := fmt.Sprintf("%s%d", colIdx[3], idx+2)
		colNameE := fmt.Sprintf("%s%d", colIdx[4], idx+2)
		colNameF := fmt.Sprintf("%s%d", colIdx[5], idx+2)

		reportFile.SetCellValue("Sheet1", colNameA, resultRow.Id)
		reportFile.SetCellValue("Sheet1", colNameB, resultRow.CustomerName)
		reportFile.SetCellValue("Sheet1", colNameC, resultRow.HotelName)
		reportFile.SetCellValue("Sheet1", colNameD, resultRow.Total)
		if resultRow.DetailInfo != nil {
			if resultRow.DetailInfo.PaymentSource != nil {
				src := resultRow.DetailInfo.PaymentSource
				reportFile.SetCellValue("Sheet1", colNameE, src.Brand)

				res_int, err := strconv.Atoi(src.Last4)
				if err == nil {
					reportFile.SetCellInt("Sheet1", colNameF, res_int)
				} else {
					reportFile.SetCellValue("Sheet1", colNameF, "")
				}
			} else {
				reportFile.SetCellValue("Sheet1", colNameE, "")
				reportFile.SetCellValue("Sheet1", colNameF, "")
			}
		} else {
			reportFile.SetCellValue("Sheet1", colNameE, "")
			reportFile.SetCellValue("Sheet1", colNameF, "")
		}
	}

	buffer, _ := reportFile.WriteToBuffer()

	return nil, buffer.Bytes()
}

func (m *ExcelReportAction) CreateAgencyReport(name string, searchItem *repository.AgencyReportRequest) (error, []byte) {

	results, err := m.ExcelReportRepository.ExecuteAgencyReport(searchItem)
	if err != nil {
		return err, []byte{}
	}

	reportFile := excelize.NewFile()
	// Create a new sheet.
	reportFile.NewSheet("Sheet1")
	// header
	colIdx := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z"}

	reportFile.SetCellValue("Sheet1", "A1", "AgencyID")
	reportFile.SetCellValue("Sheet1", "B1", "Name")
	reportFile.SetCellValue("Sheet1", "C1", "Email")
	reportFile.SetCellValue("Sheet1", "D1", "Phone")
	reportFile.SetCellValue("Sheet1", "E1", "Address1")
	reportFile.SetCellValue("Sheet1", "F1", "Address2")
	reportFile.SetCellValue("Sheet1", "G1", "State")
	reportFile.SetCellValue("Sheet1", "H1", "Postcode")
	reportFile.SetCellValue("Sheet1", "I1", "Country")
	reportFile.SetCellValue("Sheet1", "J1", "Status")

	colName := ""
	// values
	for idxRow, resultRow := range results {
		for idxCol := 0; idxCol < len(resultRow); idxCol++ {

			if idxCol == len(resultRow)-1 {
				colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
				reportFile.SetCellValue("Sheet1", colName, getStatusName(resultRow[idxCol]))
			} else {

				res_int, err := strconv.Atoi(resultRow[idxCol])
				if err != nil {
					res_float, err := strconv.ParseFloat(resultRow[idxCol], 64)
					if err == nil { // float
						colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
						reportFile.SetCellFloat("Sheet1", colName, res_float, 2, 32)

					} else { // string
						if resultRow[idxCol] == "null" {
							resultRow[idxCol] = ""
						}
						colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
						reportFile.SetCellValue("Sheet1", colName, resultRow[idxCol])
					}
				} else { // int
					colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
					reportFile.SetCellInt("Sheet1", colName, res_int)
				}
			}
		}
	}

	buffer, _ := reportFile.WriteToBuffer()

	return nil, buffer.Bytes()
}

func (m *ExcelReportAction) CreateAgencyByAgencyIdReport(name string, searchItem *repository.AgencyByAgencyIdReportRequest) (error, []byte) {

	results, err := m.ExcelReportRepository.ExecuteAgencyByAgencyIdReport(searchItem)
	if err != nil {
		return err, []byte{}
	}

	reportFile := excelize.NewFile()
	// Create a new sheet.
	reportFile.NewSheet("Sheet1")
	// header
	colIdx := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z"}

	reportFile.SetCellValue("Sheet1", "A1", "AgencyID")
	reportFile.SetCellValue("Sheet1", "B1", "Name")
	reportFile.SetCellValue("Sheet1", "C1", "Email")
	reportFile.SetCellValue("Sheet1", "D1", "Phone")
	reportFile.SetCellValue("Sheet1", "E1", "Address1")
	reportFile.SetCellValue("Sheet1", "F1", "Address2")
	reportFile.SetCellValue("Sheet1", "G1", "State")
	reportFile.SetCellValue("Sheet1", "H1", "Postcode")
	reportFile.SetCellValue("Sheet1", "I1", "Country")
	reportFile.SetCellValue("Sheet1", "J1", "Status")

	colName := ""
	// values
	for idxRow, resultRow := range results {
		for idxCol := 0; idxCol < len(resultRow); idxCol++ {

			if idxCol == len(resultRow)-1 {
				colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
				reportFile.SetCellValue("Sheet1", colName, getStatusName(resultRow[idxCol]))
			} else {

				res_int, err := strconv.Atoi(resultRow[idxCol])
				if err != nil {
					res_float, err := strconv.ParseFloat(resultRow[idxCol], 64)
					if err == nil { // float
						colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
						reportFile.SetCellFloat("Sheet1", colName, res_float, 2, 32)

					} else { // string
						if resultRow[idxCol] == "null" {
							resultRow[idxCol] = ""
						}
						colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
						reportFile.SetCellValue("Sheet1", colName, resultRow[idxCol])
					}
				} else { // int
					colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
					reportFile.SetCellInt("Sheet1", colName, res_int)
				}
			}
		}
	}

	buffer, _ := reportFile.WriteToBuffer()

	return nil, buffer.Bytes()
}

func (m *ExcelReportAction) CreateUserReport(name string, searchItem *repository.UserReportRequest) (error, []byte) {

	results, err := m.ExcelReportRepository.ExecuteUserReport(searchItem)
	if err != nil {
		return err, []byte{}
	}

	reportFile := excelize.NewFile()
	// Create a new sheet.
	reportFile.NewSheet("Sheet1")
	// header
	colIdx := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z"}

	reportFile.SetCellValue("Sheet1", "A1", "ID")
	reportFile.SetCellValue("Sheet1", "B1", "UserName")
	reportFile.SetCellValue("Sheet1", "C1", "FirstName")
	reportFile.SetCellValue("Sheet1", "D1", "LastName")
	reportFile.SetCellValue("Sheet1", "E1", "Agency")
	reportFile.SetCellValue("Sheet1", "F1", "Email")
	reportFile.SetCellValue("Sheet1", "G1", "Status")
	reportFile.SetCellValue("Sheet1", "H1", "Phone")
	reportFile.SetCellValue("Sheet1", "I1", "Role")

	reportFile.SetColWidth("Sheet1", "H", "H", 20)

	colName := ""
	// values
	for idxRow, resultRow := range results {
		for idxCol := 0; idxCol < len(resultRow); idxCol++ {

			if idxCol == len(resultRow)-3 {
				status := ""
				colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
				if resultRow[idxCol] == "1" {
					status = "actived"
				} else {
					status = "inactived"
				}
				reportFile.SetCellValue("Sheet1", colName, status)
			} else {
				res_int, err := strconv.Atoi(resultRow[idxCol])
				if err != nil {
					res_float, err := strconv.ParseFloat(resultRow[idxCol], 64)
					if err == nil { // float
						colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
						reportFile.SetCellFloat("Sheet1", colName, res_float, 2, 32)

					} else { // string
						if resultRow[idxCol] == "null" {
							resultRow[idxCol] = ""
						}
						colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
						reportFile.SetCellValue("Sheet1", colName, resultRow[idxCol])
					}
				} else { // int
					colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
					reportFile.SetCellInt("Sheet1", colName, res_int)
				}
			}
		}
	}

	buffer, _ := reportFile.WriteToBuffer()

	return nil, buffer.Bytes()
}

func (m *ExcelReportAction) CreateLoyaltyReport(name string, searchItem *loyalty.LoyaltyReportRequest) (error, []byte) {

	results, err := m.ExcelReportRepository.ExecuteLoyaltyReport(searchItem.ProfileId, searchItem.AgencyId, searchItem.AgentId)
	if err != nil {
		return err, []byte{}
	}

	reportFile := excelize.NewFile()
	// Create a new sheet.
	reportFile.NewSheet("Sheet1")
	// header
	colIdx := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z"}

	reportFile.SetCellValue("Sheet1", "A1", "Profile")
	reportFile.SetCellValue("Sheet1", "B1", "AgencyID")
	reportFile.SetCellValue("Sheet1", "C1", "Name")
	reportFile.SetCellValue("Sheet1", "D1", "AgentID")
	reportFile.SetCellValue("Sheet1", "E1", "Status")
	reportFile.SetCellValue("Sheet1", "F1", "FirstName")
	reportFile.SetCellValue("Sheet1", "G1", "LastName")
	reportFile.SetCellValue("Sheet1", "H1", "Email")
	reportFile.SetCellValue("Sheet1", "I1", "ActivePoints")
	reportFile.SetCellValue("Sheet1", "J1", "PendingPoints")
	reportFile.SetCellValue("Sheet1", "K1", "MarketingPoints")
	reportFile.SetCellValue("Sheet1", "L1", "PointsExpiringIn30Days")
	reportFile.SetCellValue("Sheet1", "M1", "Stayed")
	reportFile.SetCellValue("Sheet1", "N1", "Future")
	reportFile.SetCellValue("Sheet1", "O1", "TotalPoints")

	colName := ""
	// values
	for idxRow, resultRow := range results {
		for idxCol := 0; idxCol < len(resultRow); idxCol++ {

			if idxCol == 0 {
				profile := ""
				colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
				profile = utils.GetCountryFromProfileString(resultRow[idxCol])
				reportFile.SetCellValue("Sheet1", colName, profile)
			} else {
				res_int, err := strconv.Atoi(resultRow[idxCol])
				if err != nil {
					res_float, err := strconv.ParseFloat(resultRow[idxCol], 64)
					if err == nil { // float
						colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
						reportFile.SetCellFloat("Sheet1", colName, res_float, 2, 32)

					} else { // string
						if resultRow[idxCol] == "null" {
							resultRow[idxCol] = ""
						}
						colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
						reportFile.SetCellValue("Sheet1", colName, resultRow[idxCol])
					}
				} else { // int
					colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
					reportFile.SetCellInt("Sheet1", colName, res_int)
				}
			}
		}
	}

	buffer, _ := reportFile.WriteToBuffer()

	return nil, buffer.Bytes()
}

func (m *ExcelReportAction) CreateRoomresOnlyReport(name string, searchItem *repository.RoomresOnlyReportRequest) (error, []byte) {

	results, err := m.ExcelReportRepository.ExecuteRoomresOnlyReport(searchItem)
	if err != nil {
		return err, []byte{}
	}

	reportFile := excelize.NewFile()
	// Create a new sheet.
	reportFile.NewSheet("Sheet1")
	// header
	colIdx := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z"}

	reportFile.SetCellValue("Sheet1", "A1", "BookingID")
	reportFile.SetCellValue("Sheet1", "B1", "Provider")
	reportFile.SetCellValue("Sheet1", "C1", "Reference")
	reportFile.SetCellValue("Sheet1", "D1", "Booking Date")
	reportFile.SetCellValue("Sheet1", "E1", "CheckIn")
	reportFile.SetCellValue("Sheet1", "F1", "CheckOut")
	reportFile.SetCellValue("Sheet1", "G1", "Status")
	reportFile.SetCellValue("Sheet1", "H1", "Total")

	colName := ""
	// values
	for idxRow, resultRow := range results {
		for idxCol := 0; idxCol < len(resultRow); idxCol++ {

			if idxCol == len(resultRow)-2 {
				colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
				reportFile.SetCellValue("Sheet1", colName, getStatusName(resultRow[idxCol]))
			} else {
				res_int, err := strconv.Atoi(resultRow[idxCol])
				if err != nil {
					res_float, err := strconv.ParseFloat(resultRow[idxCol], 64)
					if err == nil { // float
						colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
						reportFile.SetCellFloat("Sheet1", colName, res_float, 2, 32)

					} else { // string
						if resultRow[idxCol] == "null" {
							resultRow[idxCol] = ""
						}
						colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
						reportFile.SetCellValue("Sheet1", colName, resultRow[idxCol])
					}
				} else { // int
					colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
					reportFile.SetCellInt("Sheet1", colName, res_int)
				}
			}
		}
	}

	buffer, _ := reportFile.WriteToBuffer()

	return nil, buffer.Bytes()
}

func (m *ExcelReportAction) CreateSupplierMatchReport(name string, searchItem *repository.SupplierMatchReportRequest) (error, []byte) {

	results, err := m.ExcelReportRepository.ExecuteSupplierMatchReport(searchItem)
	if err != nil {
		return err, []byte{}
	}

	reportFile := excelize.NewFile()
	// Create a new sheet.
	reportFile.NewSheet("Sheet1")
	// header
	colIdx := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z"}

	reportFile.SetCellValue("Sheet1", "A1", "BookingID")
	reportFile.SetCellValue("Sheet1", "B1", "Provider")
	reportFile.SetCellValue("Sheet1", "C1", "Reference")
	reportFile.SetCellValue("Sheet1", "D1", "BookingDate")
	reportFile.SetCellValue("Sheet1", "E1", "CheckIn")
	reportFile.SetCellValue("Sheet1", "F1", "CheckOut")
	reportFile.SetCellValue("Sheet1", "G1", "Status")
	reportFile.SetCellValue("Sheet1", "H1", "Total")
	reportFile.SetCellValue("Sheet1", "I1", "RR Total")
	reportFile.SetCellValue("Sheet1", "J1", "Refunded")
	reportFile.SetCellValue("Sheet1", "K1", "IsError")
	reportFile.SetCellValue("Sheet1", "L1", "IsMismatchAmount")
	reportFile.SetCellValue("Sheet1", "M1", "IsMismatchCancellation")

	// values
	for idx, resultRow := range results {
		colNameA := fmt.Sprintf("%s%d", colIdx[0], idx+2)
		colNameB := fmt.Sprintf("%s%d", colIdx[1], idx+2)
		colNameC := fmt.Sprintf("%s%d", colIdx[2], idx+2)
		colNameD := fmt.Sprintf("%s%d", colIdx[3], idx+2)
		colNameE := fmt.Sprintf("%s%d", colIdx[4], idx+2)
		colNameF := fmt.Sprintf("%s%d", colIdx[5], idx+2)
		colNameG := fmt.Sprintf("%s%d", colIdx[6], idx+2)
		colNameH := fmt.Sprintf("%s%d", colIdx[7], idx+2)
		colNameI := fmt.Sprintf("%s%d", colIdx[8], idx+2)
		colNameJ := fmt.Sprintf("%s%d", colIdx[9], idx+2)
		colNameK := fmt.Sprintf("%s%d", colIdx[10], idx+2)
		colNameL := fmt.Sprintf("%s%d", colIdx[11], idx+2)
		colNameM := fmt.Sprintf("%s%d", colIdx[12], idx+2)

		reportFile.SetCellValue("Sheet1", colNameA, resultRow.BookingId)
		reportFile.SetCellValue("Sheet1", colNameB, resultRow.ProviderName)

		res_int, err := strconv.Atoi(resultRow.Ref)
		if err == nil {
			reportFile.SetCellInt("Sheet1", colNameC, res_int)
		} else {
			reportFile.SetCellValue("Sheet1", colNameC, "")
		}
		reportFile.SetCellValue("Sheet1", colNameD, resultRow.BookingDate)
		reportFile.SetCellValue("Sheet1", colNameE, resultRow.CheckIn)
		reportFile.SetCellValue("Sheet1", colNameF, resultRow.CheckOut)
		reportFile.SetCellValue("Sheet1", colNameG, resultRow.StatusRaw)
		reportFile.SetCellValue("Sheet1", colNameH, resultRow.Total)
		reportFile.SetCellValue("Sheet1", colNameI, resultRow.MyProviderTotal)
		reportFile.SetCellValue("Sheet1", colNameJ, resultRow.Refunded)
		reportFile.SetCellValue("Sheet1", colNameK, resultRow.IsError)
		reportFile.SetCellValue("Sheet1", colNameL, resultRow.IsMismatchAmount)
		reportFile.SetCellValue("Sheet1", colNameM, resultRow.IsMismatchCancellation)
	}

	buffer, _ := reportFile.WriteToBuffer()

	return nil, buffer.Bytes()
}

func (m *ExcelReportAction) CreateNullPaidDateReport(name string, searchItem *repository.NPaidDateReportRequest) (error, []byte) {

	results, err := m.ExcelReportRepository.ExecuteNullPaidDateReport(searchItem)
	if err != nil {
		return err, []byte{}
	}

	reportFile := excelize.NewFile()
	// Create a new sheet.
	reportFile.NewSheet("Sheet1")
	// header
	colIdx := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z"}

	reportFile.SetCellValue("Sheet1", "A1", "ID")
	reportFile.SetCellValue("Sheet1", "B1", "Itinerary")
	reportFile.SetCellValue("Sheet1", "C1", "PaymentRef")
	reportFile.SetCellValue("Sheet1", "D1", "Agency")
	reportFile.SetCellValue("Sheet1", "E1", "Supplier")
	reportFile.SetCellValue("Sheet1", "F1", "Hotel")
	reportFile.SetCellValue("Sheet1", "G1", "Check in")
	reportFile.SetCellValue("Sheet1", "H1", "Check out")
	reportFile.SetCellValue("Sheet1", "I1", "Reference")
	reportFile.SetCellValue("Sheet1", "J1", "Room type")
	reportFile.SetCellValue("Sheet1", "K1", "Customer name")
	reportFile.SetCellValue("Sheet1", "L1", "Status")
	reportFile.SetCellValue("Sheet1", "M1", "Total")

	colName := ""
	// values
	for idxRow, resultRow := range results {
		for idxCol := 0; idxCol < len(resultRow); idxCol++ {

			if idxCol == len(resultRow)-2 {
				colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
				reportFile.SetCellValue("Sheet1", colName, getStatusName(resultRow[idxCol]))
			} else {
				res_int, err := strconv.Atoi(resultRow[idxCol])
				if err != nil {
					res_float, err := strconv.ParseFloat(resultRow[idxCol], 64)
					if err == nil { // float
						colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
						reportFile.SetCellFloat("Sheet1", colName, res_float, 2, 32)

					} else { // string
						if resultRow[idxCol] == "null" {
							resultRow[idxCol] = ""
						}
						colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
						reportFile.SetCellValue("Sheet1", colName, resultRow[idxCol])
					}
				} else { // int
					colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
					reportFile.SetCellInt("Sheet1", colName, res_int)
				}
			}
		}
	}

	buffer, _ := reportFile.WriteToBuffer()

	return nil, buffer.Bytes()
}
func (m *ExcelReportAction) CreateAgentsListsReport(name string, searchItem *repository.SegmentationAgentsLists) (error, []byte) {

	results, err := m.ExcelReportRepository.ExecuteSegmentationAgentsListsReport(searchItem.ProfileId, searchItem.AgentStatus, searchItem.RowNum, searchItem.ColNum, searchItem.AgentType)
	if err != nil {
		return err, []byte{}
	}
	reportFile := excelize.NewFile()
	// Create a new sheet.
	reportFile.NewSheet("Sheet1")
	// header
	colIdx := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z"}

	reportFile.SetCellValue("Sheet1", "A1", "Agent ID")
	reportFile.SetCellValue("Sheet1", "B1", "Name")
	reportFile.SetCellValue("Sheet1", "C1", "Agency Name")
	reportFile.SetCellValue("Sheet1", "D1", "Signup Date")
	reportFile.SetCellValue("Sheet1", "E1", "Loyalty Tier Level")
	reportFile.SetCellValue("Sheet1", "F1", "New Record")
	colName := ""
	// values
	for idxRow, resultRow := range results {
		for idxCol := 0; idxCol < len(resultRow); idxCol++ {
			if idxCol == 3 {
				dateStr := resultRow[idxCol]
				parsedDate, err := time.Parse("2006-01-02 15:04:05 -0700 -0700", dateStr)
				if err == nil {
					formattedDate := parsedDate.Format("02-Jan-2006")
					colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
					reportFile.SetCellValue("Sheet1", colName, formattedDate)
					continue
				}
			}

			res_int, err := strconv.Atoi(resultRow[idxCol])
			if err != nil {
				res_float, err := strconv.ParseFloat(resultRow[idxCol], 64)
				if err == nil { // float
					colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
					reportFile.SetCellFloat("Sheet1", colName, res_float, 2, 32)

				} else { // string
					if resultRow[idxCol] == "null" {
						resultRow[idxCol] = ""
					}
					colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
					reportFile.SetCellValue("Sheet1", colName, resultRow[idxCol])
				}
			} else { // int
				colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
				reportFile.SetCellInt("Sheet1", colName, res_int)
			}
		}
	}

	buffer, _ := reportFile.WriteToBuffer()

	return nil, buffer.Bytes()
}
func getStatusName(status string) string {
	switch status {
	case "0":
		return "New"
	case "1":
		return "Booking Received"
	case "3":
		return "Booking Pending"
	case "5":
		return "Booking Confirmed"
	case "10":
		return "Booking Cancelled"
	case "14":
		return "Cancelled With Charges"
	case "100":
		return "Itinerary Draft"
	case "101":
		return "Itinerary Deleted"
	case "102":
		return "Itinerary Unavailable"
	case "103":
		return "Itinerary Expired"
	case "104":
		return "Itinerary Hold"
	case "105":
		return "Itinerary Hold New"
	case "106":
		return "Itinerary Hold Cancel"
	case "107":
		return "Itinerary Hold Pending"
	case "108":
		return "Itinerary Hold Failed"
	case "109":
		return "Itinerary Deferred"
	default:
		return "-"
	}
}
