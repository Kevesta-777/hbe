package resource

const EmailTransferHold string = ` 

<h2>Confirmation of held transfer booking</h2>

<p>Hi {{ .User.FirstName }},</p>

{{ if .TransferBooking.IsHeld }}
<h3>Confirmation of held transfer booking {{ .TransferBooking.Firstname }} {{ .TransferBooking.Lastname }}, please pay within 7 days from today.</h3>
<p>This transfer booking has been made:</p>
<p>As a {{.AffiliateProfile.AffiliateProfileDetails.Content.Confirmation.NetRate}}</p>

{{ else }}
<h3>We are just confirming your transfer booking with the supplier.</h3>
<p>We will come back to you with your confirmation within the next 2 hours.</p>
<p>Whilst we are confirming, this transfer booking won't appear in your Recent Reservations - please do not place the same transfer booking again until we have come back to you with the updated status.</p>
{{ end }}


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
              <td style="padding-left:0"> Arrival Time:</td>
              <td>{{ .FromDetails.Flight.ArrivalDateTime | date_ddmmmyyyyAthhmm }}</td>
            </tr>
            {{ end }}
          {{ end }} 
          {{ if .FromDetails.Accommodation }}
            {{ if ne .FromDetails.Accommodation.PickupDateTime "" }}
            <tr valign="top">
              <td style="padding-left:0">Pickup Time:</td>
              <td>{{ .FromDetails.Accommodation.PickupDateTime | date_ddmmmyyyyAthhmm }}</td>
            </tr>
            {{ end }}
          {{ end }} 
          {{ if .FromDetails.Cruise }}
            {{ if ne .FromDetails.Cruise.ArrivalDateTime "" }}
            <tr valign="top">
              <td style="padding-left:0">Arrival Time:</td>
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
              <td style="padding-left:0">Departure Time:</td>
              <td>{{ .ToDetails.Flight.DepartureDateTime | date_ddmmmyyyyAthhmm }}</td>
            </tr>
            {{ end }}
          {{ end }}
          {{ if .ToDetails.Accommodation }}
            {{ if ne .ToDetails.Accommodation.PickupDateTime "" }}
            <tr valign="top">
              <td style="padding-left:0">Pickup Time:</td>
              <td>{{ .ToDetails.Accommodation.PickupDateTime | date_ddmmmyyyyAthhmm }}</td>
            </tr>
            {{ end }}
          {{ end }}
          {{ if .ToDetails.Cruise }}
            {{ if ne .ToDetails.Cruise.DepartureDateTime "" }}
            <tr valign="top">
              <td style="padding-left:0">Departure Time:</td>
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
    <td>${{ .TransferBooking.TotalPrice }} to be paid.</td>    
  </tr>

  {{ if .DisplayGstMessage }}
    <tr valign="top">
        <td style="padding-left:0"></td>
		<td>{{ .GstMessage | html }}</td>
    </tr>
  {{ end }}

  <tr valign="top">
    <td style="padding-left:0">Agency Name:</td>
    <td>{{ .Agency.Name }}</td>
  </tr> 

  <tr valign="top">
    <td style="padding-left:0">Cancellation Policy:</td>
    <td>{{ .CancellationPolicy }}</td>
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
