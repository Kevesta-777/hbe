package action

import (
	"roomres/action/loyalty"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
)

type UserTransactionAction struct {
	Context *rrcontext.Context

	UserTransactionRepository repository.IUserTransactionRepository

	LoyaltyAction *loyalty.LoyaltyAction
	BookingAction *BookingAction
	BookingRepository repository.IBookingRepository
	AgencyRepository repository.IAgencyRepository
}

func NewUserTransactionAction(context *rrcontext.Context) *UserTransactionAction {
	return &UserTransactionAction{
		Context: context,

		UserTransactionRepository: context.RepositoryFactory.CreateUserTransactionRepository(),

		LoyaltyAction:     loyalty.NewLoyaltyAction(context),
		BookingAction:     NewBookingAction(context),
		BookingRepository: context.RepositoryFactory.CreateBookingRepository(),
		AgencyRepository:  context.RepositoryFactory.CreateAgencyRepository(),
	}
}

func (m *UserTransactionAction) ActivateTransactions(transaction *model.UserTransactionResponse) []*repository.UserTransaction {

	return m.UserTransactionRepository.UpdateTransactionStatus(
		transaction.AgencyId,
		transaction.UserId,
		transaction.TransactionIds,
		int(repository.UserTransactionStatusActive))
}
