package action

import (
	"fmt"
	"roomres/repository"
	"roomres/rrcontext"
)

type BookingMatchAction struct {
	Context *rrcontext.Context

	BookingRepository         repository.IBookingRepository
	ProfileRepository         repository.IProfileRepository
	SupplierBookingRepository repository.ISupplierBookingRepository
}

func NewBookingMatchAction(context *rrcontext.Context) *BookingMatchAction {
	return &BookingMatchAction{
		Context: context,

		BookingRepository:         context.RepositoryFactory.CreateBookingRepository(),
		ProfileRepository:         context.RepositoryFactory.CreateProfileRepository(),
		SupplierBookingRepository: context.RepositoryFactory.CreateSupplierBookingRepository(),
	}
}

func (m *BookingMatchAction) SupplierBookingMatching(providerId int) error {
	fmt.Printf("SupplierBookingMatching [%d] Starting...\n", providerId)
	err := m.SupplierBookingRepository.UpdateUnmatchedBookings(providerId)
	if err != nil {
		fmt.Printf("SupplierBookingMatching [%d] Error at UpdateUnmatchedBookings= %s\n", providerId, err.Error())
		return err
	}
	err = m.SupplierBookingRepository.UpdateIsError(providerId)
	if err != nil {
		fmt.Printf("SupplierBookingMatching [%d] Error at UpdateIsError = %s\n", providerId, err.Error())
		return err
	}
	err = m.SupplierBookingRepository.UpdateIsMismatchAmount(providerId)
	if err != nil {
		fmt.Printf("SupplierBookingMatching [%d] Error at UpdateIsMismatchAmount = %s\n", providerId, err.Error())
		return err
	}
	err = m.SupplierBookingRepository.UpdateIsMismatchCancellation(providerId)
	if err != nil {
		fmt.Printf("SupplierBookingMatching [%d] Error at UpdateIsMismatchCancellation = %s\n", providerId, err.Error())
		return err
	}

	fmt.Printf("SupplierBookingMatching [%d] Done\n", providerId)

	return nil
}

func (m *BookingMatchAction) IndividualBookingMatching(supplerBookingId int) error {
	err := m.SupplierBookingRepository.UpdateUnmatchedBooking(supplerBookingId)
	if err != nil {
		return err
	}
	err = m.SupplierBookingRepository.UpdateIsErrorIndividual(supplerBookingId)
	if err != nil {
		return err
	}
	err = m.SupplierBookingRepository.UpdateIsMismatchAmountIndividual(supplerBookingId)
	if err != nil {
		return err
	}
	err = m.SupplierBookingRepository.UpdateIsMismatchCancellationIndividual(supplerBookingId)
	if err != nil {
		return err
	}

	return nil
}
