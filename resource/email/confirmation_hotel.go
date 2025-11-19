package resource

const EmailAgentConfirmation string = `
{{ if or (eq .Booking.ProviderId 1) (eq .Booking.ProviderId 5) (eq .Booking.ProviderId 18) (eq .Booking.ProviderId 19) }}
<h2>Order Confirmation and Receipt</h2>
{{ else }}
<h2>Order Confirmation and Invoice</h2> 
{{ end }}

<p>Hi {{ .User.FirstName }},</p>

{{ if .Booking.IsConfirmed }}
	{{ if .DeferredConfirmed }}
<h3>Congratulations - your booking for {{ .Booking.CustomerName }} is complete and now paid for.</h3>
	{{ else }}
<h3>Congratulations - your booking for {{ .Booking.CustomerName }} is complete.</h3>
	{{ end }}
<p>This booking has been made:</p>
  {{ if or (eq .Booking.ProviderId 1) (eq .Booking.ProviderId 18) }}

    <p>As a commissionable rate - you will receive {{currency_custom .Booking.CommissionPayout .BookingCurrencySign }} commission from room-res.com in 30 days.</p>

  {{ else if or (eq .Booking.ProviderId 5) (eq .Booking.ProviderId 19) }}
<p>As a {{.AffiliateProfile.AffiliateProfileDetails.Content.Confirmation.PackageRate}}</p>
  {{ else }}
<p>As a {{.AffiliateProfile.AffiliateProfileDetails.Content.Confirmation.NetRate}}</p>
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
  {{ if ne .Booking.VoucherBookingRef "" }}
  <tr valign="top">
    <td style="padding-left:0">Customer Reference No:</td>
    <td>{{ .Booking.VoucherBookingRef }}</td>
  </tr>
  {{ end }}
  {{ if ne .Booking.ConfirmationNumbers "" }}
  <tr valign="top">
    <td style="padding-left:0">Confirmation Numbers:</td> 
    <td>{{ .Booking.ConfirmationNumbers | html }}</td>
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
  {{ if ne .Booking.GetBeddingMessage "" }}
  <tr valign="top">
    <td style="padding-left:0">&nbsp;</td>
    <td>Bedding requests cannot be guaranteed. Please contact the property to confirm.</td>
  </tr>
  {{ end }}
  <tr valign="top">
    <td style="padding-left:0">Payment Details:</td>
    <td>
      <table border="0" cellpadding="10" cellspacing="0" style="border:1px solid #ccc">
        <tr>
          <td bgcolor="#f2f2f2" style="background-color:#f2f2f2;border-bottom:1px solid #ccc;">{{ .Booking.GetNumNights }} {{ plural "night" .Booking.GetNumNights }}, {{currency_custom .Booking.GetPricePerNight .BookingCurrencySign }} {{ .Profile.CurrencyCode }} /night</td>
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
              <td align="right" style="text-align:right" width="100"><h2>{{currency_custom .Booking.Total .BookingCurrencySign }}</h2></td>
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
		{{ if .DisplayPayment }}
		  {{ if .Booking.IsEnett }}

			<p>Payment of <em>{{currency_custom .Booking.GetChargeCashAmount .BookingCurrencySign }} will now be processed through eNett.</em></p>
	
			{{ if gt .Booking.PaidByPoints 0.0 }}
				<p>Value of Rewards Points Redeemed = <em>{{currency_custom .Booking.PaidByPoints .BookingCurrencySign }}</em></p>
			{{ end }}

			{{ if .DisplayGstMessage }}
				<p>{{ .GstMessage | html }}</p>
			{{ end }}
	
		  {{ else if .Booking.IsCc }}
			{{ if .Booking.IsPaid }}

				{{ if .Booking.IsOnCredit }}
					<p><em>The cost of this booking is {{currency_custom .Booking.GetChargeCashAmount .BookingCurrencySign }}. However, it is booked on account and no money has been charged.</em></p>
				{{ else }}
					<p><em>{{ .Booking.GetChargeCashAmount | currency }} has been charged to your credit card.</em></p>
				{{ end }}
		
				{{ if gt .Booking.PaidByPoints 0.0 }}
					<p>Value of Rewards Points Redeemed = <em>{{currency_custom .Booking.PaidByPoints .BookingCurrencySign }}</em></p>
				{{ end }}
	
				{{ if .DisplayGstMessage }}
					<p>{{ .GstMessage | html }}</p>
				{{ end }}

			{{ end }}
		  {{ else if .Booking.IsPoa }}
			{{ if .Booking.IsPaid }}

				<p>Payment of <em>{{currency_custom .Booking.GetChargeCashAmount .BookingCurrencySign}} will now be processed through Pay On Account.</em></p>
		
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
					<p>Booking is confirmed using Book Now Pay Later. Please pay <em>{{currency_custom .Booking.GetChargeCashAmount .BookingCurrencySign}} by {{ .PayByDate }}. If we don't receive payment by this date, we will cancel the booking.</em></p>
				{{ end }}

				{{ if .IsRequestedPaymentPOA }}

					{{ if .IsSecondPoaBnplLogic }}
						<p>Itinerary {{ .Booking.BookingGroupCode }} was confirmed using Book Now Pay Later. Please confirm that you want to proceed to pay for this by {{ .PayByDate }}. If you don’t confirm that you want to proceed by this date, we will cancel the booking  To confirm, you will need to go to the itinerary in your Reservations & Sales Report, and click on the Pay Booking button - this will trigger payment for the booking to be on your next statement.</p>
					{{ else }}
						<p>Booking is confirmed using Book Now Pay Later. You selected Payment on Account - as payment <em>{{currency_custom .Booking.GetChargeCashAmount .BookingCurrencySign}} is required before {{ .PayByDate }}, currently the booking will be included in your statement on Monday in the week before {{ .PayByDate }} (unless you cancel before the statement, in which case it won't be included). You can though process payment for this booking now either using credit card or by adding it to your next Payment on Account statement.</em></p>
					{{ end }}

				{{ end }}

			{{ else }}

				{{ if ne .DeferPaymentDate "" }}
					<p>Booking is confirmed but payment has been deferred. Please pay <em>{{currency_custom .Booking.GetChargeCashAmount .BookingCurrencySign}} by {{ .DeferPaymentDate }}. If we don't receive payment by this date, we will cancel the booking.</em></p>
				{{ end }}

			{{ end }}
		{{ end }}

    </td>
  </tr>

	{{ if ne .BillablePriceMessage "" }}
	  <tr valign="top">
		<td style="padding-left:0">&nbsp;</td>
		<td>{{ .BillablePriceMessage }}</td>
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

	{{ if .PayAtHotel }}

		<tr valign="top">
			<td style="padding-left:0">Payment Schedule:</td>
			<td>
			  <table border="0" cellpadding="10" cellspacing="0" style="border:1px solid #ccc">
				<tr>
				  <td style="border-bottom:1px solid #ccc"><table border="0" cellpadding="0" cellspacing="0" width="100%">
					<table>
						<tr>
						  <td>Due now:</td>
						  <td align="right" style="text-align:right" width="100">{{ currency_custom .BillablePayNow .BillableCurrency }}</td>
						</tr>
				  	</table>
				  </td>
				</tr>
				<tr>
				  <td style="border-bottom:1px solid #ccc"><table border="0" cellpadding="0" cellspacing="0" width="100%">
					<table>
						<tr>
						  <td>Due at property:</td>
						  <td align="right" style="text-align:right" width="100">{{ currency_custom .BillablePayAtProperty .BillableCurrency }}</td>
						</tr>
				  	</table>
                  </td>
				</tr>
			  </table>	
			</td>
		</tr>
		<tr valign="top">
			<td style="padding-left:0">&nbsp;</td>
			<td><p>Payment will be taken by the property</p></td>
		</tr>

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
  {{ if ne .Booking.AgentBookingFee 0.0 }}
    <tr  valign="top">
      <td  colspan="2" style="padding-left:0;font-size:11px">
          {{ .BookingFeeInfoText | html }}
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
