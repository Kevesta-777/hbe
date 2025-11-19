package action

import (
	"encoding/json"
	"errors"
	"fmt"
	"roomres/action"
	. "roomres/api/model"
	"roomres/api/repository"
	apiutils "roomres/api/utils"
	"roomres/constants"
	"roomres/holidaytaxis"
	"roomres/model"
	repository2 "roomres/repository"
	roomresrep "roomres/repository"
	"roomres/rrcontext"
	"strings"
	"time"

	"github.com/jinzhu/gorm"
	"github.com/labstack/echo"
)

type TransferAction struct {
	Context                        echo.Context
	RrContext                      *rrcontext.Context
	TransferRepository             *repository.TransferRepository
	ProfileRepository              repository2.IProfileRepository
	TransferBookingRepository      roomresrep.ITransferBookingRepository
	SupplierStatementBookingAction *action.SupplierStatementBookingAction
	BookingAction                  *action.BookingAction
	HolidayTaxClient               *holidaytaxis.HolidayTaxClient
}

func NewTransferAction(context echo.Context, rrcontext *rrcontext.Context) *TransferAction {
	htProfile := rrcontext.Profile.GetVariableValueOrEmpty(repository2.HolidayTaxisSettingsEnum)
	return &TransferAction{
		Context:                        context,
		RrContext:                      rrcontext,
		ProfileRepository:              rrcontext.RepositoryFactory.CreateProfileRepository(),
		TransferRepository:             repository.NewTransferRepository(context.Get("db").(*gorm.DB)),
		TransferBookingRepository:      rrcontext.RepositoryFactory.CreateTransferBookingRepository(),
		SupplierStatementBookingAction: action.NewSupplierStatementBookingAction(rrcontext),
		BookingAction:                  action.NewBookingAction(rrcontext),
		HolidayTaxClient:               holidaytaxis.NewTransferBookingProviderByDbProfile(htProfile, rrcontext.Log),
	}
}

func (m *TransferAction) GetTransfers(searchItem *BookingAllSearch) (transfers []*Transfer, totalCount int, err error) {

	transfers, totalCount, err = m.TransferRepository.FindTransfers(searchItem)
	return
}

func (m *TransferAction) GetTransfer(id int) (*Transfer, error) {

	transfer, err := m.TransferRepository.Find(id)

	transfer.SupplierBookingStatements = m.SupplierStatementBookingAction.ListSupplierBookingStatementsByBookingId(id)

	if transfer.PaymentRef != "" && transfer.PaymentType == "cc" {
		profile := m.ProfileRepository.Get(transfer.ProfileId, true)
		stripeApiKey := profile.GetVariableValueOrEmpty(repository2.StripeApiKeyEnum)

		stripeInfo, err := apiutils.GetStripeInfo(transfer.PaymentRef, stripeApiKey)

		if err != nil {
			transfer.StripeInfoMessage = "unable to retrieve"
		} else {
			if stripeInfo.AmountRefunded > 0 {
				if stripeInfo.AmountRefunded == stripeInfo.Amount {
					transfer.StripeInfoMessage = fmt.Sprintf("stripe: %.2f$ - Fully Refunded", float32(stripeInfo.Amount)/100.0)
				} else {
					transfer.StripeInfoMessage = fmt.Sprintf("stripe: %.2f$ - Partially Refunded", float32(stripeInfo.Amount-stripeInfo.AmountRefunded)/100.0)
				}
			} else if stripeInfo.Captured {
				transfer.StripeInfoMessage = fmt.Sprintf("stripe: %.2f$ - Captured", float32(stripeInfo.AmountCaptured)/100.0)
			} else {
				transfer.StripeInfoMessage = fmt.Sprintf("stripe: %.2f$ - Not Captured", float32(stripeInfo.Amount)/100.0)
			}
		}
	}

	return transfer, err
}

func (m *TransferAction) GetTransferDetailsJSON(id int) (*model.TransferDetails, error) {
	transferJSON, err := m.TransferRepository.GetTransferDetailsJSON(id)
	transferBookingDetail := &model.TransferDetails{}
	err = json.Unmarshal([]byte(transferJSON), &transferBookingDetail)

	return transferBookingDetail, err
}

