package resource

import "html/template"

const DeferReport string = ` 
<h2>Defer Bookings</h2>
<p>The number of result : {{ .TotalCount }} </p>
<br />
<table border="1" cellpadding="10" cellspacing="0" style="border:1px solid #ccc">
	<thead>
		<tr bgcolor="#f2f2f2" style="background-color:#f2f2f2;border-bottom:1px solid #ccc;">
			<th scope="col" align="left" style="text-align:left">Booking ID</th>
			<th scope="col" align="left" style="text-align:left">Provider</th>
			<th scope="col" align="left" style="text-align:left">Supplier Ref</th>
			<th scope="col" align="left" style="text-align:left">Agency Name</th>
			<th scope="col" align="left" style="text-align:left">Agent Name</th>
			<th scope="col" align="left" style="text-align:left">User Name</th>
			<th scope="col" align="left" style="text-align:left">Total</th>
			<th scope="col" align="left" style="text-align:left">Currency</th>
			<th scope="col" align="left" style="text-align:left">Cancellation Deadline</th>
			<th scope="col" align="left" style="text-align:left">Defer Days</th>
			<th scope="col" align="left" style="text-align:left">Defer Payment Date</th>
		</tr>
	</thead>
	<tbody>
	{{range .Reports }}
		<tr>
			<td>{{ .BookingId }}</td>
			<td>{{ .ProviderName }}</td>
			<td>{{ .BookingRef }}</td> 
			<td>{{ .AgencyName }}</td>
			<td>{{ .AgentName }}</td>
			<td>{{ .UserName }}</td>
			<td>{{ .Total }}</td>
			<td>{{ .Currency }}</td>
			<td>{{ .CancellationDeadline }}</td>
			<td>{{ .DeferDays }}</td>
			<td>{{ .DeferPaymentDay }}</td>
		</tr>
	{{end}}
	</tbody>
</table>
{{ template "SIGNATURE" . }}
`

func CreateDeferReportTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(DeferReport),
		).New("SIGNATURE").Parse("<p>Kind Regards,<br />The Room-Res.com team</p>"),
	)

	return master
}
