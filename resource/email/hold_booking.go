package resource

const EmailAgentBookingHoldConfirmation string = `
<h2>Confirmation of held booking</h2>

<p>Hi {{ .User.FirstName }},</p>

{{ if .Booking.IsHeld }}
<h3>Confirmation of held booking {{ .Booking.CustomerName }}, please pay within 7 days from today.</h3>
<p>This booking has been made:</p>
  {{ if or (eq .Booking.ProviderId 1) (eq .Booking.ProviderId 18) }}

    {{ if .AffiliateProfile.AffiliateProfileDetails.IsAffiliate }}
    <p>As an Online Rate</p>
    {{ else }}
    <p>As a commissionable rate - you will receive {{currency_custom .Booking.CommissionPayout .BookingCurrencySign}} commission from room-res.com in 30 days.</p>
    {{ end }}

  {{ else if or (eq .Booking.ProviderId 5) (eq .Booking.ProviderId 19) }}
<p>As a {{.AffiliateProfile.AffiliateProfileDetails.Content.Confirmation.PackageRate}}</p>
  {{ else }}
<p>As a {{.AffiliateProfile.AffiliateProfileDetails.Content.Confirmation.NetRate}}</p>
  {{ end }}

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
  {{ if ne .Booking.VoucherBookingRef "" }}
  <tr valign="top">
    <td style="padding-left:0">Customer Reference No:</td>
    <td>{{ .Booking.VoucherBookingRef }}</td>
  </tr>
  {{ end }}
  {{ if ne .Booking.ConfirmationNumbers "" }}
  <tr valign="top">
    <td style="padding-left:0">Confirmation Numbers:</td>
    <td>{{ .Booking.ConfirmationNumbers }}</td>
  </tr>
  {{ end }}
  <tr valign="top">
    <td style="padding-left:0">Hotel Details:</td>
    <td>{{ .Hotel.Name }} | {{ .Hotel.FullAddress }}</td>
  </tr>
  <tr valign="top">
    <td style="padding-left:0">Stay Details:</td>
    <td>
        &bull; Check-in {{ .Booking.CheckIn | date_ddmmmyyyy }} | Check-out {{ .Booking.CheckOut | date_ddmmmyyyy }}<br />
        &bull; {{ .Booking.GetNumRooms }} {{ plural "Room" .Booking.GetNumRooms }} <br />
        &bull; {{ .Booking.GetBookedRoomsDescription }}<br />
    </td>
  </tr>
  <tr valign="top">
    <td style="padding-left:0">Payment Details:</td>
    <td>
      <table border="0" cellpadding="10" cellspacing="0" style="border:1px solid #ccc">
        <tr>
          <td bgcolor="#f2f2f2" style="background-color:#f2f2f2;border-bottom:1px solid #ccc;">{{ .Booking.GetNumNights }} {{ plural "night" .Booking.GetNumNights }}, {{ .Booking.GetPricePerNight | currency }} {{ .Profile.CurrencyCode }} /night</td>
        </tr>
        {{ $surchargesLen := len .Booking.GetSurcharges }}{{ if gt $surchargesLen 0 }}
          <tr>
            <td style="border-bottom:1px solid #ccc">
              <table border="0" cellpadding="0" cellspacing="0" width="100%">
                {{range .Booking.GetSurcharges }}
                  <tr>
                    <td>{{ .Name }}</td>
                    <td align="right" style="text-align:right" width="100">{{ .Amount | currency }}</td>
                  </tr>
                {{ end }}
              </table></td>
          </tr>
        {{ end }}
        <tr>
          <td style="border-bottom:1px solid #ccc"><table border="0" cellpadding="0" cellspacing="0" width="100%">
            <tr>
              <td>Total price:</td>
              <td align="right" style="text-align:right" width="100"><h2>{{ .Booking.Total | currency }}</h2></td>
            </tr>
          </table></td>
        </tr>
        {{ $feesLen := len .Booking.GetHotelFees }} {{if gt $feesLen 0 }}
        <tr>
          <td style="border-bottom:1px solid #ccc"><table border="0" cellpadding="0" cellspacing="0" width="100%">
            {{range .Booking.GetHotelFees }}
            <tr>
              <td>{{ .Name }}</td>
              <td align="right" style="text-align:right" width="100">{{ .Amount | currency }}</td>
            </tr>
            {{ end }}
          </table></td>
        </tr>
        {{ end }}
      </table>
      {{ if .Booking.IsEnett }}
        <p>Payment of <em>{{ .Booking.Total | currency }} will now be processed through eNett.</em></p>

		{{ if .DisplayGstMessage }}
			<p>{{ .GstMessage | html }}</p>
		{{ end }}

      {{ else if .Booking.IsCc }}
        {{ if .Booking.IsPaid }}
			{{ if .Booking.IsOnCredit }}
				<p><em>The cost of this booking is {{ .Booking.Total | currency }}. However, it is booked on account and no money has been charged.</em></p>
			{{ else }}
        		<p><em>{{ .Booking.Total | currency }} has been charged to your credit card.</em></p>
			{{ end }}
		{{ else }}
			{{ if .Booking.IsOnCredit }}
				<p><em>The cost of this booking is {{ .Booking.Total | currency }}. However, it is booked on account and no money has been charged.</em></p>
			{{ else }}
				<p><em>{{ .Booking.Total | currency }} will be charged to your credit card.</em></p>
			{{ end }}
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
  {{ if ne .Booking.BookingDetails.CancelPolicies "" }}
  <tr valign="top">
    <td colspan="2" style="padding-left:0">
      <h4>Cancellation Policies:</h4>
      {{ .Booking.BookingDetails.CancelPolicies | html }}
    </td>
  </tr>
  {{ end }}
  {{ if ne .Booking.BookingDetails.HotelNotes "" }}
  <tr valign="top">
    <td colspan="2" style="padding-left:0" class="notes">
      <h4>Additional Hotel Information and Notes:</h4>
      {{ .Booking.BookingDetails.HotelNotes | html }}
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

  {{ if eq .Booking.ProviderId 6 }}
  <tr valign="top">
    <td colspan="2" style="padding-left:0" class="notes">This booking is Pre-paid, booked and payable by Agoda.com</td>
  </tr>
  {{ end }}


</table>
<br />
<p>Should there be any issues with the booking, please contact us.</p>
{{ template "SIGNATURE" . }}
`
