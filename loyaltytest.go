package main

import (
	"fmt"
	loyalty2 "roomres/model/loyalty"

	"roomres/action"
	"roomres/action/loyalty"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"time"

	"github.com/joho/godotenv"

	"log"
)

var (
	repositoryFactory *repository.RepositoryFactory

	loyaltyAction           *loyalty.LoyaltyAction
	userTransactionAction   *action.UserTransactionAction
	bookingAction           *action.BookingAction
	itineraryAction         *action.ItineraryAction
	providerInventoryAction *action.ProviderInventoryAction
)

func main() {

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Init()

	response := loyaltyAction.GetLoyaltyDashboard(&loyalty2.DashboardRequest{AgencyId: 7860, UserId: 70175})

	fmt.Println(response.Dashboard.UserInfo.NextGoal, "|", response.Dashboard.UserInfo.NextGoalNotes)

	return

	loyaltyAction.ApplyLoyaltyTierChanges()
	loyaltyAction.ApplyBehaviouralTierChanges()
	loyaltyAction.ApplyBookingsToNextTierChanges()

	//loyaltyAction.CalculateManualConfirmedBooking()

	//ChargeItineraries()

	//TestProviderRules()

	//RunEarningProcess()

	//TransferPoints()

	//GetLoyaltyINfo()

	//RefreshLoyaltyStatus()

	//Test1()

	//RunTierManagementProcess()

	//RunEarningProcessTest()
	//RunEarningProcess()
	//RunRefundProcess()

	//TestBookingScope()

	//TestEarningProcess()

	//TestRefund()
	//TestCharge()
	//TestLoyaltyStatus()
	//TestEarnings()
}

type ProviderInventory struct {
	LowestRateValue float32
	ProviderIdValue int
}

func (m *ProviderInventory) LowestRate() float32 {
	return m.LowestRateValue
}

func (m *ProviderInventory) ProviderId() int {
	return m.ProviderIdValue
}

func TestProviderRules() {

	inventory := []*ProviderInventory{
		{ProviderIdValue: 7, LowestRateValue: 25.0},
		{ProviderIdValue: 5, LowestRateValue: 2.0},
		{ProviderIdValue: 3, LowestRateValue: 10.0},
	}

	inventory_ := []model.IProviderInventory{}

	for _, v := range inventory {
		inventory_ = append(inventory_, v)
	}

	inventory_ = providerInventoryAction.SortSupportingProviderInventory(1, 6, inventory_)

	inventory = []*ProviderInventory{}

	for _, v := range inventory_ {
		inventory = append(inventory, v.(*ProviderInventory))
	}

	for _, v := range inventory {
		fmt.Printf("\n -- %v ", *v)
	}
}

func ChargeItineraries() {

	//25737 ,24986, 25645, 25310, 25703, 25270, 25601, 25148, 25647, 25711, 25422, 25426

	itineraryAction.ChargeByItineraryId(2323, 25426)

}

func GetLoyaltyINfo() {

	b := loyaltyAction.GetUserLoyaltyInfo(&model.LoyaltyInfoRequest{AgencyId: 4, UserId: 1824})

	fmt.Printf("%v %v %v \n", b.LoyaltyPoints, b.PendingLoyaltyPoints, b.PointsToAmountRatio)

	//1951 4877

	//b = loyaltyAction.GetUserLoyaltyInfo(&model.LoyaltyInfoRequest{AgencyId: 1951, UserId: 4822})

	//fmt.Printf("%v %v \n", b.LoyaltyPoints, b.PendingLoyaltyPoints)

	//4822
}

func RefreshLoyaltyStatus() {

	loyaltyAction.RefreshLoyaltyStatus()
}

func Test1() {

	loyaltyAction.GenerateAllEarnings(97, 6946)
}

