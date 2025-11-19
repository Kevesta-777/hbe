package action

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"roomres/api/config"
	. "roomres/api/model"
	"roomres/api/repository"

	"github.com/jinzhu/gorm"
	"github.com/labstack/echo"
	"github.com/xuri/excelize/v2"
)

var SQL_GET_DUPLICATE_REPORT string = `
select bookings.id, agencies.name as agencyname, providers.name as providername, 
activepropertylist."Name" as hotelname, bookings.created_at, bookings.check_in,  bookings.check_out, bookings.booking_ref, bookings.room_type,
users.username as username, bookings.status, (bookings.total::numeric)::text, dupbookings.order_id 
from (select bookings.* from 
	(select agency_id, customer_name, room_type, check_in, check_out, min(created_at) created_at,
		count(agency_id) as num_duplicates, ROW_NUMBER () OVER (ORDER BY min(created_at)) as order_id
	from (select * from bookings where (status = 5 or status = 104 or status = 109) and product_type_id = 1) bookings
	group by agency_id, customer_name, room_type, check_in, check_out
	having (count(agency_id) > 1 and count(customer_name) > 1 and count(room_type) > 1 
			and count(check_in) > 1 and count(check_out) > 1) and check_in >= now()
	) bookings, agencies
	 where bookings.agency_id = agencies.id
	 order by check_in desc) dupbookings, bookings, agencies, users, activepropertylist, providers
	 where dupbookings.agency_id = bookings.agency_id and dupbookings.customer_name = bookings.customer_name
	 and dupbookings.room_type = bookings.room_type and dupbookings.check_in = bookings.check_in
	 and dupbookings.check_out = bookings.check_out and (bookings.status = 5 or bookings.status = 104 or bookings.status = 109)
	 and bookings.agency_id = agencies.id and bookings.user_id = users.id 
	and bookings.hotel_id = activepropertylist."EANHotelID"
	and bookings.provider_id = providers.id
	order by dupbookings.order_id, bookings.created_at
`

var SQL_GET_DEFFERED_CONFIRM_REPORT string = `
SELECT bookings.id, itinerary.code as itinerary_code, agencies.name as agencyname, providers.name as providername,  
activepropertylist."Name" as hotelname, itinerary.cancellation_deadline as itinerary_cancellation_deadline,
bookings.check_in,  bookings.check_out, bookings.booking_ref, bookings.room_type, bookings.customer_name, bookings.status, 
(itinerary.cancellation_deadline  - agencies.defer_days * INTERVAL '1 day') as defer_payment_date, (bookings.total::numeric)::text

FROM bookings 
left join activepropertylist on activepropertylist."EANHotelID" = bookings.hotel_id left join itinerary on itinerary.id = bookings.itinerary_id
left join agencies on agencies.id = bookings.agency_id left join providers on providers.id = bookings.provider_id
WHERE bookings.status = 109
order by itinerary_cancellation_deadline desc
`
var SQL_GET_HELD_BOOKING_REPORT string = `
SELECT bookings.id, itinerary.cancellation_deadline as itinerary_cancellation_deadline, itinerary.hold_at as hold_at, itinerary.code as itinerary_code,
agencies.name as agencyname, providers.name as providername,  activepropertylist."Name" as hotelname, bookings.check_in,  bookings.check_out,
bookings.booking_ref, bookings.room_type, bookings.customer_name, bookings.status, (bookings.total::numeric)::text
FROM bookings left join itinerary on itinerary.id = bookings.itinerary_id left join activepropertylist on activepropertylist."EANHotelID" = bookings.hotel_id
left join agencies on agencies.id = bookings.agency_id left join providers on providers.id = bookings.provider_id
WHERE bookings.status = 104 and itinerary.status = 5
order by itinerary.hold_at desc
`

var SQL_GET_FAILED_TO_CANCLE_REPORT string = `
SELECT bookings.id, itinerary.cancellation_deadline as itinerary_cancellation_deadline, itinerary.hold_at as hold_at, itinerary.code as itinerary_code,
agencies.name as agencyname, providers.name as providername,  activepropertylist."Name" as hotelname, bookings.check_in,  bookings.check_out,
bookings.booking_ref, bookings.room_type, bookings.customer_name, bookings.status, (bookings.total::numeric)::text
FROM bookings left join itinerary on itinerary.id = bookings.itinerary_id left join activepropertylist on activepropertylist."EANHotelID" = bookings.hotel_id
left join agencies on agencies.id = bookings.agency_id left join providers on providers.id = bookings.provider_id
WHERE bookings.status = 104 and itinerary.status <> 5
order by itinerary.hold_at desc
`

