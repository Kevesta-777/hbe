package resource

const EmailBookingOfHcn string = `
<p>Dear {{ .User.FirstName }},</p>
<p>
We have confirmed your booking with the hotel for Room-Res booking {{ .Booking.BookingId }}, and have received a Hotel Confirmation Number for the booking.
</p>

<br />
<table border="0" cellpadding="10" cellspacing="0" width="600">
  <tr valign="top">
    <td width="220" style="padding-left:0">The Hotel Confirmation Number is:</td>
    <td>{{ .Hcn }}</td>
  </tr>
  <tr valign="top"><td></td><td></td></tr>
  <tr valign="top">
    <td style="padding-left:0">Booking Details:</td>
    <td></td>
  </tr>
  
  <tr valign="top">
    <td style="padding-left:10">Room-Res Booking ID:</td>
    <td>{{ .Booking.BookingId }}</td>
  </tr>

  <tr valign="top">
    <td style="padding-left:10">Customer Name:</td>
    <td>{{ .Booking.CustomerName }}</td>
  </tr>

  <tr valign="top">
    <td style="padding-left:10">Hotel Details:</td>
    <td>{{ .Hotel.Name }} | {{ .Hotel.FullAddress }}</td>
  </tr>

  <tr valign="top">
    <td style="padding-left:10">Stay Details:</td>
    <td> Check-in {{ .Booking.CheckIn | date_ddmmmyyyy }} | Check-out {{ .Booking.CheckOut | date_ddmmmyyyy }}</td>
  </tr>

</table>
<br />
{{ template "SIGNATURE" . }}
`
