package main

import (
	"fmt"
	"github.com/joho/godotenv"
	"roomres/action/zoho"
	"roomres/repository"
	"roomres/rrcontext"
)

func initEnvVars() {
	err := godotenv.Load()
	if err != nil {
		fmt.Printf("Error loading .env file")
	}
}

func main() {
	initEnvVars()

	zohoAction := zoho.NewZohoAction(&rrcontext.Context{
		RepositoryFactory: repository.NewRepositoryFactoryWithDefaults(),
	})

	fmt.Println("Processing promos for the following view IDs:")
	for _, v := range zohoAction.ZohoPromoViews {
		fmt.Print("%+v\n", v)
	}

	zohoAction.ApplyAllZohoPromoViews()

	//zohoAction.SaveFlatAmountZohoPromoToRRDB()
	//zohoAction.SaveFixedRateZohoPromoToRRDB()
}
