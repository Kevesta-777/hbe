package main

import (
	"fmt"
	"regexp"
	"strings"
)

func main() {

	fmt.Println(GetRawRoomGroupName("riverview svsdvdf [] %757 dfvdfv  dfvdfv"))

}

func GetRawRoomGroupName(roomType string) string {
	roomType = strings.ToLower(roomType)
	fmt.Println("qq", roomType)
	m1 := regexp.MustCompile(`\([a-z ]+\)`)
	roomType = m1.ReplaceAllString(roomType, "")

	fmt.Println("qq", roomType)

	roomType = strings.ReplaceAll(roomType, "front", "view")
	roomType = strings.ReplaceAll(roomType, "city", "")
	roomType = strings.ReplaceAll(roomType, "ocean", "")
	roomType = strings.ReplaceAll(roomType, "river", "")
	roomType = strings.ReplaceAll(roomType, "harbour", "")
	roomType = strings.ReplaceAll(roomType, "partial", "")
	roomType = strings.ReplaceAll(roomType, "accessible", "")
	roomType = strings.ReplaceAll(roomType, "de luxe", "deluxe")
	roomType = strings.ReplaceAll(roomType, "free breakfast", "")

	subs := strings.Split(roomType, " ")
	ret := []string{}
	for _, sub := range subs {
		sub = strings.ReplaceAll(sub, "room", "")
		sub = strings.ReplaceAll(sub, "with", "")
		sub = strings.ReplaceAll(sub, "only", "")
		sub = strings.ReplaceAll(sub, "-", "")
		sub = strings.ReplaceAll(sub, ",", "")

		sub = strings.ReplaceAll(sub, "guest", "standard")
		sub = strings.ReplaceAll(sub, "twin", "double")
		sub = strings.ReplaceAll(sub, "superior", "premier")
		if sub != "" {
			ret = append(ret, strings.ToUpper(sub[0:1])+strings.ToLower(sub[1:]))
		}
	}
	return strings.Join(ret, " ")
}
