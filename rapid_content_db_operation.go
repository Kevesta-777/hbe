package main

import (
	"fmt"
	"log"
	"os"
	"roomres/repository"

	"github.com/joho/godotenv"
)

var (
	factory *repository.RepositoryFactory
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	if len(os.Args) < 2 {
		fmt.Print("table name is missing \n")
		return
	}

	//tableName := os.Args[1]

	factory = repository.NewRepositoryFactoryWithDefaults()

	commonRepository := factory.CreateCommonRepository()

	/*
		tableDdl := commonRepository.GenerateTableDDL("autocomplete")

		fmt.Println(tableDdl)

		return

	*/

	/*
		//commonRepository.CloneTable("autocomplete", "autocomplete_tmp")
		commonRepository.CloneTable("activepropertylist", "activepropertylist_tmp")
		commonRepository.CloneTable("regioneanhotelidmapping", "regioneanhotelidmapping_tmp")
		commonRepository.CloneTable("trainmetrostationcoordinateslist", "trainmetrostationcoordinateslist_tmp")
		commonRepository.CloneTable("parentregionlist", "parentregionlist_tmp")
		commonRepository.CloneTable("regioncentercoordinateslist", "regioncentercoordinateslist_tmp")
		commonRepository.CloneTable("airportcoordinateslist", "airportcoordinateslist_tmp")
		commonRepository.CloneTable("pointsofinterestcoordinateslist", "pointsofinterestcoordinateslist_tmp")

		return

	*/

	//commonRepository.RenameTable("activepropertylist_b_20210506", "activepropertylist_tmp")

	tablesToDeploy := []*repository.DeployTable{
		{LiveName: "activepropertylist", TmpName: "activepropertylist_tmp", BackupName: "activepropertylist_b_20240525"},
		{LiveName: "autocomplete", TmpName: "autocomplete_tmp", BackupName: "autocomplete_b_20240525"},
		{LiveName: "regioneanhotelidmapping", TmpName: "regioneanhotelidmapping_tmp", BackupName: "regioneanhotelidmapping_b_20240525"},
		{LiveName: "trainmetrostationcoordinateslist", TmpName: "trainmetrostationcoordinateslist_tmp", BackupName: "trainmetrostationcoordinateslist_b_20240525"},
		{LiveName: "parentregionlist", TmpName: "parentregionlist_tmp", BackupName: "parentregionlist_b_20240525"},
		{LiveName: "regioncentercoordinateslist", TmpName: "regioncentercoordinateslist_tmp", BackupName: "regioncentercoordinateslist_b_20240525"},
		{LiveName: "airportcoordinateslist", TmpName: "airportcoordinateslist_tmp", BackupName: "airportcoordinateslist_b_20240525"},
		{LiveName: "pointsofinterestcoordinateslist", TmpName: "pointsofinterestcoordinateslist_tmp", BackupName: "pointsofinterestcoordinateslist_b_20240525"},
	}

	/*

		tablesToDeploy := []*repository.DeployTable{
			{LiveName:"hotelprovidermapping", TmpName:"hotelprovidermapping_tmp", BackupName:"hotelprovidermapping_b_20210712"},
		}
	*/

	commonRepository.DeployTables(tablesToDeploy)

	//commonRepository.RollbackTables(tablesToDeploy)

	//;
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}
