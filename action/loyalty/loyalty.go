package loyalty

import (
	"roomres/action/auth"
	"roomres/repository"
	"roomres/rrcontext"
)

const (
	PointsToAmountRatio float32 = 0.01
)

type LoyaltyAction struct {
	Context *rrcontext.Context

	LoyaltyEarningRepository        repository.ILoyaltyEarningRepository
	LoyaltySegmentRepository        repository.ILoyaltySegmentRepository
	LoyaltyTierRepository           repository.ILoyaltyTierRepository
	UserRepository                  repository.IUserRepository
	LoyaltyPromotionRepository      repository.ILoyaltyPromotionRepository
	UserTransactionRepository       repository.IUserTransactionRepository
	BookingRepository               repository.IBookingRepository
	AgencyRepository                repository.IAgencyRepository
	LoyaltyReportRepository         repository.ILoyaltyReportRepository
	LoyaltyTierLevelRepository      repository.ILoyaltyTierLevelRepository
	LoyaltyTierPromoRepository      repository.ILoyaltyTierPromoRepository
	UserLoyaltyTierUpdateRepository repository.IUserLoyaltyTierUpdateRepository

	AuthAction *auth.AuthAction
}

func NewLoyaltyAction(context *rrcontext.Context) *LoyaltyAction {
	return &LoyaltyAction{
		Context: context,

		LoyaltyEarningRepository:        context.RepositoryFactory.CreateLoyaltyEarningRepository(),
		LoyaltySegmentRepository:        context.RepositoryFactory.CreateSegmentataionRepository(),
		LoyaltyTierRepository:           context.RepositoryFactory.CreateLoyaltyTierRepository(),
		UserRepository:                  context.RepositoryFactory.CreateUserRepository(),
		LoyaltyPromotionRepository:      context.RepositoryFactory.CreateLoyaltyPromotionRepository(),
		UserTransactionRepository:       context.RepositoryFactory.CreateUserTransactionRepository(),
		BookingRepository:               context.RepositoryFactory.CreateBookingRepository(),
		AgencyRepository:                context.RepositoryFactory.CreateAgencyRepository(),
		LoyaltyReportRepository:         context.RepositoryFactory.CreateLoyaltyReportRepository(),
		LoyaltyTierLevelRepository:      context.RepositoryFactory.CreateLoyaltyTierLevelRepository(),
		LoyaltyTierPromoRepository:      context.RepositoryFactory.CreateLoyaltyTierPromoRepository(),
		UserLoyaltyTierUpdateRepository: context.RepositoryFactory.CreateUserLoyaltyTierUpdateRepository(),

		AuthAction: auth.NewAuthAction(context),
	}
}