func TransferPoints() {

	//4906;381
	//6969;1443
	//9563;1443
	//226,135
	//3795,1860
	//13385,2387
	//5008,2000
	//2944,1375
	//12719,3911

	//14988,380
	//491,291
	//3804,1857
	//10705,3220
	//10080,3220
	//10395,3925
	//21894,6299
	//14777,1767
	//14635,3911

	//13446,5132
	//59292,5128
	//1396,565
	//2505,1138
	//55016,8369
	//12719,5134
	//56421,2425
	//75803,1244

	loyaltyAction.TransferPointsAgentRelocationById(75803, 1244)

}

func RunTierManagementProcess() {

	loyaltyAction.ManageUserTiersByUserId(5515)
	loyaltyAction.ManageUserTiersByUserId(7392)

}

func RunEarningProcess() {

	loyaltyAction.CalculatePoints(&model.EarningCalculationContext{ContextDate: utils.GetCurrentLocalCompanyTime()})

	//loyaltyAction.CalculatePointsPerProfile(1, &model.EarningCalculationContext{ContextDate: utils.GetCurrentLocalCompanyTime()})
}

func RunEarningProcessTest() {

	loyaltyAction.CalculatePointsPerBookingById(381947, utils.GetCurrentLocalCompanyTime())

	loyaltyAction.CalculatePointsPerBookingById(381762, utils.GetCurrentLocalCompanyTime())
	loyaltyAction.CalculatePointsPerBookingById(381760, utils.GetCurrentLocalCompanyTime())
	loyaltyAction.CalculatePointsPerBookingById(381759, utils.GetCurrentLocalCompanyTime())
	loyaltyAction.CalculatePointsPerBookingById(381757, utils.GetCurrentLocalCompanyTime())
}

func RunEarningProcess1() {

	loyaltyTierRepository := repositoryFactory.CreateLoyaltyTierRepository()

	agencyIds := []int{4}

	for _, v := range agencyIds {

		loyaltyTiers := loyaltyTierRepository.ListByProfileAndAgency(1, v, 0)

		fmt.Printf("--%v \n", *loyaltyTiers[0])

		context := &model.EarningCalculationContext{ContextDate: utils.GetCurrentLocalCompanyTime()}

		loyaltyAction.CalculatePointsPerAccountLoyaltyTier(loyaltyTiers[0], context)

	}

}

func RunRefundProcess() {

	userTransactionAction.RefundBookingById(123272)
}

func TestBookingScope() {

	/*
		bookingAction.PreserveBookingLoyaltyScope(&model.BookingScopeRequest{
			BookingIds: []int{71853},
		})

		bookingAction.PreserveBookingLoyaltyScope(&model.BookingScopeRequest{
			BookingIds: []int{71852},
		})

		bookingAction.PreserveBookingLoyaltyScope(&model.BookingScopeRequest{
			BookingIds: []int{71851},
		})

		bookingAction.PreserveBookingLoyaltyScope(&model.BookingScopeRequest{
			BookingIds: []int{71850},
		})

		bookingAction.PreserveBookingLoyaltyScope(&model.BookingScopeRequest{
			BookingIds: []int{71849},
		})

		bookingAction.PreserveBookingLoyaltyScope(&model.BookingScopeRequest{
			BookingIds: []int{71848},
		})*/

	/*
		71853
		71852
		71851
		71850
		71849
		71848

	*/
}

func TestEarningProcess() {

	loyaltyAction.CalculatePoints(&model.EarningCalculationContext{ContextDate: time.Date(2019, 1, 31, 0, 0, 0, 0, utils.GetCompanyLocation())})
}

func TestRefund() {

	response := userTransactionAction.Refund(&model.UserTransactionRefundRequest{
		AgencyId: 1,
		UserId:   107,
		Amount:   50.0,

		ObjectType: repository.UserTransactionObjectTypeBooking,
		ObjectId:   71853,
	})

	fmt.Printf("%v \n", response)

}

