package model

import (
	"fmt"
	"roomres/model/carrental"
	utils "roomres/utils"
	"strings"

	. "github.com/ahmetb/go-linq"
)

type CarRentalDetails struct {
	BookingRequest *CarRentalBookingRequest `json:"bookingRequest"`

	// ConfirmationRequest  interface{}         `json:"confirmationRequest"`
	ConfirmationResponse *carrental.VehResRS `json:"confirmationResponse"`

	CancellationResponse *carrental.VehCancelResRS `json:"cancellationResponse"`

	CancellationPolicyText string                   `json:"cancellationPolicyText"`
	RateDetail             *carrental.VehRateRuleRS `json:"rateDetail"`
	Errors                 interface{}              `json:"errors"`
}

type CarRentalSimple struct {
	VehicleName  string `json:"vehicleName"`
	VehicleCode  string `json:"vehicleCode"`
	PickupTime   string `json:"pickupTime"`
	DropoffTime  string `json:"dropoffTime"`
	FromLocation string `json:"fromLocation"`
	ToLocation   string `json:"toLocation"`
	Phone        string `json:"phone"`
	FullName     string `json:"fullName"`
}

func (m *CarRentalDetails) IsConfirmed() bool {
	return m.ConfirmationResponse != nil && m.ConfirmationResponse.VehResRSCore != nil && m.ConfirmationResponse.VehResRSCore.ReservationStatus == "Confirmed"
}

func (m *CarRentalDetails) GetName() string {
	vehicle := m.RateDetail.Vehicle
	return vehicle.VehMakeModel.Name + " or similar"
}

func (m *CarRentalDetails) GetNameBasic() string {
	vehicle := m.RateDetail.Vehicle
	return vehicle.VehMakeModel.Name
}

func (m *CarRentalDetails) GetPhone() string {
	return m.BookingRequest.Phone
}

func (m *CarRentalDetails) GetPickupTime() string {
	vehRentalCore := m.RateDetail.VehRentalCore
	return utils.ConvertStringToTimeWithFormat(vehRentalCore.PickUpDateTime, utils.LayoutUTC).Format(utils.LayoutDD_Month_YYYY_AT_HH_MM)
}

func (m *CarRentalDetails) GetDropoffTime() string {
	vehRentalCore := m.RateDetail.VehRentalCore
	return utils.ConvertStringToTimeWithFormat(vehRentalCore.ReturnDateTime, utils.LayoutUTC).Format(utils.LayoutDD_Month_YYYY_AT_HH_MM)
}

func (m *CarRentalDetails) GetFromLocation() string {

	LocationDetails := m.RateDetail.LocationDetails

	fromLocations := []string{}

	if LocationDetails[0].Address.StreetNmbr != "" {
		fromLocations = append(fromLocations, LocationDetails[0].Address.StreetNmbr)
	}
	if LocationDetails[0].Address.AddressLine != "" {
		fromLocations = append(fromLocations, LocationDetails[0].Address.AddressLine)
	}
	if LocationDetails[0].Address.CityName != "" {
		fromLocations = append(fromLocations, LocationDetails[0].Address.CityName)
	}
	if LocationDetails[0].Address.PostalCode != "" {
		fromLocations = append(fromLocations, LocationDetails[0].Address.PostalCode)
	}
	if LocationDetails[0].Address.StateProv != nil && LocationDetails[0].Address.StateProv.StateCode != "" {
		fromLocations = append(fromLocations, LocationDetails[0].Address.StateProv.StateCode)
	}
	if LocationDetails[0].Address.CountryName != "" {
		fromLocations = append(fromLocations, LocationDetails[0].Address.CountryName)
	}
	return strings.Join(fromLocations, ", ")
}

