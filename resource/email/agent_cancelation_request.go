package resource

import (
	"html/template"
)

const EmailCancelationRequestOLD string = `
<p>Hi {{ .User.FirstName }},</p>
<p>Booking #{{ .Booking.BookingId }} for {{ .Booking.CustomerName }} has been cancelled.</p>

<p>We are working on your request & due to the increased volume of enquiries related to the COVID-19 situation we will respond to you as soon as possible.</p>
<p><b>In the case of non-refundable bookings checking in on/before 31st January 2021, <font color="red">there is no need to contact us</font> - Please ensure you cancel the booking via your Room-Res account </b></p>
<p>we will automatically reach out to the supplier and ask they approach the hotel to request the property waive the original conditions of the booking and allow a full refund for the reservation. We can not guarantee any refunds at this stage but we are always working to ensure the best outcome at all times. <b>For December bookings you can expect an outcome from the Room-Res team by the end of December and for January bookings, an outcome by the end of January, there is no need to follow up.</b></p>
<p><b>To proceed with a cancellation waiver request you must first cancel the booking via your Reservations & Sales Report.</b></p>
<p><b>In the case of non-refundable bookings checking in on or after 1st February - at this stage hotels/suppliers are only working on bookings up to December 31st</b> but please do cancel ANY booking your customer will not be using and it will go into a holding pattern with Room-Res to be actioned accordingly.</p>
<p>In light of governments around the world starting to ease lockdown restrictions, most suppliers are no longer applying blanket ‘force majeure’ policies to ‘non-refundable’ bookings staying on June and beyond.  Whilst some hotels will continue to offer full or partial refunds on certain bookings, increasingly we are also seeing many properties offering date changes, vouchers and other make goods, in lieu of cash refunds.  As well as those offering flexibility, we are also increasingly seeing hotels standing by the original booking conditions.  As such, with each booking subject to different terms, we need to handle these on an individual basis to ensure the best outcome.  Be assured that our team are working hard on your behalf, and on behalf of your clients, to maximise the outcome for every single booking - do bear with us whilst we continue to manage through these requests and it may take up to 45 days for an outcome.</p>
<p>If your matter is urgent and the reservation is checking in within 24/48 hours, please call us on +612 8294 9690.</p>

{{ template "SIGNATURE" . }}
`

const EmailCancelationRequest string = `
<p>Hi {{ .User.FirstName }},</p>
<p>Booking #{{ .Booking.BookingId }} for {{ .Booking.CustomerName }} has been cancelled.</p>

<p>If you have cancelled the booking in error or due to extenuating circumstances please contact our customer support team for further assistance and we will try to help.</p>
<p>For refundable bookings, refunds may take up to 14 working days to be processed back to your original form of payment.  Please check the cancellation policy on your confirmation invoice for more information.</p>

<p style="display: none">{{ .Checksum }}</p>
{{ template "SIGNATURE" . }}
`

