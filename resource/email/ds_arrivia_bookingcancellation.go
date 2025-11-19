package resource

import "html/template"

const DSArriviaBookingCancellationTemplate string = `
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

	<p>Unfortunately one of your bookings has been cancelled. It is a booking {{ .BookingRef }} for {{ .HotelName }}. The database has been updated so that the relevant nights have been added back into the available inventory. Below is an email for you to forward to the hotel to confirm the details for this cancellation.</p>
  <p>Kind Regards,<br />
  <a href="https://room-res.com" target="_blank">Room-Res.com</a>
  </p>

  <p>Dear {{ .HotelName }},</p>
  <p>This email is to let you know that one of the guests that we had confirmed was using part of our allocation to stay at your hotel has cancelled their trip. The details are as follows:  <br/>
  Customer Name: {{ .CustomerName }} <br/>
  Check-in Date: {{ .CheckInDate }} <br/>
  Check-out Date: {{ .CheckOutDate }}<br/>
  Number of Nights: {{ .NumberOfNights }}<br/>
  Room Name: {{ .RoomName }} <br/>
  Number of Rooms: {{ .NumberOfRooms }} <br/>
  Hotel Confirmation Number: {{ .HotelConfirmationNumber }} <br/>
  We will let you know the new customer details for this room from our allocation when we have a new booking. </p>

    <p>Kind Regards,<br />
    Arrivia
    </p>
  </body>
</html>
`

func CreateDSArriviaBookingCancellationTemplate() *template.Template {

	t := template.New("MASTER")

	return template.Must(t.Parse(DSArriviaBookingCancellationTemplate))
}
