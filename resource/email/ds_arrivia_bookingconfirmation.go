package resource

import "html/template"

const DSArriviaBookingConfirmationTemplate string = `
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
    <p>Dear Arrivia,</p>

	<p>Great news. We have confirmed a booking {{ .BookingRef }} for {{ .HotelName }} from your inventory. The database has been updated. Below is an email for you to forward to the hotel to confirm the details and get the Hotel Confirmation Number from them.</p>
  <p>Kind Regards,<br />
  <a href="https://room-res.com" target="_blank">Room-Res.com</a>
  </p>

  <p>Dear {{ .HotelName }},</p>
  <p>This email is to confirm details for a booking from our allocation with your hotel. The details are as follows:  <br/>
  Customer Name: {{ .CustomerName }} <br/>
  Check-in Date: {{ .CheckInDate }} <br/>
  Check-out Date: {{ .CheckOutDate }}<br/>
  Number of Nights: {{ .NumberOfNights }}<br/>
  Room Name: {{ .RoomName }} <br/>
  Number of Rooms: {{ .NumberOfRooms }} <br/>
  <br/>
  Guests: <br/>
{{range .Rooms }}
  Room {{.RoomNumber}}: {{.GuestName}} <br/>
{{ end }}
  <br/>

  Please can you confirm to us your confirmation number so that we can share with the guest.</p>

    <p>Kind Regards,<br />
    Arrivia
    </p>
  </body>
</html>
`

func CreateDSArriviaBookingConfirmationTemplate() *template.Template {

	t := template.New("MASTER")

	return template.Must(t.Parse(DSArriviaBookingConfirmationTemplate))
}
