package action

import (
	"fmt"
	"regexp"
	"roomres/repository"
	"roomres/utils"
	"strconv"
	"strings"
	"time"
)

func (m *BookingAction) ListDoubleRefundBookings(createdFrom, createdTo string) []*repository.Booking {

	dubBookings := []*repository.Booking{}

	createdFromTime, _ := time.Parse(utils.LayoutYYYYMMDD, createdFrom)
	createdToTime, _ := time.Parse(utils.LayoutYYYYMMDD, createdTo)

	bookings := m.BookingRepository.ListByCreatedDate(createdFromTime, createdToTime)

	fmt.Println("Total:", len(bookings))

	for i, booking := range bookings {

		fullBoooking := m.BookingRepository.Get(booking.BookingId)

		if fullBoooking.BookingDetails != nil {

			if m.IsDoubleRefund(fullBoooking.BookingDetails.Notes) {

				dubBookings = append(dubBookings, fullBoooking)

				fmt.Println(i, fullBoooking.BookingId, fullBoooking.Total, "-YES")

			} else {
				//fmt.Println(fullBoooking.BookingId, "-NO")
			}
		}
	}

	fmt.Println("Total Dups: ", len(dubBookings))

	return dubBookings
}


func (m *BookingAction) IsDoubleRefund(bookingNotes string) bool {

	if bookingNotes == "" {
		return false
	}

	re := regexp.MustCompile(`Booking Refund #`)

	//fmt.Println(re.FindAllStringIndex(bookingNotes, -1))

	refundIndex := map[int]int{}

	for _, ints := range re.FindAllStringIndex(bookingNotes, -1) {

		j := strings.Index(bookingNotes[ints[1]:], " ")

		refundId, err := strconv.Atoi(bookingNotes[ints[1]:ints[1] + j])

		if err == nil {

			if prevPos, ok := refundIndex[refundId]; ok {

				numLines := strings.Count(bookingNotes[prevPos: ints[1]], "\n\n")

				//fmt.Println(bookingNotes[prevPos: ints[1]], numLines)

				if numLines > 1 {
					return false
				} else {
					return true
				}
			}

			refundIndex[refundId] = ints[1]
		}
	}

	return false
}
