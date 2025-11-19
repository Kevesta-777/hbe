package main

import (
	"flag"
	"fmt"

	"roomres/api/command"
	"roomres/api/config"
	"roomres/api/db"
)

func main() {
	whitelistPtr := flag.String("whitelist", "", "Organization Ids which concatnated by delimiter, to apply whitelist. if ALL, then means all organizations.")
	flag.Parse()
	args := flag.Args()
	if len(args) == 0 {
		fmt.Println("Wrong command")
		return
	}
	fmt.Println("Loading configuration...")
	// Load configuration
	conf := config.LoadConfiguration("./config/config.json")
	fmt.Println("Load completed")

	fmt.Println("Connecting DB...")
	appDB := db.New(conf)
	defer appDB.Close()

	fmt.Println("DB connected")

	if args[0] == "update" {
		fmt.Println("Starting update process...")
		//update user with whitelist
		command.UpdateContacts(appDB, conf, *whitelistPtr)
		fmt.Println("Finished")
	} else {
		fmt.Println("Nothing to do")
	}
}
