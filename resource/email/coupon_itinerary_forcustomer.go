package resource

import (
	"html/template"
)

func CreateItineraryForCustomerCouponTemplate() *template.Template {

	master := CreateMasterQuotaTemplate()

	master.New("CONTENT").Parse(ItineraryForCustomerCouponBody)

	return master
}

const ItineraryForCustomerCouponBody string = `<main>
{{ if gt .NumberOfBooking 1 }}
<p class="new-page">
{{ else }}
<p class="single-page">
{{ end }}
	{{ if and .Agency .Agency.SettingsCheckGenericBrand}}
	{{ else if .AffiliateProfile.AffiliateProfileDetails.IsAffiliate }}

		{{ if .AffiliateProfile.AffiliateProfileDetails.MetaProfile }}

			{{ if eq .AffiliateProfile.Id 14 }}
				{{ if .AgencySetting.AgencyLogo }}
					<div class="logo"><img src="{{ .AgencySetting.AgencyLogo.Url }}" alt="{{ .Agency.Name }}" /></div>
				{{ end }}
			{{ else }}

				<div class="logo">
				  <div class="logo_meta_agency"><img src="{{ .AffiliateProfile.AffiliateProfileDetails.LogoVoucher }}" alt="{{ .Agency.Name }}" height='90px' /></div>
				  <div class="divider">&nbsp;</div>
                  {{ if .AgencySetting.AgencyLogo }}
				  		<div><img src="{{ .AgencySetting.AgencyLogo.Url }}" alt="{{ .Agency.Name }}" /></div>
                  {{ end }}
				</div>

			{{ end }}

		{{ else }}

			{{ if and (eq .AffiliateProfile.Id 12) .AffiliateProfile.AffiliateProfileDetails.UseAvatar .User.UserSettings.HasAvatar }}
	
				<div class="logo"><img src="{{ .User.UserSettings.Avatar.ImgUrl }}" alt="{{ .User.FullName }}" /></div>
			{{ else }}
				<div class="logo"><img src="{{ .AffiliateProfile.AffiliateProfileDetails.LogoVoucher }}" alt="{{ .Agency.Name }}" height='200px' /></div>
			{{ end }}

		{{ end }}


	{{ else }}
		{{ if .AgencySetting.AgencyLogo }}
			<div class="logo"><img src="{{ .AgencySetting.AgencyLogo.Url }}" alt="{{ .Agency.Name }}" /></div>
		{{ end }}
	{{ end }}
	<h1>
		{{ if and .User .Agency (not .Agency.SettingsCheckGenericBrand)}}
			{{ .Agency.Name }}{{ " - " }}
		{{ end }}
		Itinerary 
	</h1>
	{{ $showEachPrice := .ShowEachPrice }}
	{{ $showDetail := .ShowDetail }}
	{{ $showCancelPolicy := .ShowCancelPolicy }}
	{{ $showTotalPrice := .ShowTotalPrice }}
	<div class="{{ .AffiliateProfile.AffiliateProfileDetails.Styles.Voucher.BookingSummary }}">
    	<h3 class="{{ .AffiliateProfile.AffiliateProfileDetails.Styles.Voucher.Title }}">
			This is a quote for {{ .CustomerName }}, provided by {{ .User.FirstName }} {{ .User.LastName }}.
			{{ if $showTotalPrice }} 
			The total price for all items on the quote is ${{ .Total }}
			{{ end }}
		</h3>
		
		{{ range $i, $templateBooking := .TemplateBookings }}

			{{ if eq $templateBooking.ProductTypeId 1 }}

					{{ $booking := $templateBooking.Booking }}
					<table border="0" cellpadding="10" cellspacing="0" width="100%" class="border" style="margin-top:10px;">
					<tr><td></td><tr>
					<thead>
					<tr class="booking-card-header" bordercolor="#085189">
						{{ if $booking.BookingData.Hotel }}
						<td colspan="6" class="border-head">{{ $booking.BookingData.Hotel.Name }}, {{ $booking.BookingData.Hotel.City }}</td>
						{{ end }}
						<td colspan="4" class="border-head" style="width:100px;text-align: right;">{{ $booking.BookingData.CheckInDisplay }} - {{ $booking.BookingData.CheckOutDisplay }}</td>
					</tr>
					</thead>
					<tr>
						<td colspan="4" valign="top">
						<div class="hotel-image-div">
						{{ if $booking.BookingData.Hotel }}
							{{ $imageNum := len $booking.BookingData.Hotel.HotelImages }}
							{{ if gt $imageNum 0 }}
								{{ range $j, $image := $booking.BookingData.Hotel.HotelImages }}
									{{ if eq $j 0 }}
									<img src="{{ $image.ImageUrl }}" width="280" height="200"> </img>
									{{ end }}
								{{ end }}
							{{ end }}
							<div style="margin-top:10px;">{{ $booking.BookingData.Hotel.Address1 }}{{" "}}{{ $booking.BookingData.Hotel.Address2 }}, {{ $booking.BookingData.Hotel.City }}, {{ $booking.BookingData.Hotel.Country }}</div>
							
						{{ end }}
						</div>
						</td>
			
						<td colspan="3" valign="top" style="width:250px;">
						<table>
							<tr>
								<td colspan="2">
									<h3>Room Details</h3>
								</td>
							</tr>
							{{ $roomsLen := len $booking.BookingData.BookingDetails.Rooms }}
							{{ range $i, $room := $booking.BookingData.BookingDetails.Rooms }}
								{{ if gt $roomsLen 0 }}
								<tr class="spaceUnder">
									<td colspan="2">
										<h6 style="font-size:14px;font-weight:bold;margin-bottom:5px;margin-top:{{ conditional (gt $i 0) "15px" "0" }}">Room {{ add_int $i 1 }}: {{ $booking.BookingData.RoomType }}</h6>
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
									${{ $booking.BookingData.Total }} {{ $booking.BookingData.ProfileCurrency }}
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
							{{ if and ($showCancelPolicy) ($templateBooking.NonRefundable) }}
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

				{{ $booking := $templateBooking.TransferBooking }}


				<table border="0" cellpadding="10" cellspacing="0" width="100%" class="border-t" style="margin-top:10px;">
					<tr><td></td><tr>
					<thead>
					<tr class="transferbooking-card-header">
					{{ $transfersLen := len $booking.Transfers }}
					{{ if gt $transfersLen 0 }}
						{{range $booking.Transfers }}
						<td colspan="8" class="border-head-t">Transfer from {{ .FromDetails.GetSummaryName }} to {{ .ToDetails.GetSummaryName }}</td>		
						{{ end }}
					{{ end }} 
						<td style="width:100px;">{{ $booking.PickupOneway | date_ddmmmyyyy }}</td>
					</tr>
					</thead>
					<tr>
					{{ if gt $transfersLen 0 }}
						{{ range $j, $transfer := $booking.Transfers }}
						<td colspan="4">
							{{ if eq $j 0 }}
							<img src="{{ $transfer.ProductImage }}" width="280" height="140"> </img>
							{{ end }}
							<div style="margin-top:10px;">{{ $transfer.ProductType }}</div>
							<div style="margin-top:10px;">{{ $transfer.MaxPax }} Passengers</div>
							<div style="margin-top:10px;">{{ $transfer.Luggage }} X Suitcases</div>
							<div style="margin-top:10px;">{{ $transfer.TransferTime }} Mins</div>
						</td>
						{{ end }}
					{{ end }}
						<td colspan="3" valign="top" style="width:250px;">
						<table>
							<tr>
								<td colspan="2">
									<h3>Transfer Details</h3>
								</td>
							</tr>
							{{ if gt $transfersLen 0 }}
								{{range $booking.Transfers }}
								<tr class="spaceUnder">
									<td>From: </td>
									<td>{{ .FromDetails.Name }}</td>
								</tr>

								<tr class="spaceUnder">
									<td style="padding-left:0">Pickup Time:</td>
									<td>{{ $templateBooking.TransferInfo.PickupTime }}</td>
								</tr>			

								<tr class="spaceUnder">
									<td>To: </td>
									<td>{{ .ToDetails.Name }}</td>
								</tr>
								<tr class="spaceUnder">
									<td>Passenger Name: </td>
									<td>{{ $booking.Firstname }} {{ $booking.Lastname }}</td>
								</tr>
								<tr class="spaceUnder">
									<td>Email: </td>
									<td>{{ $booking.Email }}</td>
								</tr>

								{{ if $templateBooking.TransferInfo.FlightNumber }}
								<tr class="spaceUnder">
									<td style="padding-left:0">Flight Number:</td>
									<td>{{ $templateBooking.TransferInfo.FlightNumber }}</td>
								</tr>
								{{ end }}
			
								{{ if $templateBooking.TransferInfo.FlightTime }}
								<tr class="spaceUnder">
									<td style="padding-left:0">Flight Time:</td>
									<td>{{ $templateBooking.TransferInfo.FlightTime }}</td>
								</tr>
								{{ end }}

								{{ if $templateBooking.TransferInfo.CruiseLabel }}
								<tr class="spaceUnder">
									<td style="padding-left:0">{{ $templateBooking.TransferInfo.CruiseLabel }}</td>
									<td>{{ $templateBooking.TransferInfo.CruiseTime }}</td>
								</tr>
								{{ end }}

								{{ end }}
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
									${{ $booking.TotalPrice }} {{ $booking.Currency }}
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
							{{ if and ($showCancelPolicy) ($templateBooking.NonRefundable) }}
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

					{{ $booking := $templateBooking.Booking }}
					{{ $modality := index $templateBooking.Attraction.Modalities 0 }}

					<table border="0" cellpadding="10" cellspacing="0" width="100%" class="border-a" style="margin-top:10px;">
					<tr><td></td><tr>
					<thead>
					<tr class="booking-attraction-card-header" bordercolor="#634b80">
						<td colspan="8" class="border-head-a">{{ $templateBooking.Attraction.Name }} - {{ $modality.Name }}</td>
						<td class="border-head-a" style="width:100px;">{{ $booking.BookingData.CheckInDisplay }}</td>
					</tr>
					</thead>
					<tr>
						<td colspan="4" valign="top">
						<div class="hotel-image-div">
							<img src="{{ $templateBooking.Attraction.GetMainImageUrl }}" width="280" height="200"> </img>
							<div style="margin-top:10px;">{{ $templateBooking.Attraction.GetAddress }}</div>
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
								<td>{{ $booking.BookingData.CheckInDisplay }}</td>
							</tr>
							<tr class="spaceUnder">
								<td>To:</td>
								<td>{{ $booking.BookingData.CheckOutDisplay }}</td>
							</tr>
							<tr class="spaceUnder">
								<td>Duration:</td>
								<td>{{ $modality.DurationValue }} {{ $modality.DurationMetric }}</td>
							</tr>

							<tr>
								<td>
									<h6 style="font-size:14px;font-weight:bold;margin-bottom:5px;margin-top:5px">Passengers</h6>
								</td>
							</tr>

							{{ range $j, $pax := $templateBooking.AttractionBookingRequest.Paxes }}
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
									${{ $booking.BookingData.Total }} {{ $booking.BookingData.ProfileCurrency }}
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
							{{ if and ($showCancelPolicy) ($templateBooking.NonRefundable) }}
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
					{{ $bookingRequest := $carrental.BookingRequest }}

					<table border="0" cellpadding="10" cellspacing="0" width="100%" class="border-a" style="margin-top:10px;">
					<tr><td></td><tr>
					<thead>
					<tr class="booking-carrental-card-header" bordercolor="#634b80">
						<td colspan="8" class="border-head-a">{{ $carrental.GetName }}</td>
						<td class="border-head-a" style="width:100px;">{{ $booking.BookingData.CheckInDisplay }}</td>
					</tr>
					</thead>
					<tr>
						<td colspan="4" valign="top">
							<div class="hotel-image-div">
								<img src="{{ $carrental.GetVehicleImage }}" width="280" height="200"> </img>
							</div>
							<div style="marginTop:15px;display:flex">
								<div style="flex:1">
									<div style="margin-bottom:10px">{{ $carrental.GetDoors }} Doors</div>
									<div style="margin-bottom:10px">{{ $carrental.GetPassengers }} Passengers</div>}
									<div style="margin-bottom:10px">{{ $carrental.GetBags }} x Suitcases</div>}
								</div>
								<div style="flex:1">
									<div style="margin-bottom:10px">{{ $carrental.IsAutomatic }} Doors</div>
									<div style="margin-bottom:10px">{{ $carrental.IsAirCondition }}</div>}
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
								<td>{{ $carrental.GetFromLocation }}</td>
							</tr>
							<tr class="spaceUnder">
								<td>Pickup Time:</td>
								<td>{{ $carrental.GetPickupTime }}</td>
							</tr>
							<tr class="spaceUnder">
								<td>To:</td>
								<td>{{ $carrental.GetToLocation }}</td>
							</tr>
							<tr class="spaceUnder">
								<td>Dropoff Time:</td>
								<td>{{ $carrental.GetDropoffTime }}</td>
							</tr>
							<tr class="spaceUnder">
								<td>Driver Information:</td>
								<td>
									<div>
										<span>Name:</span>
										<span>{{$bookingRequest.Fitstname}} {{$bookingRequest.Lastname}}</div>
									</div>
									<div>
										<span>Email:</span>
										<span>{{$bookingRequest.Email}}</div>
									</div>
									<div>
										<span>Birthdate:</span>
										<span>{{$bookingRequest.Birthdate}}</div>
									</div>
									<div>
										<span>Address:</span>
										<span>{{$carrental.GetAddress}}</div>
									</div>
									<div>
										<span>Phone:</span>
										<span>{{$bookingRequest.Phone}}</div>
									</div>
								</td>
							</tr>
							{{ if $carrental.HasAdditionalItems }}		
							<tr class="spaceUnder">
								<td>Additional Items:</td>
								<td>
									{{ range $i, $item := $carrental.BookingRequest.SpecialEquipPrefs }}
										<div>{{$item.Item}}</div>
									{{ end }}
								</td>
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
									${{ $booking.BookingData.Total }} {{ $booking.BookingData.ProfileCurrency }}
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
							{{ if and ($showCancelPolicy) ($templateBooking.NonRefundable) }}
								<h4>Cancellation Policies:</h4>
								This rate is non-refundable rate.
							{{ end }}
							</div>
						</td>
					</tr>
					{{ end }}

				</table>

			{{ end }}

		{{ end }}


	{{ if .ShowAgentNotes }}
	<br />
	<h3>{{ .AgentNotes }}<h3>
	<br />
	{{ end }}

	<h3>Thanks,</h3>
	<h3>{{ .User.FirstName }} {{ .User.LastName }}</h3>
	</div>
	</p>
</main>
`

