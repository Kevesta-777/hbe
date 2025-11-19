package resource

import (
	"html/template"
)

func CreateMultiTourCouponTemplate() *template.Template {

	master := CreateMasterCouponTemplate()

	master.New("CONTENT").Parse(MultiTourCouponBody)

	return master
}

const MultiTourCouponBody string = `<main>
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
		MultiTour Confirmation
	</h1>
	<div class="{{ .AffiliateProfile.AffiliateProfileDetails.Styles.Voucher.BookingSummary }}">
    <h3 class="{{ .AffiliateProfile.AffiliateProfileDetails.Styles.Voucher.Title }}">Thank you {{ .Booking.CustomerName }}! We have confirmed the following multi tour booking for you.</h3>

	<table border="0" cellpadding="10" cellspacing="0" width="100%" class="details">
		<tr>
			<td width="200px"><strong>Tour Name:</strong></td>
			<td>{{.MultiTour.ActivityDetail.Title}}</td>
		</tr>
		<tr>
			<td ><strong>Tour Dates:</strong></td>
			<td>From {{ .Booking.CheckIn | date_ddmmmyyyy }}, Duration {{.MultiTour.ActivityDetail.DurationText}}</td>
		</tr>
		<tr>
			<td ><strong>Customer Name:</strong></td>
			<td>{{ .Booking.CustomerName }}</td>
		</tr>		
		<tr>
			<td ><strong>Pax Details:</strong></td>
			<td>{{ .MultiTour.GetPaxInfo }}</td>
		</tr>		
		<tr style="display:none">
			<td>
				<div class="image-list">
				{{ $imgsLen := len .Photos }}
				{{ if gt $imgsLen 0 }}
					{{ range $i, $photo := .Photos }}
						{{ if ne $photo "" }}
							"{{ $photo }}"
							<img src="{{ $photo }}" alt="" class="image-item" loading="lazy"></img>
							
						{{ end }}
					{{ end }}
				{{ end }}
				</div>
			</td>
		</tr>

		{{ if .MultiTour.ActivityDetail }}
		<tr>
			<td ><strong>What's included?</strong></td>
			<td>{{.MultiTour.ActivityDetail.Included | html }}</td>
		</tr>
		<tr>
			<td ><strong>Exclusions:</strong></td>
			<td>{{.MultiTour.ActivityDetail.Excluded | html }}</td>
		</tr>
		<tr>
			<td ><strong>Please note:</strong></td>
			<td>{{.MultiTour.ActivityDetail.Attention | html }}</td>
		</tr>
		<tr>
			<td ><strong>Requirements:</strong></td>
			<td>{{.MultiTour.ActivityDetail.Requirements | html }}</td>
		</tr>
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
