package resource

const EmailTransferConfirmation string = `
<h2>Order Confirmation and Invoice</h2> 

<p>Hi {{ .User.FirstName }},</p>

{{ if .TransferBooking.IsConfirmed }}
	{{ if .DeferredConfirmed }}
<h3>Congratulations - your transfer booking for {{ .TransferBooking.Firstname }}  {{ .TransferBooking.Lastname }} is complete and now paid for.</h3>
	{{ else }}
<h3>Congratulations - your transfer booking for {{ .TransferBooking.Firstname }}  {{ .TransferBooking.Lastname }} is complete.</h3>
	{{ end }}

<p>This transfer booking has been made:</p>  
  {{if .Coupon }}
<p>Please find attached in this email the Customer Coupon.</p>
  {{ end }}

{{ else }}
<h3>We are just confirming your transfer booking with the supplier.</h3>
<p>We will come back to you with your confirmation within the next 2 hours.</p>
<p>Whilst we are confirming, this booking won't appear in your Recent Reservations - please do not place the same transfer booking again until we have come back to you with the updated status.</p>
{{ end }}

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
    <td style="padding-left:0">Baggage:</td>
    <td>{{ .NumberOfSuitcases }} x Suitcases</td>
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
		<td>
	{{ if .DisplayPayment }}
	  {{ if .Booking.IsEnett }}
		<p>Payment of <em>{{currency_custom .Booking.GetChargeCashAmount .BookingCurrencySign }} will now be processed through eNett.</em></p>

		{{ if gt .Booking.PaidByPoints 0.0 }}
			<p>Value of Rewards Points Redeemed = <em>{{currency_custom .Booking.PaidByPoints .BookingCurrencySign}}</em></p>
		{{ end }}

	  {{ else if .Booking.IsCc }}
		{{ if .Booking.IsPaid }}

			<p><em>{{currency_custom .Booking.GetChargeCashAmount .BookingCurrencySign}} has been charged to your credit card.</em></p>
	
			{{ if gt .Booking.PaidByPoints 0.0 }}
				<p>Value of Rewards Points Redeemed = <em>{{currency_custom .Booking.PaidByPoints .BookingCurrencySign}}</em></p>
			{{ end }}

		{{ end }}
	  {{ else if .Booking.IsPoa }}
		{{ if .Booking.IsPaid }}

			<p>Payment of <em>{{currency_custom .Booking.GetChargeCashAmount .BookingCurrencySign}} will now be processed through Pay On Account.</em></p>
	
			{{ if gt .Booking.PaidByPoints 0.0 }}
				<p>Value of Rewards Points Redeemed = <em>{{currency_custom .Booking.PaidByPoints .BookingCurrencySign}}</em></p>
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


  {{ if .DisplayGstMessage }}
    <tr valign="top">
        <td style="padding-left:0"></td>
		<td>{{ .GstMessage | html }}</td>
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
    <td style="padding-left:0">Agency Name:</td>
    <td>{{ .Agency.Name }}</td>
  </tr> 
  <tr valign="top">
    <td style="padding-left:0">Cancellation Policy:</td>
    <td>{{ .CancellationPolicy }}</td>
  </tr>
  {{ if ne .Booking.AgentBookingFee 0.0 }}
    <tr  valign="top">
      <td  colspan="2" style="padding-left:0;font-size:11px">
          {{ .BookingFeeInfoText | html }}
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
        {{ (.ResourceHelper.LoadString "booking.roomres-promo") | html }}
      </p>
    {{ end }}
  </td>
</tr>

</table>

<br />

<p>This booking has been supplied by Holiday Taxis.</p>

<br />
<p>Should there be any issues with the transfer booking, please contact us.</p>
{{ template "SIGNATURE" . }}
`