func (m *TransferAction) UpdateTransfer(transfer *Transfer) error {
	oldTransfer := m.TransferBookingRepository.Get(transfer.Id)

	oldTransfer.ItineraryCode = transfer.ItineraryCode
	oldTransfer.BookingReference = transfer.BookingRef
	oldTransfer.PaymentRef = transfer.PaymentRef
	oldTransfer.AgencyId = transfer.AgencyId
	oldTransfer.Firstname = transfer.FirstName
	oldTransfer.Lastname = transfer.LastName
	oldTransfer.Email = transfer.Email
	oldTransfer.Telephone = transfer.Telephone
	oldTransfer.PickupOneway = transfer.PickupOneway

	pickupOnewayStr := transfer.PickupOneway.Format("2006-01-02T15:04:05")

	transferBookingDetail := &model.TransferDetails{}
	json.Unmarshal([]byte(oldTransfer.DetailsJson), &transferBookingDetail)

	transferBookingDetail.BookingRequest.Request.Transfers[0] = transfer.TransferInfo[0]

	if transferBookingDetail.BookingRequest.Response == nil {
		transferBookingDetail.BookingRequest.Request.Transfers[0].TransferTime = transfer.TransferInfo[0].TransferTime
		transferBookingDetail.BookingRequest.Request.Transfers[0].TransferId = transfer.Id
		transferBookingDetail.BookingRequest.Request.Transfers[0].ProductType = transfer.TransferInfo[0].ProductType
		if transfer.TransferInfo[0].FromDetails != nil {
			transferBookingDetail.BookingRequest.Request.Transfers[0].FromDetails.Name = transfer.TransferInfo[0].FromDetails.Name
			if transfer.TransferInfo[0].FromDetails.Flight != nil {
				if transferBookingDetail.BookingRequest.Request.Transfers[0].FromDetails.Flight != nil {
					transferBookingDetail.BookingRequest.Request.Transfers[0].FromDetails.Flight.ArrivalDateTime = transfer.TransferInfo[0].FromDetails.Flight.ArrivalDateTime
					transferBookingDetail.BookingRequest.Request.Transfers[0].FromDetails.Flight.FlightNumber = transfer.TransferInfo[0].FromDetails.Flight.FlightNumber
				}
			}
			if transfer.TransferInfo[0].FromDetails.Accommodation != nil {
				transferBookingDetail.BookingRequest.Request.Transfers[0].FromDetails.Accommodation.PickupDateTime = transfer.TransferInfo[0].FromDetails.Accommodation.PickupDateTime
				transferBookingDetail.BookingRequest.Request.Transfers[0].FromDetails.Accommodation.PickupDateTime = transfer.TransferInfo[0].FromDetails.Accommodation.PickupDateTime
			}
		}
		if transfer.TransferInfo[0].ToDetails != nil {
			transferBookingDetail.BookingRequest.Request.Transfers[0].ToDetails.Name = transfer.TransferInfo[0].ToDetails.Name
			if transfer.TransferInfo[0].ToDetails.Flight != nil {
				if transferBookingDetail.BookingRequest.Request.Transfers[0].ToDetails.Flight != nil {
					transferBookingDetail.BookingRequest.Request.Transfers[0].ToDetails.Flight.DepartureDateTime = transfer.TransferInfo[0].ToDetails.Flight.DepartureDateTime
					transferBookingDetail.BookingRequest.Request.Transfers[0].ToDetails.Flight.FlightNumber = transfer.TransferInfo[0].ToDetails.Flight.FlightNumber
				}
			}
			if transfer.TransferInfo[0].ToDetails.Accommodation != nil {
				transferBookingDetail.BookingRequest.Request.Transfers[0].ToDetails.Accommodation.PickupDateTime = transfer.TransferInfo[0].ToDetails.Accommodation.PickupDateTime
				transferBookingDetail.BookingRequest.Request.Transfers[0].ToDetails.Accommodation.PickupDateTime = transfer.TransferInfo[0].ToDetails.Accommodation.PickupDateTime
			}
		}
	} else {
		transferBookingDetail.BookingRequest.Response.Transfers[0].TransferTime = transfer.TransferInfo[0].TransferTime
		transferBookingDetail.BookingRequest.Response.Transfers[0].TransferId = transfer.Id
		transferBookingDetail.BookingRequest.Response.Transfers[0].ProductType = transfer.TransferInfo[0].ProductType
		if transfer.TransferInfo[0].FromDetails != nil {
			transferBookingDetail.BookingRequest.Response.Transfers[0].FromDetails.Name = transfer.TransferInfo[0].FromDetails.Name
			if transfer.TransferInfo[0].FromDetails.Flight != nil {
				if transferBookingDetail.BookingRequest.Response.Transfers[0].FromDetails.Flight != nil {
					transferBookingDetail.BookingRequest.Response.Transfers[0].FromDetails.Flight.ArrivalDateTime = transfer.TransferInfo[0].FromDetails.Flight.ArrivalDateTime
					transferBookingDetail.BookingRequest.Response.Transfers[0].FromDetails.Flight.FlightNumber = transfer.TransferInfo[0].FromDetails.Flight.FlightNumber
				}
			}
			if transfer.TransferInfo[0].FromDetails.Accommodation != nil {
				transferBookingDetail.BookingRequest.Response.Transfers[0].FromDetails.Accommodation.PickupDateTime = transfer.TransferInfo[0].FromDetails.Accommodation.PickupDateTime
				transferBookingDetail.BookingRequest.Response.Transfers[0].FromDetails.Accommodation.PickupDateTime = transfer.TransferInfo[0].FromDetails.Accommodation.PickupDateTime
			}
		}
		if transfer.TransferInfo[0].ToDetails != nil {
			transferBookingDetail.BookingRequest.Response.Transfers[0].ToDetails.Name = transfer.TransferInfo[0].ToDetails.Name
			if transfer.TransferInfo[0].ToDetails.Flight != nil {
				if transferBookingDetail.BookingRequest.Response.Transfers[0].ToDetails.Flight != nil {
					transferBookingDetail.BookingRequest.Response.Transfers[0].ToDetails.Flight.DepartureDateTime = transfer.TransferInfo[0].ToDetails.Flight.DepartureDateTime
					transferBookingDetail.BookingRequest.Response.Transfers[0].ToDetails.Flight.FlightNumber = transfer.TransferInfo[0].ToDetails.Flight.FlightNumber
				}
			}
			if transfer.TransferInfo[0].ToDetails.Accommodation != nil {
				transferBookingDetail.BookingRequest.Response.Transfers[0].ToDetails.Accommodation.PickupDateTime = transfer.TransferInfo[0].ToDetails.Accommodation.PickupDateTime
				transferBookingDetail.BookingRequest.Response.Transfers[0].ToDetails.Accommodation.PickupDateTime = transfer.TransferInfo[0].ToDetails.Accommodation.PickupDateTime
			}
		}
	}

	transferBookingDetail.BookingRequest.PickupOneway = pickupOnewayStr

	if transferBookingDetail.BookingRequest.Request != nil {
		r := transferBookingDetail.BookingRequest.Request

		if r.Transfers[0].FromDetails != nil {
			fd := r.Transfers[0].FromDetails

			if fd.Flight != nil {
				fd.Flight.ArrivalDateTime = pickupOnewayStr
			}
			if fd.Accommodation != nil {
				fd.Accommodation.PickupDateTime = pickupOnewayStr
			}
			if fd.Cruise != nil {
				fd.Cruise.ArrivalDateTime = pickupOnewayStr
			}
		}
	}
	if transferBookingDetail.BookingRequest.Response != nil {
		r := transferBookingDetail.BookingRequest.Response

		if r.Transfers[0].FromDetails != nil {
			fd := r.Transfers[0].FromDetails

			if fd.Flight != nil {
				fd.Flight.ArrivalDateTime = pickupOnewayStr
			}
			if fd.Accommodation != nil {
				fd.Accommodation.PickupDateTime = pickupOnewayStr
			}
			if fd.Cruise != nil {
				fd.Cruise.ArrivalDateTime = pickupOnewayStr
			}
		}
	}

	detailsJson, err := json.Marshal(transferBookingDetail)

	if err != nil {
		oldTransfer.DetailsJson = "{}"
	} else {
		oldTransfer.DetailsJson = string(detailsJson)
	}

	return m.TransferRepository.Update(oldTransfer)
}

