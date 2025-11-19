package main

import (
	"fmt"
	"os"
	"time"

	"roomres/hoteldataimport/config"
	"roomres/hoteldataimport/db"
	"roomres/hoteldataimport/hb"
	"roomres/hoteldataimport/utils"
)

func main() {
	if len(os.Args) == 1 {
		fmt.Printf(`"Wrong input\nAvailable params : country | hotel | destination | acommodation | board | 
		category | chain | currency | facility | facilitygroup | facilitytypology | issue | language | 
		promotion | room | segment | terminal | imagetype | groupcategory | ratecomment | ratecommentdetail"`)
		return
	}
	param := os.Args[1]
	if param != "country" && param != "hotel" && param != "destination" && param != "accommodation" && param != "board" &&
		param != "category" && param != "chain" && param != "currency" && param != "facility" && param != "facilitygroup" &&
		param != "facilitytypology" && param != "issue" && param != "language" && param != "promotion" && param != "room" &&
		param != "segment" && param != "terminal" && param != "imagetype" && param != "groupcategory" && param != "ratecomment" &&
		param != "ratecommentdetail" {
		fmt.Printf("Wrong input\nAvailable params : country | hotel | destination ")
		return
	}

	// Load configuration
	conf := config.LoadConfiguration("./config/config.json")

	appDB := db.New(conf)

	appDB.AutoMigrate(
		//gta tables
		&hb.HB_Hotel{},
		&hb.HB_Country{},
		&hb.HB_Destination{},
		&hb.HB_Accommodation{},
		&hb.HB_Board{},
		&hb.HB_Category{},
		&hb.HB_Chain{},
		&hb.HB_Currency{},
		&hb.HB_Facility{},
		&hb.HB_FacilityGroup{},
		&hb.HB_FacilityTypology{},
		&hb.HB_Issue{},
		&hb.HB_Language{},
		&hb.HB_Promotion{},
		&hb.HB_Room{},
		&hb.HB_Segment{},
		&hb.HB_Terminal{},
		&hb.HB_ImageType{},
		&hb.HB_GroupCategory{},
		&hb.HB_RateComment{},
		&hb.HB_RateCommentDetail{},
	)

	//hbClient := hb.InitClient(appDB, "h55jva9hu38jkpgc3xgk8ges", "vxMbEBDBAx")
	hbClient := hb.InitClient(appDB, conf.Hb.ApiKey, conf.Hb.ApiSecret)

	if param == "country" {
		//Init country data
		total, err := hbClient.GetTotalCountryCount()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}
		fmt.Printf("Total Country Count : %d\n", total)
		respData, err := hbClient.GetCountries(1, total)
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}
		err = hbClient.SaveCountriesIntoDB(respData)
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("Country data saved successfully\n")
	} else if param == "hotel" {
		lastUpdateTime := ""
		if len(os.Args) >= 3 {
			lastUpdateTime = os.Args[2]
		}
		//Init hotel data
		total, err := hbClient.GetTotalHotelCount(lastUpdateTime)
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}
		fmt.Printf("Total Hotel Count : %d\n", total)

		//1 group is 100 counts
		groupCount := total/100 + 1
		groups := []*hb.SearchRequest{}
		for i := 0; i < groupCount; i++ {
			groups = append(groups, &hb.SearchRequest{
				From:           i*100 + 1,
				To:             (i + 1) * 100,
				LastUpdateTime: lastUpdateTime,
			})
		}
		err = SendSearchRequests(hbClient, groups)
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}
		fmt.Printf("Hotel data saved successfully\n")
	} else if param == "destination" {
		//Init country data
		total, err := hbClient.GetTotalDestinationCount()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}
		fmt.Printf("Total Destination Count : %d\n", total)

		groupCount := total/500 + 1
		for i := 0; i < groupCount; i++ {
			respData, err := hbClient.GetDestinations(i*500+1, (i+1)*500)
			if err != nil {
				fmt.Printf("Error = %s\n", err)
				return
			}
			err = hbClient.SaveDestinationsIntoDB(respData)
			if err != nil {
				fmt.Printf("Error = %s\n", err)
				return
			}
		}

		fmt.Printf("Destination data saved successfully\n")
	} else if param == "accommodation" {
		respData, err := hbClient.GetAccommodations(1, 1000)
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}
		err = hbClient.SaveAccommodationsIntoDB(respData)
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("Accommodation data saved successfully\n")
	} else if param == "facility" {
		respData, err := hbClient.GetFacilities(1, 1000)
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}
		err = hbClient.SaveFacilitiesIntoDB(respData)
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("Facilities data saved successfully\n")
	} else if param == "facilitygroup" {
		respData, err := hbClient.GetFacilityGroups(1, 1000)
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}
		err = hbClient.SaveFacilityGroupsIntoDB(respData)
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("FacilityGroups data saved successfully\n")
	} else if param == "facilitytypology" {
		respData, err := hbClient.GetFacilityTypologies(1, 1000)
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}
		err = hbClient.SaveFacilityTypologiesIntoDB(respData)
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("FacilityTypologies data saved successfully\n")
	} else if param == "imagetype" {
		respData, err := hbClient.GetImageTypes(1, 1000)
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}
		err = hbClient.SaveImageTypesIntoDB(respData)
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("ImageTypes data saved successfully\n")
	} else if param == "category" {
		respData, err := hbClient.GetCategories(1, 1000)
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}
		err = hbClient.SaveCategoriesIntoDB(respData)
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("Categories data saved successfully\n")
	} else if param == "room" {
		//Init country data
		total, err := hbClient.GetTotalRoomCount()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}
		fmt.Printf("Total Room Count : %d\n", total)

		groupCount := total/500 + 1
		for i := 0; i < groupCount; i++ {
			respData, err := hbClient.GetRooms(i*500+1, (i+1)*500)
			if err != nil {
				fmt.Printf("Error = %s\n", err)
				return
			}
			err = hbClient.SaveRoomsIntoDB(respData)
			if err != nil {
				fmt.Printf("Error = %s\n", err)
				return
			}
		}

		fmt.Printf("Rooms data saved successfully\n")
	}
}

func SendSearchRequests(hbClient *hb.HBClient, searchRequests []*hb.SearchRequest) error {

	//var requestChannel chan *AvailabilityResponse = make(chan *AvailabilityResponse)
	closableChannel := utils.NewClosableChannel()

	var responses []*hb.ProcessResponse

	var i int = 0
	var maxBatches int = 5 //parallel maximum threads

	for i < maxBatches {
		go ProcessRequestChannel(closableChannel, hbClient, searchRequests[i])
		i++
	}

	for len(responses) < len(searchRequests) {

		exit := false

		select {
		case response := <-closableChannel.Channel:
			responses = append(responses, response.(*hb.ProcessResponse))
		case <-time.After(time.Second * 270):
			exit = true
			closableChannel.Close()
			break
		}

		if exit {
			break
		}

		if i < len(searchRequests) {
			go ProcessRequestChannel(closableChannel, hbClient, searchRequests[i])
			i++
		}
	}

	return nil
}

func ProcessRequestChannel(closableChannel *utils.ClosableChannel, hbClient *hb.HBClient, searchRequest *hb.SearchRequest) {
	err := hbClient.ProcessHotels(searchRequest)

	closableChannel.Execute(func(channel chan interface{}) {
		if err != nil {
			channel <- &hb.ProcessResponse{
				Result: err.Error(),
			}
		} else {
			channel <- &hb.ProcessResponse{
				Result: "Success",
			}
		}
	})
}
