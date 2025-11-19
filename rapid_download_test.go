package main

import (
	"bufio"
	"compress/gzip"

	//"bytes"
	"fmt"
	//"io/ioutil"
	"net/http"
	"time"
)

func main() {

	url := "https://content-files-s3-p-ed-usw2.s3.us-west-2.amazonaws.com/V2.3/propertycontent.expediacollect.en-US.jsonl.gz?X-Amz-Security-Token=IQoJb3JpZ2luX2VjELT%2F%2F%2F%2F%2F%2F%2F%2F%2F%2FwEaCXVzLXdlc3QtMiJIMEYCIQDV2xEpQ2KmwDvBkA8JeJLXKRPHHpAGJ0fZqg90UmZvrAIhAJoq1CIc%2BLwt7bHMD0T7FLFY%2BoomYpH4LpEoMlLnMmNZKv8DCP3%2F%2F%2F%2F%2F%2F%2F%2F%2F%2FwEQAhoMMTYwOTI1MTg1OTYyIgwRePABNMxp9Ys%2B3Ugq0wOLd68ao8rVd%2BXfi5COoYiCKSMxcC7BtV8B9vR2Yf6sT%2B9WWAiE6f1zl%2FbL%2BU3V5VJVHhdJ73nvozsxRYv3wVITws3nT24SSEJl%2FAVeF%2BjXicyac0eOLuvj9yctNhYgDBCj3MvrOzmeQ5yviob3xZd00zCzn0%2BS5vNAJckBvyht3vPJMMm%2BVOGNfJRld5Gyomvdmsp4WrD9F%2FmKCWzVaWiTv8DnctmjyzFSII96ZTB7n0cHJCCakq8Nfze%2Be9l3yJG%2F1wc6qnwusV6wS4FvczTZUz5i%2BDSawWvBLA755mJBJ8qTuKq059BsNMYvm36wmAwKxmaxrV%2Fomir4GldKjWtR%2FlDO3E3sJOiJJ7We4SLmgkLx0YD%2Bwz5kxRzU4Gr0RuOPX%2Bedk%2BIp4W6OcNfh8Nmw868GMoR9YE68X3avd%2FYHSokWcxVDVvJuLqqgur%2BwPC2mXg9UK4dXoOonteVWrwKRhlEii%2FXPzBVa%2FRelY5I1RbYChOKTJT680yq2JXtTBrab9eFhp2sQkHf40pqVfz2KgUxyqtx7m3PI4vuRcRdI9Xc15IYfZw1wv7auTc2Y02j2Z67KvEA4%2FzQ1YqD6e3NbbRJf6AVNEkmMsQUAZcBvN7NDKTDAypL2BTruAXvk6vMQ6Lbre%2BUtJdxiKbYv2spGkEdVLPJXOShrGasOa2Y%2FSV01k519PPbXwa9aJQnt9%2B8%2FQvO%2F5j6J4TeueExPvsTTrV7qGSvcP1TuxrG5hnT%2BAhMGuzqHvvUHZ2l%2B6bn6EWcEb0q7cC83Fnwxvf6Tr4tEMKqngO1SECZhK24BAfsn8SLab%2Fnpe2oXuRu%2BPI%2Ftk%2BFm0%2FinKHOuCw2e1cBdbgn%2FRgh2xl7YfxXv%2F8X77L5fOyQGc6MMLrsCZCObQFjzJMs5jcUTIlU%2Feea3d2m86BXlVi9roRDuWJqQhW7K92Xjod9i02BVT6SfPQc%3D&X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Date=20200520T053343Z&X-Amz-SignedHeaders=host&X-Amz-Expires=3599&X-Amz-Credential=ASIASK57DO6VHTEUIZOF%2F20200520%2Fus-west-2%2Fs3%2Faws4_request&X-Amz-Signature=7a495004316b3c809d43880ea782e945fc91664f216a0f5b844064b2047c7b20"

	req, _ := http.NewRequest("GET", url, nil)

	req.Header.Add("Accept", "application/json")
	req.Header.Add("Accept-Encoding", "gzip")
	req.Header.Add("Customer-Session-Id", "test")
	req.Header.Add("User-Agent", "test user agent")
	req.Header.Add("Cache-Control", "no-cache")
	req.Header.Add("Postman-Token", "ddd672c3-ce54-4108-961b-520f896737e5,38bda537-d5e2-488e-a742-9db7e018d8c1")
	req.Header.Add("Host", "content-files-s3-p-ed-usw2.s3.us-west-2.amazonaws.com")
	req.Header.Add("Connection", "keep-alive")
	req.Header.Add("cache-control", "no-cache")

	res, _ := http.DefaultClient.Do(req)

	defer res.Body.Close()

/*
	body, _ := ioutil.ReadAll(res.Body)

	fmt.Println(res)
	fmt.Println(string(body))


	return

	 */

/*
	for {
		time.Sleep(time.Second * 2)
		var buffer []byte = make([]byte, 100)
		n, err:= res.Body.Read(buffer)

		fmt.Printf("read %d, %s, %s\n", n, err,  string(buffer))
	}

	return

 */

	buffReader := bufio.NewReader(res.Body)

	zr, _ := gzip.NewReader(buffReader)

	lineBuffReader := bufio.NewReader(zr)

	for {

		line, err := lineBuffReader.ReadString('\n')

		fmt.Printf("read %s, |||%s\n", string(line) , err)

		time.Sleep(time.Second * 2)
	}


	for{

		var buffer []byte = make([]byte, 100)

		num, err := zr.Read(buffer)

		fmt.Printf("read %d, %s\n", num, string(buffer))


		if err != nil {
			fmt.Printf("error %v\n", err)
		}

		time.Sleep(time.Second * 2)
	}

	for {

		var buffer []byte = make([]byte, 100)

		fmt.Printf("available %d\n", buffReader.Buffered())

		num, err := buffReader.Read(buffer)

		fmt.Printf("read %d, %s\n", num, string(buffer))


		if err != nil {
			fmt.Printf("error %v\n", err)
		}

		time.Sleep(time.Second * 2)
	}

}