func MergeDiffsWithDetailJSON(oldTransfers *model.Transfer, diffMap map[string]interface{}) (err error) {

	assignStringIfNotEmpty := func(diffAttrib string, current *string) {
		if current == nil {
			return
		}
		if newValue, ok := diffMap[diffAttrib].(string); ok {
			*current = newValue
		}
	}

	//validate and set instructions
	assignStringIfNotEmpty(constants.TransferDiff_Instructions, oldTransfers.GetInstructions().GetInstruction())

	//validate and set transport Provider
	assignStringIfNotEmpty(constants.TransferDiff_TransportProvider, oldTransfers.GetTransportProvider())

	//validate and set Flight or Cruise number to and from
	assignStringIfNotEmpty(constants.TransferDiff_FromDetailsFlightNumber, oldTransfers.GetFromDetails().GetFlight().GetFlightNumber())
	assignStringIfNotEmpty(constants.TransferDiff_ToDetailsFlightNumber, oldTransfers.GetToDetails().GetFlight().GetFlightNumber())
	assignStringIfNotEmpty(constants.TransferDiff_FromDetailsShipName, oldTransfers.GetFromDetails().GetCruise().GetShipName())
	assignStringIfNotEmpty(constants.TransferDiff_ToDetailsShipName, oldTransfers.GetToDetails().GetCruise().GetShipName())

	//validate and set location name
	assignStringIfNotEmpty(constants.TransferDiff_FromDetailsLocationName, &oldTransfers.GetFromDetails().Name)
	assignStringIfNotEmpty(constants.TransferDiff_ToDetailsLocationName, &oldTransfers.GetToDetails().Name)

	//validate Accommodation to and from
	assignAccomIfExists := func(diffAttrib string, current *model.AccommodationLocation) {
		if current == nil {
			return
		}
		if newValue, ok := diffMap[diffAttrib].([]interface{}); ok {
			current.Name = newValue[0].(string)
			current.AddressLine1 = newValue[1].(string)
			current.AddressLine2 = newValue[2].(string)
			current.AddressLine3 = newValue[3].(string)
		}
	}
	fromAccom := oldTransfers.GetFromDetails().GetAccommodation()
	toAccom := oldTransfers.GetToDetails().GetAccommodation()
	assignAccomIfExists(constants.TransferDiff_FromDetailsAccommodation, fromAccom)
	assignAccomIfExists(constants.TransferDiff_ToDetailssAccommodation, toAccom)

	//validate and set contact and emergency numbers
	assignStringIfNotEmpty(constants.TransferDiff_ReconfirmationTelephone, oldTransfers.GetInstructions().GetReconfirmationTel())
	assignStringIfNotEmpty(constants.TransferDiff_EmergencyTelephone, oldTransfers.GetInstructions().GetEmergencyTel())

	//validate and set arrival and departure dates
	assignStringIfNotEmpty(constants.TransferDiff_PickUpTime, oldTransfers.GetFromDetails().GetFlight().GetArrivalDateTime())
	assignStringIfNotEmpty(constants.TransferDiff_PickUpTime, oldTransfers.GetFromDetails().GetCruise().GetArrivalDateTime())
	assignStringIfNotEmpty(constants.TransferDiff_PickUpTime, oldTransfers.GetFromDetails().GetAccommodation().GetPickupDateTime())
	assignStringIfNotEmpty(constants.TransferDiff_DepartureTime, oldTransfers.GetToDetails().GetFlight().GetDepartureDateTime())
	assignStringIfNotEmpty(constants.TransferDiff_DepartureTime, oldTransfers.GetToDetails().GetCruise().GetDepartureDateTime())
	assignStringIfNotEmpty(constants.TransferDiff_DepartureTime, oldTransfers.GetToDetails().GetAccommodation().GetPickupDateTime())

	assignIntIfNotEmpty := func(diffAttrib string, current *int) {
		if current == nil {
			return
		}
		if newValue, ok := diffMap[diffAttrib].(float64); ok { //unmarshall converts ints in JSON to floats.
			*current = int(newValue)
		}
	}

	//validate and set luggage
	assignIntIfNotEmpty(constants.TransferDiff_Luggage, oldTransfers.GetLuggage())

	//set num Passengers
	assignIntIfNotEmpty(constants.TransferDiff_NumAdults, &oldTransfers.NoAdults)
	assignIntIfNotEmpty(constants.TransferDiff_NumChildren, &oldTransfers.NoChildren)
	assignIntIfNotEmpty(constants.TransferDiff_NumInfants, &oldTransfers.NoInfants)

	return nil
}

