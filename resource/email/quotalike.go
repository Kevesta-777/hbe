package resource

const EmailQuotaLike string = ` 
<div>
{{ if .IsTemplate }}
	<p>The Template Itinerary called {{.ItineraryCode}} that you created a webpage quote for has just been liked by {{.CustomerName}},  email : {{.CustomerEmail}} .</p>
{{ else }}
	<p>You created a quote for itinerary {{.ItineraryCode}} that has just been liked by {{.CustomerName}},  email : {{.CustomerEmail}} .</p>
{{ end }}
<p>You can see the quote <a href="{{.QuoteLink}}">here</a>.</p>
<p>You can see the itinerary that you built the quote from <a href="{{.ItineraryLink}}">here</a>.</p>
</div>
`