const EmailCancelationRequestUSOLD string = `
<p>Hi {{ .User.FirstName }},</p>
<p>Booking #{{ .Booking.BookingId }} for {{ .Booking.CustomerName }} has been cancelled.</p>

<p>We are working on your request & due to the increased volume of enquiries related to the COVID-19 situation we will respond to you as soon as possible.</p>
<p><b>In the case of non-refundable bookings checking in on/before 31st January 2021, <font color="red">there is no need to contact us</font> - Please ensure you cancel the booking via your Room-Res account </b></p>
<p>we will automatically reach out to the supplier and ask they approach the hotel to request the property waive the original conditions of the booking and allow a full refund for the reservation. We can not guarantee any refunds at this stage but we are always working to ensure the best outcome at all times. <b>For December bookings you can expect an outcome from the Room-Res team by the end of December and for January bookings, an outcome by the end of January, there is no need to follow up.</b></p>
<p><b>To proceed with a cancellation waiver request you must first cancel the booking via your Reservations & Sales Report.</b></p>
<p><b>In the case of non-refundable bookings checking in on or after 1st February - at this stage hotels/suppliers are only working on bookings up to December 31st</b> but please do cancel ANY booking your customer will not be using and it will go into a holding pattern with Room-Res to be actioned accordingly.</p>
<p>In light of governments around the world starting to ease lockdown restrictions, most suppliers are no longer applying blanket ‘force majeure’ policies to ‘non-refundable’ bookings staying on June and beyond.  Whilst some hotels will continue to offer full or partial refunds on certain bookings, increasingly we are also seeing many properties offering date changes, vouchers and other make goods, in lieu of cash refunds.  As well as those offering flexibility, we are also increasingly seeing hotels standing by the original booking conditions.  As such, with each booking subject to different terms, we need to handle these on an individual basis to ensure the best outcome.  Be assured that our team are working hard on your behalf, and on behalf of your clients, to maximise the outcome for every single booking - do bear with us whilst we continue to manage through these requests and it may take up to 45 days for an outcome.</p>
<p>If your matter is urgent and the reservation is checking in within 24/48 hours, please call us on 1 888 788 9644.</p>

{{ template "SIGNATURE" . }}
`

const EmailCancelationRequestUS string = `
<p>Hi {{ .User.FirstName }},</p>
<p>Booking #{{ .Booking.BookingId }} for {{ .Booking.CustomerName }} has been cancelled.</p>

<p>If you have cancelled the booking in error or due to extenuating circumstances please contact our customer support team for further assistance and we will try to help.</p>
<p>For refundable bookings, refunds may take up to 30 working days to be processed back to your original form of payment.  Please check the cancellation policy on your confirmation invoice for more information.</p>

<p style="display: none">{{ .Checksum }}</p>
{{ template "SIGNATURE" . }}
`
const EmailCancelationRequestNZ string = `
<p>Hi {{ .User.FirstName }},</p>
<p>Booking #{{ .Booking.BookingId }} for {{ .Booking.CustomerName }} has been cancelled.</p>

<p>If you have cancelled the booking in error or due to extenuating circumstances please contact our customer support team for further assistance and we will try to help.</p>
<p>For refundable bookings, refunds may take up to 30 working days to be processed back to your original form of payment.  Please check the cancellation policy on your confirmation invoice for more information.</p>

<p style="display: none">{{ .Checksum }}</p>
{{ template "SIGNATURE" . }}
`
const EmailCancelationRequestIN string = `
<p>Hi {{ .User.FirstName }},</p>
<p>Booking #{{ .Booking.BookingId }} for {{ .Booking.CustomerName }} has been cancelled.</p>

<p>If you have cancelled the booking in error or due to extenuating circumstances please contact our customer support team for further assistance and we will try to help.</p>
<p>For refundable bookings, refunds may take up to 30 working days to be processed back to your original form of payment.  Please check the cancellation policy on your confirmation invoice for more information.</p>

<p style="display: none">{{ .Checksum }}</p>
{{ template "SIGNATURE" . }}
`

const EmailTransCancelationRequest string = `
<p>Hi {{ .User.FirstName }},</p>
<p>Booking #{{ .Booking.BookingId }} for {{ .Booking.CustomerName }} has been cancelled.</p>
<p>If you believe this has been cancelled in error, please contact us immediately.</p>

{{ template "SIGNATURE" . }}
`

func CreateEmailCancellationRequestTemplate(profileId int) *template.Template {

	master := CreateMasterEmailTemplate()

	templateBody := EmailCancelationRequest

	if profileId == 2 {
		templateBody = EmailCancelationRequestUS
	} else if profileId == 3 {
		templateBody = EmailCancelationRequestNZ
	} else if profileId == 4 {
		templateBody = EmailCancelationRequestIN
	}

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(templateBody),
		).New("SIGNATURE").Parse(EmailSignatureTemplate),
	)

	return master
}
