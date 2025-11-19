package main

import (
	"fmt"
	"log"
	"roomres/action/content/migration"
	"roomres/repository"
	"roomres/rrcontext"

	"github.com/joho/godotenv"
)

var (
	repositoryFactory     *repository.RepositoryFactory
	migrationAction *migration.MigrationAction
)

func main() {

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Init()

	migrationAction.ConvertAutocompleteToRapidIds()
}

func Init() {

	fmt.Println("Connecting DB...")
	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()

	profiles := repositoryFactory.CreateProfileRepository().Map(true)

	migrationAction = migration.NewMigrationAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		Profiles: profiles,
		Profile:  profiles[1],

		Request: nil,

		RepositoryFactory: repositoryFactory,
	})
}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}
}
