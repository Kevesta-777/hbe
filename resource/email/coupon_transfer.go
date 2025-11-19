package resource

import (
	"html/template"
)

func CreateTransferCouponTemplate() *template.Template {

	master := CreateMasterCouponTemplate()

	master.New("CONTENT").Parse(TransferCouponBody)

	return master
}

const TransferCouponBody = `
{{ if gt .NumberOfBooking 1 }}
<p class="new-page">
{{ else }} 
<p class="single-page">
{{ end }}
{{ if and .Agency .Agency.SettingsCheckGenericBrand}}
{{ else if .AffiliateProfile.AffiliateProfileDetails.IsAffiliate }}

	{{ if and .Agency .Agency.SettingsCheckVoucherUserAgencyLogoVsUserAvatar .AgencySetting.AgencyLogo }}

		<div class="logo"><img src="{{ .AgencySetting.AgencyLogo.Url }}" alt="{{ .Agency.Name }}" height='200px' /></div>

	{{ else if .AffiliateProfile.AffiliateProfileDetails.MetaProfile }}

		{{ if eq .AffiliateProfile.Id 14 }}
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

{{ else if and .Agency .Agency.SettingsCheckVoucherUserAvatar .User.UserSettings.HasAvatar }}

	<div class="logo"><img src="{{ .User.UserSettings.Avatar.ImgUrl }}" alt="{{ .User.FullName }}" /></div>

{{ else }}
	{{ if .AgencySetting.AgencyLogo }}
		<div class="logo"><img src="{{ .AgencySetting.AgencyLogo.Url }}" alt="{{ .Agency.Name }}" /></div>
	{{ end }}
{{ end }}

<div class="{{ .AffiliateProfile.AffiliateProfileDetails.Styles.Voucher.BookingSummary }}">
<h3 class="{{ .AffiliateProfile.AffiliateProfileDetails.Styles.Voucher.Title }}">Thank you {{ .TransferBooking.Firstname }} {{ .TransferBooking.Lastname }}! We have confirmed the following transfer booking for you.</h3>

<table border="0" cellpadding="10" cellspacing="0" width="100%" class="details">

	<tr valign="top">
    <td style="padding-left:0">Transfer ID:</td>
    <td>{{ .TransferId }}</td>
	</tr>


	<tr>
	{{ if ne .TransferBooking.BookingReference "" }}
		<td class="label" width="150">Your Reference No:</td>
		<td>{{ .TransferBooking.BookingReference }}</td>
	{{ end }}
	</tr>
	<tr>
		<td class="label">Transfer Details:</td>
	</tr>


	<tr valign="top">
    <td style="padding-left:0">Number of Passengers:</td>
    <td>{{ .NumberOfPax }}</td>
	</tr>
	<tr valign="top">
    <td style="padding-left:0">Baggage:</td>
    <td>{{ .NumberOfSuitcases }} x Suitcases</td>
	</tr>

 {{ $instructions := .Instructions }}

  {{ $transfersLen := len .Transfers }}{{ if gt $transfersLen 0 }}
  <tr>
    <td>
				{{range .Transfers }}

				  <tr valign="top">
					<td style="padding-left:0">From:</td>
					<td>{{ .FromDetails.GetName }}</td>
				  </tr>


					{{ if .FromDetails.Flight }}
						{{ if ne .FromDetails.Flight.FlightNumber "" }}
						<tr valign="top">
							<td style="padding-left:0">Flight Number:</td>
							<td>{{ .FromDetails.Flight.FlightNumber }}</td>
						</tr>
						{{ end }}	
						{{ if ne .FromDetails.Flight.ArrivalDateTime "" }}
						<tr valign="top">
							<td style="padding-left:0">Arrival Time:</td>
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
						{{ if ne .FromDetails.Cruise.GetArrivalDateTimeStr "" }}
						<tr valign="top">
							<td style="padding-left:0">Arrival Time:</td>
							<td>{{ .FromDetails.Cruise.GetArrivalDateTimeStr | date_ddmmmyyyyAthhmm }}</td>
						</tr>
						{{ end }}
					{{ end }}

					<tr valign="top">
						<td style="padding-left:0">To:</td>
						<td>{{ .ToDetails.GetName }}</td>
					</tr>
					{{ if .ToDetails.Flight }}
						{{ if ne .ToDetails.Flight.FlightNumber "" }}
						<tr valign="top">
							<td style="padding-left:0">Flight Number:</td>
							<td>{{ .ToDetails.Flight.FlightNumber }}</td>
						</tr>
						{{ end }}		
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
						{{ if ne .ToDetails.Cruise.GetDepartureDateTimeStr "" }}
							<tr valign="top">
								<td style="padding-left:0">Departure Time:</td>
								<td>{{ .ToDetails.Cruise.GetDepartureDateTimeStr | date_ddmmmyyyyAthhmm }}</td>
							</tr>
						{{ end }}
					{{ end }}

					{{ if $instructions }}

						<tr valign="top">
							<td style="padding-left:0">Re-Confirmation Phone:</td>
							<td><b>{{ $instructions.ReConfirmationTel }}</b></td>
						</tr>
	
						<tr valign="top">
							<td style="padding-left:0">Emergency Phone:</td>
							<td><b>{{ $instructions.EmergencyTel }}</b></td>
						</tr>
	
						<tr valign="top">
							<td style="padding-left:0">Instructions:</td>
							<td>{{ $instructions.Instruction | html }}</td>
						</tr>

					{{ end }}

					{{ if or (.FromDetails.Flight) (.ToDetails.Flight) }}
						<tr valign="top">
							<td style="padding-left:0">Please Note:</td>
							<td>If your outbound flight is delayed, cancelled or your final connecting flight has changed please call the supplier immediately on the telephone number shown on this booking voucher to advise them of the changes.</td>
						</tr>
					{{ end }}
        {{ end }}
      </td>
  </tr>
  {{ end }}   
	
	<tr valign="top">
		<td style="padding-left:0">Transport Provider:</td> 
		<td>{{ .TransportProvider }}</td>
	</tr>

	<tr valign="top">
		<td style="padding-left:0">Vehicle Type:</td> 
		<td>{{ .VehicleType }}</td>
	</tr>

	<tr valign="top">
		<td style="padding-left:0">Transfer Time:</td> 
		<td>{{ .TransferTime }} mins</td>
	</tr>

	<tr>
		<td class="label">Contact Details:</td>
		<td>
			{{ if and (ne .TransferBooking.Firstname "") (ne .TransferBooking.Lastname "") }}
			<p style="margin-bottom:6px;margin-top:0">
				{{ .TransferBooking.Firstname }}{{" "}}{{ .TransferBooking.Lastname }}
				{{ if ne .TransferBooking.Telephone "" }}
					- {{ .TransferBooking.Telephone }}
				{{ end }}
			</p>
			{{ end }}	
			{{ if ne .TransferBooking.Email "" }}
			<p style="margin-bottom:6px;margin-top:0">
				{{ .TransferBooking.Email }}
			</P>
			{{ end }}	
		</td>
	</tr>			
	
	<tr>
		<td colspan="2" class="notes">
			<h4>Additional Transfer Information and Notes:</h4>
		</td>
	</tr>
	<tr>
		<td colspan="2" class="notes">
			{{ .ProductDescription | html }}
		</td>
	</tr>
	
	{{ if eq .VehicleType "Shuttle Transfer" }}
	<tr>
		<td colspan="2" class="notes">
			Transfer times are only estimated as they depend on traffic and the number of pick-ups en-route.
		</td>		
	</tr>
	{{ end }}

	{{ if and .User .Agency }}
			<tr class="{{ .AffiliateProfile.AffiliateProfileDetails.Styles.Voucher.Highlight }}">
				<td colspan="2"><table border="0" cellpadding="0" cellspacing="0" width="100%">

					{{ if .Agency.SettingsCheckVoucherNoNames }}
					<tr>
						<td class="label" width="150">Contact Details:</td>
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
									
								{{ end }}
						</td>
					</tr>

					<tr>
						<td colspan="2" class="notes">
							<h3>This booking has been supplied by Holiday Taxis.</h3>
In the event that you are unable to contact the Supplier using the details above, please contact Holiday Taxis line using the following numbers: +44 1273 828 200.
						</td>
					</tr>
		{{ end }}

		</table></td>
	</tr>
	{{ end }} 

</table>
</div>
<br />
</p>
`
