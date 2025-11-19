package resource

const EmailAdminConfirmation string = ` 
{{ if eq .Booking.ItineraryId 0 }}
  {{ if .Booking.IsConfirmed }}
  <h2>Booking {{ .Booking.BookingId }} Confirmed</h2>
  {{ else }}
  <h2>Booking {{ .Booking.BookingId }} in New. {{ .Message }}</h2>
  {{ end }}
{{ else }}
  {{ if .Booking.IsConfirmed }}
  <h2>Itinerary {{ .Itinerary.Code }} Booking {{ .Booking.BookingId }} Confirmed</h2>
  {{ else }}
  <h2>Itinerary {{ .Itinerary.Code }} Booking {{ .Booking.BookingId }} in New. {{ .Message }}</h2>
  {{ end }}
{{ end }}
`

/*

<p>Booking #{{ $booking->id }} for {{ $booking->user->agency->name }} has been created.</p>
@if (!$booking->isConfirmed)
<p><strong>IMPORTANT:</strong> This booking has <strong>NOT</strong> been confirmed, please check booking with {{ $booking->provider ? $booking->provider->name : 'provider' }} on status.</p>
@endif
<br />
<table border="0" cellpadding="10" cellspacing="0" width="600">
  <tr valign="top">
    <td width="160" style="padding-left:0">Room-res Booking ID:</td>
    <td>{{ $booking->id }}</td>
  </tr>
  @if ($booking->booking_group_code != '')
  <tr valign="top">
    <td style="padding-left:0">Itinerary Code:</td>
    <td>{{ $booking->booking_group_code }}</td>
  </tr>
  @endif
  @if ($booking->booking_ref != '')
  <tr valign="top">
    <td style="padding-left:0">Customer Reference No:</td>
    <td>{{ $booking->booking_ref }}</td>
  </tr>
  @endif
  @if ($booking->confirmationNumbers != '')
  <tr valign="top">
    <td style="padding-left:0">Confirmation Numbers:</td>
    <td>{!! $booking->confirmationNumbers !!}</td>
  </tr>
  @endif
  <tr valign="top">
    <td style="padding-left:0">Status:</td>
    <td>{{ $booking->statusDisplay }}</td>
  </tr>
  <tr valign="top">
    <td style="padding-left:0">Agency Details:</td>
    <td>
      {{ $booking->user->agency->name }}<br />
      Booked by: {{ $booking->user->name }}
    </td>
  </tr>
  <tr valign="top">
    <td width="140" style="padding-left:0">Hotel Details:</td>
    <td>{{ $booking->hotelName . ' | ' . $booking->hotelAddress }}</td>
  </tr>
  <tr valign="top">
    <td style="padding-left:0">Stay Details:</td>
    <td>
        &bull; Check-in {{ $booking->check_in->format('j M Y') }} | Check-out {{ $booking->check_out->format('j M Y') }}<br />
        &bull; {{ $booking->numRooms }} {{ str_plural('Room', $booking->numRooms) }}<br />
        &bull; {{ $booking->bookedRoomsDescription }}<br />
    </td>
  </tr>
  <tr valign="top">
    <td style="padding-left:0">Payment Details:</td>
    <td>
      <table border="0" cellpadding="10" cellspacing="0" style="border:1px solid #ccc">
        <tr>
          <td bgcolor="#f2f2f2" style="background-color:#f2f2f2;border-bottom:1px solid #ccc;">{{ $booking->numNights . ' ' . str_plural('night', $booking->numNights) }}, {{ currency($booking->pricePerNight) }} {{ $booking->user->agency->getDisplayCurrencyCode() }}  /night</td>
        </tr>
        @if (count($booking->getSurcharges()))
        <tr>
          <td style="border-bottom:1px solid #ccc"><table border="0" cellpadding="0" cellspacing="0" width="100%">
            @foreach($booking->getSurcharges() as $surcharge)
            <tr>
              <td>{{ $surcharge->description }}</td>
              <td align="right" style="text-align:right" width="100">{{ currency($surcharge->amount) }}</td>
            </tr>
            @endforeach
          </table></td>
        </tr>
        @endif
        <tr>
          <td style="border-bottom:1px solid #ccc"><table border="0" cellpadding="0" cellspacing="0" width="100%">
            <tr>
              <td>Total price:</td>
              <td align="right" style="text-align:right" width="100"><h2>{{ currency($booking->total) }}</h2></td>
            </tr>
          </table></td>
        </tr>
        @if (count($booking->getHotelFees()))
        <tr>
          <td style="border-bottom:1px solid #ccc"><table border="0" cellpadding="0" cellspacing="0" width="100%">
            @foreach($booking->getHotelFees() as $hotelFee)
            <tr>
              <td>{{ $hotelFee->description }}</td>
              <td align="right" style="text-align:right" width="100">{{ currency($hotelFee->amount) }}</td>
            </tr>
            @endforeach
          </table></td>
        </tr>
        @endif
      </table>
      @if ($booking->isEnett)
        <p>Payment of <em>{{ currency($booking->total) }} will now be processed through eNett.</em></p>
      @else
        @if ($booking->paid_at)
        <p><em>{{ currency($booking->total) }} has been charged to your credit card.</em></p>
        @endif
        @if ($booking->user->agency->profile_id == 1)
          @if ($booking->isAu)
          <p>This price is inclusive of 10% GST<br />ABN 24 610 780 320</p>
          @endif
        @endif
      @endif
    </td>
  </tr>
  <tr valign="top">
    <td style="padding-left:0">Customer Details:</td>
    <td>
      {{ $booking->customer_name }}
      @if ($booking->phone != '')
      <br />{{ $booking->phone }}
      @endif
    </td>
  </tr>
  @if ($booking->cancelPolicies != '')
  <tr valign="top">
    <td colspan="2" style="padding-left:0">
      <h4>Cancellation Policies:</h4>
      {!! $booking->cancelPolicies !!}
    </td>
  </tr>
  @endif
  @if ($booking->hotelNotes != '')
  <tr valign="top">
    <td colspan="2" style="padding-left:0">
      <h4>Additional Hotel Information and Notes:</h4>
      {!! $booking->hotelNotes !!}
    </td>
  </tr>
  @endif

  @if ($booking->providerInfo != '')
  <tr valign="top">
    <td colspan="2" height="1" style="font-size:1px;line-height:1px;height:1px;border-bottom:1px solid #ccc">&nbsp;</td>
  </tr>
  <tr valign="top">
    <td colspan="2" style="padding-left:0">
      {{ $booking->providerInfo }}
    </td>
  </tr>
  @endif

  @if ($booking->provider_id == 6)
  <tr valign="top">
    <td colspan="2" style="padding-left:0" class="notes">This booking is Pre-paid, booked and payable by Agoda.com</td>
  </tr>
  @endif


</table>

*/
