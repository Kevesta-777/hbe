package resource

const EmailAgentMultiTourDepositConfirmation string = `
<h2>Booking Deposit Confirmation</h2> 

<p>Hi {{ .User.FirstName }},</p>

<p>You have Paid a Deposit of {{.Booking.DepositTotal | currency}} to confirm this booking. You now need to make payment of the remaining 90% by {{.CancelDeadLine}}. You can click <a href="{{.ItineraryLink}}">here</a>.</p>

<br />
<p>Should there be any issues with the booking, please contact us.</p>
{{ template "SIGNATURE" . }}
`
