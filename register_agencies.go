package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"roomres/repository"
	"roomres/utils"
	"strconv"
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
	//agencies := ReadAgencies("/Users/dmitrymarenkin/Downloads/etg_4.csv")
	//agencies := ReadAgencies("/Users/dmitrymarenkin/Downloads/miles_1.csv")
	//agencies := ReadAgencies("/Users/dmitrymarenkin/Downloads/miles_2.csv")
	//agencies := ReadAgencies("/Users/dmitrymarenkin/Downloads/travelmanagers_20210119.csv")

	//agencies := ReadAgencies("/Users/dmitrymarenkin/Downloads/1000miles_20210120.csv")

	//agencies := ReadAgencies("/Users/dmitrymarenkin/Downloads/1000miles_20210121.csv")

	//agencies := ReadAgencies("/Users/dmitrymarenkin/Downloads/travelmanagers_20210130.csv")

	//agencies := ReadAgencies("/Users/dmitrymarenkin/Downloads/travelmanagers_20210205.csv")

	//agencies := ReadAgencies("/Users/dmitrymarenkin/Downloads/travelmanagers_20210211.csv")

	//agencies := ReadAgencies("/Users/dmitrymarenkin/Downloads/etg_20210225.csv")

	agencies := ReadAgencies("/Users/dmitrymarenkin/Downloads/travelmanagers_20210301.csv")

	ProcessAgencies(agencies)
}

type Agency struct {
	AgencyRecord *repository.Agency
	RootUser     *repository.User

	Users []*repository.User
}

func ProcessAgencies(agencies []*Agency) {

	agencyRepository := factory.CreateAgencyRepository()
	userRepository := factory.CreateUserRepository()

	for _, agency := range agencies {

		fmt.Printf("agency %s \n", agency.AgencyRecord.Email)

		if agency.RootUser != nil {

			if len(userRepository.ListByEmail(agency.RootUser.Email)) > 0 ||
				len(userRepository.ListByUserName(agency.RootUser.Email)) > 0 {

				fmt.Printf("--exiting user %s \n", agency.RootUser.Email)

				continue
			}
		}

		for _, v := range agency.Users {

			if len(userRepository.ListByEmail(v.Email)) > 0 ||
				len(userRepository.ListByUserName(v.Email)) > 0 {

				fmt.Printf("--exiting user %s \n", v.Email)

				continue
			}
		}

		agencyRepository.Save(agency.AgencyRecord)

		if agency.RootUser != nil {
			agency.RootUser.AgencyId = agency.AgencyRecord.Id

			fmt.Printf("user %s \n", agency.RootUser.Email)

			userRepository.Save(agency.RootUser)
		}

		for _, v := range agency.Users {

			v.AgencyId = agency.AgencyRecord.Id

			userRepository.Save(v)
		}

	}
}