func (m *CarRentalDetails) GetToLocation() string {
	LocationDetails := m.RateDetail.LocationDetails
	toLocations := []string{}

	if LocationDetails[1].Address.StreetNmbr != "" {
		toLocations = append(toLocations, LocationDetails[1].Address.StreetNmbr)
	}
	if LocationDetails[1].Address.AddressLine != "" {
		toLocations = append(toLocations, LocationDetails[1].Address.AddressLine)
	}
	if LocationDetails[1].Address.CityName != "" {
		toLocations = append(toLocations, LocationDetails[1].Address.CityName)
	}
	if LocationDetails[1].Address.PostalCode != "" {
		toLocations = append(toLocations, LocationDetails[1].Address.PostalCode)
	}
	if LocationDetails[1].Address.StateProv != nil && LocationDetails[1].Address.StateProv.StateCode != "" {
		toLocations = append(toLocations, LocationDetails[1].Address.StateProv.StateCode)
	}
	if LocationDetails[1].Address.CountryName != "" {
		toLocations = append(toLocations, LocationDetails[1].Address.CountryName)
	}

	return strings.Join(toLocations, ", ")
}

func (m *CarRentalDetails) GetSupplierInfo() string {

	return ""
}

func (m *CarRentalDetails) GetProviderName() string {

	return ""
}

func (m *CarRentalDetails) GetPayableByInfo() string {

	return ""
}

func (m *CarRentalDetails) GetNotes() string {

	return ""
}

func (m *CarRentalDetails) GetBookingComments() string {

	return ""
}

func (m *CarRentalDetails) GetCancelPolicies() string {

	return m.CancellationPolicyText
}

func (m *CarRentalDetails) GetSupplierImage() string {

	return m.RateDetail.TPA_Extensions.SupplierLogo.Url
}

func (m *CarRentalDetails) GetVehicleImage() string {

	return m.RateDetail.Vehicle.PictureURL
}

func (m *CarRentalDetails) GetCategory() string {
	VEHICLE_CATEGORIES := []string{
		"",
		"Car",
		"Van",
		"SUV",
		"Convertible",
		"Truck",
		"Motorcycle",
		"Limo",
		"Station Wagon",
		"Pickup",
		"Motorhome",
		"All-Terrain",
		"Recreational",
		"Sport",
		"Special",
		"Extended cab pickup",
		"Regular cab pickup",
		"Special offer",
		"Coupe",
		"Monospace",
		"2 wheel vehicle",
		"Roadster",
		"Crossover",
		"Commercial van/truck",
		"2-3 door car",
		"2/4 door car",
		"4-5 door car",
		"Premium Elite",
	}

	return VEHICLE_CATEGORIES[m.RateDetail.Vehicle.VehType.VehicleCategory]
}

func (m *CarRentalDetails) GetPassengers() int {

	return m.RateDetail.Vehicle.PassengerQuantity
}

func (m *CarRentalDetails) GetDoors() int {

	return m.RateDetail.Vehicle.VehType.DoorCount
}

func (m *CarRentalDetails) GetBags() int {

	return m.RateDetail.Vehicle.BaggageQuantity
}

func (m *CarRentalDetails) IsAutomatic() string {

	return m.RateDetail.Vehicle.TransmissionType
}

func (m *CarRentalDetails) IsAirCondition() string {

	if m.RateDetail.Vehicle.AirConditionInd {
		return "Air Conditional"
	}

	return "No Air Conditional"
}

func (m *CarRentalDetails) GetAddress() string {
	addresses := []string{}
	if m.BookingRequest.Address != "" {
		addresses = append(addresses, m.BookingRequest.Address)
	}
	if m.BookingRequest.Street != "" {
		addresses = append(addresses, m.BookingRequest.Street)
	}
	if m.BookingRequest.City != "" {
		addresses = append(addresses, m.BookingRequest.City)
	}
	if m.BookingRequest.PostalCode != "" {
		addresses = append(addresses, m.BookingRequest.PostalCode)
	}
	if m.BookingRequest.Country != "" {
		addresses = append(addresses, m.BookingRequest.Country)
	}
	return strings.Join(addresses, ", ")
}

func (m *CarRentalDetails) GetCNReservationID() string {
	if m.ConfirmationResponse != nil {
		if m.ConfirmationResponse.VehResRSCore.VehReservation.VehSegmentCore.ConfIDs[0].ID_Context != "" {
			return m.ConfirmationResponse.VehResRSCore.VehReservation.VehSegmentCore.ConfIDs[0].ID_Context
		} else {
			return m.ConfirmationResponse.VehResRSCore.VehReservation.VehSegmentCore.ConfIDs[1].ID_Context
		}
	}

	return ""
}

