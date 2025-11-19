package resource

import (
	"html/template"
)

func CreateItineraryForCustomerFromQuoteTemplate() *template.Template {

	master := CreateMasterQuotaTemplate()

	master.New("CONTENT").Parse(ItineraryForCustomerFromQuoteBody)

	return master
}

const ItineraryForCustomerFromQuoteBody string = `<main>
<p class="single-page">
	{{ if .AffiliateProfile.AffiliateProfileDetails.IsAffiliate }}

		{{ if .AffiliateProfile.AffiliateProfileDetails.MetaProfile }}

			{{ if eq .AffiliateProfile.Id 14 }}
				<div class="logo"><img src="{{ .AgencyLogo }}" alt="{{ .AgencyName }}" /></div>
			{{ else }}

				<div class="logo">
				  <div class="logo_meta_agency"><img src="{{ .AffiliateProfile.AffiliateProfileDetails.LogoVoucher }}" alt="{{ .AgencyName }}" height='90px' /></div>
				  <div class="divider">&nbsp;</div>
                  <div><img src="{{ .AgencyLogo }}" alt="{{ .AgencyName }}" /></div>
				</div>

			{{ end }}

		{{ else }}

			{{ if and (eq .AffiliateProfile.Id 12) .AffiliateProfile.AffiliateProfileDetails.UseAvatar .User.UserSettings.HasAvatar }}
	
				<div class="logo"><img src="{{ .User.UserSettings.Avatar.ImgUrl }}" alt="{{ .User.FullName }}" /></div>
			{{ else }}
				<div class="logo"><img src="{{ .AffiliateProfile.AffiliateProfileDetails.LogoVoucher }}" alt="{{ .AgencyName }}" height='200px' /></div>
			{{ end }}

		{{ end }}


	{{ else }}
		<div class="logo"><img src="{{ .AgencyLogo }}" alt="{{ .AgencyName }}" /></div>
	{{ end }}
	<h1>
		{{ .AgencyName }}{{ " - " }}
		Itinerary 
	</h1>
	{{ $showEachPrice := .CustomerQuote.ShowEachPrice }}
	{{ $showDetail := .CustomerQuote.ShowDetail }}
	{{ $showCancelPolicy := .CustomerQuote.ShowCancelPolicy }}
	{{ $showTotalPrice := .CustomerQuote.ShowTotalPrice }}
	{{ $profileCurrencySign := .CustomerQuote.ProfileCurrencySign }}
	<div class="{{ .AffiliateProfile.AffiliateProfileDetails.Styles.Voucher.BookingSummary }}">
    	<h3 class="{{ .AffiliateProfile.AffiliateProfileDetails.Styles.Voucher.Title }}">
			This is a quote for {{ .CustomerQuote.CustomerName }}, provided by {{ .User.FirstName }} {{ .User.LastName }}.
			{{ if $showTotalPrice }} 
			The total price for all items on the quote is {{ $profileCurrencySign }}{{ .CustomerQuote.Total }}
			{{ end }}
		</h3>
		
		{{ range $i, $templateBooking := .TemplateBookings }}

			{{ if eq $templateBooking.ProductTypeId 1 }}

					{{ $booking := $templateBooking.Booking }}
					<table border="0" cellpadding="10" cellspacing="0" width="100%" class="border" style="margin-top:10px;">
					<tr><td></td><tr>
					<thead>
					<tr class="booking-card-header" bordercolor="#085189">
						<td colspan="6" class="border-head">{{ $booking.HotelName }}, {{ $booking.City }}</td>
						<td colspan="4" class="border-head" style="width:100px;text-align: right;">{{ $booking.CheckInDisplay }} - {{ $booking.CheckOutDisplay }}</td>
					</tr>
					</thead>
					<tr>
						<td colspan="4" valign="top">
						<div class="hotel-image-div">
							<img src="{{ $booking.HotelImageUrl }}" width="280" height="200"> </img>
							<div style="margin-top:10px;">{{ $booking.Address1 }}{{" "}}{{ $booking.Address2 }}, {{ $booking.City }}, {{ $booking.Country }}</div>
						</div>
						</td>
			
						<td colspan="3" valign="top" style="width:250px;">
						<table>
							<tr>
								<td colspan="2">
									<h3>Room Details</h3>
								</td>
							</tr>
							{{ $roomsLen := len $booking.Rooms }}
							{{ range $i, $room := $booking.Rooms }}
								{{ if gt $roomsLen 0 }}
								<tr class="spaceUnder">
									<td colspan="2">
										<h6 style="font-size:14px;font-weight:bold;margin-bottom:5px;margin-top:{{ conditional (gt $i 0) "15px" "0" }}">Room {{ add_int $i 1 }}: {{ $booking.RoomType }}</h6>
									</td>
								</tr>
								<tr class="spaceUnder">
									<td>Adults:</td>
									<td>{{ $room.Adults }}</td>
								</tr>
								<tr class="spaceUnder">
									<td>Children:</td>
									<td>{{ $room.Children }}</td>
								</tr>
								<tr class="spaceUnder">
									<td valign="top">BoardType:</td>
									<td>{{ $room.BoardType }}</td>
								</tr>
								{{ end }}
								{{ range $j, $guest := $room.Guests }}
								<tr class="spaceUnder">
									<td><h8 style="font-size:14px;font-weight:bold;margin-bottom:5px;margin-top:5px">Guest {{ add_int $j 1 }}</h8></td>
								</tr>
								<tr class="spaceUnder">
									<td valign="top">Name:</td>
									<td>{{ $guest.Title }} {{ $guest.FirstName }} {{ $guest.LastName }}</td>
								</tr>
								{{ end }}
							{{ end }}
						</table>
						</td>
			
						{{ if $showEachPrice }}
						<td colspan="3" valign="top">
						<table>
							<tr>
								<td colspan="2">
									<h3>Price</h3>
								</td>
							</tr>
							<tr>
								<td>
									{{ $profileCurrencySign }}{{ $booking.Total }} {{ $booking.ProfileCurrency }}
								</td>
							</tr>
						</table>
						</td>
						{{ end }}
					</tr>
			
					{{ if or $showDetail $showCancelPolicy }}
					<tr>
						<td colspan="6" valign="top">
						<table>
							<tr>
								<td colspan="2">
									{{ if ne $booking.HotelDescription "" }}
										{{ $booking.HotelDescription | html }}
									{{ end }}
								</td>
							</tr>
						</table>
						</td>
						<td colspan="4" valign="top">
							<div class="hotel-detail-left-div">
							{{ if and ($showCancelPolicy) ($booking.NonRefundable) }}
								<h4>Cancellation Policies:</h4>
								This rate is non-refundable rate.
							{{ end }}
							</div>
						</td>
					</tr>
					{{ end }}
			
				</table>

			{{ end }}


			{{ if eq $templateBooking.ProductTypeId 2 }}

				{{ $booking := $templateBooking.Transfer }}


				<table border="0" cellpadding="10" cellspacing="0" width="100%" class="border-t" style="margin-top:10px;">
					<tr><td></td><tr>
					<thead>
					<tr class="transferbooking-card-header">
						<td colspan="8" class="border-head-t">Transfer from {{ $booking.FromName }} to {{ $booking.ToName }}</td>		
						<td style="width:100px;">{{ $booking.PickupOneway | date_ddmmmyyyy }}</td>
					</tr>
					</thead>
					<tr>
						<td colspan="4">
							<img src="{{ $booking.ProductImage }}" width="280" height="140"> </img>
							<div style="margin-top:10px;">{{ $booking.ProductType }}</div>
							<div style="margin-top:10px;">{{ $booking.MaxPax }} Passengers</div>
							<div style="margin-top:10px;">{{ $booking.Luggage }} X Suitcases</div>
							<div style="margin-top:10px;">{{ $booking.TransferTime }} Mins</div>
						</td>
						<td colspan="3" valign="top" style="width:250px;">
						<table>
							<tr>
								<td colspan="2">
									<h3>Transfer Details</h3>
								</td>
							</tr>
							<tr class="spaceUnder">
								<td>From: </td>
								<td>{{ $booking.FromName }}</td>
							</tr>

							<tr class="spaceUnder">
								<td style="padding-left:0">Pickup Time:</td>
								<td>{{ $booking.PickupTime }}</td>
							</tr>			

							<tr class="spaceUnder">
								<td>To: </td>
								<td>{{ $booking.ToName }}</td>
							</tr>
							<tr class="spaceUnder">
								<td>Passenger Name: </td>
								<td>{{ $booking.Firstname }} {{ $booking.Lastname }}</td>
							</tr>
							<tr class="spaceUnder">
								<td>Email: </td>
								<td>{{ $booking.Email }}</td>
							</tr>

							{{ if $booking.FlightNumber }}
							<tr class="spaceUnder">
								<td style="padding-left:0">Flight Number:</td>
								<td>{{ $booking.FlightNumber }}</td>
							</tr>
							{{ end }}
		
							{{ if $booking.FlightTime }}
							<tr class="spaceUnder">
								<td style="padding-left:0">Flight Time:</td>
								<td>{{ $booking.FlightTime }}</td>
							</tr>
							{{ end }}

							{{ if $booking.CruiseLabel }}
							<tr class="spaceUnder">
								<td style="padding-left:0">{{ $booking.CruiseLabel }}</td>
								<td>{{ $booking.CruiseTime }}</td>
							</tr>
							{{ end }}
						</table>
						</td>
						{{ if $showEachPrice }}
						<td colspan="3" valign="top">
						<table>
							<tr>
								<td>
									<h3>Price</h3>
								</td>
							</tr>
							<tr>
								<td>
									{{ $profileCurrencySign }}{{ $booking.Total }} {{ $booking.Currency }}
								</td>
							</tr>
						</table>
						</td>
						{{ end }}
					</tr>

					{{ if or $showDetail $showCancelPolicy }}
					<tr>
						<td colspan="6" valign="top">&nbsp;</td>
						<td colspan="4" valign="top">
							<div class="hotel-detail-left-div">
							{{ if and ($showCancelPolicy) ($booking.NonRefundable) }}
								<h4>Cancellation Policies:</h4>
								This rate is non-refundable rate.
							{{ end }}
							</div>
						</td>
					</tr>
					{{ end }}
				</table>
			{{ end }}

			{{ if eq $templateBooking.ProductTypeId 3 }}
					{{ $booking := $templateBooking.Attraction }}
					<table border="0" cellpadding="10" cellspacing="0" width="100%" class="border-a" style="margin-top:10px;">
					<tr><td></td><tr>
					<thead>
					<tr class="booking-attraction-card-header" bordercolor="#634b80">
						<td colspan="8" class="border-head-a">{{ $booking.Name }} - {{ $booking.ModalityName }}</td>
						<td class="border-head-a" style="width:100px;">{{ $booking.CheckInDisplay }}</td>
					</tr>
					</thead>
					<tr>
						<td colspan="4" valign="top">
						<div class="hotel-image-div">
							<img src="{{ $booking.Image }}" width="280" height="200"> </img>
							<div style="margin-top:10px;">{{ $booking.Address }}</div>
						</div>
						</td>
			
						<td colspan="3" valign="top" style="width:250px;">
						<table>
							<tr>
								<td colspan="2">
									<h3>Attraction Details</h3>
								</td>
							</tr>
							<tr class="spaceUnder">
								<td>From:</td>
								<td>{{ $booking.CheckInDisplay }}</td>
							</tr>
							<tr class="spaceUnder">
								<td>To:</td>
								<td>{{ $booking.CheckOutDisplay }}</td>
							</tr>
							<tr class="spaceUnder">
								<td>Duration:</td>
								<td>{{ $booking.DurationValue }} {{ $booking.DurationMetric }}</td>
							</tr>

							<tr>
								<td>
									<h6 style="font-size:14px;font-weight:bold;margin-bottom:5px;margin-top:5px">Passengers</h6>
								</td>
							</tr>

							{{ range $j, $pax := $booking.Paxes }}
							<tr class="spaceUnder">
								<td>{{ add_int $j 1 }}.</td>	
								<td>{{ $pax.Firstname }} {{ $pax.Lastname }}</td>
							</tr>
							{{ end }}

						</table>
						</td>
			
						{{ if $showEachPrice }}
						<td colspan="3" valign="top">
						<table>
							<tr>
								<td colspan="2">
									<h3>Price</h3>
								</td>
							</tr>
							<tr>
								<td>
									{{ $profileCurrencySign }}{{ $booking.Total }} {{ $booking.ProfileCurrency }}
								</td>
							</tr>
						</table>
						</td>
						{{ end }}
					</tr>
			
					{{ if or $showDetail $showCancelPolicy }}
					<tr>
						<td colspan="6" valign="top">&nbsp;</td>
						<td colspan="4" valign="top">
							<div class="hotel-detail-left-div">
							{{ if and ($showCancelPolicy) ($booking.NonRefundable) }}
								<h4>Cancellation Policies:</h4>
								This rate is non-refundable rate.
							{{ end }}
							</div>
						</td>
					</tr>
					{{ end }}

				</table>

			{{ end }}

			{{ if eq $templateBooking.ProductTypeId 4 }}
					{{ $booking := $templateBooking.Booking }}
					{{ $carrental := $templateBooking.CarRental }}

					<table border="0" cellpadding="10" cellspacing="0" width="100%" class="border-a" style="margin-top:10px;">
					<tr><td></td><tr>
					<thead>
					<tr class="booking-carrental-card-header" bordercolor="#634b80">
						<td colspan="8" class="border-head-a">{{ $carrental.VehicleName }} {{ $carrental.VehicleCode }}</td>
						<td class="border-head-a" style="width:100px;">{{ $carrental.CheckInDisplay }}</td>
					</tr>
					</thead>
					<tr>
						<td colspan="4" valign="top">
						{{ $carrental.Image }}
							<div class="hotel-image-div">
								<img src="{{ $carrental.Image }}" width="280" height="200"> </img>
							</div>
							<div style="marginTop:15px;display:flex">
								<div style="flex:1">
									<div style="margin-bottom:10px">{{ $carrental.Doors }} Doors</div>
									<div style="margin-bottom:10px">{{ $carrental.Passengers }} Passengers</div>
									<div style="margin-bottom:10px">{{ $carrental.Bags }} x Suitcases</div>
								</div>
								<div style="flex:1">
									<div style="margin-bottom:10px">{{ $carrental.Automatic }} Doors</div>
									<div style="margin-bottom:10px">{{ $carrental.AirCondition }}</div>
								</div>
							</div>
						</td>
			
						<td colspan="3" valign="top" style="width:250px;">
						<table>
							<tr>
								<td colspan="2">
									<h3>Car Rental Details</h3>
								</td>
							</tr>
							<tr class="spaceUnder">
								<td>From:</td>
								<td>{{ $carrental.FromLocation }}</td>
							</tr>
							<tr class="spaceUnder">
								<td>Pickup Time:</td>
								<td>{{ $carrental.PickupTime }}</td>
							</tr>
							<tr class="spaceUnder">
								<td>To:</td>
								<td>{{ $carrental.ToLocation }}</td>
							</tr>
							<tr class="spaceUnder">
								<td>Dropoff Time:</td>
								<td>{{ $carrental.DropoffTime }}</td>
							</tr>
						</table>
						</td>
			
						{{ if $showEachPrice }}
						<td colspan="3" valign="top">
						<table>
							<tr>
								<td colspan="2">
									<h3>Price</h3>
								</td>
							</tr>
							<tr>
								<td>
									{{ $profileCurrencySign }}{{ $booking.BookingData.Total }} {{ $booking.BookingData.ProfileCurrency }}
								</td>
							</tr>
						</table>
						</td>
						{{ end }}
					</tr>

				</table>

			{{ end }}

			{{ if eq $templateBooking.ProductTypeId 98 }}
					{{ $booking := $templateBooking.Flight }}
					<table border="0" cellpadding="10" cellspacing="0" width="100%" class="border-a" style="margin-top:10px;">
					<tr><td></td><tr>
					<thead>
					<tr class="booking-flight-card-header" bordercolor="#447816">
						<td colspan="8" class="border-head-a">Flight on {{ $booking.CheckInDisplay }} at {{ $booking.TimeOfDeparture }}</td>
					</tr>
					</thead>
					<tr>
						<td colspan="4" valign="top">
						<div class="hotel-image-div">
							<img src="https://content-room-res.s3-ap-southeast-2.amazonaws.com/flight.png" width="280" height="200"> </img>
						</div>
						</td>
			
						<td colspan="3" valign="top" style="width:250px;">
						<table>
							<tr>
								<td colspan="2">
									<h3>Flight Details</h3>
								</td>
							</tr>
							<tr class="spaceUnder">
								<td>From:</td>
								<td>{{ $booking.From }}</td>
							</tr>
							<tr class="spaceUnder">
								<td>To:</td>
								<td>{{ $booking.To }}</td>
							</tr>
							<tr class="spaceUnder">
								<td>Flight Number:</td>
								<td>{{ $booking.FlightNumber }}</td>
							</tr>
							<tr class="spaceUnder">
								<td>Class of Seat:</td>
								<td>{{ $booking.ClassOfSeat }}</td>
							</tr>
							<tr class="spaceUnder">
								<td>Arrival Time:</td>
								<td>{{ $booking.DateOfArrival }} at {{ $booking.TimeOfArrival }}</td>
							</tr>
						</table>
						</td>
					</tr>
				</table>

			{{ end }}

			{{ if eq $templateBooking.ProductTypeId 99 }}
					{{ $booking := $templateBooking.AnotherElement }}
					<table border="0" cellpadding="10" cellspacing="0" width="100%" class="border-a" style="margin-top:10px;">
					<tr><td></td><tr>
					<thead>
					<tr class="booking-another-element-card-header" bordercolor="#634b80">
						<td colspan="8" class="border-head-a">{{ $booking.Title }}</td>
						<td class="border-head-a" style="width:100px;">{{ $booking.CheckInDisplay }}</td>
					</tr>
					</thead>
					<tr>
						<td colspan="4" valign="top">
						<div class="hotel-image-div">
							<img src="{{ $booking.Picture }}" width="280" height="200"> </img>
						</div>
						</td>
			
						<td colspan="3" valign="top" style="width:250px;">
						<table>
							<tr>
								<td colspan="2">
									{{ $booking.Description | html }}
								</td>
							</tr>

						</table>
						</td>
					</tr>
				</table>
			{{ end }}
		{{ end }}


	{{ if .CustomerQuote.ShowAgentNotes }}
	<br />
	<h3>{{ .CustomerQuote.AgentNotes }}<h3>
	<br />
	{{ end }}

	<h3>Thanks,</h3>
	<h3>{{ .User.FirstName }} {{ .User.LastName }}</h3>
	</div>
	</p>
</main>
`
