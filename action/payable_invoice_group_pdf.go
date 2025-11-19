package action

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	_ "image/png"
	"roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
	"strings"
)

const PdfTemplate_part1 string = `<!doctype html>
<html class="no-js" lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>Booking confirmation</title>
    <style type="text/css">
    html, body { color:#333; font-size:14px; font-family:Helvetica, Arial, sans-serif; margin:0; }
    body { padding:10px; }
    main { margin:0 auto; width:800px; }
    .title-part {
        	
	}
	.agency-name {
		font-size:8px;
		font-weight:600;
		margin-bottom:2px;
	}
	.title { 
		font-weight:600;
		font-size:16px;
		margin-bottom:20px;
	}
	.agency-name-value {
	   font-size:8px;
	   margin-bottom:8px;
	}
	.payment-date {
		font-size:8px;
		font-weight:600;
		margin-bottom:2px;
	}
	.payment-date-bottom {
		font-size:8px;
		font-weight:600;
		margin-bottom:4px;
	}
	.payment-date-value {
		font-size:8px;
	}
	.right-title {
		font-size:8px;
		font-weight:600;
		margin-bottom:2px;
	}
	.right-value {
		font-size:8px;
		margin-bottom:2px;
	}
	.bottom-value {
		font-size:8px;
		margin-bottom:3px;
	}
	.right-part {
		 text-align:right;
		 float:right;
	}
	.d-flex {
		display:flex;
	}
	.column {
	  margin-right:15px;
	}
	.head-line {
		display:flex;
		width:100%;
		border-bottom:1px solid black;
		font-size:8px;
		padding-bottom:2px;
		font-weight:600;
		margin-bottom:4px;
		text-align:left;
	}
	.credit-title {
		font-size:10px;
		margin:3px 0;
		margin-top:7px;

	}
	.border-line {
		width:100%;
		height: 1px;
		background-color:1px solid black;
		font-size:12px;
		padding-bottom:2px;
	}
	.content-line {
		  display:flex;
		  width:100%;
		  font-size:10px;
		  padding-bottom:2px;
		  padding:3px 0;
	}
	
	.agent {
		flex:1;
	}
	.booking-id {
		flex:1;
		
	}
	.content-booking-id {
		flex:1;
		
	}
	.id-content {
		padding-left:10px;
	}
	.hotelName {
		flex:1;
	}
	.total {
		flex:1;
		text-align:right;
	}
	.customer {
		flex:1;
		padding-left:15px;
	}
	.divider {
	  width:200px;
	  border-top:1px solid black;
	  margin-top:20px;
	  display:flex;
	  justify-content:space-between;
	  font-size:10px;
	  padding-top:20px;
	}
	.table-container {
		padding:20px;
	}
	.logo-image {
		width: 170px;
		margin-right:25px;
		margin-bottom:10px;
		object-fit:cover;
	}
	table {border-collapse: collapse; border-spacing: 0;}
	thead tr th {
		border-bottom: 1px solid black; 
		border-collapse: separate; 
		border-spacing: 5px 5px;
		padding-bottom:5px;
		margin-bottom:5px;
	} 
	.text-right {
		text-align: right;
	}
`
const PdfTemplate_part3 string = `
    </style>
  </head>
  <body>
    {{ template "CONTENT" . }}
  </body>
</html>
`