func GenerateBookingNoteFromDiffSync(diffSync *[]model.TransferSupplierDiff) string {
	var sb strings.Builder
	sb.WriteString("Synced Booking with supplier data:\n")
	for _, diff := range *diffSync {
		sb.WriteString("<b>" + diff.Attrib + "</b>")
		sb.WriteString(":")
		if diff.Attrib == constants.TransferDiff_Instructions {
			sb.WriteString("<i> [*Changed*] </i>\n")
			continue
		}
		if ours, ok := diff.Ours.(string); ok {
			sb.WriteString(ours)
		}
		if ours, ok := diff.Ours.([]string); ok {
			for _, part := range ours {
				sb.WriteString(part)
				sb.WriteString(",")
			}
		}
		sb.WriteString(" => ")
		if theirs, ok := diff.Theirs.(string); ok {
			sb.WriteString(theirs)
		}
		if theirs, ok := diff.Theirs.([]string); ok {
			for _, part := range theirs {
				sb.WriteString(part)
				sb.WriteString(",")
			}
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

func (m *TransferAction) ApplyTransferDiff(id int, diffArray *[]model.TransferSupplierDiff) (err error) {
	var diffMap = make(map[string]interface{})

	for _, diff := range *diffArray {
		diffMap[diff.Attrib] = diff.Theirs
	}

	oldTransfer := m.TransferBookingRepository.Get(id)
	fullDetails := &model.TransferDetails{}
	json.Unmarshal([]byte(oldTransfer.DetailsJson), &fullDetails)
	htResponse := fullDetails.BookingRequest.Response.GetTransfer()
	if err != nil {
		return err
	}
	if htResponse == nil {
		apiResponse, err := m.HolidayTaxClient.GetBooking(oldTransfer.BookingReference)
		if err != nil {
			return err
		}
		htResponse = apiResponse.GetBooking().GetTransfer()
		fullDetails.BookingRequest.Response = &model.BookingRequestBody{
			General:   apiResponse.GetBooking().General,
			Pricing:   apiResponse.GetBooking().Pricing,
			Contact:   apiResponse.GetBooking().Contact,
			Transfers: []*model.Transfer{htResponse},
			Ref:       "ManualBooking",
		}
	}
	err = MergeDiffsWithDetailJSON(htResponse, diffMap)
	if err != nil {
		return err
	}
	err = MergeDiffsWithDetailJSON(fullDetails.BookingRequest.Request.GetTransfer(), diffMap) //Duplicate the data to request section🤷‍♂️
	if err != nil {
		return err
	}
	if pickUpTimeTop, ok := diffMap[constants.TransferDiff_PickUpTime].(string); ok {
		t, err := time.Parse(constants.Transfer_Time_Format, pickUpTimeTop)
		if err == nil {
			fullDetails.BookingRequest.PickupOneway = pickUpTimeTop
			m.TransferRepository.UpdatePickupDate(id, t)
		}
	}
	var detailsRaw []byte
	detailsRaw, err = json.Marshal(fullDetails)
	if err != nil {
		return err
	}
	err = m.TransferRepository.UpdateTransferDetailsJSON(id, string(detailsRaw))
	if err != nil {
		return err
	}
	noteResponse := m.BookingAction.AddBookingNote(&model.BookingAddNoteRequest{
		BookingId: id, Note: GenerateBookingNoteFromDiffSync(diffArray)})
	if noteResponse.ReturnCode == 0 {
		err = errors.New("could not generate comment for the diff")
	}

	return err
}
