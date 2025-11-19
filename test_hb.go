package main

import (
	"fmt"
	roomresutils "roomres/utils"
	"time"
)

func main() {

	fmt.Println(roomresutils.GetSHA256Hash(fmt.Sprintf("%s%s%d", "api key", "secret key", time.Now().Unix())))
}
