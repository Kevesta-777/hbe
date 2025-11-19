package email

import (
	"encoding/json"
	"fmt"
	"os"
	"roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) GenerateCustomerTransferCoupon(bookingId int) *model.Coupon {

	template := resource.CreateTransferCouponTemplate()

	var data struct {
		Agency             *repository.Agency
		User               *repository.User
		TransferBooking    *repository.TransferBooking
		Profile            *repository.Profile
		AffiliateProfile   *repository.AffiliateProfile
		TransportProvider  string
		ProductDescription string
		Coupon             string
		Email              string
		From               string
		DepartureDateTime  string
		To                 string
		ArrivalDateTime    string
		BookingDate        string
		VehicleType        string
		TransferTime       int
		TransferId         int
		Transfers          []*model.Transfer
		Instructions       *model.Instructions

		NumberOfPax       int
		NumberOfSuitcases int
		NumberOfBooking   int

		AgencySetting *repository.AgencySettings
	}

	details := &model.TransferDetails{}

	data.TransferBooking = m.TransferBookingRepository.Get(bookingId)
	json.Unmarshal([]byte(data.TransferBooking.DetailsJson), &details)
	data.Transfers = details.BookingRequest.Request.Transfers
	if details.BookingRequest.Response == nil {
		data.Transfers = details.BookingRequest.Request.Transfers
		data.Instructions = details.BookingRequest.Request.Transfers[0].Instructions
		data.TransportProvider = details.BookingRequest.Request.Transfers[0].TransportProvider
		data.ProductDescription = details.BookingRequest.Request.Transfers[0].ProductDescription
		data.VehicleType = details.BookingRequest.Request.Transfers[0].ProductType
		data.TransferTime = details.BookingRequest.Request.Transfers[0].TransferTime
		data.TransferId = details.BookingRequest.Request.Transfers[0].TransferId
		data.NumberOfSuitcases = details.BookingRequest.Request.Transfers[0].Luggage
	} else {
		data.Transfers = details.BookingRequest.Response.Transfers
		data.Instructions = details.BookingRequest.Response.Transfers[0].Instructions
		data.TransportProvider = details.BookingRequest.Response.Transfers[0].TransportProvider
		data.ProductDescription = details.BookingRequest.Response.Transfers[0].ProductDescription
		data.VehicleType = details.BookingRequest.Response.Transfers[0].ProductType
		data.TransferTime = details.BookingRequest.Response.Transfers[0].TransferTime
		data.TransferId = details.BookingRequest.Response.Transfers[0].TransferId
		data.NumberOfSuitcases = details.BookingRequest.Response.Transfers[0].Luggage
	}
	data.Email = data.TransferBooking.Email
	data.User = m.UserRepository.Get(data.TransferBooking.UserId)
	data.Agency = m.AgencyRepository.Get(data.TransferBooking.AgencyId)
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)
	data.Coupon = ""

	data.AgencySetting = m.AgencyRepository.GetSettings(data.TransferBooking.AgencyId)

	data.NumberOfPax = NumberOfPax(data.Transfers)
	data.NumberOfBooking = 0
	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
	}
	/*------------ Local test for email  ---------------*/
	pdf_transfer_f, err := os.OpenFile(
		"../temp/coupon_transfer.html",
		os.O_WRONLY|os.O_TRUNC|os.O_CREATE,
		0666,
	)

	if err != nil {
		// print it out
		fmt.Println("File open fail!")
	}
	defer pdf_transfer_f.Close()

	byteSlice := []byte(output)
	_, err = pdf_transfer_f.Write(byteSlice)
	if err != nil {
		fmt.Println("File writing fail!")
	}
	/*--------------------------------------------------*/
	couponPdf, _ := m.PdfClient.HtmlToPdf(&utils.PdfRequest{Html: output})

	return &model.Coupon{Body: couponPdf.Pdf}
}

func NumberOfPax(transfers []*model.Transfer) int {

	number := 0

	for _, v := range transfers {

		number += v.NoAdults + v.NoChildren + v.NoInfants
	}

	return number
}