func TestCharge() {

	response := userTransactionAction.Charge(&model.UserTransactionRequest{

		AgencyId: 1,
		UserId:   107,

		Items: func() []*model.UserTransactionItem {

			return []*model.UserTransactionItem{

				{

					ObjectType: repository.UserTransactionObjectTypeBooking,
					ObjectId:   1111,

					Amount: 100.4,
				},

				{

					ObjectType: repository.UserTransactionObjectTypeBooking,
					ObjectId:   2222,

					Amount: 103.4,
				},
			}

		}(),

		TotalAmount: 1000.20,
		PointsToUse: 11000.0,
	})

	userTransactionAction.ActivateTransactions(response)

	/*

		AgencyId int
		UserId   int

		ObjectType repository.UserTransactionObjectType
		ObjectId   int

		Amount       float32
		PointsAmount float32

	*/

}

func TestLoyaltyStatus() {

	response := loyaltyAction.GetUserLoyaltyInfo(&model.LoyaltyInfoRequest{
		AgencyId:       1,
		UserId:         107,
		IncludeDetails: false,
	})

	fmt.Printf("%v \n", response)
}

func TestEarnings() {

	TestEarningContext(&model.EarningContext{

		ProfileId:          1,
		AffiliateProfileId: 1,
		AgencyId:           1,
		UserId:             107,

		ContextDate: utils.GetLocalCompanyTime(time.Now()),

		Items: []*model.EarningContextItem{
			{HotelId: 23, ProviderId: 3, BookingAmount: 100.00},
		},
	})

	TestEarningContext(&model.EarningContext{

		ProfileId:          1,
		AffiliateProfileId: 1,
		AgencyId:           1,
		UserId:             107,

		ContextDate: utils.GetLocalCompanyTime(time.Now()),

		Items: []*model.EarningContextItem{
			{HotelId: 1, ProviderId: 3, BookingAmount: 100.00},
			{HotelId: 45, ProviderId: 3, BookingAmount: 1000.00},
		},
	})

}

func TestEarningContext(context *model.EarningContext) {

	earnings := loyaltyAction.CalculateLoyaltyEarning(context, loyaltyAction.GenerateScope(context))

	for _, v := range earnings.Items {

		fmt.Printf("%v \n", v)
	}

}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}
}

func Init() {

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()

	loyaltyTierLevels := repositoryFactory.CreateLoyaltyTierLevelRepository().List()

	providerInventoryRules := repositoryFactory.CreateProviderInventoryRuleRepository().List()

	profile := repositoryFactory.CreateProfileRepository().Get(1, true)
	profiles := map[int]*repository.Profile{1: profile}

	agency := repositoryFactory.CreateAgencyRepository().Get(1)

	loyaltyAction = loyalty.NewLoyaltyAction(&rrcontext.Context{

		User:   nil,
		Agency: agency,

		Profiles: profiles,
		Profile:  profiles[1],

		LoyaltyTierLevels: loyaltyTierLevels,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	userTransactionAction = action.NewUserTransactionAction(&rrcontext.Context{

		User:   nil,
		Agency: agency,

		Profiles: profiles,
		Profile:  profiles[1],

		LoyaltyTierLevels: loyaltyTierLevels,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	bookingAction = action.NewBookingAction(&rrcontext.Context{

		User:   nil,
		Agency: agency,

		Profiles: profiles,
		Profile:  profiles[1],

		LoyaltyTierLevels: loyaltyTierLevels,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	itineraryAction = action.NewItineraryAction(&rrcontext.Context{

		User:   nil,
		Agency: agency,

		Profiles: profiles,
		Profile:  profile,

		LoyaltyTierLevels: loyaltyTierLevels,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	providerInventoryAction = action.NewProviderInventoryAction(&rrcontext.Context{

		User:   nil,
		Agency: agency,

		Profiles: profiles,
		Profile:  profile,

		LoyaltyTierLevels:      loyaltyTierLevels,
		ProviderInventoryRules: providerInventoryRules,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	return
}
