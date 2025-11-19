package main

import (
	"roomres/hoteldataimport/bookingcom"
	"roomres/hoteldataimport/config"
	"roomres/hoteldataimport/db"
)

func main() {
	conf := config.LoadConfiguration("./config/config.json")

	appDB := db.New(conf)

	appDB.AutoMigrate(
		//gta tables
		&bookingcom.Bookingcom_Hotel{},
	)

	bookingClient := bookingcom.InitClient(appDB, "YW55dGhpbmdlbHNldHJhdmVsOkh1eW50NzhoeW4x")

	bookingClient.ProcessHotels()
}
