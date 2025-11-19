package main

import (
  "roomres/utils"
  "fmt"
)


func main () {

  input := `{"HotelRoomReservationResponse":{"customerSessionId":"uhuhuiwhfiuwhef","itineraryId":315619948,"confirmationNumbers":1234,"processedWithConfirmation":true,"supplierType":"E","reservationStatusCode":"CF","existingItinerary":false,"numberOfRoomsBooked":2,"checkInInstructions":"Extra-person charges may apply and vary depending on property policy. <br \/>Government-issued photo identification and a credit card or cash deposit are required at check-in for incidental charges. <br \/>Special requests are subject to availability upon check-in and may incur additional charges. Special requests cannot be guaranteed. <br \/> <br \/> Please note that cultural norms and guest policies may differ by country and by property. The policies listed are provided by the property. Please note there is a farmers' market held at this hotel's car park every Sunday from 7 AM. Guests should expect some noise. For more details, please contact the property using the information on the reservation confirmation received after booking.","arrivalDate":"12\/05\/2018","departureDate":"12\/06\/2018","hotelName":"Parkway Hotel","hotelAddress":"5 Frenchs Forest Road","hotelCity":"Frenchs Forest","hotelStateProvinceCode":"NW","hotelPostalCode":2086,"hotelCountryCode":"AU","roomDescription":"Economy Queen & Single","tripAdvisorRating":1.5,"tripAdvisorReviewCount":26,"tripAdvisorRatingUrl":"http:\/\/www.tripadvisor.com\/img\/cdsi\/img2\/ratings\/traveler\/1.5-123456-4.gif","specialCheckInInstructions":"This hotel’s reception is open daily from 10 AM to 11 PM Monday through Saturday and from 10 AM to 9 PM on Sunday. This property allows no late check-in. For more details, please contact the office using the information on the reservation confirmation received after booking.","rateOccupancyPerRoom":2,"RateInfos":{"@size":"1","RateInfo":{"@priceBreakdown":"true","@promo":"false","@rateChange":"false","RoomGroup":{"Room":[{"numberOfAdults":2,"numberOfChildren":0,"firstName":"wfwefwef1","lastName":"wefwef1","bedTypeId":62,"bedTypeDescription":"1 queen and 1 single bed","rateKey":"66adf0e4-4976-4d1a-8e9d-ac0c91eb483c","ChargeableNightlyRates":{"@baseRate":"95.00","@rate":"95.00","@promo":"false"}},{"numberOfAdults":2,"numberOfChildren":0,"firstName":"sfsdf","lastName":"sdfsdfsdf","bedTypeId":62,"bedTypeDescription":"1 queen and 1 single bed","rateKey":"e4b6a751-9dad-43d2-90af-db114746ad04","ChargeableNightlyRates":{"@baseRate":"95.00","@rate":"95.00","@promo":"false"}}]},"ChargeableRateInfo":{"@averageBaseRate":"95.00","@averageRate":"95.00","@commissionableUsdTotal":"190.00","@currencyCode":"AUD","@maxNightlyRate":"95.00","@nightlyRateTotal":"190.00","@grossProfitOffline":"27.08","@grossProfitOnline":"27.08","@total":"190.00","NightlyRatesPerRoom":{"@size":"1","NightlyRate":{"@baseRate":"95.00","@rate":"95.00","@promo":"false"}}},"cancellationPolicy":"We understand that sometimes your travel plans change. We do not charge a change or cancel fee. However, this property (Parkway Hotel) imposes the following penalty to its customers that we are required to pass on: Cancellations or changes made after 2:00 PM (GMT+11:00) on Dec 4, 2018, or no-shows, are subject to a 1 Night Room & Tax penalty.  ","CancelPolicyInfoList":{"CancelPolicyInfo":[{"versionId":337517526,"cancelTime":"14:00:00","startWindowHours":0,"nightCount":1,"currencyCode":"AUD","timeZoneDescription":"(GMT+11:00)"},{"versionId":337517525,"cancelTime":"14:00:00","startWindowHours":24,"nightCount":0,"currencyCode":"AUD","timeZoneDescription":"(GMT+11:00)"}]},"nonRefundable":false,"rateType":"MerchantStandard"}}}}`



  output := utils.ConvertValuesToArray([]string{"confirmationNumbers"}, input)

  fmt.Println(output)

}
