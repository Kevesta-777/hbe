package resource

import "html/template"

const EmailAgodaMismatchReport string = ` 
<h2>Agoda Mismatch Bookings</h2>
<p>From : {{ .FromDate }} </p>
<p>To : {{ .ToDate }} </p>
<p>The number of result : {{ .TotalCount }} </p>
<br />
<table border="1" cellpadding="10" cellspacing="0" style="border:1px solid #ccc">
	<thead>
		<tr bgcolor="#f2f2f2" style="background-color:#f2f2f2;border-bottom:1px solid #ccc;">
			<th scope="col" align="left" style="text-align:left">BOOKING ID</th>
			<th scope="col" align="left" style="text-align:left">AGODA BOOKING REF</th>
			<th scope="col" align="left" style="text-align:left">ROOM-RES STATUS</th>
			<th scope="col" align="left" style="text-align:left">AGODA STATUS</th>
			<th scope="col" align="left" style="text-align:left">ROOM-RES PRICE</th>
			<th scope="col" align="left" style="text-align:left">AGODA PRICE</th>
			<th scope="col" align="left" style="text-align:left">BOOKING DATE</th>
			<th scope="col" align="left" style="text-align:left">AGODA BOOKING LINK</th>
		</tr>
	</thead>
	<tbody>
	{{range .Reports }}
		<tr>
			<td>{{ .BookingId }}</td>
			<td>{{ .BookingRef }}</td> 
			<td>{{ .Status }}</td>
			<td>{{ .SupplierStatus }}</td>
			<td>{{ .Price }}</td>
			<td>{{ .AgodaPrice }}</td>
			<td>{{ .BookingDate }}</td>
			<td>{{ .AgodaUrl }}</td>
		</tr>
	{{end}}
	</tbody>
</table>
{{ template "SIGNATURE" . }}
`

func CreateEmailAgodaMismatchReportTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailAgodaMismatchReport),
		).New("SIGNATURE").Parse("<p>Kind Regards,<br />The Room-Res.com team</p>"),
	)

	return master
}


const EmailGenericMismatchReport string = ` 
<h2>{{ .ProviderReportName }} Mismatch Bookings</h2>
<p>From : {{ .FromDate }} </p>
<p>To : {{ .ToDate }} </p>
<p>The number of result : {{ .TotalCount }} </p>
<br />
<table border="1" cellpadding="10" cellspacing="0" style="border:1px solid #ccc">
	<thead>
		<tr bgcolor="#f2f2f2" style="background-color:#f2f2f2;border-bottom:1px solid #ccc;">
			<th scope="col" align="left" style="text-align:left">BOOKING ID</th>
			<th scope="col" align="left" style="text-align:left">{{ .ProviderReportNameCap }} BOOKING REF</th>
			<th scope="col" align="left" style="text-align:left">ROOM-RES STATUS</th>
			<th scope="col" align="left" style="text-align:left">{{ .ProviderReportNameCap }} STATUS</th>
			<th scope="col" align="left" style="text-align:left">ROOM-RES PRICE</th>
			<th scope="col" align="left" style="text-align:left">{{ .ProviderReportNameCap }} PRICE</th>
			<th scope="col" align="left" style="text-align:left">BOOKING DATE</th>
			<th scope="col" align="left" style="text-align:left">{{ .ProviderReportNameCap }} BOOKING LINK</th>
		</tr>
	</thead>
	<tbody>
	{{range .Reports }}
		<tr>
			<td>{{ .BookingId }}</td>
			<td>{{ .BookingRef }}</td> 
			<td>{{ .Status }}</td>
			<td>{{ .SupplierStatus }}</td>
			<td>{{ .Price }}</td>
			<td>{{ .AgodaPrice }}</td>
			<td>{{ .BookingDate }}</td>
			<td>{{ .AgodaUrl }}</td>
		</tr>
	{{end}}
	</tbody>
</table>
{{ template "SIGNATURE" . }}
`

func CreateEmailGenericMismatchReportTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(EmailGenericMismatchReport),
		).New("SIGNATURE").Parse("<p>Kind Regards,<br />The Room-Res.com team</p>"),
	)

	return master
}