package main

import (
	"fmt"
	"os"
	roomresutils "roomres/utils"
	"time"
)

func main() {

	fmt.Println("api key:", os.Args[1])
	fmt.Println("secret key:", os.Args[2])

	fmt.Println("key:", roomresutils.GetSHA256Hash(fmt.Sprintf("%s%s%d", os.Args[1], os.Args[2], time.Now().Unix())))
}
