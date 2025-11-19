
package main

import (
    // "fmt"
    // "testing"
    // "encoding/json"
    
    // hbecommon "roomres/hbe/common"
    // // roomresutils "roomres/utils"
    //  "roomres/providers/getaroom"
    
)

// var hotelProviderSettingForGetaroom hbecommon.HotelProviderSettings = hbecommon.HotelProviderSettings{
//  SearchEndPoint:  "https://availability.integration2.testaroom.com/api/1.1/room_availability",
//  ApiKey:          "96ab6bf1-edf6-5e2f-b957-9df5f5cb0f59",
//  SecretKey:       "e2eea6cd-5ff1-5ebb-b648-2d13d53c47e9",
// }

// func TestBookingSample(t *testing.T) {
//     // var searchRequest hbecommon.HotelSearchRequest
//     getaroomClient:= getaroom.NewHotelBookingProvider(&hotelProviderSettingForGetaroom,nil)
// 	getaroomClient.Init()
//     jsonBookRequest := `{
//         "HotelId":"bf7bdcbc-83e5-4fba-b3a9-bc0f97f222f5",
//         "Rooms":[
//             {
//                 "Ref":"{\"RoomId\":\"3488e4f5-9435-49a8-8b16-c191052f3198\", \"Token\":\"3,4cff7cb1eb6cf6799d0009e1,ac61253a34bf8d851a1e251d0fa4856527feaa88\",\"RateId\":\"206429568\"}"
//             }
//         ]   
//     }`
//     var bookingHotelRequest *hbecommon.BookingHotel
// 	bookingHotelRequest = new(hbecommon.BookingHotel)
// 	err := json.Unmarshal([]byte(jsonBookRequest), bookingHotelRequest)
//     if err != nil {
//         t.Errorf("Cannot parse request json : %s", err)
//         return
// 	}
// 	str_res,_ := json.Marshal(bookingHotelRequest)
// 	fmt.Printf("str_res=====%s", str_res)
// }

func CreateHttpHeaders() map[string]string {

    return map[string]string{
       "Content-Type": "multipart/form-data; boundary=1",
    }
}