const PdfBody string = `
		<div style="display:flex; justify-content:space-between; margin-top:100px;">
			<table style="width:100%">
				<tr>
					<td>
						<div class="title-part">
							<div class="title"><h4>STATEMENT FOR PAYMENT</h4></div>
							<div class="agency-name"><h4>{{.AgencyName}}</h4></div>
							<div class="agency-name-value">{{.Attn}}</div>
							<div class="payment-date"><h4>Payment Due Date:</h4></div>
							<div class="payment-date-value">{{.PaymentDueDate}}</div>
						</div>
					</td>
					<td align="right">
						<div class="right-part">
							<img  class="logo-image" src="https://content-room-res.s3.ap-southeast-2.amazonaws.com/excel_logo.png" alt="logo"/>
							<table>
								<tr>
									<td style="vertical-align:top;">
										<div class="column" style="text-align:left">
											<div class="right-title"><h4>Statement Date:</h4></div>
											<div class="right-value">{{.StatementDate}}</div>
											<div class="right-title"><h4>Statement Number:</h4></div>
											<div class="right-value">{{.StatementNumber}}</div>
										</div>
									</td>
									<td style="vertical-align:top;">
										<div class="column" style="text-align:left">
											<div class="right-title"><h4>Room-Res.com</h4></div>
											<div class="right-value">{{.Address1}}</div>
											<div class="right-value">{{.Address2}}</div>
											<div class="right-title"><h4>ABN:</h4></div>
											<div class="right-value">{{.Abn}}</div>
										</div> 
									</td>
								</tr>
							</table>
								       	
							</div>
						</div>    
					</td>
				</tr>
			</table>
		</div>
		<div class="table-container">
			<table style="width:100%">
				<thead class="head-container">
					<tr class="head-line">
							<th class="booking-id">Booking ID</th>
							<th class="agent">Agent</th>
							<th class="hotelName">Hotel Name</th>
							<th class="customer">Customer</th>
							<th class="total">Booking Totals</th>
					</tr>
				</thead>
				{{range .PositiveInvoices }}
					<tr class="content-line">
						<td class="content-booking-id">
							<div class="id-content">{{.BookingId}}</div>
						</td>
						<td class="agent">{{.AgencyName}}</td>
						<td class="hotelName">{{.HotelName}}</td>
						<td class="customer">{{.CustomerName}}</td>
						<td class="total">{{.Amount}}</td>
					</tr>
				{{end}}
			</table>
			<div style="width:100%;height:1px;background-color: black; margin-top:2px"></div>
			{{ if gt .NegativeInvoicesLength 0}}
				<div class="credit-title"><h4>Credit</h4></div>
				<table style="width:100%">
			{{else}}
			<div></div>
			{{end}}
			{{range .NegativeInvoices }}
				<tr class="content-line">
					<td class="content-booking-id">
						<div class="id-content">{{.BookingId}}</div>
					</td>
					<td class="agent">{{.AgencyName}}</td>
					<td class="hotelName">{{.HotelName}}</td>
					<td class="customer">{{.CustomerName}}</td>
					<td class="total">{{.Amount}}</td>
				</tr>
			{{end}}
			{{ if gt .NegativeInvoicesLength 0}}
				</table>
			<div class="border-line"></div>
			{{else}}
			<div></div>
			{{end}}
			<table style="width:100%;">
				<tr>
					<td>
						<div style="padding-top:40px;">
							<div class="payment-date-bottom"><h4>Payment Due Date: {{.BottomPaymentDueDate}}</h4></div>
							<div class="bottom-value">Bank name: {{.BankName}}</div>
							<div class="bottom-value">Account name: {{.AccountName}}</div>
							<div class="bottom-value">Bank address: {{.BankAddress}}</div>
							<div class="bottom-value">Account Number: {{.AccountNumber}}</div>
							<div class="bottom-value">SWIFT: {{.Swift}}</div>
							<div class="bottom-value">Currency: {{.Currency}}</div>
						</div>
					</td>
					<td class="text-right" style="vertical-align:top;">
						<div style="text-align:right; float:right;">
							<div class="divider">
								<h4>Total AUD <span style="margin-left:50px;">{{.Total}}</span></h4>
							</div>
						</div>
					</td>
				</tr>
			</table>
		</div>
`

var CouponMasterTemplate = PdfTemplate_part1 + PdfTemplate_part3

