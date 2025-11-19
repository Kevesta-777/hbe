package main

import (
	"encoding/json"
	"fmt"
	"roomres/utils"
)

type TestType struct {
	Name  string                      `json:"Name"`
	Value map[string]*json.RawMessage `json:"value"`
}

func main() {

	test := &TestType{Name: "<sdfsd>sdfsdfs"}
	test.Value = utils.GenerateProviderBookingGenericJson("test", `{"sfs"""""'fsdf":3434, "dfdfd":445}`)

	data, err := json.Marshal(test)

	if err != nil {
		panic(err)
	}

	fmt.Printf("%s \n", string(data))

	{
		var test1 TestType
		json.Unmarshal(data, &test1)
		fmt.Printf("%v", test1)
	}

}