func (m *CarRentalDetails) GetRoomResReservationID() string {
	if m.ConfirmationResponse != nil {
		if m.ConfirmationResponse.VehResRSCore.VehReservation.VehSegmentCore.ConfIDs[0].ID != "" {
			return m.ConfirmationResponse.VehResRSCore.VehReservation.VehSegmentCore.ConfIDs[0].ID
		} else {
			return m.ConfirmationResponse.VehResRSCore.VehReservation.VehSegmentCore.ConfIDs[1].ID
		}
	}

	return ""
}

func (m *CarRentalDetails) GetSupplierIdentifier() string {
	if m.ConfirmationResponse != nil && m.ConfirmationResponse.VehResRSCore.VehReservation.Customer.Primary.PaymentForm != nil {
		return m.ConfirmationResponse.VehResRSCore.VehReservation.Customer.Primary.PaymentForm.Voucher.SupplierIdentifier
	}

	return ""
}

func (m *CarRentalDetails) GetReservationStatus() string {
	if m.ConfirmationResponse != nil {
		return m.ConfirmationResponse.VehResRSCore.ReservationStatus
	}
	return ""
}

func (m *CarRentalDetails) GetReservationDate() string {
	if m.ConfirmationResponse != nil {
		return m.ConfirmationResponse.TimeStamp.Format(utils.LayoutDDMMYYYY_HH_MM_Backslash)
	}
	return ""
}

func (m *CarRentalDetails) GetPhoneNumberOfRentalStation() string {
	if m.RateDetail != nil {
		phoneNumbers := []string{}
		if m.RateDetail.LocationDetails[0].Telephone[0].PhoneNumber != "" {
			phoneNumbers = append(phoneNumbers, m.RateDetail.LocationDetails[0].Telephone[0].PhoneNumber)
		}
		if m.RateDetail.LocationDetails[0].Telephone[1].PhoneNumber != "" {
			phoneNumbers = append(phoneNumbers, m.RateDetail.LocationDetails[0].Telephone[1].PhoneNumber)
		}

		return strings.Join(phoneNumbers, ",")
	}

	return ""
}

func (m *CarRentalDetails) GetPhoneNumberOfReturnStation() string {
	if m.RateDetail != nil {
		phoneNumbers := []string{}
		if m.RateDetail.LocationDetails[1].Telephone[0].PhoneNumber != "" {
			phoneNumbers = append(phoneNumbers, m.RateDetail.LocationDetails[1].Telephone[0].PhoneNumber)
		}
		if m.RateDetail.LocationDetails[1].Telephone[1].PhoneNumber != "" {
			phoneNumbers = append(phoneNumbers, m.RateDetail.LocationDetails[1].Telephone[1].PhoneNumber)
		}

		return strings.Join(phoneNumbers, ",")
	}

	return ""
}

func (m *CarRentalDetails) GetOperationTimeText(operationTime *carrental.OperationTime) string {
	dayOfWeek := ""
	if operationTime.Mon {
		dayOfWeek = "Monday"
	} else if operationTime.Tue {
		dayOfWeek = "Tuesday"
	} else if operationTime.Weds {
		dayOfWeek = "Wednesday"
	} else if operationTime.Thur {
		dayOfWeek = "Thursday"
	} else if operationTime.Fri {
		dayOfWeek = "Friday"
	} else if operationTime.Sat {
		dayOfWeek = "Saturday"
	} else if operationTime.Sun {
		dayOfWeek = "Sunday"
	}

	return fmt.Sprintf("%s  %s-%s", dayOfWeek, operationTime.Start, operationTime.End)
}

func (m *CarRentalDetails) GetOpeningHoursRentalStation() []string {
	if m.RateDetail != nil {
		openingHours := []string{}
		if m.RateDetail.LocationDetails[0].AdditionalInfo.OperationSchedules != nil {
			for _, item := range m.RateDetail.LocationDetails[0].AdditionalInfo.OperationSchedules.OperationSchedule[0].OperationTime {
				openingHours = append(openingHours, m.GetOperationTimeText(item))
			}
		}

		return openingHours
	}

	return []string{}
}

