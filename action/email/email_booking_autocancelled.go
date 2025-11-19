package email

import (
	"fmt"
	"os"
	"strconv"

	// . "roomres/model"
	"roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"

	"github.com/xuri/excelize/v2"
)

var SQL_HELD_BOOKING_REPORT string = `
SELECT bookings.id, 
	case 
		when itinerary.cancellation_deadline < timestamp '1900-01-01' then ''
		else  
		itinerary.cancellation_deadline
	end as itinerary_cancellation_deadline, 
	case
		when itinerary.hold_at < timestamp '1900-01-01' then ''
		else 
			itinerary.hold_at
	end as hold_at, itinerary.code as itinerary_code,
agencies.name as agencyname, providers.name as providername,  activepropertylist."Name" as hotelname, bookings.check_in, bookings.check_out, 
bookings.booking_ref, bookings.room_type, bookings.customer_name, bookings.status, (bookings.total::numeric)::text
FROM bookings left join itinerary on itinerary.id = bookings.itinerary_id left join activepropertylist on activepropertylist."EANHotelID" = bookings.hotel_id
left join agencies on agencies.id = bookings.agency_id left join providers on providers.id = bookings.provider_id
WHERE bookings.status = 104 and itinerary.status <> 5
order by itinerary.hold_at desc
`

func (m *EmailAction) SendEmailAutoCancelledHelds(emails []string, bookingHeld []*model.BookingHeld, totalCount int) {

	template := resource.CreateEmailAutoCancelledHeldsTemplate()

	var data struct {
		Bookings         []*model.BookingHeld
		TotalCount       int
		AffiliateProfile *repository.AffiliateProfile
		ResourceHelper   *resource.ResourceHelper
	}

	data.Bookings = bookingHeld
	data.TotalCount = totalCount
	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
	}

	/*------------ Local test for email  ---------------*/
	email_f, err := os.OpenFile(
		"../email_transfer.html",
		os.O_WRONLY|os.O_TRUNC|os.O_CREATE,
		0666,
	)

	if err != nil {
		// print it out
		fmt.Println("File open fail!")
	}
	defer email_f.Close()

	byteSlice := []byte(output)
	_, err = email_f.Write(byteSlice)
	if err != nil {
		fmt.Println("File writing fail!")
	}
	/*---------------- add excel report ----------------------------------*/

	err, content := m.CreateHeldBookingReport()

	if err != nil {
		fmt.Println("Report can not create.")
	}
	excelAttachments := []*utils.EmailAttachment{}

	if content != nil {
		excelAttachments = append(excelAttachments,
			&utils.EmailAttachment{
				Type:      "application/octet-stream",
				Name:      "held booking report.xlsx",
				ContentId: "HeldBookingReport",
				Payload:   content,
			},
		)
	}
	/*----------------------------------------------------------------------*/
	emailAddress := &utils.EmailAddress{}
	emailAddress.Email = os.Getenv("ROOMRES_AU_SUPPORT_EMAIL")
	emailAddress.Name = os.Getenv("ROOMRES_AU_BOOKING_EMAIL_NAME")

	emailFrom := emailAddress

	emailTos := utils.ConvertToEmailAddresses(emails)
	fmt.Println("------>", emailFrom, emailTos, bookingHeld)

	subject := fmt.Sprintf("Auto cancelled held booking report")

	m.EmailClient.SendEmailMulti(
		emailFrom,
		emailTos,
		&utils.EmailBody{
			Subject:  subject,
			HtmlBody: output,
			TextBody: subject,
		},
		excelAttachments,
	)

}

func (m *EmailAction) CreateHeldBookingReport() (error, []byte) {
	sql := SQL_HELD_BOOKING_REPORT
	results, err := m.ExcelReportRepository.Execute(sql)
	if err != nil {
		return err, []byte{}
	}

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