type ReportAction struct {
	Context          echo.Context
	ReportRepository *repository.ReportRepository
}

func NewReportAction(context echo.Context) *ReportAction {
	return &ReportAction{
		Context:          context,
		ReportRepository: repository.NewReportRepository(context.Get("db").(*gorm.DB)),
	}
}

func (m *ReportAction) GetReports(query string) (reports []*config.Report, err error) {
	conf := config.LoadConfiguration("./config/config.json")
	reportsConf := conf.Reports

	return reportsConf, nil
}

func (m *ReportAction) GetReport(id int) (*Report, error) {
	return m.ReportRepository.Find(id)
}

func (m *ReportAction) CreateReport(name string) (error, string) {
	// 1. get configuration
	fmt.Printf("Here -1 \n")
	conf := config.LoadConfiguration("./config/config.json")
	reportsConf := conf.Reports
	var reportConf *config.Report = nil
	for _, c := range reportsConf {
		if c.Name == name {
			reportConf = c
			break
		}
	}

	if reportConf != nil {
		// 2. execute raw sql
		fmt.Printf("Here -2 \n")
		sql := reportConf.Query
		results, err := m.ReportRepository.Execute(sql)
		if err != nil {
			return err, ""
		}
		fmt.Printf("results=%s\n", results)
		// 3. read excel template
		fmt.Printf("Here -3 \n")
		xlsx, err := excelize.OpenFile(reportConf.PathToTemplate)
		if err != nil {
			fmt.Println(err)
			return err, ""
		}

		reportFile := excelize.NewFile()
		// Create a new sheet.
		reportFile.NewSheet("Sheet1")
		// header
		colIdx := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z"}

		rows, _ := xlsx.GetRows("Sheet1")

		for rowIdx, row := range rows {
			for idx, colCell := range row {
				col := strings.TrimSpace(colCell)
				if col != "" {
					colName := fmt.Sprintf("%s%d", colIdx[idx], rowIdx+1)
					reportFile.SetCellValue("Sheet1", colName, col)
				}
			}
		}
		// values
		for idxRow, resultRow := range results {
			for idxCol := 0; idxCol < len(resultRow); idxCol++ {
				colName := fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+reportConf.HeaderRows+1)
				reportFile.SetCellValue("Sheet1", colName, resultRow[idxCol])
			}
		}
		// Save xlsx file by the given path.
		fileName := fmt.Sprintf("Report-%s.xlsx", time.Now().Format("20060102150405"))

		path, err := os.Getwd()

		physicalPath := fmt.Sprintf("%s/reports/reports/%s", path, fileName)
		fmt.Printf("physicalPath = %s\n", physicalPath)
		err = reportFile.SaveAs(physicalPath)
		if err != nil {
			fmt.Println(err)
			return err, physicalPath
		}

		return nil, "/static/reports/" + fileName
	}

	return nil, ""
}

func (m *ReportAction) UpdateReport(report *Report) error {
	return m.ReportRepository.Update(report)
}

func (m *ReportAction) DeleteReport(id int) error {
	return m.ReportRepository.Delete(id)
}

