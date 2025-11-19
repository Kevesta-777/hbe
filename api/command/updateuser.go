package command

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	. "roomres/api/command/model"
	"roomres/api/config"
	"roomres/utils"
	. "roomres/utils"

	//. "github.com/ahmetb/go-linq"
	"github.com/jinzhu/gorm"
)

var SQL_SELECT_USERS string = ` 
	select t1.id, t1.agency_id, t1.role, t1.email, t1.status, t1.firstname, t1.lastname, t1.created_at, t1.bookings_to_next_tier,
	t1.activated, t1.loyalty_tier_level_id, t1.loyalty_tier_level_date, t1.loyalty_amount_active, t1.loyalty_amount_pending,
	t1.loyalty_points_spent, t1.loyalty_points_earned, t1.total_number_of_bookings, t1.total_revenue, t1.total_profit, t1.last90days_number_of_bookings,
	t1.last90days_revenue, t1.last90days_profit, t1.last7days_number_of_bookings, t1.last7days_revenue, t1.last7days_profit, t1.days_since_last_booking,
	t1.active_campaign_contact_id, t2.profile_id, t2.name as agency_name,
	t2.phone as agency_phone, t2.agency_type_id, t2.suburb as agency_suburb, t2.state as agency_state, 
	t2.affiliate_profile_id, t2.settings as agency_settings,
	t3.last90days_searches as stats_last90days_searches, t3.last21days_searches as stats_last21days_searches, 
	t3.last7days_searches as stats_last7days_searches, t3.last_search_at as stats_last_search_at,
	t4.travel_type as user_travel_type, t4.destination_book as user_destination_book, t4.destination_travel as user_destination_travel, 
	t4.birthday as user_birthday, t4.country as user_country, t4.residence as user_residence, t4.state as user_state
	from users t1 
	left outer join agencies t2 on t1.agency_id = t2.id left outer join users_stats t3 on t1.id = t3.user_id
	left outer join user_profile_extend t4 on t1.id = t4.user_id
	`

var SQL_SELECT_NEXT_TIER string = ` 
	select
		u.id as user_id, 
		u.email,
		case 
			when u.loyalty_tier_level_id = 1 then 'Silver' 
			when u.loyalty_tier_level_id = 2 then 'Gold' 
			when u.loyalty_tier_level_id = 3 then 'Platinum' 
			else ''
		end as "Tier",
		coalesce(bookings."NextTier", 'Gold') as "NextTier",
		coalesce(bookings."BookingsToNextTier", 60) as "BookingsToNextTier"
	from users u
	join agencies a on u.agency_id = a.id
	join loyalty_tier lt on u.loyalty_tier_level_id = lt.tier_level and u.agency_id = lt.agency_id and a.profile_id = lt.profile_id
	left outer join
	(
	select 
	b.user_id, 
	case 
		when ltl.tier_level= 1 then 'Silver' 
		when ltl.tier_level = 2 then 'Gold' 
		when ltl.tier_level= 3 then 'Platinum' 
		else ''
	end as "NextTier",	
	u.email, 
	ltl.bookings_per_year, 
	ltl0.bookings_per_year, 
	coalesce(ltl.bookings_per_year - ltl0.bookings_per_year - count( * ), 0) as "BookingsToNextTier",  
	count( * )
	from bookings b
	join users u on b.user_id = u.id
	join agencies a on u.agency_id = a.id
	join loyalty_tier lt on u.loyalty_tier_level_id = lt.tier_level and u.agency_id = lt.agency_id and a.profile_id = lt.profile_id
	join loyalty_tier_level ltl0 on lt.profile_id = ltl0.profile_id and lt.tier_level = ltl0.tier_level
	left outer join loyalty_tier_level ltl on lt.profile_id = ltl.profile_id and (lt.tier_level+1) = ltl.tier_level
	where b.paid_at > u.loyalty_tier_level_date and b.status = 5
	group by b.user_id, u.loyalty_tier_level_id, u.email, ltl.bookings_per_year, ltl0.bookings_per_year, ltl.tier_level
	) bookings on u.id = bookings.user_id
	where not a.loyalty_activated_at is null
	order by u.email`

var SQL_SELECT_HOLD_ITINERARY string = `
select
	bookings.user_id,
	users.email,
	agencies.profile_id,
	itinerary.agency_id,
	itinerary.created_at as "ItineraryBookingDate",
	itinerary.code as "ItineraryHoldCode",
	itinerary.name as "ItineraryHoldGuestName",
	itinerary.first_check_in as "ItineraryHoldFirstCheckIn",
	itinerary.num_hotels as "ItineraryHoldHotelNumber",
	itinerary.hotel_names as "ItineraryHoldHotelNames",
	itinerary.hold_at + interval '1h' *74 as "ItineraryHoldTill",
	(select string_agg("URL", ',') from hotelimagelist
		where hotelimagelist."EANHotelID" = bookings.hotel_id and hotelimagelist."DefaultImage" = true) as "ItineraryHoldHotelPictures"
from itinerary, users, bookings, agencies
where itinerary.status = 5 and itinerary.id in 
(select itinerary_id from bookings where status = 104) and bookings.itinerary_id = itinerary.id and itinerary.user_id = users.id and users.agency_id = agencies.id 
order by users.email, hold_at desc`

var SQL_ROOMRES_REWARDS_JOINING_DATE string = ` 
select 
users.id::text as user_id, 
case 
	when agencies.loyalty_activated_at is null then null
	when agencies.loyalty_activated_at < users.created_at then users.created_at
	when agencies.loyalty_activated_at >= users.created_at then agencies.loyalty_activated_at
	else null
end as res_val
from users
join agencies on users.agency_id = agencies.id
	`

var SQL_DAYS_SINCE_ROOMRES_REWARDS_JOINING_DATE string = ` 
select 
users.id::text as user_id, 
case 
	when agencies.loyalty_activated_at is null then ''
	when agencies.loyalty_activated_at < users.created_at then extract(day from (CURRENT_DATE - users.created_at))::text
	when agencies.loyalty_activated_at >= users.created_at then extract(day from (CURRENT_DATE - agencies.loyalty_activated_at))::text
	else null
end as res_val
from users
join agencies on users.agency_id = agencies.id
	`

var SQL_DAYS_SINCE_JOINING_DATE string = `
	select 
		users.id::text as user_id, 
		case
			when users.activated Is null then ''
			when users.activated Is not null then extract(day from (CURRENT_DATE - users.activated))::text
		end as res_val
	from users 
	`

var SQL_TOTAL_BOOKINGS_SINCE_JOINING string = `
	select 
		bookings.user_id::text, coalesce(count(bookings.id), 0)::text as res_val
	from bookings, users
	where users.id = bookings.user_id and bookings.status = 5 and (users.activated Is not null and users.activated < bookings.created_at)
	group by bookings.user_id 
	`
var SQL_ACCOUNT_OWNER string = `
	select
		users.id::text as user_id,
		a.res_val
	from users
		join (
		 select
				a.id,
				array_to_json(array[a.settings::json->'referral'])->>0 as res_val
		 from agencies a
		 order by a.id
		) a on users.agency_id = a.id
	`
var SQL_CITY string = `
	select
		users.id::text as user_id,
		a.res_val
	from users
		join (
		 select
				a.id,
				array_to_json(array[a.settings::json->'profile'->'company'->'suburb'])->>0 as res_val
		 from agencies a
		 order by a.id
		) a on users.agency_id = a.id
	`

var SQL_STATE string = `
	select
		users.id::text as user_id,
		a.res_val
	from users
		join (
		 select
				a.id,
				array_to_json(array[a.settings::json->'profile'->'company'->'state'])->>0 as res_val
		 from agencies a
		 order by a.id
		) a on users.agency_id = a.id
	`

