package resource

import (
	"html/template"
)

func CreateCouponTemplate() *template.Template {

	master := CreateMasterCouponTemplate()

	master.New("CONTENT").Parse(CouponBody)

	return master
}

const CouponBody string = `<main>
{{ if gt .NumberOfBooking 1 }}
<p class="new-page">
{{ else }} 
<p class="single-page">
{{ end }}
    {{ if and .Agency .Agency.SettingsCheckGenericBrand}}
	{{ else if and .AffiliateProfile.AffiliateProfileDetails.IsAffiliate }}

		{{ if and .Agency .Agency.SettingsCheckVoucherUserAgencyLogoVsUserAvatar .AgencySetting.AgencyLogo }}
	
			<div class="logo"><img src="{{ .AgencySetting.AgencyLogo.Url }}" alt="{{ .Agency.Name }}" height='200px' /></div>

		{{ else if .AffiliateProfile.AffiliateProfileDetails.MetaProfile }}

			{{ if or (eq .AffiliateProfile.Id 14) (eq .AffiliateProfile.Id 33) }}
				{{ if .AgencySetting.AgencyLogo }}
					<div class="logo"><img src="{{ .AgencySetting.AgencyLogo.Url }}" alt="{{ .Agency.Name }}" /></div>
				{{ end }}
			{{ else }}

				<div class="logo">
				  <div class="logo_meta_agency"><img src="{{ .AffiliateProfile.AffiliateProfileDetails.LogoVoucher }}" alt="{{ .Agency.Name }}" height='90px' /></div>
				  <div class="divider">&nbsp;</div>
                  {{ if .AgencySetting.AgencyLogo }}
				  		<div><img src="{{ .AgencySetting.AgencyLogo.Url }}" alt="{{ .Agency.Name }}" /></div>
                  {{ end }}
				</div>

			{{ end }}

		{{ else }}

			{{ if and (eq .AffiliateProfile.Id 12) .AffiliateProfile.AffiliateProfileDetails.UseAvatar .User.UserSettings.HasAvatar }}
	
				<div class="logo"><img src="{{ .User.UserSettings.Avatar.ImgUrl }}" alt="{{ .User.FullName }}" /></div>
			{{ else }}
				<div class="logo"><img src="{{ .AffiliateProfile.AffiliateProfileDetails.LogoVoucher }}" alt="{{ .Agency.Name }}" height='200px' /></div>
			{{ end }}

		{{ end }}

	{{ else if and .Agency .Agency.SettingsCheckVoucherUserAgencyLogoVsUserAvatar .AgencySetting.AgencyLogo }}

		<div class="logo"><img src="{{ .AgencySetting.AgencyLogo.Url }}" alt="{{ .Agency.Name }}" /></div>

	{{ else if and .Agency .Agency.SettingsCheckVoucherUserAvatar .User.UserSettings.HasAvatar }}

		<div class="logo"><img src="{{ .User.UserSettings.Avatar.ImgUrl }}" alt="{{ .User.FullName }}" /></div>

	{{ else }}
		{{ if .AgencySetting.AgencyLogo }}
			<div class="logo"><img src="{{ .AgencySetting.AgencyLogo.Url }}" alt="{{ .Agency.Name }}" /></div>
		{{ end }}
	{{ end }}
	<h1>
		{{ if and .User .Agency (not .Agency.SettingsCheckGenericBrand)}}
			{{ .Agency.Name }}{{ " - " }}
		{{ end }}
		Travel Confirmation
	</h1>
	<div class="{{ .AffiliateProfile.AffiliateProfileDetails.Styles.Voucher.BookingSummary }}">
    <h3 class="{{ .AffiliateProfile.AffiliateProfileDetails.Styles.Voucher.Title }}">Thank you {{ .Booking.CustomerName }}! We have confirmed the following hotel booking for you.</h3>
		<table border="0" cellpadding="10" cellspacing="0" width="100%" class="details">
      <tr>
				{{ if and (ne .Booking.ProviderId 6) (ne .Booking.ProviderId 7) }}
          <td class="label" width="150">Your Reference No:</td>
          <td>{{ .Booking.VoucherBookingRef }}</td>
        {{ end }}
      </tr>
			{{ if ne .Booking.ConfirmationNumbers "" }}
      <tr valign="top">
            <td class="label" width="170">Confirmation Numbers:</td>
        <td>{{ .Booking.ConfirmationNumbers }}</td>
      </tr>
      {{ end }}
      <tr>
        <td class="label">Hotel Details:</td>
        <td>{{ .Hotel.Name }} | {{ .HotelAddress }}</td>
      </tr>
			{{ if eq .Booking.ProviderId 6 }}
        <tr>
          <td colspan="2">This booking is Pre-paid, booked and payable by Agoda.com</td>
        </tr>
        <tr>
          <td class="label" width="150">Agoda Booking ID:</td>
          <td>
              {{ .Booking.VoucherBookingRef }}
              (Please present this prepaid voucher and refer to this ID upon Check in.)
          </td>
        </tr>
      {{ end }}
			{{ if eq .Booking.ProviderId 7 }}
        <tr>
          <td class="label" width="150">Your Reference No:</td>
          <td>{{ .Booking.VoucherBookingRef }}</td>
        </tr>
        <tr><td>&nbsp;</td><td>{{ .Booking.VoucherBookingRef }}</td></tr>
      {{ end }}
			<tr>
        <td class="label">Stay Details:</td>
        <td>
            &bull; Check-in {{ .Booking.CheckIn | date_ddmmmyyyy }} | Check-out {{ .Booking.CheckOut | date_ddmmmyyyy }}<br />
            &bull; {{ .Booking.GetNumRooms }} {{ plural "Room" .Booking.GetNumRooms }}  <br />
						&bull; {{ .Booking.GetBookedRoomsDescription }}<br />
						&bull; {{ .Booking.GetBreakfastDescription }}<br />
		  {{ if ne .Booking.GetBeddingMessage "" }}
			Bedding requests cannot be guaranteed. Please contact the property to confirm. <br />
		  {{ end }}
        </td>
      </tr>
			<tr>
        <td class="label">Guest Details:</td>
        <td>
					{{ $roomsLen := len .Booking.BookingDetails.Rooms }}
					{{ range $i, $room := .Booking.BookingDetails.Rooms }}
						{{ if gt $roomsLen 1 }}
							<h6 style="font-size:14px;font-weight:bold;margin-bottom:5px;margin-top:{{ conditional (gt $i 0) "15px" "0" }}">Room {{ add_int $i 1 }}</h6>
						{{ end }}
						{{ range $j, $guest := $room.Guests }}
							{{ if and (ne $guest.FirstName "") (ne $guest.LastName "") }}
							<p style="margin-bottom:6px;margin-top:0">
								{{ $guest.FirstName }}{{" "}}{{ $guest.LastName }}
								{{ if $guest.IsChild }}
									{{ $guest.Age }}{{ plural "year" $guest.Age }}{{" old"}}
								{{ end }}
								{{ if and (ne $room.Phone "") (eq $j 0) }}
									- {{ $room.Phone }}
								{{ end }}
							</p>
							{{ end }}
						{{ end }}
					{{ end }}
        </td>
      </tr>

      {{ if .DisplayPayment }}
		<tr>
			<td class="label">Payment</td>
			<td>
				<table>
				<tr>
                  <td width="65%">Rate:</td>
				  <td style="white-space: nowrap">{{ .Booking.GetNumNights }} {{ plural "night" .Booking.GetNumNights }}, {{ currency_custom .Booking.GetBillablePricePerNight $.BillableCurrency }} / night</td>
				</tr>

                {{range .Booking.GetSurcharges }}
                  <tr>
                    <td width="65%">{{ .Name }}:</td>
                    <td align="right" style="text-align:right">{{ currency_custom .BillableAmount $.BillableCurrency }}</td>
                  </tr>
                {{ end }}
					<tr>
					  <td width="65%"><b>Total price:</b></td>
					  <td align="right" style="text-align:right">{{ currency_custom .BillablePayAtProperty .BillableCurrency }}</td>
					</tr>
				{{range .Booking.GetHotelFees }}
				<tr>
				  <td width="65%">{{ .Name }}</td>
				  <td align="right" style="text-align:right">{{ currency_custom .BillableAmount $.BillableCurrency }}</td>
				</tr>
				{{ end }}
				</table>
			</td>
		</tr>
	  {{ end }}

      {{ if ne .Booking.SpecialRequest "" }}
		  <tr>
			<td colspan="2" class="notes">
			  <h4>Special Request (Subject to hotel confirmation):</h4>
			  {{ .Booking.SpecialRequest }}
			</td>
		  </tr>
      {{ end }}
      {{ if or (ne .Booking.BookingDetails.HotelNotes "") (ne .Booking.HotelPhoneNumber "") }}
      <tr>
        <td colspan="2" class="notes">
          <h4>Additional Hotel Information and Notes:</h4>
        </td>
      </tr>
        {{ if ne .Booking.HotelPhoneNumber "" }}
        <tr>
          <td class="label" width="150">Hotel Phone Number:</td>
          <td>{{ .Booking.HotelPhoneNumber }}</td>
        </tr>
        {{ end }}
	{{ range $i, $item := .Booking.BookingDetails.GetHotelNoteItems }}
		<tr>
			<td colspan="2" class="notes">
			{{ $item | html }}
			</td>
		</tr>
	{{ end }}
      {{ end }}
			{{ if and (and .User .Agency) (or (not .Agency.SettingsCheckVoucherNoNames) (ne .ProviderInfo "")) }}
			<tr class="{{ .AffiliateProfile.AffiliateProfileDetails.Styles.Voucher.Highlight }}">
				<td colspan="2"><table border="0" cellpadding="0" cellspacing="0" width="100%">

					{{ if .Agency.SettingsCheckVoucherNoNames }}
					<tr>
						<td class="label" width="150">Agent Details:</td>
						<td>
									{{ if ne .Agency.Phone "" }}
									Phone: {{ .Agency.Phone }}<br />
									{{ end }}
						</td>
					</tr>
					{{ else }}
					<tr>
						<td class="label" width="150">Agent Details:</td>
						<td>
								{{ if .Agency.SettingsCheckVoucherAgentName }}
									{{ .User.FirstName }} {{ .User.LastName }}<br />
									{{ if ne .User.Email "" }}
									Email: {{ .User.Email }}<br />
									{{ end }}
									{{ if ne .User.Phone "" }}
									Phone: {{ .User.Phone }}<br />
									{{ end }}
								{{ else }}
									{{ .Agency.Name }}<br />
									{{ if ne .Agency.Email "" }}
									Email: {{ .Agency.Email }}<br />
									{{ end }}
									{{ if ne .Agency.Phone ""}}
									Phone: {{ .Agency.Phone }}<br />
									{{ end }}
									{{ if ne .AgencySetting.Bio "" }}
									<div>{{ .AgencySetting.Bio }}</div>
									{{ end }}
								{{ end }}
						</td>
					</tr>
					{{ end }}

					{{ if ne .ProviderInfo "" }}
					<tr>
						<td colspan="2">
							<br />
							{{ .ProviderInfo | html }}
						</td>
					</tr>
					{{ end }}

				</table></td>
			</tr>
			{{ end }}
			</table>
		</div>
		</p>
	</main>
`