func (m *ReportAction) CreateDupReport(name string) (error, []byte) {

	sql := SQL_GET_DUPLICATE_REPORT
	results, err := m.ReportRepository.Execute(sql)
	if err != nil {
		return err, []byte{}
	}
	fmt.Printf("results=%s\n", results)

	reportFile := excelize.NewFile()
	// Create a new sheet.
	reportFile.NewSheet("Sheet1")
	// header
	colIdx := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z"}

	reportFile.SetCellValue("Sheet1", "A1", "ID")
	reportFile.SetCellValue("Sheet1", "B1", "Agency")
	reportFile.SetCellValue("Sheet1", "C1", "Supplier")
	reportFile.SetCellValue("Sheet1", "D1", "Hotel")
	reportFile.SetCellValue("Sheet1", "E1", "Booking date")
	reportFile.SetCellValue("Sheet1", "F1", "Check in")
	reportFile.SetCellValue("Sheet1", "G1", "Check out")
	reportFile.SetCellValue("Sheet1", "H1", "Reference")
	reportFile.SetCellValue("Sheet1", "I1", "Room type")
	reportFile.SetCellValue("Sheet1", "J1", "Customer name")
	reportFile.SetCellValue("Sheet1", "K1", "Status")
	reportFile.SetCellValue("Sheet1", "L1", "Total")

	colName := ""
	// values
	for idxRow, resultRow := range results {
		fmt.Println("resultRow", len(resultRow))
		for idxCol := 0; idxCol < len(resultRow)-1; idxCol++ {

			if idxCol == len(resultRow)-3 {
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

func (m *ReportAction) CreateDeferredConfirmedReport(name string) (error, []byte) {

	sql := SQL_GET_DEFFERED_CONFIRM_REPORT
	results, err := m.ReportRepository.Execute(sql)
	if err != nil {
		return err, []byte{}
	}
	fmt.Printf("results=%s\n", results)

	reportFile := excelize.NewFile()
	// Create a new sheet.
	reportFile.NewSheet("Sheet1")
	// header
	colIdx := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z"}

	reportFile.SetCellValue("Sheet1", "A1", "ID")
	reportFile.SetCellValue("Sheet1", "B1", "Itinerary")
	reportFile.SetCellValue("Sheet1", "C1", "Agency")
	reportFile.SetCellValue("Sheet1", "D1", "Supplier")
	reportFile.SetCellValue("Sheet1", "E1", "Hotel")
	reportFile.SetCellValue("Sheet1", "F1", "Itinerary CancelDeadline")
	reportFile.SetCellValue("Sheet1", "G1", "Check in")
	reportFile.SetCellValue("Sheet1", "H1", "Check out")
	reportFile.SetCellValue("Sheet1", "I1", "Reference")
	reportFile.SetCellValue("Sheet1", "J1", "Room type")
	reportFile.SetCellValue("Sheet1", "K1", "Customer name")
	reportFile.SetCellValue("Sheet1", "L1", "Status")
	reportFile.SetCellValue("Sheet1", "M1", "Defer Payment Date")
	reportFile.SetCellValue("Sheet1", "N1", "Total")

	colName := ""
	// values
	for idxRow, resultRow := range results {
		fmt.Println("resultRow", len(resultRow))
		for idxCol := 0; idxCol < len(resultRow); idxCol++ {

			if idxCol == len(resultRow)-3 {
				colName := fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
				reportFile.SetCellValue("Sheet1", colName, "Itinerary Deffered")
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

func (m *ReportAction) CreateHeldbookingsReport(name string, fCheck string) (error, []byte) {
	var sql string
	if fCheck == "failToCancel" {
		sql = SQL_GET_FAILED_TO_CANCLE_REPORT
	} else {
		sql = SQL_GET_HELD_BOOKING_REPORT
	}

	results, err := m.ReportRepository.Execute(sql)
	if err != nil {
		return err, []byte{}
	}
	fmt.Printf("results=%s\n", results)

	reportFile := excelize.NewFile()
	// Create a new sheet.
	reportFile.NewSheet("Sheet1")
	// header
	colIdx := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z"}

	reportFile.SetCellValue("Sheet1", "A1", "ID")
	reportFile.SetCellValue("Sheet1", "B1", "CancelDeadline")
	reportFile.SetCellValue("Sheet1", "C1", "Held At")
	reportFile.SetCellValue("Sheet1", "D1", "Itinerary")
	reportFile.SetCellValue("Sheet1", "E1", "Agency")
	reportFile.SetCellValue("Sheet1", "F1", "Supplier")
	reportFile.SetCellValue("Sheet1", "G1", "Hotel")
	reportFile.SetCellValue("Sheet1", "H1", "Check in")
	reportFile.SetCellValue("Sheet1", "I1", "Check out")
	reportFile.SetCellValue("Sheet1", "J1", "Reference")
	reportFile.SetCellValue("Sheet1", "K1", "Room type")
	reportFile.SetCellValue("Sheet1", "L1", "Customer")
	reportFile.SetCellValue("Sheet1", "M1", "Status")
	reportFile.SetCellValue("Sheet1", "N1", "Total")

	colName := ""
	// values
	for idxRow, resultRow := range results {
		for idxCol := 0; idxCol < len(resultRow); idxCol++ {

			if idxCol == len(resultRow)-2 {
				colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
				reportFile.SetCellValue("Sheet1", colName, "Itinerary Hold")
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
