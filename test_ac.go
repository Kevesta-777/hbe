package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

func main() {

	url := "https://room-res.api-us1.com/api/3/fieldValues?limit=100&offset=0"

	req, _ := http.NewRequest("GET", url, nil)

	req.Header.Add("Api-Token", "b93d25d47d475e6a2875257b731930a467dd801a936eb1c23255a596a6339c103f6d0d5c")

	client := &http.Client{}
	client.Timeout = 0
	//res, _ := http.DefaultClient.Do(req)
	res, _ := client.Do(req)

	defer res.Body.Close()
	body, _ := ioutil.ReadAll(res.Body)

	fmt.Println(res)
	fmt.Println(string(body))

}
