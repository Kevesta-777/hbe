package resource

const EmailTransferCancelation string = ` 
<h2>Order Cancellation</h2> 

<p>Hi {{ .User.FirstName }},</p>

<h3>Transfer {{ .TransferBooking.Id }} of Itinerary  {{ .TransferBooking.ItineraryCode }} Cancellation has been requested.</h3>

<table border="0" cellpadding="10" cellspacing="0" width="600">
  <tr valign="top">
    <td width="160" style="padding-left:0">Room-Res Booking Id:</td>
    <td>{{ .TransferBooking.Id }}</td>
  </tr>
  <tr valign="top">
    <td width="160" style="padding-left:0">Customer Reference Number:</td>
    <td>{{ .TransferBooking.BookingReference }}</td>
  </tr>
</table>

<br />
<table border="0" cellpadding="10" cellspacing="0" width="600">
  <tr valign="top">
    <td width="160" style="padding-left:0"><b>Transfer Details:</b></td>
  </tr>

  {{ $transfersLen := len .Transfers }}{{ if gt $transfersLen 0 }}
  <tr>
    <td>
        {{range .Transfers }}
          <tr valign="top">
            <td style="padding-left:0">From:</td>
            <td>{{ .FromDetails.GetName }}</td>
          </tr>
          {{ if .FromDetails.Flight }}
            {{ if ne .FromDetails.Flight.ArrivalDateTime "" }}
            <tr valign="top">
              <td style="padding-left:0">Date:</td>
              <td>{{ .FromDetails.Flight.ArrivalDateTime | date_ddmmmyyyyAthhmm }}</td>
            </tr>
            {{ end }}
          {{ end }} 
          {{ if .FromDetails.Accommodation }}
            {{ if ne .FromDetails.Accommodation.PickupDateTime "" }}
            <tr valign="top">
              <td style="padding-left:0">Date:</td>
              <td>{{ .FromDetails.Accommodation.PickupDateTime | date_ddmmmyyyyAthhmm }}</td>
            </tr>
            {{ end }}
          {{ end }} 
          {{ if .FromDetails.Cruise }}
            {{ if ne .FromDetails.Cruise.ArrivalDateTime "" }}
            <tr valign="top">
              <td style="padding-left:0">Date:</td>
              <td>{{ .FromDetails.Cruise.ArrivalDateTime | date_ddmmmyyyyAthhmm }}</td>
            </tr>
            {{ end }}
          {{ end }} 

         
          <tr valign="top">
            <td style="padding-left:0">To:</td>
            <td>{{ .ToDetails.GetName }}</td>
          </tr>
         
          {{ if .ToDetails.Flight }}
            {{ if ne .ToDetails.Flight.DepartureDateTime "" }}
            <tr valign="top">
              <td style="padding-left:0">Date:</td>
              <td>{{ .ToDetails.Flight.DepartureDateTime | date_ddmmmyyyyAthhmm }}</td>
            </tr>
            {{ end }}
          {{ end }}
          {{ if .ToDetails.Accommodation }}
            {{ if ne .ToDetails.Accommodation.PickupDateTime "" }}
            <tr valign="top">
              <td style="padding-left:0">Date:</td>
              <td>{{ .ToDetails.Accommodation.PickupDateTime | date_ddmmmyyyyAthhmm }}</td>
            </tr>
            {{ end }}
          {{ end }}
          {{ if .ToDetails.Cruise }}
            {{ if ne .ToDetails.Cruise.DepartureDateTime "" }}
            <tr valign="top">
              <td style="padding-left:0">Date:</td>
              <td>{{ .ToDetails.Cruise.DepartureDateTime | date_ddmmmyyyyAthhmm }}</td>
            </tr>
            {{ end }}
          {{ end }}
        {{ end }}
      </td>
  </tr>
  {{ end }}   

  <tr valign="top">
    <td style="padding-left:0">Number of Passengers:</td>
    <td>{{ .NumberOfPax }}</td>
	</tr>

  <tr valign="top">
    <td style="padding-left:0">Customer Name:</td>
    <td>{{ .TransferBooking.Firstname }} {{ .TransferBooking.Lastname }}</td>
  </tr>  

  <tr valign="top">
    <td style="padding-left:0">Customer Email:</td>
    <td>{{ .TransferBooking.Email }}</td>
  </tr>  
  
  <tr valign="top">
    <td style="padding-left:0">Customer Phone:</td>
    <td>{{ .TransferBooking.Telephone }}</td>
  </tr> 

  <tr valign="top">
    <td style="padding-left:0">Payment Details:</td>
    <td>Transfer      {{ .TransferBooking.TotalPrice }}$</td>
  </tr>

  <tr valign="top">
    <td style="padding-left:0">Agency Name:</td>
    <td>{{ .Agency.Name }}</td>
  </tr> 

  <tr valign="top">
    <td colspan="2" height="1" style="font-size:1px;line-height:1px;height:1px;border-bottom:1px solid #ccc">&nbsp;</td>
  </tr>

  <tr valign="top">
  <td colspan="2" style="padding-left:0">
    {{ if .AffiliateProfile.AffiliateProfileDetails.IsAffiliate }}
      <p style="margin-top:0">{{ .ResourceHelper.LoadString .AffiliateProfile.AffiliateProfileDetails.EmailPromo }}</p>
    {{ else }}
      <p style="margin-top:0">      
        {{ (.ResourceHelper.LoadString "booking.roomres-promo") | html }}
      </p>
    {{ end }}
  </td>
</tr>

</table>
<br />
<p>Should there be any issues with the transfer booking, please contact us.</p>
{{ template "SIGNATURE" . }}
`
