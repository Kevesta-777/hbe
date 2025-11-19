package resource

import (
	"html/template"
)

const CouponMasterTemplate_part1 string = `<!doctype html>
<html class="no-js" lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>Booking confirmation</title>
    <style type="text/css">
    html, body { color:#333; font-size:14px; font-family:Helvetica, Arial, sans-serif; margin:0; }
    body { padding:10px; }
    main { margin:0 auto; width:800px; }
    .logo { margin:0 0 20px 20px; }
    .divider {
      float: left;
      height: 95px;
      border-left-width: 2px;
      border-left-style: solid;
      border-left-color: #808184;
      margin-top: 5px;
      margin-left: 5px;
    }
    .logo_meta_agency{float: left;}
    .border {
        border:solid 1px #085189;
    }
    .border-t {
        border:solid 1px #008a87;
    }
    .border-a {
        border:solid 1px #634b80;
    }
    .border-head {
        border-bottom:solid 1px #085189;
    }
    .border-head-t {
        border-bottom:solid 1px #008a87;
    }
    .border-head-a {
        border-bottom:solid 1px #634b80;
    }
    .booking-card-header {
        color: #ffffff;
        background: #085189;
        padding: 10px;
    }
    .booking-attraction-card-header {
        color: #ffffff;
        background: #634b80;
        padding: 10px;
    }
    .booking-flight-card-header {
        color: #ffffff;
        background: #447816;
        padding: 10px;
    }
    .booking-another-element-card-header {
        color: #ffffff;
        background: #3c7d97;
        padding: 10px;
    }
    .transferbooking-card-header {
        color: #ffffff;
        padding: 20px 0px 0 0px;
        background: #008a87;
        padding: 10px;
    }
    .hotel-image-div {
        max-width: 350px;
        overflow-wrap: break-word;
    }
    .hotel-detail-left-div {
        min-width: 350px;
    }
    .image-list {
        display: flex;
        -webkit-box-align: center;
        align-items: center;
        flex-wrap: nowrap;
        margin-right: -4px;
        margin-left: -4px;
        overflow-x: auto;
    }
    .image-item {
        width: 120px;
        height: 120px;
        margin-right: 10px;
    }
    h1 { font-size:2em; font-weight:100; margin:0 0 6px 20px; }
    h3.title { border-bottom:1px solid #00ACEE; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
    h3.title-ct { border-bottom:1px solid #FFC002; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
    h3.title-tcon { border-bottom:1px solid #892B58; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
    h3.title-ctm { border-bottom:1px solid #5D348B; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
    h3.title-gt { border-bottom:1px solid #D3813E; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
    h3.title-wts { border-bottom:1px solid #2D6625; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
    h3.title-mta { border-bottom:1px solid #C84D93; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	h3.title-amex { border-bottom:1px solid #2771CA; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
    h3.title-e5s { border-bottom:1px solid #23504A; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
    h3.title-westa { border-bottom:1px solid #C73734; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	h3.title-outside { border-bottom:1px solid #912527; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	h3.title-arc { border-bottom:1px solid #AF964C; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
    h3.title-etg { border-bottom:1px solid #164978; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
    h3.title-tman { border-bottom:1px solid #D75F27; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
    h3.title-sav { border-bottom:1px solid #402955; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	h3.title-mast{ border-bottom:1px solid #2C419A; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	h3.title-miles{ border-bottom:1px solid #000; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	h3.title-tq{ border-bottom:1px solid #91699D; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	h3.title-smt{ border-bottom:1px solid #00529B; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	h3.title-atac{ border-bottom:1px solid #0032A0; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	h3.title-xtrm{ border-bottom:1px solid #00838E; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	h3.title-khm{ border-bottom:1px solid #0071AE; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	h3.title-int{ border-bottom:1px solid #D60032; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	h3.title-alt{ border-bottom:1px solid #007392; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	h3.title-ind{ border-bottom:1px solid #DD1014; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	h3.title-raa { border-bottom:1px solid #ffe600; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	h3.title-ent { border-bottom:1px solid #00ACEE; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	h3.title-env1 { border-bottom:1px solid #051524; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	h3.title-env2 { border-bottom:1px solid #283660; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	h3.title-env3 { border-bottom:1px solid #b39559; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	h3.title-env4 { border-bottom:1px solid #051524; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
    .booking-summary { border:8px solid #00ACEE; padding:15px 25px; }
    .booking-summary-ct { border:8px solid #FFC002; padding:15px 25px; }
    .booking-summary-tcon { border:8px solid #892B58; padding:15px 25px; }
    .booking-summary-ctm { border:8px solid #5D348B; padding:15px 25px; }
    .booking-summary-gt { border:8px solid #D3813E; padding:15px 25px; }
    .booking-summary-wts { border:8px solid #2D6625; padding:15px 25px; }
    .booking-summary-mta { border:8px solid #C84D93; padding:15px 25px; }
	.booking-summary-amex { border:8px solid #2771CA; padding:15px 25px; }
    .booking-summary-e5s { border:8px solid #23504A; padding:15px 25px; }
    .booking-summary-westa { border:8px solid #C73734; padding:15px 25px; }
	.booking-summary-outside { border:8px solid #912527; padding:15px 25px; }
	.booking-summary-arc { border:8px solid #AF964C; padding:15px 25px; }
    .booking-summary-etg { border:8px solid #164978; padding:15px 25px; }
    .booking-summary-tman { border:8px solid #D75F27; padding:15px 25px; }
	.booking-summary-sav { border:8px solid #402955; padding:15px 25px; }
	.booking-summary-mast { border:8px solid #2C419A; padding:15px 25px; }
	.booking-summary-miles { border:8px solid #000; padding:15px 25px; }
	.booking-summary-tq { border:8px solid #91699D; padding:15px 25px; }
	.booking-summary-smt { border:8px solid #00529B; padding:15px 25px; }
	.booking-summary-atac { border:8px solid #0032A0; padding:15px 25px; }
	.booking-summary-xtrm { border:8px solid #00838E; padding:15px 25px; }
	.booking-summary-khm { border:8px solid #0071AE; padding:15px 25px; }
	.booking-summary-int { border:8px solid #D60032; padding:15px 25px; }
	.booking-summary-alt { border:8px solid #007392; padding:15px 25px; }
	.booking-summary-ind { border:8px solid #DD1014; padding:15px 25px; }
	.booking-summary-raa { border:8px solid #ffe600; padding:15px 25px; }
	.booking-summary-ent { border:8px solid #00ACEE; padding:15px 25px; }
	.booking-summary-env1 { border:8px solid #051524; padding:15px 25px; }
	.booking-summary-env2 { border:8px solid #283660; padding:15px 25px; }
	.booking-summary-env3 { border:8px solid #b39559; padding:15px 25px; }
	.booking-summary-env4 { border:8px solid #051524; padding:15px 25px; }
    table.details { margin:1em 0; }
    table.details td { padding:0 0 20px; vertical-align:top; }
    table.details td.label { color:#808080; padding-right:15px; }
    table.details tr.highlight > td { border-bottom:1px solid #00ACEE; border-top:1px solid #00ACEE; padding-top:15px; padding-bottom:15px; }
    table.details tr.highlight-ct > td { border-bottom:1px solid #FFC002; border-top:1px solid #FFC002; padding-top:15px; padding-bottom:15px; }
    table.details tr.highlight-tcon > td { border-bottom:1px solid #892B58; border-top:1px solid #892B58; padding-top:15px; padding-bottom:15px; }
    table.details tr.highlight-ctm > td { border-bottom:1px solid #5D348B; border-top:1px solid #5D348B; padding-top:15px; padding-bottom:15px; }
    table.details tr.highlight-gt > td { border-bottom:1px solid #D3813E; border-top:1px solid #D3813E; padding-top:15px; padding-bottom:15px; }
    table.details tr.highlight-wts > td { border-bottom:1px solid #2D6625; border-top:1px solid #2D6625; padding-top:15px; padding-bottom:15px; }
    table.details tr.highlight-mta > td { border-bottom:1px solid #C84D93; border-top:1px solid #C84D93; padding-top:15px; padding-bottom:15px; }
	table.details tr.highlight-amex > td { border-bottom:1px solid #2771CA; border-top:1px solid #2771CA; padding-top:15px; padding-bottom:15px; }
    table.details tr.highlight-e5s > td { border-bottom:1px solid #23504A; border-top:1px solid #23504A; padding-top:15px; padding-bottom:15px; }
    table.details tr.highlight-westa > td { border-bottom:1px solid #C73734; border-top:1px solid #C73734; padding-top:15px; padding-bottom:15px; }
	table.details tr.highlight-outside > td { border-bottom:1px solid #912527; border-top:1px solid #912527; padding-top:15px; padding-bottom:15px; }
	table.details tr.highlight-arc > td { border-bottom:1px solid #AF964C; border-top:1px solid #AF964C; padding-top:15px; padding-bottom:15px; }
    table.details tr.highlight-etg > td { border-bottom:1px solid #164978; border-top:1px solid #164978; padding-top:15px; padding-bottom:15px; }
    table.details tr.highlight-tman > td { border-bottom:1px solid #D75F27; border-top:1px solid #D75F27; padding-top:15px; padding-bottom:15px; }
	table.details tr.highlight-sav > td { border-bottom:1px solid #402955; border-top:1px solid #402955; padding-top:15px; padding-bottom:15px; }
	table.details tr.highlight-mast > td { border-bottom:1px solid #2C419A; border-top:1px solid #2C419A; padding-top:15px; padding-bottom:15px; }
	table.details tr.highlight-miles > td { border-bottom:1px solid #000; border-top:1px solid #000; padding-top:15px; padding-bottom:15px; }
	table.details tr.highlight-tq > td { border-bottom:1px solid #91699D; border-top:1px solid #91699D; padding-top:15px; padding-bottom:15px; }
	table.details tr.highlight-smt > td { border-bottom:1px solid #00529B; border-top:1px solid #00529B; padding-top:15px; padding-bottom:15px; }
	table.details tr.highlight-atac > td { border-bottom:1px solid #0032A0; border-top:1px solid #0032A0; padding-top:15px; padding-bottom:15px; }
	table.details tr.highlight-xtrm > td { border-bottom:1px solid #00838E; border-top:1px solid #00838E; padding-top:15px; padding-bottom:15px; }
	table.details tr.highlight-khm > td { border-bottom:1px solid #0071AE; border-top:1px solid #0071AE; padding-top:15px; padding-bottom:15px; }
	table.details tr.highlight-int > td { border-bottom:1px solid #D60032; border-top:1px solid #D60032; padding-top:15px; padding-bottom:15px; }
	table.details tr.highlight-alt > td { border-bottom:1px solid #007392; border-top:1px solid #007392; padding-top:15px; padding-bottom:15px; }
	table.details tr.highlight-ind > td { border-bottom:1px solid #DD1014; border-top:1px solid #DD1014; padding-top:15px; padding-bottom:15px; }
	table.details tr.highlight-raa > td { border-bottom:1px solid #ffe600; border-top:1px solid #ffe600; padding-top:15px; padding-bottom:15px; }
	table.details tr.highlight-ent > td { border-bottom:1px solid #00ACEE; border-top:1px solid #00ACEE; padding-top:15px; padding-bottom:15px; }
	table.details tr.highlight-env1 > td { border-bottom:1px solid #051524; border-top:1px solid #051524; padding-top:15px; padding-bottom:15px; }
	table.details tr.highlight-env2 > td { border-bottom:1px solid #283660; border-top:1px solid #283660; padding-top:15px; padding-bottom:15px; }
	table.details tr.highlight-env3 > td { border-bottom:1px solid #b39559; border-top:1px solid #b39559; padding-top:15px; padding-bottom:15px; }
	table.details tr.highlight-env4 > td { border-bottom:1px solid #051524; border-top:1px solid #051524; padding-top:15px; padding-bottom:15px; }
    table.details tr.highlight td td { padding-bottom:0 }
    table.details tr.highlight-ct td td { padding-bottom:0 }
    table.details tr.highlight-tcon td td { padding-bottom:0 }
    table.details tr.highlight-ctm td td { padding-bottom:0 }
    table.details tr.highlight-gt td td { padding-bottom:0 }
    table.details tr.highlight-wts td td { padding-bottom:0 }
    table.details tr.highlight-mta td td { padding-bottom:0 }
	table.details tr.highlight-amex td td { padding-bottom:0 }
    table.details tr.highlight-e5s td td { padding-bottom:0 }
    table.details tr.highlight-westa td td { padding-bottom:0 }
	table.details tr.highlight-outside td td { padding-bottom:0 }
	table.details tr.highlight-arc td td { padding-bottom:0 }
    table.details tr.highlight-etg td td { padding-bottom:0 }
    table.details tr.highlight-tman td td { padding-bottom:0 }
	table.details tr.highlight-sav td td { padding-bottom:0 }
	table.details tr.highlight-mast td td { padding-bottom:0 }
	table.details tr.highlight-miles td td { padding-bottom:0 }
	table.details tr.highlight-tq td td { padding-bottom:0 }
	table.details tr.highlight-smt td td { padding-bottom:0 }
	table.details tr.highlight-atac td td { padding-bottom:0 }
	table.details tr.highlight-xtrm td td { padding-bottom:0 }
	table.details tr.highlight-khm td td { padding-bottom:0 }
	table.details tr.highlight-int td td { padding-bottom:0 }
	table.details tr.highlight-alt td td { padding-bottom:0 }
	table.details tr.highlight-ind td td { padding-bottom:0 }
	table.details tr.highlight-raa td td { padding-bottom:0 }
	table.details tr.highlight-ent td td { padding-bottom:0 }
	table.details tr.highlight-env1 td td { padding-bottom:0 }
	table.details tr.highlight-env2 td td { padding-bottom:0 }
	table.details tr.highlight-env3 td td { padding-bottom:0 }
	table.details tr.highlight-env4 td td { padding-bottom:0 }
    table.details td.notes { font-size:11px; line-height:12px; }
    table.details td.notes p, table.details td.notes h4, table.details td.notes h5, table.details td.notes li { font-size:11px; line-height:12px; margin:0 0 6px; padding:0; }
    table.details td.notes h4 { font-size:13px; line-height:13px; }
    .new-page { page-break-before: always; }
    .single-page { page-break-before: avoid; }
	tr.spaceUnder>td {
	  padding-bottom: 10px;
	}
`

