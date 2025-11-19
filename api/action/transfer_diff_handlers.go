package action

import (
	"errors"
	"reflect"
	"roomres/constants"
	"roomres/model"
	"roomres/utils"
)

func pureHandleTransferLocationDiffs(
	diffs *[]*model.TransferSupplierDiff,
	theirTransfers *model.Transfer,
	ourTransfers *model.Transfer,
) error {
	locationNameToTheirs := theirTransfers.GetToDetails().Name
	locationNameFromTheirs := theirTransfers.GetFromDetails().Name
	locationNameToOurs := ourTransfers.GetToDetails().Name
	locationNameFromOurs := ourTransfers.GetFromDetails().Name

	if locationNameToTheirs != "" && locationNameToOurs != locationNameToTheirs {
		*diffs = append(*diffs, &model.TransferSupplierDiff{
			Attrib: constants.TransferDiff_ToDetailsLocationName,
			Ours:   locationNameToOurs,
			Theirs: locationNameToTheirs,
		})
	}
	if locationNameFromTheirs != "" && locationNameFromOurs != locationNameFromTheirs {
		*diffs = append(*diffs, &model.TransferSupplierDiff{
			Attrib: constants.TransferDiff_FromDetailsLocationName,
			Ours:   locationNameFromOurs,
			Theirs: locationNameFromTheirs,
		})
	}

	//flight no to or from and accommodation
	var transferEnumArray [2]int
	originTheirs, theirsOriginTypeEnum := theirTransfers.GetFromDetails().GetSubLocation()
	originOurs, oursOriginTypeEnum := ourTransfers.GetFromDetails().GetSubLocation()
	destinationTheirs, theirsDestinationTypeEnum := theirTransfers.GetToDetails().GetSubLocation()
	destinationOurs, oursDestinationTypeEnum := ourTransfers.GetToDetails().GetSubLocation()
	if theirsOriginTypeEnum != oursOriginTypeEnum {
		return errors.New("Unable to resolve mismatch between origin types in supplier data vs our data.")
	}
	if theirsDestinationTypeEnum != oursDestinationTypeEnum {
		return errors.New("Unable to resolve mismatch between destination types in supplier data vs our data.")
	}
	transferEnumArray[constants.TransferEnum_TO] = theirsOriginTypeEnum
	transferEnumArray[constants.TransferEnum_FROM] = theirsDestinationTypeEnum

	doLocationDiff := func(theirs model.LocationSpecificDetail, ours model.LocationSpecificDetail, isFrom bool) {
		if ours != nil && theirs != nil &&
			theirs.GetLocationType() == ours.GetLocationType() {
			fromToStr := utils.Ternary(isFrom, "From Details ", "To Details ")

			theirIdentifer := theirs.GetIdentifier()
			ourIdentifier := ours.GetIdentifier()
			var isEqual = true
			if theirs.GetLocationType() == "Accommodation" &&
				!reflect.DeepEqual(theirIdentifer, ourIdentifier) {
				isEqual = false
			}
			if theirs.GetLocationType() != "Accommodation" &&
				*theirIdentifer.(*string) != *ourIdentifier.(*string) {
				isEqual = false
			}
			if !isEqual {
				*diffs = append(*diffs, &model.TransferSupplierDiff{
					Attrib: fromToStr + theirs.GetLocationType(),
					Ours:   ourIdentifier,
					Theirs: theirIdentifer,
				})
			}
			if theirs.GetRendevousTime() != ours.GetRendevousTime() {
				pickUpDepartStr := utils.Ternary(isFrom, constants.TransferDiff_PickUpTime, constants.TransferDiff_DepartureTime)
				*diffs = append(*diffs, &model.TransferSupplierDiff{
					Attrib: pickUpDepartStr,
					Ours:   ours.GetRendevousTime(),
					Theirs: theirs.GetRendevousTime(),
				})
			}
		}
	}
	doLocationDiff(originTheirs, originOurs, true)
	doLocationDiff(destinationTheirs, destinationOurs, false)

	return nil
}

