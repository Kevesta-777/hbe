package resource

const EmailAgentCarRentalBookingHoldConfirmation string = `
<h2>Confirmation of held booking</h2>

<p>Hi {{ .User.FirstName }},</p>

{{ if .Booking.IsHeld }}

<h3>Confirmation of held car rental booking {{ .Booking.CustomerName }}, please pay within 7 days from today.</h3>
<p>This car rental booking has been made:</p>
<p>As a {{.AffiliateProfile.AffiliateProfileDetails.Content.Confirmation.NetRate}}</p>

{{ else }}
<h3>We are just confirming your booking with the supplier.</h3>
<p>We will come back to you with your confirmation within the next 2 hours.</p>
<p>Whilst we are confirming, this booking won't appear in your Recent Reservations - please do not place the same booking again until we have come back to you with the updated status.</p>
{{ end }}

<br />
<table border="0" cellpadding="10" cellspacing="0" width="600">
  <tr valign="top">
    <td width="160" style="padding-left:0">Room-res Booking ID:</td>
    <td>{{ .Booking.BookingId }}</td>
  </tr>
  {{ if ne .Booking.BookingGroupCode "" }}
  <tr valign="top">
    <td style="padding-left:0">Itinerary Code:</td>
    <td>{{ .Booking.BookingGroupCode }}</td>
  </tr>
  {{ end }}
  {{ if ne .Booking.ProviderBookingRef "" }}
  <tr valign="top">
    <td style="padding-left:0">Customer Reference No:</td>
    <td>{{ .Booking.ProviderBookingRef }}</td>
  </tr>
  {{ end }}

  <tr valign="top">
	<td style="padding-left:0">Customer Details:</td>
	<td>
	  {{ .Booking.CustomerName }}
      {{ if ne .CarRental.GetPhone "" }}
      <br />{{ .CarRental.GetPhone }}
      {{ end }}
	</td>
  </tr>

  <tr valign="top">
    <td style="padding-left:0">CarRental Details:</td>
    <td>{{ .CarRental.GetName }}</td>
  </tr>
  <tr valign="top">
    <td style="padding-left:0">Stay Details:</td>
    <td>
      <ul>
        <li>
          Pickup {{.CarRental.GetPickupTime}}
        </li>
        <li>
          Dropoff {{.CarRental.GetDropoffTime}}
        </li>
        <li>
          From {{.CarRental.GetFromLocation}}
        </li>
        <li>
          To {{.CarRental.GetToLocation}}
        </li>
      </ul>
    </td>
  </tr>
  {{ if .CarRental.HasAdditionalItems }}		
    <tr valign="top">
      <td style="padding-left:0">Additional Items:</td>
      <td>
        {{ range $i, $item := .CarRental.BookingRequest.SpecialEquipPrefs }}
          <div>{{$item.Item}}</div>
        {{ end }}
      </td>
    </tr>	
  {{ end }}
  <tr valign="top">
    <td style="padding-left:0">Booking Date:</td>
    <td>{{ .Booking.GetBookingDateLocal | date_ddmmmyyyy }}</td>
  </tr>
  <tr valign="top">
    <td style="padding-left:0">Payment Details:</td>
    <td>
      <table border="0" cellpadding="10" cellspacing="0" style="border:1px solid #ccc">
        <tr>
          <td style="border-bottom:1px solid #ccc"><table border="0" cellpadding="0" cellspacing="0" width="100%">
            <tr>
              <td>Total price:</td>
              <td align="right" style="text-align:right" width="100"><h2>{{ .Booking.Total | currency }}</h2></td>
            </tr>
          </table></td>
        </tr>
      </table>
      {{ if .Booking.IsEnett }}
        <p>Payment of <em>{{ .Booking.Total | currency }} will now be processed through eNett.</em></p>

		{{ if .DisplayGstMessage }}
			<p>{{ .GstMessage | html }}</p>
		{{ end }}

      {{ else if .Booking.IsCc }}
        {{ if .Booking.IsPaid }}
        	<p><em>{{ .Booking.Total | currency }} has been charged to your credit card.</em></p>
		{{ else }}
			<p><em>{{ .Booking.Total | currency }} will be charged to your credit card.</em></p>
        {{ end }}

		{{ if .DisplayGstMessage }}
			<p>{{ .GstMessage | html }}</p>
		{{ end }}

      {{ else if .Booking.IsPoa }}
        {{ if .Booking.IsPaid }}
        	<p>Payment of <em>{{ .Booking.Total | currency }} will now be processed through Pay On Account.</em></p>
		{{ else }}
			<p>Payment of <em>{{ .Booking.Total | currency }} will now be processed through Pay On Account.</em></p>
        {{ end }}

		{{ if .DisplayGstMessage }}
			<p>{{ .GstMessage | html }}</p>
		{{ end }}

      {{ end }}
    </td>
  </tr>
  <tr valign="top">
    <td style="padding-left:0">Booking Date:</td>
    <td>{{ .BookingDate }}</td>
  </tr>
  <tr valign="top">
    <td style="padding-left:0">Customer Details:</td>
    <td>
      {{ .Booking.CustomerName }}
      {{ if ne .Booking.Phone "" }}
      <br />{{ .Booking.Phone }}
      {{ end }}
    </td>
  </tr>
  <tr valign="top">
    <td style="padding-left:0">Agency Name:</td>
    <td>{{ .Agency.Name }}</td>
  </tr>
  {{ if ne .CarRental.GetCancelPolicies "" }}
  <tr valign="top">
    <td colspan="2" style="padding-left:0">
      <h4>Cancellation Policies:</h4>
      {{ .CarRental.GetCancelPolicies | html }}
    </td>
  </tr>
  {{ end }}

  {{ if ne .CarRental.GetBookingComments "" }}
  <tr valign="top">
    <td colspan="2" style="padding-left:0" class="notes">
      <h4>Remarks:</h4>
      {{ .CarRental.GetBookingComments | html }}
    </td>
  </tr>
  {{ end }}

  {{ if ne .CarRental.GetNotes "" }}
  <tr valign="top">
    <td colspan="2" style="padding-left:0" class="notes">
      <h4>Additional CarRental Information:</h4>
      {{ .CarRental.GetNotes | html }}
    </td>
  </tr>
  {{ end }}

  <tr valign="top">
    <td colspan="2" height="1" style="font-size:1px;line-height:1px;height:1px;border-bottom:1px solid #ccc">&nbsp;</td>
  </tr>

  <tr valign="top">
    <td colspan="2" style="padding-left:0">
      {{ if .AffiliateProfile.AffiliateProfileDetails.IsAffiliate }}
        <p style="margin-top:0">{{ .ResourceHelper.LoadString .AffiliateProfile.AffiliateProfileDetails.EmailPromo }}</p>
      {{ else }}
        <p style="margin-top:0">
        {{ if .Booking.IsAu }}
          {{ (.ResourceHelper.LoadString "booking.roomres-promo-au") | html }}
        {{ else }}
          {{ (.ResourceHelper.LoadString "booking.roomres-promo") | html }}
        {{ end }}
        </p>
      {{ end }}
      {{ if ne .ProviderInfo "" }}
        {{ .ProviderInfo | html }}
      {{ end }}
    </td>
  </tr>


</table>
<br />
<p>Should there be any issues with the booking, please contact us.</p>
{{ template "SIGNATURE" . }}
`
