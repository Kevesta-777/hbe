package resource

const EmailCustomizeQuotaMultiple string = ` 
<p>Hi {{ .User.FirstName }},</p>
<p>Great news!</p>

<p>{{.FirstName}} {{.LastName}} checked out the template that you created, {{.TemplateCode}}. This was a template you created with a choice of hotels.</p>

<p>Better still, they checked the choice of hotels for {{.FirstCheckIn}}, and selected the hotel they wanted, and are keen to preceed! {{.FirstName}}'s details are as follows:</p>

<div>{{.EmailAddress}}</div>
<div>{{.PhoneNumber}}</div>

<p>They provided all the required details to book, so we have updated the new itinerary they created - you can see that <a href="{{.ItineraryUrl}}">here</a>. You can go ahead and book this itinerary - it is a duplicate of your original template so your original template won’t be effected.</p>

<p>You can see (and if you like, re-send to the customer) the final updated quote for this itinerary <a href="{{.CustomQuoteUrl}}">here</a>. You can see on this quote the final price that was quoted to the customer was ${{.QuotePrice}}. You can also see your original template <a href="{{.TemplateUrl}}">here.</a></p>

<p>All that remains is to take the money from the customer and to confirm the itinerary!</p>

<p>Good luck,</p>
<p>Team <a href="https://room-res.com">Room-Res.com</a></p>
`