func PureGetSupplierDiffFromTransferDetail(
	transferDetails *model.TransferDetails,
	holidayTaxiBooking *model.Transfer,
) ([]*model.TransferSupplierDiff, error) {
	diffs := make([]*model.TransferSupplierDiff, 0)
	var err error = nil
	theirTransfers := holidayTaxiBooking
	if theirTransfers == nil {
		return diffs, errors.New("Could not get transfer details from Holiday Taxis")
	}
	ourTransfers := transferDetails.BookingRequest.Response.GetTransfer()
	if ourTransfers == nil {
		ourTransfers = transferDetails.BookingRequest.Request.GetTransfer()
	}

	err = pureHandleTransferLocationDiffs(&diffs, theirTransfers, ourTransfers)
	if err != nil {
		return diffs, err
	}

	//instruction
	theirInstruction := theirTransfers.GetInstructions().Instruction
	var ourInstruction string

	//Reconfirm Numbers:
	theirReconfirmationTel := theirTransfers.GetInstructions().ReConfirmationTel
	var ourReconfirmationTel string
	theirEmergencyTel := theirTransfers.GetInstructions().EmergencyTel
	var ourEmergencyTel string

	if ourTransfers.GetInstructions() == nil {
		ourInstruction = ""
		ourReconfirmationTel = ""
		ourEmergencyTel = ""
	} else {
		ourInstruction = ourTransfers.GetInstructions().Instruction
		ourReconfirmationTel = ourTransfers.GetInstructions().ReConfirmationTel
		ourEmergencyTel = ourTransfers.GetInstructions().EmergencyTel
	}
	if theirInstruction != ourInstruction && theirInstruction != "" {
		diffs = append(diffs, &model.TransferSupplierDiff{
			Attrib: constants.TransferDiff_Instructions,
			Ours:   ourInstruction,
			Theirs: theirInstruction,
		})
	}

	if theirReconfirmationTel != ourReconfirmationTel && theirReconfirmationTel != "" {
		diffs = append(diffs, &model.TransferSupplierDiff{
			Attrib: constants.TransferDiff_ReconfirmationTelephone,
			Theirs: theirReconfirmationTel,
			Ours:   ourReconfirmationTel,
		})
	}

	if theirEmergencyTel != ourEmergencyTel && theirEmergencyTel != "" {
		diffs = append(diffs, &model.TransferSupplierDiff{
			Attrib: constants.TransferDiff_EmergencyTelephone,
			Theirs: theirEmergencyTel,
			Ours:   ourEmergencyTel,
		})
	}

	//transportprovider
	theirTravelProvider := theirTransfers.TransportProvider
	ourTravelProvider := ourTransfers.TransportProvider
	if theirTravelProvider != ourTravelProvider && theirInstruction != "" {
		diffs = append(diffs, &model.TransferSupplierDiff{
			Attrib: constants.TransferDiff_TransportProvider,
			Ours:   ourTravelProvider,
			Theirs: theirTravelProvider,
		})
	}

	theirLuggage := *(theirTransfers.GetLuggage())
	ourLuggage := *(ourTransfers.GetLuggage())
	if theirLuggage != ourLuggage {
		diffs = append(diffs, &model.TransferSupplierDiff{
			Attrib: constants.TransferDiff_Luggage,
			Theirs: theirLuggage,
			Ours:   ourLuggage,
		})
	}

	theirNumAdults := theirTransfers.NoAdults
	theirNumChildren := theirTransfers.NoChildren
	theirNumInfants := theirTransfers.NoInfants
	ourNumAdults := ourTransfers.NoAdults
	ourNumChildren := ourTransfers.NoChildren
	ourNumInfants := ourTransfers.NoInfants
	if theirNumAdults != ourNumAdults {
		diffs = append(diffs, &model.TransferSupplierDiff{
			Attrib: constants.TransferDiff_NumAdults,
			Theirs: theirNumAdults,
			Ours:   ourNumAdults,
		})
	}
	if theirNumChildren != ourNumChildren {
		diffs = append(diffs, &model.TransferSupplierDiff{
			Attrib: constants.TransferDiff_NumChildren,
			Theirs: theirNumChildren,
			Ours:   ourNumChildren,
		})
	}
	if theirNumInfants != ourNumInfants {
		diffs = append(diffs, &model.TransferSupplierDiff{
			Attrib: constants.TransferDiff_NumInfants,
			Theirs: theirNumInfants,
			Ours:   ourNumInfants,
		})
	}

	return diffs, err
}
