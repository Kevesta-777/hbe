package main

import (
	"fmt"
	"strings"
)

func main() {

	temp:=`
mkdir -p /tmp/unzipped/
mkdir -p /tmp/unzipped/TeamAmerica_en-US
unzip /tmp/TeamAmerica_en-US.zip -d /tmp/unzipped/TeamAmerica_en-US
`

	values := []string{
		"Agoda_en-US",
		"DOTW_en-US",
		"GTADynamic_en-US",
		"HotelBeds_en-US",
		"HotelsCom_en-US",
		"SunHotels_en-US",
		"TotalStay_en-US",
		"TeamAmerica_en-US",
	}

	for _, value := range values {

		t := strings.Replace(temp, "TeamAmerica_en-US", value, -1)

		fmt.Println()
		fmt.Println(t)
	}

}
