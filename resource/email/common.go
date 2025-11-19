package resource

import (
	"html/template"
	"roomres/utils"
)

const EmailMasterTemplate string = `
<!doctype html>
<html class="no-js" lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>@yield('title')</title>
    <style type="text/css">
    html, body { color:#333; font-size:14px; font-family:Helvetica, Arial, sans-serif; margin:0; }
    body { max-width:600px; padding:10px 20px; }
    </style>
  </head>
  <body>
    {{ template "CONTENT" . }}
  </body>
</html>
`

const EmailSignatureTemplate string = `
{{if .AffiliateProfile.AffiliateProfileDetails.IsAffiliate }}
  {{ .ResourceHelper.LoadString .AffiliateProfile.AffiliateProfileDetails.EmailSignature | html }}
{{ else }}
  <p>Kind Regards,<br />The Room-Res.com team</p>
{{ end }} 
`

const EmailSignatureTemplateForSpecialRequest string = `
{{if .AffiliateProfile.AffiliateProfileDetails.IsAffiliate }}
  {{ .ResourceHelper.LoadString .AffiliateProfile.AffiliateProfileDetails.EmailSignature | html }}
{{ else }}
  <p>Kind regards,<br />Room-Res Support team</p>
{{ end }} 
`

const EmailAutoCancelledHelds string = `
<h2>Auto cancelled Held Bookings.</h2>
<p>The number of result : {{ .TotalCount }} </p>
<br />
<table border="1" cellpadding="10" cellspacing="0" style="border:1px solid #ccc">
	<thead>
		<tr bgcolor="#f2f2f2" style="background-color:#f2f2f2;border-bottom:1px solid #ccc;">
			<th scope="col" align="left" style="text-align:left">ID</th>
			<th scope="col" align="left" style="text-align:left">CancelDeadline</th>
			<th scope="col" align="left" style="text-align:left">HeldAt</th>
			<th scope="col" align="left" style="text-align:left">Itinerary</th>
			<th scope="col" align="left" style="text-align:left">Agency</th>
			<th scope="col" align="left" style="text-align:left">Supplier</th>
			<th scope="col" align="left" style="text-align:left">Hotel</th>
			<th scope="col" align="left" style="text-align:left">CheckIn</th>
			<th scope="col" align="left" style="text-align:left">CheckOut</th>
			<th scope="col" align="left" style="text-align:left">Reference</th>
			<th scope="col" align="left" style="text-align:left">RoomType</th>
			<th scope="col" align="left" style="text-align:left">Customer</th>
			<th scope="col" align="left" style="text-align:left">Booking Status</th>
			<th scope="col" align="left" style="text-align:left">Total</th>
		</tr>
	</thead>
	<tbody>
	{{range .Bookings }}
		<tr>
			<td>{{ .Id }}</td>
			<td>{{ .ItineraryCancellactionDeadline | date_ddmmmyyyyhhmm }}</td> 
			<td>{{ .HoldAt | date_ddmmmyyyyhhmm }}</td>
			<td>{{ .ItineraryCode }}</td>
			<td>{{ .AgencyName }}</td>
			<td>{{ .ProviderName }}</td>
			<td>{{ .HotelName }}</td>
			<td>{{ .CheckIn | date_ddmmmyyyy }}</td>
			<td>{{ .CheckOut | date_ddmmmyyyy }}</td>
			<td>{{ .BookingRef }}</td>
			<td>{{ .RoomType }}</td> 
			<td>{{ .CustomerName }}</td>
			<td>Itinerary Hold</td>
			<td>{{ .Total }}</td>
		</tr>
	{{end}}
	</tbody>
</table>
{{ template "SIGNATURE" . }}
`

func AddCommonFuncs(masterTemplate *template.Template) {
	masterTemplate.Funcs(template.FuncMap{"currency": utils.CurrencyFormatter})
	masterTemplate.Funcs(template.FuncMap{"currency_custom": utils.CurrencyFormatterCustomCurrency})
	masterTemplate.Funcs(template.FuncMap{"whole_number": utils.WholeNumberFormatter})
	masterTemplate.Funcs(template.FuncMap{"conditional": utils.ConditionalOperator})
	masterTemplate.Funcs(template.FuncMap{"plural": utils.PluralFormatter})
	masterTemplate.Funcs(template.FuncMap{"add_int": utils.AddInt})
	masterTemplate.Funcs(template.FuncMap{"date_ddmmmyyyy": utils.DateDDMMMYYYFormat})
	masterTemplate.Funcs(template.FuncMap{"date_ddmmmyyyyhhmm": utils.DateDDMMMYYYHHMMFormat})
	masterTemplate.Funcs(template.FuncMap{"date_ddmmmyyyyAthhmm": utils.DateDDMMMYYYAtHHMMFormat})
	masterTemplate.Funcs(template.FuncMap{"html": utils.HtmlFormatter})
}

func CreateMasterEmailTemplate() *template.Template {

	t := template.New("MASTER")
	AddCommonFuncs(t)

	return template.Must(t.Parse(EmailMasterTemplate))
}

func CreateEmailAutoCancelledHeldsTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailAutoCancelledHelds),
		).New("SIGNATURE").Parse("<p>Kind Regards,<br />The Room-Res.com team</p>"),
	)

	return master
}

func CreateAgentEmailConfimationRequestTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailAgentConfirmation),
		).New("SIGNATURE").Parse(EmailSignatureTemplate),
	)

	return master
}

func CreateSendPdfInvoiceTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailSendPdfInvoice),
		).New("SIGNATURE").Parse(EmailSignatureTemplate),
	)

	return master
}

func CreateBookingEmailOfHcnRequestTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailBookingOfHcn),
		).New("SIGNATURE").Parse(EmailSignatureTemplate),
	)

	return master
}

func CreateAgentEmailAttractionConfimationRequestTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailAgentAttractionConfirmation),
		).New("SIGNATURE").Parse(EmailSignatureTemplate),
	)

	return master
}

func CreateAgentEmailAttractionConfimationRequestForUpsellTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailAgentAttractionConfirmationUpsell),
		).New("SIGNATURE").Parse(EmailSignatureTemplate),
	)

	return master
}

func CreateAgentEmailCarRentalConfimationRequestTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailAgentCarRentalConfirmation),
		).New("SIGNATURE").Parse(EmailSignatureTemplate),
	)

	return master
}

func CreateAgentEmailMultiTourConfimationRequestTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailAgentMultiTourConfirmation),
		).New("SIGNATURE").Parse(EmailSignatureTemplate),
	)

	return master
}

func CreateAgentEmailMultiTourDepositConfimationRequestTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailAgentMultiTourDepositConfirmation),
		).New("SIGNATURE").Parse(EmailSignatureTemplate),
	)

	return master
}

func CreateAgentEmailBookingHoldConfimationRequestTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailAgentBookingHoldConfirmation),
		).New("SIGNATURE").Parse(EmailSignatureTemplate),
	)

	return master
}

func CreateAgentEmailAttractionBookingHoldConfimationRequestTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailAgentAttractionBookingHoldConfirmation),
		).New("SIGNATURE").Parse(EmailSignatureTemplate),
	)

	return master
}

func CreateAgentEmailCarRentalBookingHoldConfimationRequestTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailAgentCarRentalBookingHoldConfirmation),
		).New("SIGNATURE").Parse(EmailSignatureTemplate),
	)

	return master
}

func CreateAgentEmailMultiTourBookingHoldConfimationRequestTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailAgentMultiTourBookingHoldConfirmation),
		).New("SIGNATURE").Parse(EmailSignatureTemplate),
	)

	return master
}

func CreateAdminEmailConfimationRequestTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailAdminConfirmation),
		).New("SIGNATURE").Parse(EmailSignatureTemplate),
	)

	return master
}

func CreateAdminEmailSpecialRequestTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailAdminSpecialRequest),
		).New("SIGNATURE2").Parse(EmailSignatureTemplateForSpecialRequest),
	)

	return master
}

func CreateAdminEmailSpecialRequestByTypeTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailAdminSpecialRequestByType),
		).New("SIGNATURE2").Parse(EmailSignatureTemplateForSpecialRequest),
	)

	return master
}

func CreateAdminEmailSpecialRequestByTypeTemplateForAgent() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailAdminSpecialRequestByTypeForAgent),
		).New("SIGNATURE2").Parse(EmailSignatureTemplateForSpecialRequest),
	)

	return master
}

func CreateAdminEmailItineraryFailureTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailAdminItineraryFailure),
		).New("SIGNATURE").Parse(EmailSignatureTemplate),
	)

	return master
}

func CreateTransferEmailConfimationRequestTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailTransferConfirmation),
		).New("SIGNATURE").Parse(EmailSignatureTemplate),
	)

	return master
}

func CreateTransferEmailHoldRequestTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailTransferHold),
		).New("SIGNATURE").Parse(EmailSignatureTemplate),
	)

	return master
}

func CreateTransferEmailCancelationRequestTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailTransferCancelation),
		).New("SIGNATURE").Parse(EmailSignatureTemplate),
	)

	return master
}

func CreateQuotaLikeEmailTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailQuotaLike),
		).New("SIGNATURE").Parse(EmailSignatureTemplate),
	)

	return master
}

func CreateCustomizeQuotaEmailTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		master.New("CONTENT").Parse(EmailCustomizeQuota),
	)

	return master
}

func CreateCustomizeQuotaMultipleEmailTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		master.New("CONTENT").Parse(EmailCustomizeQuotaMultiple),
	)

	return master
}

func CreateCustomizeQuotaFailureEmailTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		master.New("CONTENT").Parse(EmailCustomizeQuotaFailure),
	)

	return master
}

func CreateBookingChangedEmailTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		master.New("CONTENT").Parse(EmailBookingChanged),
	)

	return master
}

func CreateCustomizeQuotaHoldSuccessEmailTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		master.New("CONTENT").Parse(EmailCustomizeQuotaHoldSuccess),
	)

	return master
}

func CreateCustomizeQuotaHoldFailureEmailTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		master.New("CONTENT").Parse(EmailCustomizeQuotaHoldFailure),
	)

	return master
}