var CustomFieldNames []string = []string{
	"LoyaltyAmountActive", "LoyaltyAmountPending", "LoyaltyPointsSpent", "LoyaltyPointsEarned", "Disabled",
	"TotalBookingsSinceJoining", "TotalNumberOfBookings", "TotalRevenueValue", "TotalProfitValue",
	"Last90DaysNumberOfBookings", "Last90DaysRevenueValue", "Last90DaysProfitValue",
	"Last7DaysNumberOfBookings", "Last7DaysRevenueValue", "Last7DaysProfitValue",
	"DaysSinceLastBooking",
	"Agent ID", "Agency ID", "Agency",
	"ItineraryHoldCode1", "ItineraryHoldGuestName1", "ItineraryHoldFirstCheckIn1", "ItineraryHoldHotelNumber1", "ItineraryHoldHotelNames1", "ItineraryHoldTill1", "ItineraryHoldHotelPictures1",
	"ItineraryHoldCode2", "ItineraryHoldGuestName2", "ItineraryHoldFirstCheckIn2", "ItineraryHoldHotelNumber2", "ItineraryHoldHotelNames2", "ItineraryHoldTill2", "ItineraryHoldHotelPictures2",
	"ItineraryHoldCode3", "ItineraryHoldGuestName3", "ItineraryHoldFirstCheckIn3", "ItineraryHoldHotelNumber3", "ItineraryHoldHotelNames3", "ItineraryHoldTill3", "ItineraryHoldHotelPictures3",
	"Profile", "Tier", "NextTier", "BookingsToNextTier",
	"AgencyPhone", "AgencyType", "ProfileId", "AgencySuburb", "AgencyState", "AffiliateProfileId",
	"IsEnettSet", "UserRole", "StatusInteger", "BookingsToNextTierNew",
	"AgentStatus", "AgentName", "AgentType", "AccountOwner", "City", "State", "Group",
	"AgentAccountCreationDate", "RoomresRewardsJoiningDate", "DaysSinceRoomresRewardsJoiningDate", "DaysSinceJoiningDate",
	"SpentPoints",
	"ItineraryHoldBookingDate1", "ItineraryHoldSpentPoints1",
	"ItineraryHoldBookingDate2", "ItineraryHoldSpentPoints2",
	"ItineraryHoldBookingDate3", "ItineraryHoldSpentPoints3",
	"Last90DaysSearches", "Last21DaysSearches", "Last7DaysSearches", "DaysSinceLastSearch",
	"UserTravelType", "UserDestinationBook", "UserDestinationTravel", "UserBirthday",
	"UserCountry", "UserResidence", "UserState",
}
var CustomFieldTypes []string = []string{
	"text", "text", "text", "text", "text",
	"text", "text", "text", "text",
	"text", "text", "text",
	"text", "text", "text",
	"text",
	"text", "text", "text",
	"text", "text", "date", "text", "text", "date", "text",
	"text", "text", "date", "text", "text", "date", "text",
	"text", "text", "date", "text", "text", "date", "text",
	"text", "text", "text", "text",
	"text", "text", "text", "text", "text", "text",
	"text", "text", "text", "text",
	"text", "text", "text", "text", "text", "text", "text",
	"date", "date", "text", "text",
	"text",
	"text", "text",
	"text", "text",
	"text", "text",
	"text", "text", "text", "text",
	"text", "text", "text", "date",
	"text", "text", "text",
}
var CustomFieldMap map[string]*CustomField = map[string]*CustomField{}

var CustomFieldValueMap = make(map[string]interface{})

