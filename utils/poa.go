package utils

import "fmt"

func GeneratePOAPaymentReference(itineraryId int) string {
	return fmt.Sprintf("poa%d", itineraryId)
}

func GeneratePOARefundReference(paymentRef string) string {
	return fmt.Sprintf("refund-%s", paymentRef)
}

func GeneratePOAGstMessage(gstType int) string {

	if gstType == 1 {
		return "This booking price is inclusive of 10% GST"
	}

	return "Booking is GST-free. Price includes $0.00 GST"
}

func CalculateGstAmount(gstType int, total float32) float32 {

	if gstType == 1 {
		return total / 11.0
	}

	return 0.0
}
