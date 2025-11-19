package main

import (
	"encoding/json"
	"fmt"
	"roomres/utils"
)

type TT struct {
	Name string
}

func main() {

	var s map[string]*json.RawMessage

	err := json.Unmarshal([]byte("null"), &s)

	s["fdfd"] = utils.GenerateRawMessageString("dfdf")

	fmt.Println(err, "--", s)

	return

	tts := []*TT{}

	for i := 0; i < 10; i++ {
		tts = append(tts, &TT{Name: fmt.Sprintf("%d", i)})
	}

	var tt_ref *TT

	for i, tt := range tts {

		if i == 3 {
			tt_ref = tt
		}
	}

	fmt.Printf("%v", tt_ref)
}
