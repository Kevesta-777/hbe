package resource

const EmailAdminItineraryFailure string = `
<div>
	<table border="0" cellpadding="10" cellspacing="0" width="100%">

{{range $index, $element := .ContentItems}}
      <tr>
		<td>{{ $element | html }}</td>
      </tr>
{{end}}

	</table>
</div>
`