const CouponMasterTemplate_part2 string = `
    table, tr, td, th, tbody, thead, tfoot {
        page-break-inside: avoid !important;
    }
`

const CouponMasterTemplate_part3 string = `
    </style>
  </head>
  <body>
    {{ template "CONTENT" . }}
  </body>
</html>
`

var CouponMasterTemplate = CouponMasterTemplate_part1 + CouponMasterTemplate_part3
var QuotaMasterTemplate = CouponMasterTemplate_part1 + CouponMasterTemplate_part2 + CouponMasterTemplate_part3

var test = `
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
						{{ if ne .Agency.Bio "" }}
						<div>{{ .Agency.Bio }}</div>
						{{ end }}
					{{ end }}
			</td>
		</tr>
		{{ end }}

		{{ if ne .ProviderInfo "" }}
		<tr>
			<td colspan="2">
				<br />
				{{ .ProviderInfo }}
			</td>
		</tr>
		{{ end }}

	</table></td>
</tr>
{{ end }}
`

func CreateMasterCouponTemplate() *template.Template {

	t := template.New("MASTER")
	AddCommonFuncs(t)

	return template.Must(t.Parse(CouponMasterTemplate))
}

func CreateMasterQuotaTemplate() *template.Template {

	t := template.New("MASTER")
	AddCommonFuncs(t)

	return template.Must(t.Parse(QuotaMasterTemplate))
}
