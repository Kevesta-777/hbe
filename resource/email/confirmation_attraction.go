package resource

const EmailAgentAttractionConfirmation string = `
<h2>Order Confirmation and Invoice</h2> 

<p>Hi {{ .User.FirstName }},</p>

{{ if .Booking.IsConfirmed }}
	{{ if .DeferredConfirmed }}
<h3>Congratulations - your attraction booking for {{ .Booking.CustomerName }} is complete and now paid for.</h3>
	{{ else }}
<h3>Congratulations - your attraction booking for {{ .Booking.CustomerName }} is complete.</h3>
	{{ end }}

  {{if .Coupon }}
<p>Please find attached in this email the Customer Coupon.</p>


	{{ with $vouchers := .Attraction.GetVouchers }} 

		{{ if gt (len $vouchers) 0 }}

<p>PLEASE NOTE: For this particular attraction there is an additional voucher that you must download and provide to your customer - it is the voucher they will need to use the booked activity.</p>

		{{ end }}

	{{ end }}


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
    <td style="padding-left:0">Attraction Details:</td>
    <td>{{ .Attraction.GetName }} | {{ .Attraction.GetAddress }}</td>
  </tr>
  <tr valign="top">
    <td style="padding-left:0">Activity Name:</td>
    <td>{{ .Attraction.GetModalityName }}</td>
  </tr>
  <tr valign="top">
    <td style="padding-left:0">Attraction Dates:</td>
    <td>
        &bull; From {{ .Booking.CheckIn | date_ddmmmyyyy }} | To {{ .Booking.CheckOut | date_ddmmmyyyy }}<br />
    </td>
  </tr>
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
		{{ if .DisplayPayment }}
		  {{ if .Booking.IsEnett }}

			<p>Payment of <em>{{ .Booking.GetChargeCashAmount | currency }} will now be processed through eNett.</em></p>
	
			{{ if gt .Booking.PaidByPoints 0.0 }}
				<p>Value of Rewards Points Redeemed = <em>{{ .Booking.PaidByPoints | currency }}</em></p>
			{{ end }}

			{{ if .DisplayGstMessage }}
				<p>{{ .GstMessage | html }}</p>
			{{ end }}
	
		  {{ else if .Booking.IsCc }}
			{{ if .Booking.IsPaid }}

				<p><em>{{ .Booking.GetChargeCashAmount | currency }} has been charged to your credit card.</em></p>
		
				{{ if gt .Booking.PaidByPoints 0.0 }}
					<p>Value of Rewards Points Redeemed = <em>{{ .Booking.PaidByPoints | currency }}</em></p>
				{{ end }}
	
				{{ if .DisplayGstMessage }}
					<p>{{ .GstMessage | html }}</p>
				{{ end }}

			{{ end }}
	      {{ else if .Booking.IsPoa }}
			{{ if .Booking.IsPaid }}

				<p>Payment of <em>{{ .Booking.GetChargeCashAmount | currency }} will now be processed through Pay On Account.</em></p>
		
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
					<p>Booking is confirmed using Book Now Pay Later. Please pay <em>{{ .Booking.GetChargeCashAmount | currency }} by {{ .PayByDate }}. If we don't receive payment by this date, we will cancel the booking.</em></p>
				{{ end }}
				{{ if .IsRequestedPaymentPOA }}
					<p>Booking is confirmed using Book Now Pay Later. You selected Payment on Account - as payment <em>{{ .Booking.GetChargeCashAmount | currency }} is required before {{ .PayByDate }}, currently the booking will be included in your statement on Monday in the week before {{ .PayByDate }} (unless you cancel before the statement, in which case it won't be included). You can though process payment for this booking now either using credit card or by adding it to your next Payment on Account statement.</em></p>
				{{ end }}
			{{ else }}
				{{ if ne .DeferPaymentDate "" }}
					<p>Booking is confirmed but payment has been deferred. Please pay <em>{{ .Booking.GetChargeCashAmount | currency }} by {{ .DeferPaymentDate }}. If we don't receive payment by this date, we will cancel the booking.</em></p>
				{{ end }}
			{{ end }}
		{{ end }}
    </td>
  </tr>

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
    <td style="padding-left:0">Customer Details:</td>
    <td>
      {{ .Booking.CustomerName }}
      {{ if ne .Attraction.GetPhone "" }}
      <br />{{ .Attraction.GetPhone }}
      {{ end }}
    </td>
  </tr>


  <tr valign="top">
    <td style="padding-left:0">Pax Distribution:</td>
    <td>
      {{ .Attraction.GetPaxInfo }}
    </td>
  </tr>

  <tr valign="top">
    <td style="padding-left:0">Agency Name:</td>
    <td>{{ .Agency.Name }}</td>
  </tr>

  {{ if ne .Attraction.GetCancelPolicies "" }}
  <tr valign="top">
    <td colspan="2" style="padding-left:0">
      <h4>Cancellation Policies:</h4>
      {{ .Attraction.GetCancelPolicies | html }}
    </td>
  </tr>
  {{ end }}
  {{ if ne .Booking.AgentBookingFee 0.0 }}
    <tr  valign="top">
      <td  colspan="2" style="padding-left:0;font-size:11px">
          {{ .BookingFeeInfoText | html }}
      </td>
    </tr>
  {{ end }}

	{{ with $vouchers := .Attraction.GetVouchers }} 

		{{ if gt (len $vouchers) 0 }}

		  <tr valign="top">
			<td colspan="2" style="padding-left:0">
			  <h4>Vouchers from these links must be download and given to your customer, as <u>they will require them</u> to use this booked activity:</h4>
			</td>
		  </tr>
		
			{{ range $vouchers }}
			
			  <tr valign="top">
				<td style="padding-left:0">&nbsp;</td>
				<td><a href="{{ .VoucherUrl }}" target="_blank">{{ .VoucherUrl }}</a></td>
			  </tr>
			
			{{ end }}

		{{ end }}

	{{ end }}


	{{ with $questions := .Attraction.GetQuestions }} 

		{{ if gt (len $questions) 0 }}

		  <tr valign="top">
			<td colspan="2" style="padding-left:0">
			  <h4>Questions:</h4>
			</td>
		  </tr>
		
			{{ range $questions }}
			
			  <tr valign="top">
				<td style="padding-left:0">{{ .Question }}</td>
				<td>{{ .Answer }}</td>
			  </tr>
			
			{{ end }}

		{{ end }}

	{{ end }}


  {{ if ne .Attraction.GetBookingComments "" }}
  <tr valign="top">
    <td colspan="2" style="padding-left:0" class="notes">
      <h4>Remarks:</h4>
      {{ .Attraction.GetBookingComments | html }}
    </td>
  </tr>
  {{ end }}


  {{ if ne .Attraction.GetNotes "" }}
  <tr valign="top">
    <td colspan="2" style="padding-left:0" class="notes">
      <h4>Additional Attraction Information:</h4>
      {{ .Attraction.GetNotes | html }}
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
