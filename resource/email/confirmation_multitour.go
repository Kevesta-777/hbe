package resource

const EmailAgentMultiTourConfirmation string = `
<h2>Order Confirmation and Invoice</h2> 

<p>Hi {{ .User.FirstName }},</p>

{{ if .Booking.IsConfirmed }}
	{{ if .DeferredConfirmed }}
<h3>Congratulations - your multi tour booking for {{ .Booking.CustomerName }} is complete and now paid for.</h3>
	{{ else }}
<h3>Congratulations - your multi tour booking for {{ .Booking.CustomerName }} is complete.</h3>
	{{ end }}

  {{if .Coupon }}
<p>Please find attached in this email the Customer Coupon.</p>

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
  {{ if ne .Booking.ProviderBookingRef "" }}
  <tr valign="top">
    <td style="padding-left:0">Customer Reference No:</td>
    <td>{{ .Booking.ProviderBookingRef }}</td>
  </tr>
  {{ end }}
  <tr valign="top">
    <td style="padding-left:0">Tour Name:</td>
    <td>{{.MultiTour.ActivityDetail.Title}}</td>
  </tr>
  <tr valign="top">
    <td style="padding-left:0">Tour Dates:</td>
    <td>From {{ .Booking.CheckIn | date_ddmmmyyyy }}, Duration {{.MultiTour.ActivityDetail.DurationText}}</td>
  </tr>
  <tr valign="top">
    <td style="padding-left:0">Customer Name:</td>
    <td>{{ .Booking.CustomerName }}</td>
  </tr>		
  <tr valign="top">
    <td style="padding-left:0">Pax Details:</td>
    <td>{{ .MultiTour.GetPaxInfo }}</td>
  </tr>		
  {{ if .Booking.IsConfirmed }}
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
      {{ if gt .Booking.DepositTotal 0.0 }}
        <p>You had already paid deposit of {{ .Booking.DepositTotal | currency }}.</p>
      {{ end }}
		{{ if .DisplayPayment }}
		  {{ if .Booking.IsEnett }}

			<p>Payment of <em>{{ .Booking.GetChargeCashAmountForMultiTour | currency }} will now be processed through eNett.</em></p>
	
			{{ if gt .Booking.PaidByPoints 0.0 }}
				<p>Value of Rewards Points Redeemed = <em>{{ .Booking.PaidByPoints | currency }}</em></p>
			{{ end }}

			{{ if .DisplayGstMessage }}
				<p>{{ .GstMessage | html }}</p>
			{{ end }}
	
		  {{ else if .Booking.IsCc }}
			{{ if .Booking.IsPaid }}

				<p><em>{{ .Booking.GetChargeCashAmountForMultiTour | currency }} has been charged to your credit card.</em></p>
		
				{{ if gt .Booking.PaidByPoints 0.0 }}
					<p>Value of Rewards Points Redeemed = <em>{{ .Booking.PaidByPoints | currency }}</em></p>
				{{ end }}
	
				{{ if .DisplayGstMessage }}
					<p>{{ .GstMessage | html }}</p>
				{{ end }}

			{{ end }}
	      {{ else if .Booking.IsPoa }}
			{{ if .Booking.IsPaid }}

				<p>Payment of <em>{{ .Booking.GetChargeCashAmountForMultiTour | currency }} will now be processed through Pay On Account.</em></p>
		
				{{ if gt .Booking.PaidByPoints 0.0 }}
					<p>Value of Rewards Points Redeemed = <em>{{ .Booking.PaidByPoints | currency }}</em></p>
				{{ end }}
	
				{{ if .DisplayGstMessage }}
					<p>{{ .GstMessage | html }}</p>
				{{ end }}

			{{ end }}
		  {{ end }}
		{{ end }}

		{{ if not .DeferredConfirmed }}

			{{ if .IsPayLater }}
				
				{{ if .IsRequestedPaymentCC }}
					<p>Booking is confirmed using Book Now Pay Later. Please pay <em>{{ .Booking.GetChargeCashAmountForMultiTour | currency }} by {{ .PayByDate }}. If we don't receive payment by this date, we will cancel the booking.</em></p>
				{{ end }}
	
				{{ if .IsRequestedPaymentPOA }}
					<p>Booking is confirmed using Book Now Pay Later. You selected Payment on Account - as payment <em>{{ .Booking.GetChargeCashAmountForMultiTour | currency }} is required before {{ .PayByDate }}, currently the booking will be included in your statement on Monday in the week before {{ .PayByDate }} (unless you cancel before the statement, in which case it won't be included). You can though process payment for this booking now either using credit card or by adding it to your next Payment on Account statement.</em></p>
				{{ end }}
	
			{{ else }}
	
				{{ if ne .DeferPaymentDate "" }}
					<p>Booking is confirmed but payment has been deferred. Please pay <em>{{ .Booking.GetChargeCashAmountForMultiTour | currency }} by {{ .DeferPaymentDate }}. If we don't receive payment by this date, we will cancel the booking.</em></p>
				{{ end }}
	
			{{ end }}

		{{ end }}
    </td>
  </tr>
  {{ end }}

	{{ if .DisplayPayment }}
	  {{ if .Booking.IsEnett }}
	  <tr valign="top">
		<td style="padding-left:0">Enett Payment Reference:</td>
		<td>E{{ .Booking.PaymentRef }}</td>
	  </tr>
	  {{ end }}
	{{ end }}


  {{ if .Agency.IsLoyaltyActive }}

  <tr valign="top">
    <td style="padding-left:0">You Earned:</td>
    <td>{{ .Booking.PointsEarned | whole_number }} Points</td>
  </tr>

  {{ end }}
  {{ if ne .Booking.AgentBookingFee 0.0 }}  
    <tr valign="top">
      <td style="padding-left:0">Booking Fee Included:</td>
      <td>
      {{ .Booking.AgentBookingFee  | currency}}
      <br/><p style="margin-top:4px;font-size:11px">{{ .BookingFeeText | html }}<p>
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
