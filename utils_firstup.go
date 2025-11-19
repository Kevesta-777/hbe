package main

import (
	"fmt"
	"strings"
)

func main() {

	values := []string{
		"hotelName",
		"hotelAddress",
		"title",
		"firstname",
		"lastname",
		"bookingEmail",
		"roomId",
		"roomRateCode",
		"roomNRF",
		"roomPromo",
		"surcharges",
		"hotelFees",
		"freeCancellation",
		"cancelReason",
		"pendingReason",
		"failedReason",
		"notes",
		"providerBooking",
		"eanAffiliateConfirmationId",
		"specialRequest",
		"bookingGroupCode",
		"hotelExternalCode",
		"guestTotalPrice",
		"balance",
		"paymentSource",
	}

	for _, value := range values {

		updatedValue := strings.ToUpper(value[:1]) + value[1:]

		fmt.Printf("bookingDetails.%s = \"\" \n", updatedValue)
	}

	for _, value := range values {

		updatedValue := strings.ToUpper(value[:1]) + value[1:]

		fmt.Printf("%s string `json:\"%s\"` \n", updatedValue, value)
	}

}
