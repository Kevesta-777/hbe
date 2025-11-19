package main

import (
	"bufio"
	"os"

	//"bytes"
	"fmt"
	//"io/ioutil"
	"net/http"
)

func main() {

	if len(os.Args) < 3 {
		fmt.Print("filename & url are missing \n")
		return
	}

	url1 := os.Args[2]

	// nee to rename url & copy link  from postman - DONOT use it from code view .
	//  put url parameter in  "" when calling from cmd line

	//url1 := "https://content-files-s3-p-ed-usw2.s3.us-west-2.amazonaws.com/V2.4/propertycontent.expediacollect.en-US.jsonl.gz?X-Amz-Security-Token=IQoJb3JpZ2luX2VjEDoaCXVzLXdlc3QtMiJHMEUCIQDz4VCup786yGbTRNZNoSdbmSjKliAeGm%2BzN%2B%2FhXFW5CgIgMT6pE8aA81PmhpIixs6isJgVl2JiZ2nRH%2Bztf0%2FtpjAq9gMIIxACGgwxNjA5MjUxODU5NjIiDPWjqxvFWpealWsWRSrTA8vIHyK2VYqvbgls3SMVrFfPOQewKu0JW5SVRJgUrsnTynGd4bNmbHbbDSWeTf1HuDuB5vuAnGG1mq94BnS12PStJ9UdVkQmRTFsghm6s7AHUW6l5%2FM8%2FJ2WDhHdV9fypw1gof85SH%2BbEEWN%2B6okZUBbzNdOFMLgyxfiphgHrs4JO8hjwj3ht1rLJWv9PrctctpDrsHhPxr3RfKBaCaacFAWBd0IcyTLks2n8XrE5UtKGG2xABrsOEpvgZJ8fLZgdwSL1Zj1EEXMPkTXwlW2krj%2Fzrv1kEPbP1ajbHOsy8jcymiSUj6vI0sasTLUwevdrK0svzPY9ACgzsdddwS6QuT8wGhtsBWV0lNm%2BlOjhfDiTblZHN7%2Fc5BJe1gXVyPpFJHHVigWh3beZPVHKz8D4zWhowY296WMLQpEytqw27WoWZOId9EdMwhywCqa93mt3G9yA%2FXrYMjt2nAlDS%2Fh6nPU2hfD6pifFCsQIAiYmjdb6FMCK4czvjJWMlwdesGTH5G5CX%2BgdOD2vgBSTBMeztmdHZMkYUDt5TzQ%2FDenufzxfmpL08Si3qiMzA9YXdwYYJvVU5LX8IoiKSUFJHzWzhuYNopr70g0rrRUtODawB3SqMefMIWS8vkFOu8Bv3RlEIfUHiTon8Rh3D%2FS1h7VeTMzNaWQbKHWQ4BMBDdJWXU76JiubNbTWM2nPqy7sGfzeFglMpKApXfaZTtwHZ0m04CyoXAN0xunWDOBNvZTR10L8xyDt6m2QCRQ3SFUVYBSWN1bZfdaPUnbah64EFEPKCHlHqyEVHY%2FzO13sN%2FCrDSdIDkzZnXC9IFBo9xezkxyslCcfaQRHLphQ2kaM%2F2GayRymdVm%2FJ5z51UBDHpITtD46gIq6SfTPLhJyb9y12S1%2BPQ1F%2Byn0KxM%2FrN2KOkbLbTPvAQUMNzSzUAJVje7NiYfakJUgjHFFBQqwvc%3D&X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Date=20200819T025402Z&X-Amz-SignedHeaders=host&X-Amz-Expires=3599&X-Amz-Credential=ASIASK57DO6VGT5ORU5V%2F20200819%2Fus-west-2%2Fs3%2Faws4_request&X-Amz-Signature=a641b81174b0ed543544b63aabf2322fa5c9db6c0bf832b735412e2d158ef836"
	//url1 := "https://content-files-s3-p-ed-usw2.s3.us-west-2.amazonaws.com/V2.4/propertycontent.expediacollect.en-US.jsonl.gz?X-Amz-Security-Token=IQoJb3JpZ2luX2VjEGwaCXVzLXdlc3QtMiJGMEQCICMrJvjuwM8fV9y2xAzMAlKUAhAFNiVx2XMTn%2BRmqhaQAiBwJJiV5obiNCQSLofDMSg5bx3RfKiP8%2FovU6OcIauNaiqzAwh1EAIaDDE2MDkyNTE4NTk2MiIMk5GyYbnYkplSGsTNKpADwK7i%2BMo4wRWOxLvWIBFZT9a6sw3D67gNrjA3DZl%2FiI5sNZQzcaTgtLUBZJ%2FI9BC6ecBS5VddP7a7U7yabNfIya%2BVfPsopNpaGS0TzPGiG%2FohRLnKjiRwL3KdakTB2WnDPIcRHpFLIStTsgd1XKioP09sCPcLahJEx1Fw%2BAIfiDmbd0ehaWcar2M0fialYosn1Lt1qCF3Anhoixgabu%2BsY9RbVoOKcP%2Bn6aRnxl95RhacePJ7B2O5ip3BxVXpbNGY1iEB7vBzr07C8nJiRmrhcmaaMjcA06kQ7VFXfZhepl7f2q1U9f6KYhUjUmRoAnheok%2FZb%2F%2Fbzmp3hI249E32AGO%2FUVc9EOegBYSiliagdyKk91WvtBH%2FZGhlmH579KcsV3suUK%2BxQ2Hegw%2Fc8Mc6sIDNeoR48hWke1FMTHSNtr8MovCCIxQbGgDDVZ6JeOeGJ91d49PxCTH6lFGTMy9TBNQKFuDfOtka9%2FKjJxxOou%2BBZIlzC0t647KBSMxPPgHmh6g%2BzySwnA6kQOJ7%2FYK1UzCepbmBBjrsAdTXbqwsrjLaNk9wBTcBaIXXrEyFpjyXxx7dUQi12aAP6%2FXmH1RFolzUdRuqXY9P1zPnfDo6mKWqOlwC4hHkGxanSn1eQ6IAyslrUcqzST58%2B1VG1umdeL8V65iwi65%2FQ58ZqfZX7XbwAtqAjrh3iDXxn025NWAGsSfuVJJ1dFH2YL2womIfrj9TBNKiSRMo9SA1VVhN1ubqiH8XQuflXuX4ILY7EHikfY9%2F4uXQgWU5bAi%2BBpmorxmtnWuIhE0D9DDryTUg%2B9kORYjwaSElSoRoK7wZjA%2FND5u72%2BfUXUmoRf7Al17ryUP1XIOK&X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Date=20210218T124536Z&X-Amz-SignedHeaders=host&X-Amz-Expires=3600&X-Amz-Credential=ASIASK57DO6VC3TKRABX%2F20210218%2Fus-west-2%2Fs3%2Faws4_request&X-Amz-Signature=bafb8b2f8d184749cd39345841f9780c09060b0e337f7bcffd447c08e26ba953"
	method := "GET"

	client := &http.Client{
	}
	req, err := http.NewRequest(method, url1, nil)

	if err != nil {
		fmt.Println(err)
	}
	res, err := client.Do(req)
	defer res.Body.Close()


	fileName := os.Args[1]

	file, err := os.Create(fileName)

	if err != nil {
		fmt.Printf("error creating file %s \n", err)
	}

	defer file.Close()

	buffReader := bufio.NewReader(res.Body)

	buffReader.WriteTo(file)
}