func AddCommonFuncs(masterTemplate *template.Template) {
	masterTemplate.Funcs(template.FuncMap{"currency": utils.CurrencyFormatter})
	masterTemplate.Funcs(template.FuncMap{"whole_number": utils.WholeNumberFormatter})
	masterTemplate.Funcs(template.FuncMap{"conditional": utils.ConditionalOperator})
	masterTemplate.Funcs(template.FuncMap{"plural": utils.PluralFormatter})
	masterTemplate.Funcs(template.FuncMap{"add_int": utils.AddInt})
	masterTemplate.Funcs(template.FuncMap{"date_ddmmmyyyy": utils.DateDDMMMYYYFormat})
	masterTemplate.Funcs(template.FuncMap{"date_ddmmmyyyyhhmm": utils.DateDDMMMYYYHHMMFormat})
	masterTemplate.Funcs(template.FuncMap{"date_ddmmmyyyyAthhmm": utils.DateDDMMMYYYAtHHMMFormat})
	masterTemplate.Funcs(template.FuncMap{"html": utils.HtmlFormatter})
}

func CreatePdfMasterTemplate() *template.Template {

	t := template.New("MASTER")
	AddCommonFuncs(t)

	return template.Must(t.Parse(CouponMasterTemplate))
}

func CreatePdfTemplate() *template.Template {

	master := CreatePdfMasterTemplate()

	master.New("CONTENT").Parse(PdfBody)

	return master
}

