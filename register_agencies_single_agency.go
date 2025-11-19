package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"roomres/repository"
	"roomres/utils"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

var (
	factory *repository.RepositoryFactory
)

func main() {

	/*
		arr1 := []string{"w1111", "w5555", "w6666"}
		arr2 := []string{"w11113", "w55552", "w6666"}

		From(arr1).Union(From(arr2)).ToSlice(&arr1)

		fmt.Printf("union %v\n", arr1)
	*/

	/*
		agencies := ReadAgencies("file name")

		for _, agency := range agencies {

		}
	*/

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	factory = repository.NewRepositoryFactoryWithDefaults()

	//agencies := ReadAgencies("/Users/dmitrymarenkin/Downloads/westa2.csv")
	//agencies := ReadAgencies("/Users/dmitrymarenkin/Downloads/mast.csv")
	//agencies := ReadAgencies("/Users/dmitrymarenkin/Downloads/mast_outstanding.csv")

	//agencies := ReadAgencies("/Users/dmitrymarenkin/Downloads/mast_test.csv")
	//agencies := ReadAgencies("/Users/dmitrymarenkin/Downloads/etg.csv")
	//agencies := ReadAgencies("/Users/dmitrymarenkin/Downloads/etg_3.csv")
	//agency := ReadAgents("/Users/dmitrymarenkin/Downloads/etg_4.csv")
	//agents := ReadAgents("/Users/dmitrymarenkin/Downloads/archer_agents.csv")
	agents := ReadAgents("/Users/dmitrymarenkin/Downloads/archer_agents_test.csv")

	ProcessAgents(6299, agents)
}

func ProcessAgents(agencyId int, agents []*repository.User) {

	userRepository := factory.CreateUserRepository()

	for i, v := range agents {

		v.AgencyId = agencyId

		fmt.Printf("user %d %s \n", i, v.Email)

		userRepository.Save(v)
	}
}

func ReadAgents(fileName string) []*repository.User {

	users := []*repository.User{}

	file, err := os.Open(fileName)
	check(err)

	reader := csv.NewReader(file)
	reader.Comma = '\t'

	tableReader := utils.NewTableReader(0, reader)

	for tableReader.Read() {

		user := &repository.User{}

		userEmail := strings.TrimSpace(tableReader.GetValue("email"))

		user.FirstName = tableReader.GetValue("first_name")
		user.LastName = tableReader.GetValue("last_name")
		user.Email = strings.ToLower(userEmail)
		user.UserName = strings.ToLower(userEmail)
		user.Phone = tableReader.GetValue("phone")
		user.Role = repository.ROLE_AGENT
		user.Status = 2                                                                // invited
		user.Password = "$2y$10$rr.WIuvGjAKB9ZsjdzJBtuiK4tg2DrGWQhIbNhh6ugDLZBiibD9OO" //Test67543 //"$2y$10$4xwN3cYVutN36OlvDx4ssO2Uys3i9HIL0uwGgJ0.sJQ8Qk3RQX71." //TestTest
		user.UserSettings = &repository.UserSettings{}
		user.UserDetails = &repository.UserDetails{}
		user.PermissionObject = &repository.PermissionObject{Permissions: []int{}}
		user.LoyaltyTierLevelId = 1
		user.LoyaltyTierLevelDate = time.Now().UTC()
		user.CreatedAt = time.Now()
		user.UpdatedAt = time.Now()

		users = append(users, user)

		fmt.Printf("%v \n", user)
	}

	return users
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}