func ReadAgencies(fileName string) []*Agency {

	agencies := []*Agency{}

	file, err := os.Open(fileName)
	check(err)

	reader := csv.NewReader(file)
	reader.Comma = '\t'

	tableReader := utils.NewTableReader(0, reader)

	for tableReader.Read() {

		agency := &Agency{AgencyRecord: &repository.Agency{}, RootUser: &repository.User{}}

		agency.AgencyRecord.Status = 0
		agency.AgencyRecord.Name = strings.TrimSpace(tableReader.GetValue("name"))

		agency.AgencyRecord.ProfileId, err = strconv.Atoi(tableReader.GetValue("profile_id"))
		check(err)

		agency.AgencyRecord.AffiliateProfileId, err = strconv.Atoi(tableReader.GetValue("affiliate_profile_id"))
		check(err)

		agency.AgencyRecord.Email = strings.ToLower(strings.TrimSpace(tableReader.GetValue("email")))
		agency.AgencyRecord.Phone = strings.TrimSpace(tableReader.GetValue("phone"))
		agency.AgencyRecord.Address1 = strings.TrimSpace(tableReader.GetValue("address1"))
		agency.AgencyRecord.Address2 = strings.TrimSpace(tableReader.GetValue("address2"))
		agency.AgencyRecord.State = strings.TrimSpace(tableReader.GetValue("state"))
		agency.AgencyRecord.Suburb = strings.TrimSpace(tableReader.GetValue("city"))
		agency.AgencyRecord.PostCode = strings.TrimSpace(tableReader.GetValue("zip"))
		agency.AgencyRecord.Country = strings.TrimSpace(tableReader.GetValue("country"))
		agency.AgencyRecord.CreatedAt = time.Now()
		agency.AgencyRecord.UpdatedAt = time.Now()

		if value, ok := tableReader.CheckValue("internal_code"); ok && strings.TrimSpace(value) != "" {
			agency.AgencyRecord.InternalCode.Valid = true
			agency.AgencyRecord.InternalCode.String = strings.TrimSpace(value)
		}

		emailAddrs := strings.Split(strings.Trim(tableReader.GetValue("email"), ";"), ";")

		rootEmail := strings.ToLower(strings.TrimSpace(emailAddrs[0]))

		if value, ok := tableReader.CheckValue("first_name"); ok && value != "" {

			agency.RootUser.FirstName = strings.TrimSpace(tableReader.GetValue("first_name"))
			agency.RootUser.LastName = strings.TrimSpace(tableReader.GetValue("last_name"))
			agency.RootUser.Email = rootEmail
			agency.RootUser.UserName = rootEmail
			agency.RootUser.Phone = strings.TrimSpace(tableReader.GetValue("phone"))
			agency.RootUser.Role = repository.ROLE_AGENT_ADMIN
			agency.RootUser.Password = "$2y$10$rr.WIuvGjAKB9ZsjdzJBtuiK4tg2DrGWQhIbNhh6ugDLZBiibD9OO" //Test67543 //"$2y$10$4xwN3cYVutN36OlvDx4ssO2Uys3i9HIL0uwGgJ0.sJQ8Qk3RQX71." //TestTest
			agency.RootUser.UserSettings = &repository.UserSettings{}
			agency.RootUser.UserDetails = &repository.UserDetails{}
			agency.RootUser.CreatedAt = time.Now()
			agency.RootUser.UpdatedAt = time.Now()

			if len(emailAddrs) > 0 {

				for i, v := range emailAddrs {

					if i > 0 {

						user := &repository.User{}

						userEmail := strings.TrimSpace(v)

						user.FirstName = fmt.Sprintf("%s %d", strings.TrimSpace(tableReader.GetValue("first_name")), i+1)
						user.LastName = strings.TrimSpace(tableReader.GetValue("last_name"))
						user.Email = strings.ToLower(strings.TrimSpace(userEmail))
						user.UserName = strings.ToLower(strings.TrimSpace(userEmail))
						user.Phone = strings.TrimSpace(tableReader.GetValue("phone"))
						user.Role = repository.ROLE_AGENT_ADMIN
						user.Password = "$2y$10$rr.WIuvGjAKB9ZsjdzJBtuiK4tg2DrGWQhIbNhh6ugDLZBiibD9OO" //Test67543 //"$2y$10$4xwN3cYVutN36OlvDx4ssO2Uys3i9HIL0uwGgJ0.sJQ8Qk3RQX71." //TestTest
						user.UserSettings = &repository.UserSettings{}
						user.UserDetails = &repository.UserDetails{}
						user.CreatedAt = time.Now()
						user.UpdatedAt = time.Now()

						agency.Users = append(agency.Users, user)

					}
				}
			}

			userIndex := 1

			for true {

				userFirstName, _ := tableReader.CheckValue(fmt.Sprintf("first_name_%d", userIndex))
				userLastName, _ := tableReader.CheckValue(fmt.Sprintf("last_name_%d", userIndex))
				userPhone, _ := tableReader.CheckValue(fmt.Sprintf("phone_%d", userIndex))
				userEmail, _ := tableReader.CheckValue(fmt.Sprintf("email_%d", userIndex))

				userFirstName = strings.TrimSpace(userFirstName)
				userLastName = strings.TrimSpace(userLastName)
				userPhone = strings.TrimSpace(userPhone)
				userEmail = strings.ToLower(strings.TrimSpace(userEmail))

				if userFirstName == "" || userLastName == "" || userPhone == "" || userEmail == "" {
					break
				}

				user := &repository.User{}

				user.FirstName = userFirstName
				user.LastName = userLastName
				user.Email = userEmail
				user.UserName = userEmail
				user.Phone = userPhone
				user.Role = repository.ROLE_AGENT_ADMIN
				user.Password = "$2y$10$rr.WIuvGjAKB9ZsjdzJBtuiK4tg2DrGWQhIbNhh6ugDLZBiibD9OO" //Test67543 //"$2y$10$4xwN3cYVutN36OlvDx4ssO2Uys3i9HIL0uwGgJ0.sJQ8Qk3RQX71." //TestTest
				user.UserSettings = &repository.UserSettings{}
				user.UserDetails = &repository.UserDetails{}
				user.CreatedAt = time.Now()
				user.UpdatedAt = time.Now()

				agency.Users = append(agency.Users, user)

				userIndex++
			}

		} else {

			agency.RootUser = nil
		}

		agencies = append(agencies, agency)

		fmt.Printf("%v \n", agency)
	}

	return agencies
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}