func (m *PayableInvoiceGroupAction) GetInvoiceListForPdf(payableInvoiceGroupId int) (error, []byte) {
	payableInvoiceGroup := m.PayableInvoiceGroupRepository.Get(payableInvoiceGroupId)
	agency := m.AgencyRepository.Get(payableInvoiceGroup.AgencyId)
	settingJson := m.Context.Profiles[agency.ProfileId].GetVariableValueOrEmpty(repository.PoaCompanyInfoEnum)

	invoiceList := m.PayableInvoiceGroupBookingRepository.GetByGroupId(payableInvoiceGroupId)
	positiveInvoices := m.PayableInvoiceGroupBookingRepository.GetPositiveInvoicesByGroupId(payableInvoiceGroupId)
	negativeInvoices := m.PayableInvoiceGroupBookingRepository.GetNegativeInvoicesByGroupId(payableInvoiceGroupId)

	var basicDataResult model.BasicData
	json.Unmarshal([]byte(settingJson), &basicDataResult)

	/*pdfg, err := wkhtmltopdf.NewPDFGenerator()
	if err != nil {
		log.Fatal(err)
	}

	pdfg.Dpi.Set(300)
	pdfg.Orientation.Set(wkhtmltopdf.OrientationPortrait)
	pdfg.Grayscale.Set(false)
	pdfg.PageSize.Set(wkhtmltopdf.PageSizeA4)

	*/

	// html := "<p>Hello World</p>"
	template := CreatePdfTemplate()

	type InvoiceRecord struct {
		BookingId    int
		AgencyName   string
		HotelName    string
		CustomerName string
		Amount       string
	}
	var data struct {
		AgencyName             string
		StatementDate          string
		NumberOfBooking        int
		PaymentDueDate         string
		BottomPaymentDueDate   string
		StatementNumber        string
		Address1               string
		Address2               string
		Abn                    string
		AccountName            string
		BankAddress            string
		BankName               string
		Bsb                    string
		AccountNumber          string
		Swift                  string
		Currency               string
		Total                  string
		Attn                   string
		PositiveInvoices       []*InvoiceRecord
		NegativeInvoices       []*InvoiceRecord
		NegativeInvoicesLength int
	}
	agencyNameStr := strings.ReplaceAll(agency.Name, " ", "")
	total := 0.0
	for _, invoice := range invoiceList {
		total += float64(invoice.Amount)
	}

	data.BottomPaymentDueDate = payableInvoiceGroup.ReportAt.AddDate(0, 0, 7).Format("02/01/2006")
	data.AgencyName = agency.Name
	data.PaymentDueDate = payableInvoiceGroup.ReportAt.AddDate(0, 0, 7).Format("02-Jan-06")
	data.StatementDate = payableInvoiceGroup.ReportAt.Format("02/01/2006")
	data.StatementNumber = agencyNameStr + "-" + payableInvoiceGroup.ReportAt.Format("02-Jan-06")
	data.Address1 = basicDataResult.AddressLine1
	data.Address2 = basicDataResult.AddressLine2
	data.Abn = basicDataResult.Abn
	data.AccountName = basicDataResult.AccountName
	data.BankAddress = basicDataResult.BankAddress
	data.BankName = basicDataResult.BankName
	data.Bsb = basicDataResult.Bsb
	data.AccountNumber = basicDataResult.AccountNumber
	data.Swift = basicDataResult.Swift
	data.Currency = basicDataResult.Currency
	data.NumberOfBooking = 0

	var financeContact string
	if agency.FinanceContact.Valid {
		financeContact = agency.FinanceContact.String
	} else {
		financeContact = ""
	}

	data.Attn = fmt.Sprintf("Attn: %s", financeContact)
	// data.PositiveInvoices = positiveInvoices
	positiveInvoiceRecords := []*InvoiceRecord{}
	negativeInvoiceRecords := []*InvoiceRecord{}
	for _, positiveInvoice := range positiveInvoices {
		invoiceRecord := &InvoiceRecord{
			BookingId:    positiveInvoice.BookingId,
			AgencyName:   positiveInvoice.AgencyName,
			HotelName:    positiveInvoice.HotelName,
			CustomerName: positiveInvoice.CustomerName,
			Amount:       fmt.Sprintf("%.2f", positiveInvoice.Amount),
		}
		positiveInvoiceRecords = append(positiveInvoiceRecords, invoiceRecord)
	}

	for _, negativeInvoice := range negativeInvoices {
		invoiceRecord := &InvoiceRecord{
			BookingId:    negativeInvoice.BookingId,
			AgencyName:   negativeInvoice.AgencyName,
			HotelName:    negativeInvoice.HotelName,
			CustomerName: negativeInvoice.CustomerName,
			Amount:       fmt.Sprintf("%.2f", negativeInvoice.Amount),
		}
		negativeInvoiceRecords = append(negativeInvoiceRecords, invoiceRecord)
	}

	data.NegativeInvoices = negativeInvoiceRecords
	data.NegativeInvoicesLength = len(negativeInvoiceRecords)
	// data.NegativeInvoices = positiveInvoiceRecords
	data.PositiveInvoices = positiveInvoiceRecords
	data.Total = fmt.Sprintf("%.2f", total)
	output, _ := ExecuteTemplate(template, &data)

	/*
		pdfg.AddPage(wkhtmltopdf.NewPageReader(strings.NewReader(output)))
		// pdfg.AddPage(wkhtmltopdf.NewPageReader(strings.NewReader(html)))
		pdfg.Create()
		return nil, pdfg.Bytes()

	*/

	poaPdf, _ := m.PdfClient.HtmlToPdf(&utils.PdfRequest{Html: output})

	if poaPdf != nil {
		return nil, poaPdf.Pdf
	} else {
		return nil, nil
	}

}

func ExecuteTemplate(template *template.Template, data interface{}) (string, error) {

	var output *bytes.Buffer = bytes.NewBufferString("")

	err := template.Execute(output, data)

	if err != nil {
		return "", err
	}

	//fmt.Printf("template :::  %s\n", output.String())

	return output.String(), nil
}

