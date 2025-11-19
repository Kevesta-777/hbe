package directsupplier

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	DirectSourceHotelID_Prefix = "ds_"
)

func HbeHotelRefToDSHotelId(value string) int {
	hotelId, _ := strconv.Atoi(strings.TrimLeft(value, DirectSourceHotelID_Prefix))
	return hotelId
}

func DsHotelIdToHbeHotelRef(value int) string {
	return fmt.Sprintf("%s%d", DirectSourceHotelID_Prefix, value)
}