func (m *CarRentalDetails) GetOpeningHoursReturnStation() []string {
	if m.RateDetail != nil {
		openingHours := []string{}
		if m.RateDetail.LocationDetails[1].AdditionalInfo.OperationSchedules != nil {
			for _, item := range m.RateDetail.LocationDetails[1].AdditionalInfo.OperationSchedules.OperationSchedule[0].OperationTime {
				openingHours = append(openingHours, m.GetOperationTimeText(item))
			}
		}

		return openingHours
	}

	return []string{}
}

func (m *CarRentalDetails) GetProductInformation() string {
	if m.ConfirmationResponse != nil {
		return m.ConfirmationResponse.VehResRSInfo.TPA_Extensions.ProductInformation.Url
	}

	return ""
}

func (m *CarRentalDetails) IsHertz() bool {
	if m.ConfirmationResponse != nil {
		return m.ConfirmationResponse.VehResRSCore.VehReservation.VehSegmentCore.Vendor.CompanyShortName == "Hertz"
	}

	return false
}

func (m *CarRentalDetails) IsAvis() bool {
	if m.ConfirmationResponse != nil {
		return m.ConfirmationResponse.VehResRSCore.VehReservation.VehSegmentCore.Vendor.CompanyShortName == "Avis" || m.ConfirmationResponse.VehResRSCore.VehReservation.VehSegmentCore.Vendor.CompanyShortName == "Budget"
	}

	return false
}

func (m *CarRentalDetails) IsKeyInGo() bool {
	if m.ConfirmationResponse != nil {
		return m.ConfirmationResponse.VehResRSCore.VehReservation.VehSegmentCore.Vendor.CompanyShortName == "Key'n Go"
	}

	return false
}

func (m *CarRentalDetails) GetRentalDays() int {
	if m.ConfirmationResponse != nil {
		rentalCore := From(m.ConfirmationResponse.VehResRSCore.VehReservation.VehSegmentCore.RentalRate.VehicleCharges.VehicleCharge).Where(func(item interface{}) bool {
			resp := item.(*carrental.VehicleCharge)
			if resp.Purpose == "original" {
				return true
			}

			return false
		}).First()
		return rentalCore.(*carrental.VehicleCharge).Calculation.Quantity
	}

	return 0
}

func (m *CarRentalDetails) GetAccountingInformation() string {
	if m.RateDetail != nil {
		if m.RateDetail.TPA_Extensions.AccountingInformation != nil && m.RateDetail.TPA_Extensions.AccountingInformation.AvNo != "" {
			return m.RateDetail.TPA_Extensions.AccountingInformation.AvNo
		}
		if m.RateDetail.TPA_Extensions.AccountingInformation != nil && m.RateDetail.TPA_Extensions.AccountingInformation.BuNo != "" {
			return m.RateDetail.TPA_Extensions.AccountingInformation.BuNo
		}
		if m.RateDetail.TPA_Extensions.AccountingInformation != nil && m.RateDetail.TPA_Extensions.AccountingInformation.AccountingNo != "" {
			return m.RateDetail.TPA_Extensions.AccountingInformation.AccountingNo
		}
	}

	return ""
}

func (m *CarRentalDetails) GetIATA() string {
	if m.RateDetail.TPA_Extensions.AccountingInformation != nil && m.RateDetail.TPA_Extensions.AccountingInformation.IATA != "" {
		return m.RateDetail.TPA_Extensions.AccountingInformation.IATA
	}

	return ""
}

func (m *CarRentalDetails) GetRateCode() string {
	if m.RateDetail.TPA_Extensions.AccountingInformation != nil && m.RateDetail.TPA_Extensions.AccountingInformation.RateCode != "" {
		return m.RateDetail.TPA_Extensions.AccountingInformation.RateCode
	}

	return ""
}

func (m *CarRentalDetails) GetPreRegistrationUrl() string {
	if m.RateDetail.TPA_Extensions.CoverageDetails != nil && m.RateDetail.TPA_Extensions.CoverageDetails.MetaItem != nil {
		return m.RateDetail.TPA_Extensions.CoverageDetails.MetaItem.Url
	}

	return ""
}

func (m *CarRentalDetails) HasAdditionalItems() bool {
	return m.BookingRequest.SpecialEquipPrefs != nil && (len(m.BookingRequest.SpecialEquipPrefs) > 0)
}
