package action

import (
	"roomres/action/loyalty"
	"roomres/model"
	"roomres/rrcontext"
	"roomres/utils"

	"roomres/repository"
)

type PendoAction struct {
	Context *rrcontext.Context

	LoyaltyAction                     *loyalty.LoyaltyAction
	PendoRepository                   repository.IPendoRepository
	LoyaltyPromotionUsageRepository   repository.ILoyaltyPromotionUsageRepository
	UserSegmentationHistoryRepository repository.IUserSegmentationHistoryRepository
	UserRepository                    repository.IUserRepository
	LoyaltySegmentRepository          repository.ILoyaltySegmentRepository
}

func NewPendoAction(context *rrcontext.Context) *PendoAction {

	return &PendoAction{
		Context:                           context,
		LoyaltyAction:                     loyalty.NewLoyaltyAction(context),
		PendoRepository:                   context.RepositoryFactory.CreatePendoRepository(),
		LoyaltyPromotionUsageRepository:   context.RepositoryFactory.CreateLoyaltyPromotionUsageRepository(),
		UserSegmentationHistoryRepository: context.RepositoryFactory.CreateUserSegmentationHistory(),
		UserRepository:                    context.RepositoryFactory.CreateUserRepository(),
		LoyaltySegmentRepository:          context.RepositoryFactory.CreateLoyaltySegmentRepository(),
	}
}

func (m *PendoAction) GetDefaultLoyaltyPromotionMessage(userTracking *repository.UserTrackingForRead) string {

	var hotelLoyaltyInfo *model.LoyaltyHotelInfo = nil
	earningContext := &model.EarningContext{
		ProfileId:          userTracking.ProfileId,
		AffiliateProfileId: userTracking.AffiliateProfileId,
		AgencyId:           userTracking.AgencyId,
		UserId:             userTracking.UserId,
		LoyaltyTierLevel:   0,
		ProviderId:         0,
		Items:              []*model.EarningContextItem{},
		ContextDate:        utils.GetCurrentLocalCompanyTime(),
	}

	earningContext.Items = append(earningContext.Items, &model.EarningContextItem{
		HotelId:        0,
		ProviderId:     0,
		AutocompleteId: 0,
		BookingAmount:  0,
		Tag:            "",
	})

	hotelLoyaltyInfo = m.LoyaltyAction.GetHotelLoyaltyInfo(&model.LoyaltyHotelRequest{
		Context: earningContext,
	})

	promotionMessage := ""
	items := hotelLoyaltyInfo.Items

	if len(items) > 0 {
		promotionMessage = items[0].PromotionMessage
	}

	return promotionMessage
}

func (m *PendoAction) CheckUserTracking(request *model.CheckUserTrackingRequest) *model.UserTrackingForRead {

	userTracking := m.PendoRepository.CheckUserTracking(request.UserId, request.AgencyId)

	if userTracking == nil {
		return &model.UserTrackingForRead{
			AllowToTrack: false,
		}
	}

	promotionMessage := m.GetDefaultLoyaltyPromotionMessage(userTracking)
	promoName := ""

	promoResult := m.LoyaltyPromotionUsageRepository.FindLatestPromoUsage(userTracking.UserId)
	if promoResult != nil {
		promoName = promoResult.LoyaltyPromotionName
	}

	segmentHistory := m.LoyaltySegmentRepository.GetSegmentFromUser(request.UserId)

	return &model.UserTrackingForRead{
		AgencyId:              userTracking.AgencyId,
		UserId:                userTracking.UserId,
		ProfileId:             userTracking.ProfileId,
		ProfileName:           userTracking.ProfileName,
		AffiliateProfileId:    userTracking.AffiliateProfileId,
		AffiliateProfileName:  userTracking.AffiliateProfileName,
		P30S:                  userTracking.P30S,
		P30H:                  userTracking.P30H,
		P30T:                  userTracking.P30T,
		P30A:                  userTracking.P30A,
		P30C:                  userTracking.P30C,
		P30Q:                  userTracking.P30Q,
		AllowToTrack:          true,
		EarningGradeMessage:   promotionMessage,
		FlatRateCampaignName:  promoName,
		SegmentationReportCol: segmentHistory[0].ColNum,
		SegmentationReportRow: segmentHistory[0].RowNum,
	}
}
