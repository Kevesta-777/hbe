package resource

import (
	"html/template"
)

func CreateAttractionCouponTemplate() *template.Template {

	master := CreateMasterCouponTemplate()

	master.New("CONTENT").Parse(AttractionCouponBody)

	return master
}

const AttractionCouponBody string = `<main>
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

			<div class="logo">
			  <div class="logo_meta_agency"><img src="{{ .AffiliateProfile.AffiliateProfileDetails.LogoVoucher }}" alt="{{ .Agency.Name }}" height='90px' /></div>
			  <div class="divider">&nbsp;</div>
			  {{ if .AgencySetting.AgencyLogo }}
					<div><img src="{{ .AgencySetting.AgencyLogo.Url }}" alt="{{ .Agency.Name }}" /></div>
			  {{ end }}
			</div>

		{{ else }}

			<div class="logo"><img src="{{ .AffiliateProfile.AffiliateProfileDetails.LogoVoucher }}" alt="{{ .Agency.Name }}" height='200px' /></div>

		{{ end }}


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
		Attraction Confirmation
	</h1>
	<div class="{{ .AffiliateProfile.AffiliateProfileDetails.Styles.Voucher.BookingSummary }}">
    <h3 class="{{ .AffiliateProfile.AffiliateProfileDetails.Styles.Voucher.Title }}">Thank you {{ .Booking.CustomerName }}! We have confirmed the following attraction booking for you.</h3>

	{{ with $vouchers := .Attraction.GetVouchers }} 

		{{ if gt (len $vouchers) 0 }}

<p>PLEASE NOTE: For this attraction, this voucher on it's own will not be valid - your agent will need to have provided you with an additional voucher which is the valid one you will require on the day.  If you don't have these, they can be accessed by your travel agent through the link included on their confirmation email.</p>

		{{ end }}

	{{ end }}

		<table border="0" cellpadding="10" cellspacing="0" width="100%" class="details">
      <tr>
          <td class="label" width="150">Your Reference No:</td>
          <td>{{ .Booking.ProviderBookingRef }}</td>
      </tr>
      <tr>
        <td class="label">Attraction Details:</td>
        <td>{{ .Attraction.GetName }} | {{ .Attraction.GetAddress }}</td>
      </tr>
      <tr>
        <td class="label">Activity Name:</td>
        <td>{{ .Attraction.GetModalityName }}</td>
      </tr>
       <tr>
        <td class="label">Attraction Dates:</td>
        <td>
            &bull; From {{ .Booking.CheckIn | date_ddmmmyyyy }} | To {{ .Booking.CheckOut | date_ddmmmyyyy }}<br />
        </td>
      </tr>

      <tr>
        <td class="label">Booking Date:</td>
        <td>{{ .Booking.GetBookingDateLocal | date_ddmmmyyyy }}</td>
      </tr>

      <tr>
        <td class="label">Customer Name:</td>
        <td>{{ .Booking.CustomerName }}</td>
      </tr>

      <tr>
        <td class="label">Pax Details:</td>
        <td>{{ .Attraction.GetPaxInfo }}</td>
      </tr>

      {{ if ne .Attraction.GetBookingComments "" }}
      <tr>
        <td colspan="2" class="notes">
          <h4>Remarks:</h4>
        </td>
      </tr>
      <tr>
        <td colspan="2" class="notes">
          {{ .Attraction.GetBookingComments| html }}
        </td>
      </tr>
      {{ end }}

      {{ if ne .Attraction.GetNotes "" }}
      <tr>
        <td colspan="2" class="notes">
          <h4>Additional Attraction Information:</h4>
        </td>
      </tr>
      <tr>
        <td colspan="2" class="notes">
          {{ .Attraction.GetNotes| html }}
        </td>
      </tr>

      <tr>
        <td class="label">Supplier Information:</td>
        <td>{{ .Attraction.GetSupplierInfo }}</td>
      </tr>

      <tr>
        <td class="label">Provider Name:</td>
        <td>{{ .Attraction.GetProviderName }}</td>
      </tr>

      <tr>
        <td class="label">Payable By:</td>
        <td>{{ .Attraction.GetPayableByInfo }}</td>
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
