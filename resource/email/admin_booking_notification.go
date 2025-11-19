package resource

import (
	"html/template"
)

const EmailAdminBookingNotification string = ` 
  <h2>Itinerary {{ .Itinerary.Code }} Booking {{ .Booking.BookingId }} Notification</h2>
  <p>Message: {{ .MessageText }}</p>
  <p>Raw Message</p>
  <p>{{ .MessageRaw }}</p>
`

func CreateAdminEmailBookingNotificationTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailAdminBookingNotification),
		).New("SIGNATURE").Parse(EmailSignatureTemplate),
	)

	return master
}
