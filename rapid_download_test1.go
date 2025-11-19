package main

import (
	"fmt"
	"net/http"
	"io/ioutil"
)

func main() {

	url1 := "https://content-files-s3-p-ed-usw2.s3.us-west-2.amazonaws.com/V2.4/propertycontent.expediacollect.en-US.jsonl.gz?X-Amz-Security-Token=IQoJb3JpZ2luX2VjEDoaCXVzLXdlc3QtMiJHMEUCIQDz4VCup786yGbTRNZNoSdbmSjKliAeGm%2BzN%2B%2FhXFW5CgIgMT6pE8aA81PmhpIixs6isJgVl2JiZ2nRH%2Bztf0%2FtpjAq9gMIIxACGgwxNjA5MjUxODU5NjIiDPWjqxvFWpealWsWRSrTA8vIHyK2VYqvbgls3SMVrFfPOQewKu0JW5SVRJgUrsnTynGd4bNmbHbbDSWeTf1HuDuB5vuAnGG1mq94BnS12PStJ9UdVkQmRTFsghm6s7AHUW6l5%2FM8%2FJ2WDhHdV9fypw1gof85SH%2BbEEWN%2B6okZUBbzNdOFMLgyxfiphgHrs4JO8hjwj3ht1rLJWv9PrctctpDrsHhPxr3RfKBaCaacFAWBd0IcyTLks2n8XrE5UtKGG2xABrsOEpvgZJ8fLZgdwSL1Zj1EEXMPkTXwlW2krj%2Fzrv1kEPbP1ajbHOsy8jcymiSUj6vI0sasTLUwevdrK0svzPY9ACgzsdddwS6QuT8wGhtsBWV0lNm%2BlOjhfDiTblZHN7%2Fc5BJe1gXVyPpFJHHVigWh3beZPVHKz8D4zWhowY296WMLQpEytqw27WoWZOId9EdMwhywCqa93mt3G9yA%2FXrYMjt2nAlDS%2Fh6nPU2hfD6pifFCsQIAiYmjdb6FMCK4czvjJWMlwdesGTH5G5CX%2BgdOD2vgBSTBMeztmdHZMkYUDt5TzQ%2FDenufzxfmpL08Si3qiMzA9YXdwYYJvVU5LX8IoiKSUFJHzWzhuYNopr70g0rrRUtODawB3SqMefMIWS8vkFOu8Bv3RlEIfUHiTon8Rh3D%2FS1h7VeTMzNaWQbKHWQ4BMBDdJWXU76JiubNbTWM2nPqy7sGfzeFglMpKApXfaZTtwHZ0m04CyoXAN0xunWDOBNvZTR10L8xyDt6m2QCRQ3SFUVYBSWN1bZfdaPUnbah64EFEPKCHlHqyEVHY%2FzO13sN%2FCrDSdIDkzZnXC9IFBo9xezkxyslCcfaQRHLphQ2kaM%2F2GayRymdVm%2FJ5z51UBDHpITtD46gIq6SfTPLhJyb9y12S1%2BPQ1F%2Byn0KxM%2FrN2KOkbLbTPvAQUMNzSzUAJVje7NiYfakJUgjHFFBQqwvc%3D&X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Date=20200819T025402Z&X-Amz-SignedHeaders=host&X-Amz-Expires=3599&X-Amz-Credential=ASIASK57DO6VGT5ORU5V%2F20200819%2Fus-west-2%2Fs3%2Faws4_request&X-Amz-Signature=a641b81174b0ed543544b63aabf2322fa5c9db6c0bf832b735412e2d158ef836"
	method := "GET"

	client := &http.Client {
	}
	req, err := http.NewRequest(method, url1, nil)

	if err != nil {
		fmt.Println(err)
	}
	res, err := client.Do(req)
	defer res.Body.Close()
	body, err := ioutil.ReadAll(res.Body)

	fmt.Println(string(body))
}