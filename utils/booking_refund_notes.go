package utils

func GetRefundTypeForNote(status, refundType int, partial bool) string {

	if status == -1 {
		return "Refund Request"
	} else if status == 1 {
		if partial {
			return "Fully Refundable Cancelled Booking"
		} else {
			return "Partially Refundable Cancelled Booking"
		}
	} else {

		switch refundType {
		case 0:
			return "Pending Refund"
			break
		case 1:
			return "Manual Refund"
		}
	}

	return ""
}