func CreateItineraryForCustomerCouponTemplate_old() *template.Template {

	master := CreateMasterCouponTemplate()

	master.New("CONTENT").Parse(ItineraryForCustomerCouponBody_old)

	return master
}

const ItineraryForCustomerCouponBody_old string = `<main>
{{ if gt .NumberOfBooking 1 }}
<p class="new-page">
{{ else }}
<p class="single-page">
{{ end }}
	{{ if .AffiliateProfile.AffiliateProfileDetails.IsAffiliate }}

		{{ if .AffiliateProfile.AffiliateProfileDetails.MetaProfile }}

			{{ if eq .AffiliateProfile.Id 14 }}
				{{ if .AgencySetting.AgencyLogo }}
					<div class="logo"><img src="{{ .AgencySetting.AgencyLogo.Url }}" alt="{{ .Agency.Name }}" /></div>
				{{ end }}
			{{ else }}

				<div class="logo">
				  <div class="logo_meta_agency"><img src="{{ .AffiliateProfile.AffiliateProfileDetails.LogoVoucher }}" alt="{{ .Agency.Name }}" height='90px' /></div>
				  <div class="divider">&nbsp;</div>
                  {{ if .AgencySetting.AgencyLogo }}
				  		<div><img src="{{ .AgencySetting.AgencyLogo.Url }}" alt="{{ .Agency.Name }}" /></div>
                  {{ end }}
				</div>

			{{ end }}

		{{ else }}

			{{ if and (eq .AffiliateProfile.Id 12) .AffiliateProfile.AffiliateProfileDetails.UseAvatar .User.UserSettings.HasAvatar }}
	
				<div class="logo"><img src="{{ .User.UserSettings.Avatar.ImgUrl }}" alt="{{ .User.FullName }}" /></div>
			{{ else }}
				<div class="logo"><img src="{{ .AffiliateProfile.AffiliateProfileDetails.LogoVoucher }}" alt="{{ .Agency.Name }}" height='200px' /></div>
			{{ end }}

		{{ end }}


	{{ else }}
		{{ if .AgencySetting.AgencyLogo }}
			<div class="logo"><img src="{{ .AgencySetting.AgencyLogo.Url }}" alt="{{ .Agency.Name }}" /></div>
		{{ end }}
	{{ end }}
	<h1>
		{{ if and .User .Agency (not .Agency.SettingsCheckGenericBrand)}}
			{{ .Agency.Name }}{{ " - " }}
		{{ end }}
		Itinerary 
	</h1>
	{{ $showEachPrice := .ShowEachPrice }}
	{{ $showDetail := .ShowDetail }}
	{{ $showCancelPolicy := .ShowCancelPolicy }}
	<div class="{{ .AffiliateProfile.AffiliateProfileDetails.Styles.Voucher.BookingSummary }}">
    	<h3 class="{{ .AffiliateProfile.AffiliateProfileDetails.Styles.Voucher.Title }}">This is a quote for {{ .User.FirstName }} {{ .User.LastName }}, provided by {{ .CustomerName }}. The total price for all items on the quote is ${{ .Total }}</h3>
		
		{{ $bookingNum := len .Bookings }}
		{{ range $i, $booking := .Bookings }}
		<table border="0" cellpadding="10" cellspacing="0" width="100%" class="border" style="margin-top:10px;">
		<tr><td></td><tr>
		<thead>
		<tr class="booking-card-header" bordercolor="#085189">
			{{ if $booking.BookingData.Hotel }}
			<td colspan="8" class="border-head">{{ $booking.BookingData.Hotel.Name }}, {{ $booking.BookingData.Hotel.City }}</td>
			{{ end }}
			<td class="border-head" style="width:100px;">{{ $booking.BookingData.CheckInDisplay }}</td>
		</tr>
		</thead>
		<tr>
			<td colspan="4" valign="top">
			<div class="hotel-image-div">
			{{ if $booking.BookingData.Hotel }}
				{{ $imageNum := len $booking.BookingData.Hotel.HotelImages }}
				{{ if gt $imageNum 0 }}
					{{ range $j, $image := $booking.BookingData.Hotel.HotelImages }}
						{{ if eq $j 0 }}
						<img src="{{ $image.ImageUrl }}" width="280" height="200"> </img>
						{{ end }}
					{{ end }}
				{{ end }}
				<div style="margin-top:10px;">{{ $booking.BookingData.Hotel.Address1 }}{{" "}}{{ $booking.BookingData.Hotel.Address2 }}, {{ $booking.BookingData.Hotel.City }}, {{ $booking.BookingData.Hotel.Country }}</div>
				
			{{ end }}
			</div>
			</td>

			<td colspan="3" valign="top" style="width:250px;">
			<table>
				<tr>
					<td colspan="2">
						<h3>Room Details</h3>
					</td>
				</tr>
				{{ $roomsLen := len $booking.BookingData.BookingDetails.Rooms }}
				{{ range $i, $room := $booking.BookingData.BookingDetails.Rooms }}
					{{ if gt $roomsLen 0 }}
					<tr>
						<td>
							<h6 style="font-size:14px;font-weight:bold;margin-bottom:5px;margin-top:{{ conditional (gt $i 0) "15px" "0" }}">Room {{ add_int $i 1 }}</h6>
						</td>
					</tr>
					<tr>
						<td>Adults:</td>
						<td>{{ $room.Adults }}</td>
					</tr>
					<tr>
						<td>Children:</td>
						<td>{{ $room.Children }}</td>
					</tr>
					<tr>
						<td valign="top">BoardType:</td>
						<td>{{ $room.BoardType }}</td>
					</tr>
					{{ end }}
					{{ range $j, $guest := $room.Guests }}
					<tr>
						<td><h8 style="font-size:14px;font-weight:bold;margin-bottom:5px;margin-top:5px">Guest {{ add_int $j 1 }}</h8></td>
					</tr>
					<tr>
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
                        ${{ $booking.BookingData.Total }} {{ $booking.BookingData.ProfileCurrency }}
                    </td>
                </tr>
			</table>
			</td>
			{{ end }}
		</tr>

		{{ if $showDetail }}
		<tr>
			<td colspan="4" valign="top">
				<div class="hotel-detail-left-div">
				{{ if and ($showCancelPolicy) (not $booking.BookingData.BookingDetails.RoomNRF) }}
					<h4>Cancellation Policies:</h4>
					This rate is non-refundable rate.
				{{ end }}
				</div>
			</td>
			<td colspan="6" valign="top">
			<table>
				<tr>
					<td colspan="2">
						<h3>Hotel Details</h3>
					</td>
				</tr>
				<tr>
					<td colspan="2">
						{{ if ne $booking.HotelDescription "" }}
							{{ $booking.HotelDescription | html }}
						{{ end }}
					</td>
				</tr>
			</table>
			</td>
		</tr>
		{{ end }}

	</table>
	{{ end }}

	{{ $transferbookingNum := len .TransferBookings }}
	{{ range $i, $booking := .TransferBookings }}
	<table border="0" cellpadding="10" cellspacing="0" width="100%" class="border-t" style="margin-top:10px;">
		<tr><td></td><tr>
		<thead>
		<tr class="transferbooking-card-header">
		{{ $transfersLen := len $booking.Transfers }}
		{{ if gt $transfersLen 0 }}
			{{range .Transfers }}
			<td colspan="8" class="border-head-t">Transfer from {{ .FromDetails.GetSummaryName }} to {{ .ToDetails.GetSummaryName }}</td>		
			{{ end }}
		{{ end }} 
			<td style="width:100px;">{{ $booking.PickupOneway | date_ddmmmyyyy }}</td>
		</tr>
		</thead>
		<tr>
		{{ if gt $transfersLen 0 }}
			{{ range $j, $transfer := $booking.Transfers }}
			<td colspan="4">
				{{ if eq $j 0 }}
				<img src="{{ $transfer.ProductImage }}" width="280" height="140"> </img>
				{{ end }}
				<div style="margin-top:10px;">{{ $transfer.ProductType }}</div>
				<div style="margin-top:10px;">{{ $transfer.MaxPax }} Passengers</div>
				<div style="margin-top:10px;">{{ $transfer.Luggage }} X Suitcases</div>
				<div style="margin-top:10px;">{{ $transfer.TransferTime }} Mins</div>
			</td>
			{{ end }}
		{{ end }}
			<td colspan="3" valign="top" style="width:250px;">
			<table>
				<tr>
					<td colspan="2">
						<h3>Transfer Details</h3>
					</td>
				</tr>
				{{ if gt $transfersLen 0 }}
					{{range .Transfers }}
					<tr>
						<td>From: </td>
						<td>{{ .FromDetails.Name }}</td>
					</tr>
					<tr>
						<td>To: </td>
						<td>{{ .ToDetails.Name }}</td>
					</tr>
					<tr>
						<td>Passenger Name: </td>
						<td>{{ $booking.Firstname }} {{ $booking.Lastname }}</td>
					</tr>
					<tr>
						<td>Email: </td>
						<td>{{ $booking.Email }}</td>
					</tr>

					{{ if .FromDetails.Flight }}
						{{ if ne .FromDetails.Flight.FlightNumber "" }}
						<tr valign="top">
							<td style="padding-left:0">Flight Number:</td>
							<td>{{ .FromDetails.Flight.FlightNumber }}</td>
						</tr>
						{{ end }}	
						{{ if ne .FromDetails.Flight.ArrivalDateTime "" }}
						<tr valign="top">
							<td style="padding-left:0">Arrival Time:</td>
							<td>{{ .FromDetails.Flight.ArrivalDateTime | date_ddmmmyyyy }}</td>
						</tr>
						{{ end }}						
					{{ end }}


					{{ if .FromDetails.Accommodation }}

						{{ if ne .FromDetails.Accommodation.PickupDateTime "" }}
						<tr valign="top">
							<td style="padding-left:0">Pickup Time:</td>
							<td>{{ .FromDetails.Accommodation.PickupDateTime | date_ddmmmyyyy }}</td>
						</tr>
						{{ end }}
					{{ end }}
					{{ if .FromDetails.Cruise }}
						{{ if ne .FromDetails.Cruise.ArrivalDateTime "" }}
						<tr valign="top">
							<td style="padding-left:0">Arrival Time:</td>
							<td>{{ .FromDetails.Cruise.ArrivalDateTime | date_ddmmmyyyy }}</td>
						</tr>
						{{ end }}
					{{ end }}

					<tr valign="top">
						<td style="padding-left:0">To:</td>
						<td>{{ .ToDetails.GetName }}</td>
					</tr>
					{{ if .ToDetails.Flight }}
						{{ if ne .ToDetails.Flight.FlightNumber "" }}
						<tr valign="top">
							<td style="padding-left:0">Flight Number:</td>
							<td>{{ .ToDetails.Flight.FlightNumber }}</td>
						</tr>
						{{ end }}		
						{{ if ne .ToDetails.Flight.DepartureDateTime "" }}
						<tr valign="top">
							<td style="padding-left:0">Departure Time:</td>
							<td>{{ .ToDetails.Flight.DepartureDateTime | date_ddmmmyyyy }}</td>
						</tr>
						{{ end }}										
					{{ end }}

					{{ if .ToDetails.Accommodation }}
						{{ if ne .ToDetails.Accommodation.PickupDateTime "" }}
							<tr valign="top">
								<td style="padding-left:0">Pickup Time:</td>
								<td>{{ .ToDetails.Accommodation.PickupDateTime | date_ddmmmyyyy }}</td>
							</tr>
						{{ end }}
					{{ end }}

					{{ if .ToDetails.Cruise }}
						{{ if ne .ToDetails.Cruise.DepartureDateTime "" }}
							<tr valign="top">
								<td style="padding-left:0">Departure Time:</td>
								<td>{{ .ToDetails.Cruise.DepartureDateTime | date_ddmmmyyyy }}</td>
							</tr>
						{{ end }}
					{{ end }}

					{{ end }}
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
                        ${{ $booking.TotalPrice }} {{ $booking.Currency }}
                    </td>
                </tr>
            </table>
			</td>
			{{ end }}
		</tr>
	</table>
	{{ end }} 
	<h3>Thanks,</h3>
	<h3>{{ .User.FirstName }} {{ .User.LastName }}</h3>
	</div>
	</p>
</main>
`
