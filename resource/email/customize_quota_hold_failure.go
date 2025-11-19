package resource

const EmailCustomizeQuotaHoldFailure string = ` 
<p>Hi {{ .User.FirstName }},</p>
<p>Great news!</p>

<p>{{.CustomerName}} checked out the template that you created, {{.TemplateCode}}.</p>

<p>Better still, they checked the choice of hotels for {{.FirstCheckIn}}, selected the hotel they wanted, and are keen to proceed! {{.FirstName}}'s details are as follows:</p>

<div>{{.EmailAddress}}</div>
<div>{{.PhoneNumber}}</div>

<p>They provided all the required details to book, so we have updated the new itinerary they created, and attempt to hold it with the supplier. Unfortunately, we were unable to hold all items. Here is a summary:</p>
{{ range $i, $bookingStatus := .BookingStatusList }}
	<p>{{ $bookingStatus }}</p>
{{ end }}
<p>We will be in touch shortly to let you know alternative options. You will then be able to see the revised itinerary <a href="{{.ItineraryUrl}}">here</a>.<p>
<p>The itinerary is a duplicate of your original template so your original template hasn’t been effected.</p>
<p>You can see (and if you like, re-send to the customer) the final updated quote for this itinerary <a href="{{.CustomQuoteUrl}}">here</a>. You can see on this quote the final price that was quoted to the customer was ${{.QuotePrice}}. You can also see your original template <a href="{{.TemplateUrl}}">here.</a></p>

<p>All that remains is to take the money from the customer and to confirm the itinerary!</p>

<p>Good luck,</p>
<p>Team <a href="https://room-res.com">Room-Res.com</a></p>
`
