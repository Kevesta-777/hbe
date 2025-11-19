package resource

const EmailCustomizeQuotaHoldSuccess string = ` 
<p>Hi {{ .User.FirstName }},</p>
<p>Great news!</p>

<p>{{.CustomerName}} checked out the template that you created, {{.TemplateCode}}.</p>

<p>Better still, they checked the choice of hotels for {{.FirstCheckIn}}, selected the hotel they wanted, and are keen to proceed! {{.FirstName}}'s details are as follows:</p>

<div>{{.EmailAddress}}</div>
<div>{{.PhoneNumber}}</div>

<p>They provided all the required details to book, so we have updated the new itinerary they created, and held it with the supplier to hold the price for your customer.</p>
<p>You can see that held itinerary <a href="{{.ItineraryUrl}}">here</a>. Once you have confirmed with your customer that they want to go ahead, you can simply make payment on Room-Res and you will then receive the confirmation and vouchers. (The itinerary is a duplicate of your original template so your original template hasn’t been effected.)<p>
<p>You can see (and if you like, re-send to the customer) the final updated quote for this itinerary <a href="{{.CustomQuoteUrl}}">here</a>. You can see on this quote the final price that was quoted to the customer was ${{.QuotePrice}}. You can also see your original template <a href="{{.TemplateUrl}}">here.</a></p>

<p>All that remains is to take the money from the customer and to confirm the itinerary!</p>

<p>Good luck,</p>
<p>Team <a href="https://room-res.com">Room-Res.com</a></p>
`
