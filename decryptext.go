package main

import (
	"fmt"
	"github.com/joho/godotenv"
	"os"
	"roomres/utils"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Print("Error loading .env file")
	}
	fmt.Print(utils.DecryptText(os.Args[1]))
}