func UpdateContacts(db *gorm.DB, config *config.Config, whitelist string) {
	fmt.Printf("whitelist = %s\n", whitelist)
	var userList []*User
	var holdItineraryList []*HoldItinerary
	var nextTierList []*NextTier
	nextTierMap := map[string]*NextTier{}
	var daysSinceJoiningDateList, daysSinceRoomresRewardsJoiningDateList, accountOwnerList, cityList, stateList []*BookingHistory
	var roomresRewardsJoiningDateList []*DateGroup
	roomresRewardsJoiningDateMap := map[string]*DateGroup{}
	daysSinceRoomresRewardsJoiningDateMap := map[string]*BookingHistory{}
	daysSinceJoiningDateMap := map[string]*BookingHistory{}
	accountOwnerMap := map[string]*BookingHistory{}
	cityMap := map[string]*BookingHistory{}
	stateMap := map[string]*BookingHistory{}

	fmt.Println("Checking custom fields")
	err := checkAndUpdateCustomFields(config)
	if err != nil {
		return
	}

	fmt.Println("Pulling all organizations")
	orgMap, err := getOrganizations(config)
	if err != nil {

		time.Sleep(time.Second * 10)

		orgMap, err = getOrganizations(config)

		if err != nil {
			return
		}
	}
	fmt.Println("Pulled all organizations")

	fmt.Println("Pulling all contacts")
	contactsMap, err := getAllContacts(config)
	if err != nil {

		time.Sleep(time.Second * 10)

		contactsMap, err = getAllContacts(config)

		if err != nil {
			return
		}
	}
	fmt.Println("Pulled all contacts")

	orgFilter := []int{}
	if whitelist != "ALL" {
		for _, temp := range strings.Split(whitelist, "|") {
			orgFilter = append(orgFilter, ConvertStringToInt(temp))
		}

		orgFilter = sort.IntSlice(orgFilter)
	}

	fmt.Printf("filter length=%d\n", len(orgFilter))

	err = db.Raw(SQL_ROOMRES_REWARDS_JOINING_DATE).Scan(&roomresRewardsJoiningDateList).Error
	if err != nil {
		fmt.Printf("Error = %s\n", err)
		return
	}
	fmt.Printf("Roomres Rewards Joining Date = %d\n", len(roomresRewardsJoiningDateList))

	err = db.Raw(SQL_DAYS_SINCE_ROOMRES_REWARDS_JOINING_DATE).Scan(&daysSinceRoomresRewardsJoiningDateList).Error
	if err != nil {
		fmt.Printf("Error = %s\n", err)
		return
	}
	fmt.Printf("Days Since Roomres Rewards Joining Date = %d\n", len(daysSinceRoomresRewardsJoiningDateList))

	err = db.Raw(SQL_DAYS_SINCE_JOINING_DATE).Scan(&daysSinceJoiningDateList).Error
	if err != nil {
		fmt.Printf("Error = %s\n", err)
		return
	}
	fmt.Printf("Days Since Joining Date = %d\n", len(daysSinceJoiningDateList))

	err = db.Raw(SQL_ACCOUNT_OWNER).Scan(&accountOwnerList).Error
	if err != nil {
		fmt.Printf("Error = %s\n", err)
		return
	}
	fmt.Printf("Account Owner List = %d\n", len(accountOwnerList))

	err = db.Raw(SQL_CITY).Scan(&cityList).Error
	if err != nil {
		fmt.Printf("Error = %s\n", err)
		return
	}
	fmt.Printf("City List = %d\n", len(cityList))

	err = db.Raw(SQL_STATE).Scan(&stateList).Error
	if err != nil {
		fmt.Printf("Error = %s\n", err)
		return
	}
	fmt.Printf("State List = %d\n", len(stateList))

	//process booking history

	for _, item := range roomresRewardsJoiningDateList {
		roomresRewardsJoiningDateMap[item.UserId] = item
	}

	for _, item := range daysSinceRoomresRewardsJoiningDateList {
		daysSinceRoomresRewardsJoiningDateMap[item.UserId] = item
	}

	for _, item := range daysSinceJoiningDateList {
		daysSinceJoiningDateMap[item.UserId] = item
	}

	for _, item := range accountOwnerList {
		accountOwnerMap[item.UserId] = item
	}

	for _, item := range cityList {
		cityMap[item.UserId] = item
	}

	for _, item := range stateList {
		stateMap[item.UserId] = item
	}
	//update sync with hold itinerary
	err = db.Raw(SQL_SELECT_HOLD_ITINERARY).Scan(&holdItineraryList).Error
	if err != nil {
		fmt.Printf("Error2 = %s\n", err)
		return
	}
	fmt.Printf("Hold Itinerary Count = %d\n", len(holdItineraryList))

	err = db.Raw(SQL_SELECT_NEXT_TIER).Scan(&nextTierList).Error
	if err != nil {
		fmt.Printf("Error3 = %s\n", err)
		return
	}
	fmt.Printf("Next Tier Count = %d\n", len(nextTierList))

	err = db.Raw(SQL_SELECT_USERS).Scan(&userList).Error
	fmt.Printf("Users = %d\n", len(userList))
	if err == nil {
		userId := 0
		itemList := []*HoldItinerary{}
		holdUserList := []int{}

		//process hold itinerary
		for idx, item := range holdItineraryList {

			/*
				// temp disable US updates
				if item.ProfileId != repository.ProfileIdAuEnum {
					fmt.Printf("contact(%s) - ITINERARY EXCLUDED US \n", item.Email)
					continue
				}

			*/

			if len(orgFilter) > 0 && item.AgencyId != 0 {
				pos := sort.SearchInts(orgFilter, item.AgencyId)
				//fmt.Printf("pos = %d\n", pos)
				if pos >= len(orgFilter) {
					continue
				}
			}

			if userId != 0 && userId != item.UserId {
				holdUserList = append(holdUserList, userId)

				//sync user's hold itinery
				contact := contactsMap[strings.ToLower(itemList[0].Email)]
				if contact != nil {
					fmt.Printf("Hold Sync For %s\n", contact.Email)
					err = syncHoldItinerary(config, contact, itemList)
					if err != nil {
						fmt.Printf("error = %s\n", err)
					}
					fmt.Printf("Hold Sync Done\n")
				}
				itemList = []*HoldItinerary{}
			}

			userId = item.UserId
			itemList = append(itemList, item)

			if idx == len(holdItineraryList)-1 {
				holdUserList = append(holdUserList, userId)

				//sync user's hold itinery
				contact := contactsMap[itemList[0].Email]
				if contact != nil {
					fmt.Printf("Hold Sync For %s\n", contact.Email)
					err = syncHoldItinerary(config, contact, itemList)
					if err != nil {
						fmt.Printf("error = %s\n", err)
					}
					fmt.Printf("Hold Sync Done\n")
				}
			}
		}

		fmt.Printf("Hold User Count=%d\n", len(holdUserList))

		//process next tier
		for _, item := range nextTierList {
			nextTierMap[item.Email] = item
		}

		userCount := 0
		updateCount := 0
		createCount := 0
		TierFieldMap := CustomFieldValueMap["Tier"].(map[string]*CustomFieldValue)
		//NextTierFieldMap := CustomFieldValueMap["NextTier"].(map[string]*CustomFieldValue)
		//BookingsToNextTierFieldMap := CustomFieldValueMap["BookingsToNextTier"].(map[string]*CustomFieldValue)
		LoyaltyAmountActiveFieldMap := CustomFieldValueMap["LoyaltyAmountActive"].(map[string]*CustomFieldValue)
		LoyaltyAmountPendingFieldMap := CustomFieldValueMap["LoyaltyAmountPending"].(map[string]*CustomFieldValue)
		LoyaltyPointsSpentFieldMap := CustomFieldValueMap["LoyaltyPointsSpent"].(map[string]*CustomFieldValue)
		LoyaltyPointsEarnedFieldMap := CustomFieldValueMap["LoyaltyPointsEarned"].(map[string]*CustomFieldValue)
		DisabledFieldMap := CustomFieldValueMap["Disabled"].(map[string]*CustomFieldValue)
		TotalBookingsSinceJoiningFieldMap := CustomFieldValueMap["TotalBookingsSinceJoining"].(map[string]*CustomFieldValue)
		TotalNumberOfBookingsFieldMap := CustomFieldValueMap["TotalNumberOfBookings"].(map[string]*CustomFieldValue)
		TotalRevenueValueFieldMap := CustomFieldValueMap["TotalRevenueValue"].(map[string]*CustomFieldValue)
		TotalProfitValueFieldMap := CustomFieldValueMap["TotalProfitValue"].(map[string]*CustomFieldValue)
		Last90DaysNumberOfBookingsFieldMap := CustomFieldValueMap["Last90DaysNumberOfBookings"].(map[string]*CustomFieldValue)
		Last90DaysRevenueValueFieldMap := CustomFieldValueMap["Last90DaysRevenueValue"].(map[string]*CustomFieldValue)
		Last90DaysProfitValueFieldMap := CustomFieldValueMap["Last90DaysProfitValue"].(map[string]*CustomFieldValue)
		Last7DaysNumberOfBookingsFieldMap := CustomFieldValueMap["Last7DaysNumberOfBookings"].(map[string]*CustomFieldValue)
		Last7DaysRevenueValueFieldMap := CustomFieldValueMap["Last7DaysRevenueValue"].(map[string]*CustomFieldValue)
		Last7DaysProfitValueFieldMap := CustomFieldValueMap["Last7DaysProfitValue"].(map[string]*CustomFieldValue)
		DaysSinceLastBookingFieldMap := CustomFieldValueMap["DaysSinceLastBooking"].(map[string]*CustomFieldValue)
		Last90DaysSearchesFieldMap := CustomFieldValueMap["Last90DaysSearches"].(map[string]*CustomFieldValue)
		Last21DaysSearchesFieldMap := CustomFieldValueMap["Last21DaysSearches"].(map[string]*CustomFieldValue)
		Last7DaysSearchesFieldMap := CustomFieldValueMap["Last7DaysSearches"].(map[string]*CustomFieldValue)
		DaysSinceLastSearchFieldMap := CustomFieldValueMap["DaysSinceLastSearch"].(map[string]*CustomFieldValue)
		UserTravelTypeFieldMap := CustomFieldValueMap["UserTravelType"].(map[string]*CustomFieldValue)
		UserDestinationBookFieldMap := CustomFieldValueMap["UserDestinationBook"].(map[string]*CustomFieldValue)
		UserDestinationTravelFieldMap := CustomFieldValueMap["UserDestinationTravel"].(map[string]*CustomFieldValue)
		UserBirthdayFieldMap := CustomFieldValueMap["UserBirthday"].(map[string]*CustomFieldValue)
		UserCountryFieldMap := CustomFieldValueMap["UserCountry"].(map[string]*CustomFieldValue)
		UserResidenceFieldMap := CustomFieldValueMap["UserResidence"].(map[string]*CustomFieldValue)
		UserStateFieldMap := CustomFieldValueMap["UserState"].(map[string]*CustomFieldValue)
		for userIndex, user := range userList {

			/*
				// temp disable US updates
				if user.ProfileId != repository.ProfileIdAuEnum {
					fmt.Printf("contact(%s) - EXCLUDED US \n", user.Email)
					continue
				}

			*/

			if user.Status == 2 || user.Status == 5 || user.Status == 10 {
				continue
			}

			if userIndex%100 == 0 {
				fmt.Println("User Index ", userIndex, " out of ", len(userList))
			}

			//check whitelist
			if len(orgFilter) > 0 && user.AgencyId != 0 {
				pos := sort.SearchInts(orgFilter, user.AgencyId)
				//fmt.Printf("pos = %d\n", pos)
				if pos >= len(orgFilter) {
					continue
				}
			}
			userCount++

			//get contact with email
			fmt.Printf("user - email %s\n", user.Email)
			contact := contactsMap[strings.ToLower(user.Email)]
			fmt.Printf("contact - %v\n", contact)

			if contact != nil {
				contactId := contact.Id

				var daysSinceJoiningDate, daysSinceRoomresRewardsJoiningDate, accountOwner, city, state string
				var roomresRewardsJoiningDate time.Time

				if roomresRewardsJoiningDateMap[ConvertIntToString(user.Id)] != nil {
					roomresRewardsJoiningDate = roomresRewardsJoiningDateMap[ConvertIntToString(user.Id)].ResVal
				}

				if daysSinceRoomresRewardsJoiningDateMap[ConvertIntToString(user.Id)] == nil {
					daysSinceRoomresRewardsJoiningDate = ""
				} else {
					daysSinceRoomresRewardsJoiningDate = daysSinceRoomresRewardsJoiningDateMap[ConvertIntToString(user.Id)].ResVal
				}

				if daysSinceJoiningDateMap[ConvertIntToString(user.Id)] == nil {
					daysSinceJoiningDate = ""
				} else {
					daysSinceJoiningDate = daysSinceJoiningDateMap[ConvertIntToString(user.Id)].ResVal
				}

				if accountOwnerMap[ConvertIntToString(user.Id)] == nil {
					accountOwner = ""
				} else {
					accountOwner = accountOwnerMap[ConvertIntToString(user.Id)].ResVal
				}

				if cityMap[ConvertIntToString(user.Id)] == nil {
					city = ""
				} else {
					city = cityMap[ConvertIntToString(user.Id)].ResVal
				}

				if stateMap[ConvertIntToString(user.Id)] == nil {
					state = ""
				} else {
					state = stateMap[ConvertIntToString(user.Id)].ResVal
				}
				//update contact fields
				customfields := []string{"AgencyPhone", "AgencyType", "ProfileId", "AgencySuburb", "AgencyState", "AffiliateProfileId",
					"AccountOwner", "City", "State", "IsEnettSet", "UserRole", "StatusInteger", "BookingsToNextTierNew", "AgentStatus", "AgentName", "AgentAccountCreationDate",
					"RoomresRewardsJoiningDate", "DaysSinceRoomresRewardsJoiningDate", "DaysSinceJoiningDate", "UserTravelType", "UserDestinationBook", "UserDestinationTravel",
					"UserBirthday", "UserCountry", "UserResidence", "UserState",
				}

				smartComparisonFields := map[string]bool{
					"DaysSinceRoomresRewardsJoiningDate": true,
					"DaysSinceJoiningDate":               true,
				}

				customvalues := []string{
					user.AgencyPhone,
					ConvertIntToString(user.AgencyType),
					ConvertIntToString(user.ProfileId),
					user.AgencySuburb,
					user.AgencyState,
					user.AffiliateProfileId,
					getAccountOwner(accountOwner),
					city,
					state,
					ConvertIntToString(user.IsEnettSet()),
					user.Role,
					ConvertIntToString(user.Status),
					user.BookingsToNextTier,
					getStatusName(user.Status),
					user.Firstname + user.Lastname,
					ConvertDateToString2(user.CreatedAt),
					ConvertDateToString2(roomresRewardsJoiningDate),
					daysSinceRoomresRewardsJoiningDate,
					daysSinceJoiningDate,
					user.UserTravelType,
					user.UserDestinationBook,
					user.UserDestinationTravel,
					ConvertDateToString2(user.UserBirthday),
					user.UserCountry,
					user.UserResidence,
					user.UserState,
				}

				err := createOrUpdateFieldBatch(config, customfields, smartComparisonFields, customvalues, contact)

				isHoldUser := false
				for _, holdUser := range holdUserList {
					if holdUser == user.Id {
						isHoldUser = true
						break
					}
				}

				if !isHoldUser {
					//fmt.Printf("not hold user = %s\n", contact.Email)
					//remove fields
					ItineraryHoldCode1 := CustomFieldValueMap["ItineraryHoldCode1"].(map[string]*CustomFieldValue)[contactId]
					if ItineraryHoldCode1 != nil {
						fields := []string{"ItineraryHoldCode1", "ItineraryHoldGuestName1", "ItineraryHoldFirstCheckIn1", "ItineraryHoldHotelNumber1", "ItineraryHoldHotelNames1", "ItineraryHoldTill1", "ItineraryHoldHotelPictures1"}
						err = deleteFieldBatch(config, fields, contact)
						if err != nil {
							fmt.Printf("error = %s\n", err)
						}
					}
					//remove fields
					ItineraryHoldCode2 := CustomFieldValueMap["ItineraryHoldCode2"].(map[string]*CustomFieldValue)[contactId]
					if ItineraryHoldCode2 != nil {
						fields := []string{"ItineraryHoldCode2", "ItineraryHoldGuestName2", "ItineraryHoldFirstCheckIn2", "ItineraryHoldHotelNumber2", "ItineraryHoldHotelNames2", "ItineraryHoldTill2", "ItineraryHoldHotelPictures2"}
						err = deleteFieldBatch(config, fields, contact)
						if err != nil {
							fmt.Printf("error = %s\n", err)
						}
					}
					//remove fields
					ItineraryHoldCode3 := CustomFieldValueMap["ItineraryHoldCode3"].(map[string]*CustomFieldValue)[contactId]
					if ItineraryHoldCode3 != nil {
						fields := []string{"ItineraryHoldCode3", "ItineraryHoldGuestName3", "ItineraryHoldFirstCheckIn3", "ItineraryHoldHotelNumber3", "ItineraryHoldHotelNames3", "ItineraryHoldTill3", "ItineraryHoldHotelPictures3"}
						err = deleteFieldBatch(config, fields, contact)
						if err != nil {
							fmt.Printf("error = %s\n", err)
						}
					}
				}

				//loyalty amount
				user.LoyaltyAmountActive = float32(math.Round(float64(user.LoyaltyAmountActive)*100) / 100)

				loyaltyAmountActive := LoyaltyAmountActiveFieldMap[contactId]
				if loyaltyAmountActive != nil {
					if user.LoyaltyAmountActive != ConvertStringToFloat32(loyaltyAmountActive.Value) {
						//update LoyaltyAmountActive value
						loyaltyAmountActive.Value = ConvertDec2Float32ToString(user.LoyaltyAmountActive)
						fmt.Println("loyaltyAmountActive.Value :", loyaltyAmountActive.Value)
						err = updateFieldValue(config, loyaltyAmountActive)
						if err == nil {
							fmt.Printf("contact(%s) - updated LoyaltyAmountActive : %.2f\n", user.Email, user.LoyaltyAmountActive)
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["LoyaltyAmountActive"].Id,
						Value:   ConvertDec2Float32ToString(user.LoyaltyAmountActive),
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created LoyaltyAmountActive : %.2f\n", user.Email, user.LoyaltyAmountActive)
					}
				}

				// loyalty amount pending
				user.LoyaltyAmountPending = float32(math.Round(float64(user.LoyaltyAmountPending)*100) / 100)

				loyaltyAmountPending := LoyaltyAmountPendingFieldMap[contactId]
				if loyaltyAmountPending != nil {
					if user.LoyaltyAmountPending != ConvertStringToFloat32(loyaltyAmountPending.Value) {
						//update LoyaltyAmountPending value
						loyaltyAmountPending.Value = ConvertDec2Float32ToString(user.LoyaltyAmountPending)
						err := updateFieldValue(config, loyaltyAmountPending)
						if err == nil {
							updateCount++
							fmt.Printf("contact(%s) - updated LoyaltyAmountPending : %.2f\n", user.Email, user.LoyaltyAmountPending)
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["LoyaltyAmountPending"].Id,
						Value:   ConvertDec2Float32ToString(user.LoyaltyAmountPending),
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created LoyaltyAmountPending : %.2f\n", user.Email, user.LoyaltyAmountPending)
					}
				}

				//loyalty points spent
				user.LoyaltyPointsSpent = float32(math.Round(float64(user.LoyaltyPointsSpent)*100) / 100)

				loyaltyPointsSpent := LoyaltyPointsSpentFieldMap[contactId]
				if loyaltyPointsSpent != nil {
					if user.LoyaltyPointsSpent != ConvertStringToFloat32(loyaltyPointsSpent.Value) {
						//update LoyaltyPointsSpent value
						loyaltyPointsSpent.Value = ConvertDec2Float32ToString(user.LoyaltyPointsSpent)
						fmt.Println("loyaltyPointsSpent.Value :", loyaltyPointsSpent.Value)
						err = updateFieldValue(config, loyaltyPointsSpent)
						if err == nil {
							fmt.Printf("contact(%s) - updated LoyaltyPointsSpent : %.2f\n", user.Email, user.LoyaltyPointsSpent)
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["LoyaltyPointsSpent"].Id,
						Value:   ConvertDec2Float32ToString(user.LoyaltyPointsSpent),
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created LoyaltyPointsSpent : %.2f\n", user.Email, user.LoyaltyPointsSpent)
					}
				}

				//loyalty points earned
				user.LoyaltyPointsEarned = float32(math.Round(float64(user.LoyaltyPointsEarned)*100) / 100)

				loyaltyPointsEarned := LoyaltyPointsEarnedFieldMap[contactId]
				if loyaltyPointsEarned != nil {
					if user.LoyaltyPointsEarned != ConvertStringToFloat32(loyaltyPointsEarned.Value) {
						//update LoyaltyPointsEarned value
						loyaltyPointsEarned.Value = ConvertDec2Float32ToString(user.LoyaltyPointsEarned)
						fmt.Println("loyaltyPointsEarned.Value :", loyaltyPointsEarned.Value)
						err = updateFieldValue(config, loyaltyPointsEarned)
						if err == nil {
							fmt.Printf("contact(%s) - updated LoyaltyPointsEarned : %.2f\n", user.Email, user.LoyaltyPointsEarned)
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["LoyaltyPointsEarned"].Id,
						Value:   ConvertDec2Float32ToString(user.LoyaltyPointsEarned),
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created LoyaltyPointsEarned : %.2f\n", user.Email, user.LoyaltyPointsEarned)
					}
				}

				// total bookings since joining

				totalBookingsSinceJoining := TotalBookingsSinceJoiningFieldMap[contactId]
				if totalBookingsSinceJoining != nil {
					if SmartCompareIntValues(user.TotalBookingsSinceJoining, ConvertStringToInt(totalBookingsSinceJoining.Value)) != 0 /*user.TotalBookingsSinceJoining != ConvertStringToInt(totalBookingsSinceJoining.Value)*/ {
						//update TotalBookingsSinceJoining value
						totalBookingsSinceJoining.Value = ConvertIntToString(user.TotalBookingsSinceJoining)
						fmt.Println("totalBookingsSinceJoining.Value :", totalBookingsSinceJoining.Value)
						err = updateFieldValue(config, totalBookingsSinceJoining)
						if err == nil {
							fmt.Printf("contact(%s) - updated TotalBookingsSinceJoining : %d\n", user.Email, user.TotalBookingsSinceJoining)
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["TotalBookingsSinceJoining"].Id,
						Value:   ConvertIntToString(user.TotalBookingsSinceJoining),
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created TotalBookingsSinceJoining : %d\n", user.Email, user.TotalBookingsSinceJoining)
					}
				}

				// total number of bookings

				totalNumberOfBookings := TotalNumberOfBookingsFieldMap[contactId]
				if totalNumberOfBookings != nil {
					if user.TotalNumberOfBookings != ConvertStringToInt(totalNumberOfBookings.Value) {
						//update TotalNumberOfBookings value
						totalNumberOfBookings.Value = ConvertIntToString(user.TotalNumberOfBookings)
						fmt.Println("totalNumberOfBookings.Value :", totalNumberOfBookings.Value)
						err = updateFieldValue(config, totalNumberOfBookings)
						if err == nil {
							fmt.Printf("contact(%s) - updated TotalNumberOfBookings : %d\n", user.Email, user.TotalNumberOfBookings)
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["TotalNumberOfBookings"].Id,
						Value:   ConvertIntToString(user.TotalNumberOfBookings),
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created TotalNumberOfBookings : %d\n", user.Email, user.TotalNumberOfBookings)
					}
				}

				// total revenue
				user.TotalRevenueValue = float32(math.Round(float64(user.TotalRevenueValue)*100) / 100)

				totalRevenueValue := TotalRevenueValueFieldMap[contactId]
				if totalRevenueValue != nil {
					if user.TotalRevenueValue != ConvertStringToFloat32(totalRevenueValue.Value) {
						//update TotalRevenueValue value
						totalRevenueValue.Value = ConvertDec2Float32ToString(user.TotalRevenueValue)
						fmt.Println("totalRevenueValue.Value :", totalRevenueValue.Value)
						err = updateFieldValue(config, totalRevenueValue)
						if err == nil {
							fmt.Printf("contact(%s) - updated TotalRevenueValue : %.2f\n", user.Email, user.TotalRevenueValue)
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["TotalRevenueValue"].Id,
						Value:   ConvertDec2Float32ToString(user.TotalRevenueValue),
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created TotalRevenueValue : %.2f\n", user.Email, user.TotalRevenueValue)
					}
				}

				// total profit
				user.TotalProfitValue = float32(math.Round(float64(user.TotalProfitValue)*100) / 100)

				totalProfitValue := TotalProfitValueFieldMap[contactId]
				if totalProfitValue != nil {
					if user.TotalProfitValue != ConvertStringToFloat32(totalProfitValue.Value) {
						//update TotalProfitValue value
						totalProfitValue.Value = ConvertDec2Float32ToString(user.TotalProfitValue)
						fmt.Println("totalProfitValue.Value :", totalProfitValue.Value)
						err = updateFieldValue(config, totalProfitValue)
						if err == nil {
							fmt.Printf("contact(%s) - updated TotalProfitValue : %.2f\n", user.Email, user.TotalProfitValue)
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["TotalProfitValue"].Id,
						Value:   ConvertDec2Float32ToString(user.TotalProfitValue),
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created TotalProfitValue : %.2f\n", user.Email, user.TotalProfitValue)
					}
				}

				// last90days number of bookings

				last90DaysNumberOfBookings := Last90DaysNumberOfBookingsFieldMap[contactId]
				if last90DaysNumberOfBookings != nil {
					if user.Last90DaysNumberOfBookings != ConvertStringToInt(last90DaysNumberOfBookings.Value) {
						//update Last90DaysNumberOfBookings value
						last90DaysNumberOfBookings.Value = ConvertIntToString(user.Last90DaysNumberOfBookings)
						fmt.Println("last90DaysNumberOfBookings.Value :", last90DaysNumberOfBookings.Value)
						err = updateFieldValue(config, last90DaysNumberOfBookings)
						if err == nil {
							fmt.Printf("contact(%s) - updated Last90DaysNumberOfBookings : %d\n", user.Email, user.Last90DaysNumberOfBookings)
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["Last90DaysNumberOfBookings"].Id,
						Value:   ConvertIntToString(user.Last90DaysNumberOfBookings),
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created Last90DaysNumberOfBookings : %d\n", user.Email, user.Last90DaysNumberOfBookings)
					}
				}

				// last90days profit
				user.Last90DaysRevenueValue = float32(math.Round(float64(user.Last90DaysRevenueValue)*100) / 100)

				last90DaysRevenueValue := Last90DaysRevenueValueFieldMap[contactId]
				if last90DaysRevenueValue != nil {
					if user.Last90DaysRevenueValue != ConvertStringToFloat32(last90DaysRevenueValue.Value) {
						//update Last90DaysRevenueValue value
						last90DaysRevenueValue.Value = ConvertDec2Float32ToString(user.Last90DaysRevenueValue)
						fmt.Println("last90DaysRevenueValue.Value :", last90DaysRevenueValue.Value)
						err = updateFieldValue(config, last90DaysRevenueValue)
						if err == nil {
							fmt.Printf("contact(%s) - updated Last90DaysRevenueValue : %.2f\n", user.Email, user.Last90DaysRevenueValue)
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["Last90DaysRevenueValue"].Id,
						Value:   ConvertDec2Float32ToString(user.Last90DaysRevenueValue),
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created Last90DaysRevenueValue : %.2f\n", user.Email, user.Last90DaysRevenueValue)
					}
				}

				//last90days revenue
				user.Last90DaysProfitValue = float32(math.Round(float64(user.Last90DaysProfitValue)*100) / 100)

				last90DaysProfitValue := Last90DaysProfitValueFieldMap[contactId]
				if last90DaysProfitValue != nil {
					if user.Last90DaysProfitValue != ConvertStringToFloat32(last90DaysProfitValue.Value) {
						//update Last90DaysProfitValue value
						last90DaysProfitValue.Value = ConvertDec2Float32ToString(user.Last90DaysProfitValue)
						fmt.Println("last90DaysProfitValue.Value :", last90DaysProfitValue.Value)
						err = updateFieldValue(config, last90DaysProfitValue)
						if err == nil {
							fmt.Printf("contact(%s) - updated Last90DaysProfitValue : %.2f\n", user.Email, user.Last90DaysProfitValue)
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["Last90DaysProfitValue"].Id,
						Value:   ConvertDec2Float32ToString(user.Last90DaysProfitValue),
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created Last90DaysProfitValue : %.2f\n", user.Email, user.Last90DaysProfitValue)
					}
				}

				// last7days number of bookings

				last7DaysNumberOfBookings := Last7DaysNumberOfBookingsFieldMap[contactId]
				if last7DaysNumberOfBookings != nil {
					if user.Last7DaysNumberOfBookings != ConvertStringToInt(last7DaysNumberOfBookings.Value) {
						//update Last7DaysNumberOfBookings value
						last7DaysNumberOfBookings.Value = ConvertIntToString(user.Last7DaysNumberOfBookings)
						fmt.Println("last7DaysNumberOfBookings.Value :", last7DaysNumberOfBookings.Value)
						err = updateFieldValue(config, last7DaysNumberOfBookings)
						if err == nil {
							fmt.Printf("contact(%s) - updated Last7DaysNumberOfBookings : %d\n", user.Email, user.Last7DaysNumberOfBookings)
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["Last7DaysNumberOfBookings"].Id,
						Value:   ConvertIntToString(user.Last7DaysNumberOfBookings),
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created Last7DaysNumberOfBookings : %d\n", user.Email, user.Last7DaysNumberOfBookings)
					}
				}

				//last7days revenue
				user.Last7DaysRevenueValue = float32(math.Round(float64(user.Last7DaysRevenueValue)*100) / 100)

				last7DaysRevenueValue := Last7DaysRevenueValueFieldMap[contactId]
				if last7DaysRevenueValue != nil {
					if user.Last7DaysRevenueValue != ConvertStringToFloat32(last7DaysRevenueValue.Value) {
						//update Last7DaysRevenueValue value
						last7DaysRevenueValue.Value = ConvertDec2Float32ToString(user.Last7DaysRevenueValue)
						fmt.Println("last7DaysRevenueValue.Value :", last7DaysRevenueValue.Value)
						err = updateFieldValue(config, last7DaysRevenueValue)
						if err == nil {
							fmt.Printf("contact(%s) - updated Last7DaysRevenueValue : %.2f\n", user.Email, user.Last7DaysRevenueValue)
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["Last7DaysRevenueValue"].Id,
						Value:   ConvertDec2Float32ToString(user.Last7DaysRevenueValue),
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created Last7DaysRevenueValue : %.2f\n", user.Email, user.Last7DaysRevenueValue)
					}
				}

				//last7days revenue
				user.Last7DaysProfitValue = float32(math.Round(float64(user.Last7DaysProfitValue)*100) / 100)

				last7DaysProfitValue := Last7DaysProfitValueFieldMap[contactId]
				if last7DaysProfitValue != nil {
					if user.Last7DaysProfitValue != ConvertStringToFloat32(last7DaysProfitValue.Value) {
						//update Last7DaysProfitValue value
						last7DaysProfitValue.Value = ConvertDec2Float32ToString(user.Last7DaysProfitValue)
						fmt.Println("last7DaysProfitValue.Value :", last7DaysProfitValue.Value)
						err = updateFieldValue(config, last7DaysProfitValue)
						if err == nil {
							fmt.Printf("contact(%s) - updated Last7DaysProfitValue : %.2f\n", user.Email, user.Last7DaysProfitValue)
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["Last7DaysProfitValue"].Id,
						Value:   ConvertDec2Float32ToString(user.Last7DaysProfitValue),
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created Last7DaysProfitValue : %.2f\n", user.Email, user.Last7DaysProfitValue)
					}
				}

				// days since last booking

				daysSinceLastBooking := DaysSinceLastBookingFieldMap[contactId]
				if daysSinceLastBooking != nil {
					if SmartCompareIntValues(user.DaysSinceLastBooking, ConvertStringToInt(daysSinceLastBooking.Value)) != 0 /*user.DaysSinceLastBooking != ConvertStringToInt(daysSinceLastBooking.Value)*/ {
						//update DaysSinceLastBooking value
						daysSinceLastBooking.Value = ConvertIntToString(user.DaysSinceLastBooking)
						fmt.Println("daysSinceLastBooking.Value :", daysSinceLastBooking.Value)
						err = updateFieldValue(config, daysSinceLastBooking)
						if err == nil {
							fmt.Printf("contact(%s) - updated DaysSinceLastBooking : %d\n", user.Email, user.DaysSinceLastBooking)
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["DaysSinceLastBooking"].Id,
						Value:   ConvertIntToString(user.DaysSinceLastBooking),
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created DaysSinceLastBooking : %d\n", user.Email, user.DaysSinceLastBooking)
					}
				}

				// last 90 days searches

				last90DaysSearches := Last90DaysSearchesFieldMap[contactId]
				if last90DaysSearches != nil {
					if user.Last90DaysSearches != ConvertStringToInt(last90DaysSearches.Value) {
						//update Last90DaysSearches value
						last90DaysSearches.Value = ConvertIntToString(user.Last90DaysSearches)
						fmt.Println("last90DaysSearches.Value :", last90DaysSearches.Value)
						err = updateFieldValue(config, last90DaysSearches)
						if err == nil {
							fmt.Printf("contact(%s) - updated Last90DaysSearches : %d\n", user.Email, user.Last90DaysSearches)
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["Last90DaysSearches"].Id,
						Value:   ConvertIntToString(user.Last90DaysSearches),
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created Last90DaysSearches : %d\n", user.Email, user.Last90DaysSearches)
					}
				}

				// last 21 days searches

				last21DaysSearches := Last21DaysSearchesFieldMap[contactId]
				if last21DaysSearches != nil {
					if user.Last21DaysSearches != ConvertStringToInt(last21DaysSearches.Value) {
						//update Last21DaysSearches value
						last21DaysSearches.Value = ConvertIntToString(user.Last21DaysSearches)
						fmt.Println("last21DaysSearches.Value :", last21DaysSearches.Value)
						err = updateFieldValue(config, last21DaysSearches)
						if err == nil {
							fmt.Printf("contact(%s) - updated Last21DaysSearches : %d\n", user.Email, user.Last21DaysSearches)
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["Last21DaysSearches"].Id,
						Value:   ConvertIntToString(user.Last21DaysSearches),
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created Last21DaysSearches : %d\n", user.Email, user.Last21DaysSearches)
					}
				}

				// last 7 days searches

				last7DaysSearches := Last7DaysSearchesFieldMap[contactId]
				if last7DaysSearches != nil {
					if user.Last7DaysSearches != ConvertStringToInt(last7DaysSearches.Value) {
						//update Last7DaysSearches value
						last7DaysSearches.Value = ConvertIntToString(user.Last7DaysSearches)
						fmt.Println("last7DaysSearches.Value :", last7DaysSearches.Value)
						err = updateFieldValue(config, last7DaysSearches)
						if err == nil {
							fmt.Printf("contact(%s) - updated Last7DaysSearches : %d\n", user.Email, user.Last7DaysSearches)
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["Last7DaysSearches"].Id,
						Value:   ConvertIntToString(user.Last7DaysSearches),
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created Last7DaysSearches : %d\n", user.Email, user.Last7DaysSearches)
					}
				}

				// days since last search

				daysSinceLastSearch := DaysSinceLastSearchFieldMap[contactId]

				days := user.GetDaysSinceLastSearch()
				if daysSinceLastSearch != nil {
					//update DaysSinceLastSearch value
					if SmartCompareIntStrValues(ConvertIntToString(days), daysSinceLastSearch.Value) != 0 /*ConvertIntToString(days) != daysSinceLastSearch.Value*/ {

						daysSinceLastSearch.Value = ConvertIntToString(days)
						fmt.Println("daysSinceLastSearch.Value :", daysSinceLastSearch.Value)
						err = updateFieldValue(config, daysSinceLastSearch)
						if err == nil {
							fmt.Printf("contact(%s) - updated DaysSinceLastSearch : %d\n", user.Email, days)
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["DaysSinceLastSearch"].Id,
						Value:   ConvertIntToString(days),
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created DaysSinceLastSearch : %d\n", user.Email, days)
					}
				}

				// user travel type

				userTravelType := UserTravelTypeFieldMap[contactId]

				if userTravelType != nil {
					//update user travel type value
					if user.UserTravelType != userTravelType.Value {
						userTravelType.Value = user.UserTravelType
						fmt.Println("userTravelType.Value :", userTravelType.Value)
						err = updateFieldValue(config, userTravelType)
						if err == nil {
							fmt.Printf("contact(%s) - updated UserTravelType : %s\n", user.Email, user.UserTravelType)
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["UserTravelType"].Id,
						Value:   user.UserTravelType,
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created UserTravelType : %s\n", user.Email, user.UserTravelType)
					}
				}

				// user destination book

				userDestinationBook := UserDestinationBookFieldMap[contactId]

				if userDestinationBook != nil {
					//update user destination book value
					if user.UserDestinationBook != userDestinationBook.Value {
						userDestinationBook.Value = user.UserDestinationBook
						fmt.Println("userDestinationBook.Value :", userDestinationBook.Value)
						err = updateFieldValue(config, userDestinationBook)
						if err == nil {
							fmt.Printf("contact(%s) - updated UserDestinationBook : %s\n", user.Email, user.UserDestinationBook)
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["UserDestinationBook"].Id,
						Value:   user.UserDestinationBook,
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created UserDestinationBook : %s\n", user.Email, user.UserDestinationBook)
					}
				}

				// user destination travel

				userDestinationTravel := UserDestinationTravelFieldMap[contactId]

				if userDestinationTravel != nil {
					//update user destination travel value
					if user.UserDestinationTravel != userDestinationTravel.Value {
						userDestinationTravel.Value = user.UserDestinationTravel
						fmt.Println("userDestinationTravel.Value :", userDestinationTravel.Value)
						err = updateFieldValue(config, userDestinationTravel)
						if err == nil {
							fmt.Printf("contact(%s) - updated UserDestinationTravel : %s\n", user.Email, user.UserDestinationTravel)
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["UserDestinationTravel"].Id,
						Value:   user.UserDestinationTravel,
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created UserDestinationTravel : %s\n", user.Email, user.UserDestinationTravel)
					}
				}

				// user birthday

				userBirthday := UserBirthdayFieldMap[contactId]

				if userBirthday != nil {
					//update user birthday value
					if ConvertDateToString2(user.UserBirthday) != userBirthday.Value {

						userBirthday.Value = ConvertDateToString2(user.UserBirthday)
						fmt.Println("userBirthday.Value :", userBirthday.Value)
						err = updateFieldValue(config, userBirthday)
						if err == nil {
							fmt.Printf("contact(%s) - updated UserBirthday : %s\n", user.Email, ConvertDateToString2(user.UserBirthday))
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["UserBirthday"].Id,
						Value:   ConvertDateToString2(user.UserBirthday),
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created UserBirthday : %s\n", user.Email, ConvertDateToString2(user.UserBirthday))
					}
				}

				// user country

				userCountry := UserCountryFieldMap[contactId]

				if userCountry != nil {
					//update user country value
					if user.UserCountry != userCountry.Value {
						userCountry.Value = user.UserCountry
						fmt.Println("userCountry.Value :", userCountry.Value)
						err = updateFieldValue(config, userCountry)
						if err == nil {
							fmt.Printf("contact(%s) - updated UserCountry : %s\n", user.Email, user.UserCountry)
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["UserCountry"].Id,
						Value:   user.UserCountry,
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created UserCountry : %s\n", user.Email, user.UserCountry)
					}
				}

				// user residence

				userResidence := UserResidenceFieldMap[contactId]

				if userResidence != nil {
					//update user residence value
					if user.UserResidence != userResidence.Value {
						userResidence.Value = user.UserResidence
						fmt.Println("userResidence.Value :", userResidence.Value)
						err = updateFieldValue(config, userResidence)
						if err == nil {
							fmt.Printf("contact(%s) - updated UserResidence : %s\n", user.Email, user.UserResidence)
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["UserResidence"].Id,
						Value:   user.UserResidence,
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created UserResidence : %s\n", user.Email, user.UserResidence)
					}
				}

				// user state

				userState := UserStateFieldMap[contactId]

				if userState != nil {
					//update user state value
					if user.UserState != userState.Value {
						userState.Value = user.UserState
						fmt.Println("userState.Value :", userState.Value)
						err = updateFieldValue(config, userState)
						if err == nil {
							fmt.Printf("contact(%s) - updated UserState : %s\n", user.Email, user.UserState)
							updateCount++
						}
					}
				} else {
					_, err = createFieldValue(config, &CustomFieldValue{
						Contact: contactId,
						Field:   CustomFieldMap["UserState"].Id,
						Value:   user.UserState,
					})
					if err == nil {
						createCount++
						fmt.Printf("contact(%s) - created UserState : %s\n", user.Email, user.UserState)
					}
				}

				if user.Status != 1 {
					disabled := DisabledFieldMap[contactId]
					if disabled != nil {
						if disabled.Value == "0" {
							disabled.Value = "1"
							err = updateFieldValue(config, disabled)
							if err == nil {
								updateCount++
								fmt.Printf("contact(%s, %s) - updated Disabled \n", user.Email, contactId)
							}
						}

					} else {
						_, err = createFieldValue(config, &CustomFieldValue{
							Contact: contactId,
							Field:   CustomFieldMap["Disabled"].Id,
							Value:   "1",
						})
						if err == nil {
							createCount++
							fmt.Printf("contact(%s, %s) - created Disabled \n", user.Email, contactId)
						}
					}
				} else {
					disabled := DisabledFieldMap[contactId]
					if disabled != nil {
						if disabled.Value == "1" {
							disabled.Value = "0"
							err = updateFieldValue(config, disabled)
							if err == nil {
								updateCount++
								fmt.Printf("contact(%s, %s) - updated Enabled \n", user.Email, contactId)
							}
						}
					}

					agenctIdMap := CustomFieldValueMap["Agent ID"].(map[string]*CustomFieldValue)
					if agenctIdMap[contactId] == nil {
						_, err = createFieldValue(config, &CustomFieldValue{
							Contact: contactId,
							Field:   CustomFieldMap["Agency"].Id,
							Value:   user.AgencyName,
						})

						if err == nil {
							fmt.Printf("created custom field <Agency> for %s\n", user.Email)
						}
						_, err = createFieldValue(config, &CustomFieldValue{
							Contact: contactId,
							Field:   CustomFieldMap["Agency ID"].Id,
							Value:   ConvertIntToString(user.AgencyId),
						})

						if err == nil {
							fmt.Printf("created custom field <Agency ID> for %s\n", user.Email)
						}
						_, err = createFieldValue(config, &CustomFieldValue{
							Contact: contactId,
							Field:   CustomFieldMap["Agent ID"].Id,
							Value:   ConvertIntToString(user.Id),
						})

						if err == nil {
							fmt.Printf("created custom field <Agenct ID> for %s\n", user.Email)
						}
					}
				}

				//next tier
				if nextTierMap[user.Email] != nil {
					fields := []string{"Tier", "NextTier", "BookingsToNextTier"}
					values := []string{nextTierMap[user.Email].Tier, nextTierMap[user.Email].NextTier, ConvertIntToString(nextTierMap[user.Email].BookingsToNextTier)}
					err := createOrUpdateFieldBatch(config, fields, nil, values, contact)
					if err != nil {
						fmt.Printf("Failed to create or update fields for next tier %s\n", user.Email)
					}
					// if TierFieldMap[contactId] == nil {
					// 	//create field values
					// 	_, err = createFieldValue(config, &CustomFieldValue{
					// 		Contact: contactId,
					// 		Field:   CustomFieldMap["Tier"].Id,
					// 		Value:   nextTierMap[user.Email].Tier,
					// 	})
					// 	if err == nil {
					// 		fmt.Printf("created custom field <Tier> for %s\n", user.Email)
					// 	}

					// 	_, err = createFieldValue(config, &CustomFieldValue{
					// 		Contact: contactId,
					// 		Field:   CustomFieldMap["NextTier"].Id,
					// 		Value:   nextTierMap[user.Email].NextTier,
					// 	})
					// 	if err == nil {
					// 		fmt.Printf("created custom field <NextTier> for %s\n", user.Email)
					// 	}

					// 	_, err = createFieldValue(config, &CustomFieldValue{
					// 		Contact: contactId,
					// 		Field:   CustomFieldMap["BookingsToNextTier"].Id,
					// 		Value:   ConvertIntToString(nextTierMap[user.Email].BookingsToNextTier),
					// 	})

					// 	if err == nil {
					// 		fmt.Printf("created custom field <BookingsToNextTier> for %s\n", user.Email)
					// 	}
					// } else {
					// 	//update field values
					// 	if TierFieldMap[contactId].Value != nextTierMap[user.Email].Tier {
					// 		TierFieldMap[contactId].Value = nextTierMap[user.Email].Tier
					// 		err = updateFieldValue(config, TierFieldMap[contactId])
					// 		if err == nil {
					// 			fmt.Printf("updated custom field <Tier> for %s\n", user.Email)
					// 		}
					// 	}
					// 	if NextTierFieldMap[contactId].Value != nextTierMap[user.Email].NextTier {
					// 		NextTierFieldMap[contactId].Value = nextTierMap[user.Email].NextTier
					// 		err = updateFieldValue(config, NextTierFieldMap[contactId])
					// 		if err == nil {
					// 			fmt.Printf("updated custom field <NextTier> for %s\n", user.Email)
					// 		}
					// 	}

					// 	val := ConvertIntToString(nextTierMap[user.Email].BookingsToNextTier)
					// 	if BookingsToNextTierFieldMap[contactId].Value != val {
					// 		BookingsToNextTierFieldMap[contactId].Value = val
					// 		err = updateFieldValue(config, BookingsToNextTierFieldMap[contactId])
					// 		if err == nil {
					// 			fmt.Printf("updated custom field <BookingsToNextTier> for %s\n", user.Email)
					// 		}
					// 	}
					// }
				} else {
					if TierFieldMap[contactId] != nil {
						//remove field values
						fields := []string{"Tier", "NextTier", "BookingsToNextTier"}
						err = deleteFieldBatch(config, fields, contact)
						if err != nil {
							fmt.Printf("error = %s\n", err)
						}
					}
				}
			} else {
				if user.Status == 1 {
					// not exist in activeCompaign, create contact
					orgId := ""
					if user.AgencyId > 0 {
						orgId = ConvertIntToString(user.AgencyId)
					}

					if orgMap[orgId] == nil {
						orgId = ""
					}
					contactId, err := createContact(config, &Contact{
						Email:     user.Email,
						Phone:     user.Phone,
						FirstName: user.Firstname,
						LastName:  user.Lastname,
						OrgId:     orgId,
					})

					if err != nil || contactId == 0 {
						fmt.Printf("Failed to create new contact=%s\n", user.Email)
					} else {
						fmt.Printf("created new contact=%s, id=%d\n", user.Email, contactId)

						profile := utils.GetCountryFromProfile(user.ProfileId)

						_, err := createFieldValue(config, &CustomFieldValue{
							Contact: ConvertIntToString(contactId),
							Field:   CustomFieldMap["Profile"].Id,
							Value:   profile,
						})

						if err == nil {
							fmt.Printf("created custom field <Profile> for %s\n", user.Email)
						}
						_, err = createFieldValue(config, &CustomFieldValue{
							Contact: ConvertIntToString(contactId),
							Field:   CustomFieldMap["Agency"].Id,
							Value:   user.AgencyName,
						})

						if err == nil {
							fmt.Printf("created custom field <Agency> for %s\n", user.Email)
						}
						_, err = createFieldValue(config, &CustomFieldValue{
							Contact: ConvertIntToString(contactId),
							Field:   CustomFieldMap["Agency ID"].Id,
							Value:   ConvertIntToString(user.AgencyId),
						})

						if err == nil {
							fmt.Printf("created custom field <Agency ID> for %s\n", user.Email)
						}
						_, err = createFieldValue(config, &CustomFieldValue{
							Contact: ConvertIntToString(contactId),
							Field:   CustomFieldMap["Agent ID"].Id,
							Value:   ConvertIntToString(user.Id),
						})

						if err == nil {
							fmt.Printf("created custom field <Agenct ID> for %s\n", user.Email)
						}
					}
				}
			}
		}

		fmt.Printf("Checked user count = %d, created = %d, updated = %d\n", userCount, createCount, updateCount)
	} else {
		fmt.Printf("user fetch Error=%+v\n", err)
	}
}

func SmartCompareIntStrValues(value1, value2 string) int {

	value1Int, err1 := strconv.Atoi(value1)
	if err1 != nil {
		return 1
	}

	value2Int, err2 := strconv.Atoi(value2)
	if err2 != nil {
		return 1
	}

	return SmartCompareIntValues(value1Int, value2Int)
}

func SmartCompareIntValues(value1, value2 int) int {

	minValue := value1

	if minValue > value2 {
		minValue = value2
	}

	if minValue <= 21 {
		return value1 - value2
	}

	if minValue > 22 && minValue <= 100 {
		return value1/5 - value2/5
	}

	if minValue > 100 && minValue <= 400 {
		return value1/20 - value2/20
	}

	return value1/200 - value2/200
}

func checkAndUpdateCustomFields(config *config.Config) error {
	fmt.Println("Pulling custom fields...")
	customFields, err := getCustomFields(config)
	if err != nil {
		fmt.Printf("get custom fields error, %s\n", err)
		return err
	}
	fmt.Printf("Pulled custom fields - %d\n", len(customFields))
	for _, field := range customFields {
		CustomFieldMap[field.Title] = field
	}

	for idx, fieldName := range CustomFieldNames {
		if CustomFieldMap[fieldName] == nil {
			CustomFieldMap[fieldName], err = createField(config, &CustomField{
				Type:       CustomFieldTypes[idx],
				Title:      fieldName,
				Descript:   fieldName,
				IsRequired: "0",
				Defval:     "",
				Visible:    "1",
			})

			if err != nil {
				fmt.Printf("Cannot create custom field <" + fieldName + ">\n")
				return err
			} else {
				fmt.Printf("Created custom field <" + fieldName + ">\n")
			}
		} else if CustomFieldMap[fieldName].Type != CustomFieldTypes[idx] {
			fmt.Printf("Original type = %s, new type = %s\n", CustomFieldMap[fieldName].Type, CustomFieldTypes[idx])
			CustomFieldMap[fieldName].Type = CustomFieldTypes[idx]
			//need to update type
			err = updateField(config, CustomFieldMap[fieldName])
			if err != nil {
				fmt.Printf("Cannot update custom field <" + fieldName + ">\n")
				return err
			} else {
				fmt.Printf("Updated custom field <" + fieldName + ">\n")
			}
		}
	}

	//get custom field values
	fmt.Printf("Pulling custom field values...\n")
	fieldValues, err := getCustomFieldValues(config)
	if err != nil {
		fmt.Printf("Failed to get custom values\n")
		return err
	} else {
		fmt.Printf("custom fields count = %d\n", len(fieldValues))
	}
	for _, fieldName := range CustomFieldNames {
		CustomFieldValueMap[fieldName] = map[string]*CustomFieldValue{}
	}

	for _, item := range fieldValues {

		if item == nil {
			fmt.Println("checkAndUpdateCustomFields: item is null in fieldValues")
			continue
		}

		for _, fieldName := range CustomFieldNames {

			if CustomFieldMap[fieldName] == nil {
				fmt.Println("checkAndUpdateCustomFields: fieldName not in CustomFieldMap")
				continue
			}

			if item.Field == CustomFieldMap[fieldName].Id {
				valueMap := CustomFieldValueMap[fieldName].(map[string]*CustomFieldValue)
				valueMap[item.Contact] = item
			}
		}
		// if item.Field == CustomFieldMap["LoyaltyAmountActive"].Id {
		// 	LoyaltyAmountActiveFieldMap[item.Contact] = item
		// } else if item.Field == CustomFieldMap["LoyaltyAmountPending"].Id {
		// 	LoyaltyAmountPendingFieldMap[item.Contact] = item
		// } else if item.Field == CustomFieldMap["Disabled"].Id {
		// 	DisabledFieldMap[item.Contact] = item
		// }
	}

	return nil
}

func syncHoldItinerary(config *config.Config, contact *Contact, holdList []*HoldItinerary) error {
	fmt.Printf("Hold Itinerary work for %s\n", contact.Email)
	if holdList[0] != nil {
		fields := []string{"ItineraryHoldCode1", "ItineraryHoldGuestName1", "ItineraryHoldFirstCheckIn1", "ItineraryHoldHotelNumber1", "ItineraryHoldHotelNames1", "ItineraryHoldTill1", "ItineraryHoldHotelPictures1"}

		values := []string{
			holdList[0].ItineraryHoldCode,
			holdList[0].ItineraryHoldGuestName,
			ConvertDateToString2(holdList[0].ItineraryHoldFirstCheckIn),
			ConvertIntToString(holdList[0].ItineraryHoldHotelNumber),
			ConvertArrayToString(holdList[0].ItineraryHoldHotelNames),
			ConvertDateToString2(holdList[0].ItineraryHoldTill),
			holdList[0].ItineraryHoldHotelPictures,
		}

		ItineraryHoldCode1 := CustomFieldValueMap["ItineraryHoldCode1"].(map[string]*CustomFieldValue)[contact.Id]
		if ItineraryHoldCode1 != nil {
			if holdList[0].ItineraryHoldCode != ItineraryHoldCode1.Value {
				err := createOrUpdateFieldBatch(config, fields, nil, values, contact)
				if err != nil {
					return err
				}
			}
		} else {
			err := createOrUpdateFieldBatch(config, fields, nil, values, contact)
			if err != nil {
				return err
			}
		}
	}

	if len(holdList) > 1 && holdList[1] != nil {
		fields := []string{"ItineraryHoldCode2", "ItineraryHoldGuestName2", "ItineraryHoldFirstCheckIn2", "ItineraryHoldHotelNumber2", "ItineraryHoldHotelNames2", "ItineraryHoldTill2", "ItineraryHoldHotelPictures2"}
		values := []string{
			holdList[1].ItineraryHoldCode,
			holdList[1].ItineraryHoldGuestName,
			ConvertDateToString2(holdList[1].ItineraryHoldFirstCheckIn),
			ConvertIntToString(holdList[1].ItineraryHoldHotelNumber),
			ConvertArrayToString(holdList[1].ItineraryHoldHotelNames),
			ConvertDateToString2(holdList[1].ItineraryHoldTill),
			holdList[1].ItineraryHoldHotelPictures,
		}

		ItineraryHoldCode2 := CustomFieldValueMap["ItineraryHoldCode2"].(map[string]*CustomFieldValue)[contact.Id]
		if ItineraryHoldCode2 != nil {
			if holdList[1].ItineraryHoldCode != ItineraryHoldCode2.Value {
				err := createOrUpdateFieldBatch(config, fields, nil, values, contact)
				if err != nil {
					return err
				}
			}
		} else {
			err := createOrUpdateFieldBatch(config, fields, nil, values, contact)
			if err != nil {
				return err
			}
		}
	} else {
		fields := []string{"ItineraryHoldCode2", "ItineraryHoldGuestName2", "ItineraryHoldFirstCheckIn2", "ItineraryHoldHotelNumber2", "ItineraryHoldHotelNames2", "ItineraryHoldTill2", "ItineraryHoldHotelPictures2"}
		err := deleteFieldBatch(config, fields, contact)
		if err != nil {
			return err
		}
	}

	if len(holdList) > 2 && holdList[2] != nil {
		fields := []string{"ItineraryHoldCode3", "ItineraryHoldGuestName3", "ItineraryHoldFirstCheckIn3", "ItineraryHoldHotelNumber3", "ItineraryHoldHotelNames3", "ItineraryHoldTill3", "ItineraryHoldHotelPictures3"}
		values := []string{
			holdList[2].ItineraryHoldCode,
			holdList[2].ItineraryHoldGuestName,
			ConvertDateToString2(holdList[2].ItineraryHoldFirstCheckIn),
			ConvertIntToString(holdList[2].ItineraryHoldHotelNumber),
			ConvertArrayToString(holdList[2].ItineraryHoldHotelNames),
			ConvertDateToString2(holdList[2].ItineraryHoldTill),
			holdList[2].ItineraryHoldHotelPictures,
		}

		ItineraryHoldCode3 := CustomFieldValueMap["ItineraryHoldCode3"].(map[string]*CustomFieldValue)[contact.Id]
		if ItineraryHoldCode3 != nil {
			if holdList[2].ItineraryHoldCode != ItineraryHoldCode3.Value {
				err := createOrUpdateFieldBatch(config, fields, nil, values, contact)
				if err != nil {
					return err
				}
			}
		} else {
			err := createOrUpdateFieldBatch(config, fields, nil, values, contact)
			if err != nil {
				return err
			}
		}
	} else {
		fields := []string{"ItineraryHoldCode3", "ItineraryHoldGuestName3", "ItineraryHoldFirstCheckIn3", "ItineraryHoldHotelNumber3", "ItineraryHoldHotelNames3", "ItineraryHoldTill3", "ItineraryHoldHotelPictures3"}
		err := deleteFieldBatch(config, fields, contact)
		if err != nil {
			return err
		}
	}

	return nil
}

func createOrUpdateFieldBatch(config *config.Config, fields []string, smartComparisonFields map[string]bool, values []string, contact *Contact) error {
	for idx, field := range fields {
		FieldValue := CustomFieldValueMap[field].(map[string]*CustomFieldValue)[contact.Id]
		if FieldValue == nil {

			if CustomFieldMap[field] == nil {
				fmt.Printf("createOrUpdateFieldBatch: contact(%s) CustomFieldMap[field] %s not found", contact.Email, field)
				continue
			}

			if CustomFieldMap[field].Type == "date" && values[idx] == "0001-01-01" {
				return nil
			}
			_, err := createFieldValue(config, &CustomFieldValue{
				Contact: contact.Id,
				Field:   CustomFieldMap[field].Id,
				Value:   values[idx],
			})
			if err == nil {
				fmt.Printf("contact(%s) - created <"+field+"> : %s\n", contact.Email, values[idx])
			} else {
				return err
			}
		} else {

			if FieldValue.Value != values[idx] {

				if CustomFieldMap[field] == nil {
					fmt.Printf("createOrUpdateFieldBatch: contact(%s) CustomFieldMap[field] %s not found", contact.Email, field)
					continue
				}

				if smartComparisonFields != nil {
					if _, ok := smartComparisonFields[field]; ok {
						if SmartCompareIntStrValues(FieldValue.Value, values[idx]) == 0 {
							continue
						}
					}
				}

				if CustomFieldMap[field].Type == "date" && values[idx] == "0001-01-01" {
					FieldValue.Value = ""
				} else {
					FieldValue.Value = values[idx]
				}

				err := updateFieldValue(config, FieldValue)
				if err == nil {
					fmt.Printf("contact(%s) - updated <"+field+"> : %s\n", contact.Email, values[idx])
				} else {
					return err
				}
			}
		}
	}

	return nil
}

func deleteFieldBatch(config *config.Config, fields []string, contact *Contact) error {
	for _, field := range fields {
		FieldValue := CustomFieldValueMap[field].(map[string]*CustomFieldValue)[contact.Id]
		if FieldValue != nil && FieldValue.Value != "" {
			FieldValue.Value = ""
			err := updateFieldValue(config, FieldValue)
			if err == nil {
				fmt.Printf("contact(%s) - removed <"+field+">\n", contact.Email)
			} else {
				return err
			}
		}
	}

	return nil
}

func getStatusName(statusInt int) string {
	if statusInt == 1 {
		return "actived"
	} else {
		return "inactived"
	}
}

func getAccountOwner(raw string) string {
	if raw == "mikeking" {
		return "Michael King"
	} else if raw == "chantal" {
		return "Chantal Broad"
	} else if raw == "danny" {
		return "Danny Roche"
	} else if raw == "sharyn" {
		return "Sharyn Van der Veeken"
	} else {
		return "Chantal Broad"
	}
}
