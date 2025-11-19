package resource

const EmailBookingChanged string = ` 
<p>Hi Support,</p>
<p>Regarding booking ID {{.BookingId}}, the agent has just updated the customer details for this booking.</p>
<p>As the booking is in {{.StatusText}} status and so already confirmed with the supplier, you will need to update the details with the supplier.</p>
<p>The details that have changed are as follows:</p>
{{ range $i, $changedContent := .ChangedContents }}
	<p>{{ $changedContent }}</p>
{{ end }}
<p>Thanks,</p>
<p>Room-Res Website!</p>
`
