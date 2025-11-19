package resource

const EmailAdminSpecialRequest string = ` 
<p>Hi Team,</p><br />
<script>
    document.getElementById("policy").innerHTML = "{{.Booking.BookingDetails.CancelPolicies}}";
</script>
<p>We would like to make the following special request for {{ .Booking.ProviderBookingRef }}</p>
<p>for {{ .Booking.CustomerName }}:</p> 
<br />
<p style="font-size:16px; font-weight:bold;">{{ .Text }}</p>
<br />
<p>For clarity, this request relates to the booking with the following details:</p>
<table border="0" cellpadding="10" cellspacing="0" width="600">
  {{ if eq .Booking.ProductTypeId 1 }}
  <tr valign="top">
    <td style="padding-left:0">Hotel:</td>
    <td>{{ .Hotel.Name }}</td>
  </tr>
  <tr valign="top">
    <td style="padding-left:0">Hotel Country:</td>
    <td>{{ .Hotel.Country }}</td>
  </tr>
  {{ end }}
  <tr valign="top">
    <td style="padding-left:0">Check-in date:</td>
    <td>{{ .Booking.CheckIn | date_ddmmmyyyy }}</td>
  </tr>
  <tr valign="top">
    <td style="padding-left:0">Check-out date:</td>
    <td>{{ .Booking.CheckOut | date_ddmmmyyyy }}</td>
  </tr>
  {{ if eq .Booking.ProductTypeId 1 }}
  <tr valign="top">
    <td style="padding-left:0">Number of rooms:</td>
    <td>{{ .NumOfRoomDisplay }}</td>
  </tr>
  <tr valign="top">
    <td style="padding-left:0">Cancellation Policy:</td>
    <td><div id="policy">{{ .Booking.BookingDetails.CancelPolicies | html }}</div></td>
    
  </tr>
 {{ end }}
</table>
<br />
{{ template "SIGNATURE2" . }}
<br />
<p>(This booking has a Room-Res booking ID of {{ .Booking.BookingId }})</p>
<br />
`
const EmailAdminSpecialRequestByTypeForAgent string = ` 
<p>Hi  {{.User.FirstName}},</p>
<br />
<p>This is to confirm that we have received your booking enquiry for {{.Booking.BookingId}}</p>
<br/>
<p>Your enquiry was as follows:</p>
<br />
<p>{{.EnquiryType}}</p>
<br />
<p>{{ .Text }}</p>
<br />
  <p>Any special requests will be sent to the hotel, but cannot be 
  guaranteed. For all other queries, we will come back to you within the next 24 hours.
  </p>
<br/>
<p>If your matter is urgent and the reservation is checking in within 48 hours, we strongly advise you please call us on {{.Phone}}.</p>
Kind regards,
<br/>
Room-Res
`

const EmailAdminSpecialRequestByType string = ` 
<p>Hi Team,</p><br />
<script>
    document.getElementById("policy").innerHTML = "{{.Booking.BookingDetails.CancelPolicies}}";
</script>
<p>{{ .User.UserName }} from  {{.Agency.Name}} sends the following:</p>
<br />
<p style="font-size:16px; font-weight:bold;">{{ .Text }}</p>
<br />
<p>For clarity, this request relates to the booking with the following details:</p>
<table border="0" cellpadding="10" cellspacing="0" width="600">
  <tr valign="top">
    <td style="padding-left:0">Customer Name:</td>
    <td>{{ .Booking.CustomerName }}</td>
  </tr>
  {{ if eq .Booking.ProductTypeId 1 }}
  <tr valign="top">
    <td style="padding-left:0">Hotel:</td>
    <td>{{ .Hotel.Name }}</td>
  </tr>
  <tr valign="top">
    <td style="padding-left:0">Hotel Country:</td>
    <td>{{ .Hotel.Country }}</td>
  </tr>
  {{ end }}
  <tr valign="top">
    <td style="padding-left:0">Check-in date:</td>
    <td>{{ .Booking.CheckIn | date_ddmmmyyyy }}</td>
  </tr>
  <tr valign="top">
    <td style="padding-left:0">Check-out date:</td>
    <td>{{ .Booking.CheckOut | date_ddmmmyyyy }}</td>
  </tr>
  {{ if eq .Booking.ProductTypeId 1 }}
  <tr valign="top">
    <td style="padding-left:0">Number of rooms:</td>
    <td>{{ .NumOfRoomDisplay }}</td>
  </tr>
  <tr valign="top">
    <td style="padding-left:0">Cancellation policy:</td>
    <td><div id="policy">{{ .Booking.BookingDetails.CancelPolicies | html }}</div></td>
  </tr>
  {{ end }}
  <tr valign="top">
    <td style="padding-left:0">Supplier Reference:</td>
    <td>{{ .Booking.ProviderBookingRef }}</td>
  </tr>
  <tr valign="top">
    <td style="padding-left:0">Supplier:</td>
    <td>{{ .Provider.Name }}</td>
  </tr>
</table>
<br />
{{ template "SIGNATURE2" . }}
<br />
<p>(This booking has a Room-Res booking ID of {{ .Booking.BookingId }})</p>
<br />
`
