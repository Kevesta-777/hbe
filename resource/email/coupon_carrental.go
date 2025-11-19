package resource

import (
	"html/template"
)

func CreateCarRentalCouponTemplate() *template.Template {

	master := CreateMasterCouponTemplate()

	master.New("CONTENT").Parse(CarRentalCouponBody)

	return master
}

const CarRentalCouponBody string = `<main>
{{ if gt .NumberOfBooking 1 }}
<p class="new-page">
{{ else }}
<p class="single-page">
{{ end }}
	{{ if and .Agency .Agency.SettingsCheckGenericBrand}}
	{{ else if .AffiliateProfile.AffiliateProfileDetails.IsAffiliate }}

		{{ if and .Agency .Agency.SettingsCheckVoucherUserAgencyLogoVsUserAvatar .AgencySetting.AgencyLogo }}
	
			<div class="logo"><img src="{{ .AgencySetting.AgencyLogo.Url }}" alt="{{ .Agency.Name }}" height='100px' /></div>

		{{ else if .AffiliateProfile.AffiliateProfileDetails.MetaProfile }}

			<div class="logo">
			  <div class="logo_meta_agency"><img src="{{ .AffiliateProfile.AffiliateProfileDetails.LogoVoucher }}" alt="{{ .Agency.Name }}" height='90px' /></div>
			  <div class="divider">&nbsp;</div>
			  {{ if .AgencySetting.AgencyLogo }}
					<div><img src="{{ .AgencySetting.AgencyLogo.Url }}" alt="{{ .Agency.Name }}"  height='100px' /></div>
			  {{ end }}
			</div>

		{{ else }}

			<div class="logo"><img src="{{ .AffiliateProfile.AffiliateProfileDetails.LogoVoucher }}" alt="{{ .Agency.Name }}" height='100px' /></div>

		{{ end }}


	{{ else if and .Agency .Agency.SettingsCheckVoucherUserAvatar .User.UserSettings.HasAvatar }}

		<div class="logo"><img src="{{ .User.UserSettings.Avatar.ImgUrl }}" alt="{{ .User.FullName }}"  height='100px' /></div>

	{{ else }}
		{{ if .AgencySetting.AgencyLogo }}
			<div class="logo"><img src="{{ .AgencySetting.AgencyLogo.Url }}" alt="{{ .Agency.Name }}"  height='100px' /></div>
		{{ end }}
	{{ end }}
	<h1>
		{{ if and .User .Agency (not .Agency.SettingsCheckGenericBrand)}}
			{{ .Agency.Name }}{{ " - " }}
		{{ end }}
		CarRental Confirmation
	</h1>
	<div class="{{ .AffiliateProfile.AffiliateProfileDetails.Styles.Voucher.BookingSummary }}">
    <h3 class="{{ .AffiliateProfile.AffiliateProfileDetails.Styles.Voucher.Title }}">Thank you {{ .Booking.CustomerName }}! We have confirmed the following attraction booking for you.</h3>

	<table border="0" cellpadding="10" cellspacing="0" width="100%" class="details">
		<tr>
			<td width="300" rowspan="4">
				<h3>Your Car</h3>
				<div>
				<img src="{{.CarRental.GetSupplierImage}}"/>
				</div>
				<div>
				<img src="{{.CarRental.GetVehicleImage}}" height='170px'/>
				</div>
				<h4>{{ .CarRental.GetName }}</h4>
				<br/>
				<div>Car Category</div>
				<div>{{ .CarRental.GetCategory }}</div>
				<br/>
				<div>{{ .CarRental.GetPassengers }} Passengers</div>
				<div>{{ .CarRental.GetDoors }} Doors</div>
				<div>{{ .CarRental.GetBags }} Bags</div>
				<div>{{ .CarRental.IsAutomatic }}</div>
				<div>{{ .CarRental.IsAirCondition }}</div>
			</td>
			<td style="padding:0">
				<h3>Reservation Overview</h3>
				<p>{{ .Booking.CustomerName }}</p>
				{{ if ne .Booking.Phone "" }}
				<br />{{ .Booking.Phone }}
				{{ end }}
				<p>{{ .CarRental.GetAddress }}</p>
				<table border="0" cellpadding="0" cellspacing="0" width="100%">
					<tr>
						<td width="400px"><strong>Reference Number:</strong></td>
						<td>{{ .CarRental.GetCNReservationID }}</td>
					</tr>
					<tr>
						<td width="400px"><strong>Supplier Identifier:</strong></td>
						<td>{{ .CarRental.GetSupplierIdentifier }}</td>
					</tr>
					<tr>
						<td width="400px"><strong>Room-Res Reference Number:</strong></td>
						<td>{{ .CarRental.GetRoomResReservationID }}</td>
					</tr>
					<tr>
						<td width="400px"><strong>Reservation Status:</strong></td>
						<td>{{ .CarRental.GetReservationStatus }}</td>
					</tr>
					<tr>
						<td width="400px"><strong>Reference Date:</strong></td>
						<td>{{ .CarRental.GetReservationDate }}</td>
					</tr>
					{{ if .CarRental.IsHertz }}
					<tr>
						<td width="400px"><strong>Rental Days:</strong></td>
						<td>{{ .CarRental.GetRentalDays }} Days</td>
					</tr>
					<tr>
						<td width="400px"><strong>Accounting Information:</strong></td>
						<td>{{ .CarRental.GetAccountingInformation }}</td>
					</tr>
					<tr>
						<td width="400px"><strong>Rate Code:</strong></td>
						<td>{{ .CarRental.GetRateCode }}</td>
					</tr>
					{{ end }}
					{{ if .CarRental.IsAvis }}
					<tr>
						<td width="400px"><strong>Accounting Information:</strong></td>
						<td>{{ .CarRental.GetAccountingInformation }}</td>
					</tr>
					<tr>
						<td width="400px"><strong>IATA Number:</strong></td>
						<td>{{ .CarRental.GetIATA }}</td>
					</tr>
					{{ end }}
					{{ if .CarRental.IsKeyInGo }}
					<tr>
						<td width="400px"><strong>Pre-registration URL:</strong></td>
						<td>{{ .CarRental.GetPreRegistrationUrl }}</td>
					</tr>
					{{ end }}
				</table>
			</td>
		</tr>
		<tr>
			<td style="padding:0">
				<h3>Car Rental Details</h3>
				<h4>Pick-Up</h4>
				<table border="0" cellpadding="0" cellspacing="0" width="100%">
					<tr>
						<td width="300px">
							<strong>Date:</strong>
						</td>
						<td>
						{{ .CarRental.GetPickupTime }}
						</td>
					</tr>
					<tr>
						<td width="300px">
							<strong>Location:</strong>
						</td>
						<td>
						{{ .CarRental.GetFromLocation }}
						</td>
					</tr>
					<tr>
						<td width="300px">
							<strong>Phone Number:</strong>
						</td>
						<td>
						{{ .CarRental.GetPhoneNumberOfRentalStation }}
						</td>
					</tr>
					<tr>
						<td width="300px">
							<strong>Opeing Hours:</strong>
						</td>
						<td>
						{{ range $i, $item := .CarRental.GetOpeningHoursRentalStation }}
						<div>{{$item}}</div>
						{{ end }}
						</td>
					</tr>
				</table>
				<h4>Drop-off</h4>
				<table border="0" cellpadding="0" cellspacing="0" width="100%">
					<tr>
						<td width="300px">
							<strong>Date:</strong>
						</td>
						<td>
						{{ .CarRental.GetDropoffTime }}
						</td>
					</tr>
					<tr>
						<td width="300px">
							<strong>Location:</strong>
						</td>
						<td>
						{{ .CarRental.GetToLocation }}
						</td>
					</tr>
					<tr>
						<td width="300px">
							<strong>Phone Number:</strong>
						</td>
						<td>
						{{ .CarRental.GetPhoneNumberOfReturnStation }}
						</td>
					</tr>
					<tr>
						<td width="300px">
							<strong>Opeing Hours:</strong>
						</td>
						<td>
						{{ range $i, $item := .CarRental.GetOpeningHoursReturnStation }}
						<div>{{$item}}</div>
						{{ end }}
						</td>
					</tr>
				</table>
			</td>
		</tr>
		<tr>
			<td>
				{{ if .CarRental.HasAdditionalItems }}		
				<h3>Additional Items</h3>
				{{ range $i, $item := .CarRental.BookingRequest.SpecialEquipPrefs }}
					<div>{{$item.Item}}</div>
				{{ end }}
				{{ end }}
			</td>
		</tr>
		<tr>
			<td>
				{{ if ne .CarRental.GetCancelPolicies "" }}
				<h4>Cancellation Policies</h4>
				{{ .CarRental.GetCancelPolicies | html }}
				{{ end }}
				<br/>
				<p>To see more information about product, click <a href="{{ .CarRental.GetProductInformation }}" target="_blank">here</a>.<p>
			</td>
		</tr>
		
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