func (m *PayableInvoiceGroupAction) SendPdfInvoice(request *model.AgencySendPdfInvoice) error {

	template := resource.CreateSendPdfInvoiceTemplate()

	var data struct {
		Agency            *repository.Agency
		AffiliateProfile  *repository.AffiliateProfile
		ResourceHelper    *resource.ResourceHelper
		ContactName       string
		ContactEmail      string
		SenderName        string
		SenderEmail       string
		CcEmails          string
		StatementFromDate string
		StatementToDate   string
	}
	data.ResourceHelper = resource.ResourceHelperGlobal
	data.Agency = m.AgencyRepository.Get(request.Id)
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)
	data.ContactName = request.ContactName
	data.ContactEmail = request.ContactEmail
	data.SenderName = m.PoaSenderSetting.SenderName
	data.SenderEmail = m.PoaSenderSetting.SenderEmail
	data.CcEmails = m.PoaSenderSetting.CcEmails
	data.StatementFromDate = utils.FewDurationBeforeFrom(request.ReportAt, 6+1)
	data.StatementToDate = utils.FewDurationBeforeFrom(request.ReportAt, 1) //request.ReportAt

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
	}

	emailFrom := &utils.EmailAddress{
		Name:  data.SenderName,
		Email: data.SenderEmail,
	}

	emailTos := []*utils.EmailAddress{}
	emailTosMain := []*utils.EmailAddress{}
	emailTosCc := []*utils.EmailAddress{}

	contactEmails := strings.Split(data.ContactEmail, ",")
	if len(contactEmails) > 0 {
		if len(contactEmails) > 1 {
			for _, contactEmail := range contactEmails {
				emailToMain := &utils.EmailAddress{
					Email: contactEmail,
				}
				emailTosMain = append(emailTosMain, emailToMain)
			}
		} else {
			emailTosMain = []*utils.EmailAddress{
				&utils.EmailAddress{Email: data.ContactEmail},
			}
		}
	}

	ccEmails := strings.Split(data.CcEmails, ",")
	if len(ccEmails) > 0 {
		if len(ccEmails) > 1 {
			for _, ccEmail := range ccEmails {
				emailToCc := &utils.EmailAddress{
					Email: ccEmail,
				}
				emailTosCc = append(emailTosCc, emailToCc)
			}
		} else {
			emailTosCc = []*utils.EmailAddress{
				&utils.EmailAddress{Email: data.CcEmails},
			}
		}
	}

	emailTos = append(emailTosMain, emailTosCc...)

	couponAttachments := []*utils.EmailAttachment{}

	_, coupon1 := m.GetInvoiceListForPdf(request.PayableInvoiceGroupId)
	_, coupon2 := m.GetInvoiceListForExcel(request.PayableInvoiceGroupId)

	if coupon1 != nil {
		couponAttachments = append(couponAttachments,
			&utils.EmailAttachment{
				Type:      "application/pdf",
				Name:      fmt.Sprintf("%s%s.pdf", request.AgencyName, request.ReportAt),
				ContentId: "Booking Voucher",
				Payload:   coupon1,
			},
		)
	}

	if coupon2 != nil {
		couponAttachments = append(couponAttachments,
			&utils.EmailAttachment{
				Type:      "application/pdf",
				Name:      fmt.Sprintf("%s%s.xlsx", request.AgencyName, request.ReportAt),
				ContentId: "Booking Voucher",
				Payload:   coupon2,
			},
		)
	}

	subject := fmt.Sprintf("%s Payment on Account Statement week ending %s", request.AgencyName, request.ReportAt)

	m.EmailClient.SendEmailMulti(
		emailFrom,
		emailTos,
		&utils.EmailBody{
			Subject:  subject,
			HtmlBody: output,
			TextBody: subject,
		},
		couponAttachments,
	)
	/*------------ Local test for email  ---------------*/

	// email_sendpdf_f, err := os.OpenFile(
	// 	"../../temp/email_sendpdf.html",
	// 	os.O_WRONLY|os.O_TRUNC|os.O_CREATE,
	// 	0666,
	// )

	// if err != nil {
	// 	// print it out
	// 	fmt.Println("File open fail!")
	// }
	// defer email_sendpdf_f.Close()

	// byteSlice := []byte(output)
	// _, err = email_sendpdf_f.Write(byteSlice)
	// if err != nil {
	// 	fmt.Println("File writing fail!")
	// }

	/*--------------------------------------------------*/

	return nil
}
