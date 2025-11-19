package main

import "fmt"
import "regexp"

func main() {

	//str := `100.100.100.100 - - [23/Feb/2015:03:03:56 +0100] "GET /folder/file.mp3 HTTP/1.1" 206 5637064 "-" "AppleCoreMedia/1.0.0.12B466 (iPhone; U; CPU OS 8_1_3 like Mac OS X; da_dk)"`

	str := `room-4-guest-34-firstname`

	//r, _ := regexp.Compile(`([.0-9]+) .*?\[([0-9a-zA-Z:\/+ ]+)\].*?"[A-Z]+ \/([^\/ ]+)\/([a-zA-Z0-9\-.]+).*" ([0-9]{3}) .*"(.*?)"$`)
	r, _ := regexp.Compile("^room-([0-9]+)-guest-([0-9]+)-firstname$")

	// Using FindStringSubmatch you are able to access the
	// individual capturing groups
	for index, match := range r.FindStringSubmatch(str) {
		fmt.Printf("[%d] %s\n", index, match)
	}
}
