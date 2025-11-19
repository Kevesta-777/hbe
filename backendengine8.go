package main

import (
	"fmt"
	"github.com/jinzhu/gorm"
	"github.com/joho/godotenv"
	"log"
	"roomres/action"
	"roomres/api/config"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	//"roomres/api/db"
)

var (
	repositoryFactory    *repository.RepositoryFactory
	repositoryFactoryLog *repository.RepositoryFactory

	// agencyAction              *action.AgencyAction
	// loyaltyAction             *loyalty.LoyaltyAction
	// transferAction            *action.TransferAction
	// bookingAction             *action.BookingAction
	// bdAction                  *bd.BdAction
	// systemReportAction        *action.SystemReportAction
	// derbyAction               *action.DerbyAction
	// itineraryTickerAction     *action.ItineraryTickerAction
	// itineraryAction           *action.ItineraryAction
	// attractionAction          *attraction.AttractionAction
	// paymentAction         	  *action.PaymentAction
	payableInvoiceGroupAction *action.PayableInvoiceGroupAction
	appDB                     *gorm.DB
	conf                      *config.Config
)

func main() {

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Init()

	//payableInvoiceGroupAction.PreparePOAInvoiceGroup(496, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	//return

	//payableInvoiceGroupAction.CreatePayableInvoiceGroup(2)
	//payableInvoiceGroupAction.CreatePayableInvoiceGroup(1)

	// 8541, 8596, 12061, 8534, 8602, 468, 3086, 1153, 203, 2547, 1039
	//  12520, 4933,  1734, 12696, 35,  9700, 832, 13139, 1866, 11028,  2594 (test), 13938, 11020, 265, 2954, 1284, 2556
	//  11050, 2554, 555, 9700,  14110, 8159, 14351, 6154, 9697, 11294, 15179, 2955, 15318, 933, 8197, 948, 15189

	//payableInvoiceGroupAction.PreparePOAInvoiceGroup(2594, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	// 5800  - temp for one booking 811266
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(5800, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	//15189
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(15189, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	//948
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(948, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	//8197
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(8197, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	//933
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(933, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	//15318
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(15318, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	//2955
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(2955, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	//15179
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(15179, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	//11294

	payableInvoiceGroupAction.PreparePOAInvoiceGroup(11294, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(9697, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	// intenal
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(6154, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(13938, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	//temp 6769
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(6769, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	payableInvoiceGroupAction.PreparePOAInvoiceGroup(14351, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	payableInvoiceGroupAction.PreparePOAInvoiceGroup(8159, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	payableInvoiceGroupAction.PreparePOAInvoiceGroup(14110, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	payableInvoiceGroupAction.PreparePOAInvoiceGroup(9700, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	payableInvoiceGroupAction.PreparePOAInvoiceGroup(555, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	payableInvoiceGroupAction.PreparePOAInvoiceGroup(11050, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(2554, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	payableInvoiceGroupAction.PreparePOAInvoiceGroup(2556, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	payableInvoiceGroupAction.PreparePOAInvoiceGroup(1284, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	payableInvoiceGroupAction.PreparePOAInvoiceGroup(2954, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	payableInvoiceGroupAction.PreparePOAInvoiceGroup(265, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	payableInvoiceGroupAction.PreparePOAInvoiceGroup(11020, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	payableInvoiceGroupAction.PreparePOAInvoiceGroup(11028, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	payableInvoiceGroupAction.PreparePOAInvoiceGroup(1866, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	payableInvoiceGroupAction.PreparePOAInvoiceGroup(13139, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	payableInvoiceGroupAction.PreparePOAInvoiceGroup(832, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	payableInvoiceGroupAction.PreparePOAInvoiceGroup(9700, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	payableInvoiceGroupAction.PreparePOAInvoiceGroup(35, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	payableInvoiceGroupAction.PreparePOAInvoiceGroup(12452, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	payableInvoiceGroupAction.PreparePOAInvoiceGroup(1039, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(2547, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(203, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(1153, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(3086, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(468, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(8602, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(8534, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(12061, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(8596, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(8541, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	payableInvoiceGroupAction.PreparePOAInvoiceGroup(12520, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(4933, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(12696, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(1734, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(7088, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(1767, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(9953, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(9954, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(727, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(5387, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(895, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(898, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(9704, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(12060, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(229, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(9716, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(11975, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(5996, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(9736, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(11014, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(11004, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(176, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(5018, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(2301, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(1381, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(2298, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(5075, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(8300, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(496, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(1244, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	payableInvoiceGroupAction.PreparePOAInvoiceGroup(2425, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(8, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(1761, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(2000, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(1806, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(4186, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(5725, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(9725, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	// orbit
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(965, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(3692, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(969, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(968, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(967, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(966, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(5542, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))
	payableInvoiceGroupAction.PreparePOAInvoiceGroup(833, utils.ConvertISOStringToDateYYYMMDD("2024-11-11"))

	// 965, 3692, 969, 968, 967, 966, 5542, 833

	//1806, 4186
	//1761,  2000

	//

	fmt.Println("qqq2")
}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}

	//appDB.Close()
}

func Init() {

	conf = config.LoadConfiguration("./config/config.json")
	fmt.Println("Config Load completed")

	fmt.Println("Connecting DB...")
	//appDB = db.New(conf)

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()
	// repositoryFactoryLog := repository.NewRepositoryFactoryByName("LOG")
	// profileRepository := repositoryFactory.CreateProfileRepository()
	// profile := profileRepository.Get(1, true)

	payableInvoiceGroupAction = action.NewPayableInvoiceGroupAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		//Profiles: profiles,
		// Profile: profile,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})
	return
}
