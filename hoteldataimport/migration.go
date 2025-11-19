package main

import (
	"roomres/hoteldataimport/agoda"
	"roomres/hoteldataimport/config"
	"roomres/hoteldataimport/db"
	"roomres/hoteldataimport/gta"
	"roomres/hoteldataimport/hb"
	"roomres/hoteldataimport/hoteldo"
	"roomres/hoteldataimport/ta"
)

func main1() {
	conf := config.LoadConfiguration("./config/config.json")
	appDB := db.New(conf)
	//m := gormigrate.New(appDB, gormigrate.DefaultOptions, []*gormigrate.Migration{})
	// you migrations here
	appDB.AutoMigrate(
		//hb tables
		&hb.HB_Hotel{},
		&hb.HB_Country{},
		&hb.HB_Destination{},
		//agoda tables
		&agoda.AGODA_Continent{},
		&agoda.AGODA_Country{},
		&agoda.AGODA_City{},
		&agoda.AGODA_Area{},
		&agoda.AGODA_Hotel{},
		&agoda.AGODA_Language{},
		&agoda.AGODA_Code{},
		&agoda.AGODA_HotelChain{},
		&agoda.AGODA_HotelBrand{},
		&agoda.AGODA_State{},
		&agoda.AGODA_Benefit{},
		//hoteldo tables
		&hoteldo.HotelDO_Destination{},
		&hoteldo.HotelDO_AvailabilityStatus{},
		&hoteldo.HotelDO_Meal{},
		&hoteldo.HotelDO_Country{},
		&hoteldo.HotelDO_City{},
		&hoteldo.HotelDO_HotelComplete{},
		&hoteldo.HotelDO_Hotel{},
		//ta tables
		&ta.TA_City{},
		&ta.TA_Vendor{},
		&ta.TA_MealPlan{},
		&ta.TA_MealType{},
		//gta tables
		&gta.Gta_Country{},
		&gta.Gta_Currency{},
		&gta.Gta_City{},
		&gta.Gta_Area{},
		&gta.Gta_Hotel{},
	)
}
