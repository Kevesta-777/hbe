package main

import (
	"fmt"
	"regexp"
	"strings"
)

const sample1 string = `
Booking in NEW, reconfirmed, payment already taken, resent docs 20 Feb 1.09pm CL
[20/02/2020 01:09:54] Caitlin Larkworthy updated booking:
- Booking Reference: -> 8165475851375

[20/02/2020 02:02:10] Caitlin Larkworthy updated booking:
- Status: New -> Confirmed

[28/03/2020 04:17:08] Lara Terzian updated booking:
- Status: Agent Cancelled -> Cancelled

[28/03/2020 04:17:08] Lara Terzian triggered new Refund Request #20349

[28/03/2020 04:17:11] Lara Terzian updated Refund #20349 from New Request -> Pending
- Is fully refundable - Yes
[28/03/2020 04:17:11] Lara Terzian updated Refund #20349 from Manual -> Fully Refundable Cancelled Booking

[24/04/2020 11:59:07] James Mooring approved Fully Refundable Cancelled Booking Refund #20349 for $581.00

[24/04/2020 11:59:08] James Mooring approved Fully Refundable Cancelled Booking Refund #20349 for $581.00
`

func main() {

	re := regexp.MustCompile(`Booking Refund #`)

	fmt.Println(re.FindAllStringIndex(sample1, -1))

	for _, ints := range re.FindAllStringIndex(sample1, -1) {

		j := strings.Index(sample1[ints[1]:], " ")

		fmt.Println(sample1[ints[1]:ints[1] + j])
	}


	re1 := regexp.MustCompile(`Booking Refund #(x*)`)

	fmt.Println(re1.FindAllStringSubmatch(sample1, -1))

	re2 := regexp.MustCompile(`(Booking Refund #(?P<refund>[0-9]+))`)
	fmt.Println(re2.MatchString(sample1))
	fmt.Printf("%q\n", re2.SubexpNames())


}
