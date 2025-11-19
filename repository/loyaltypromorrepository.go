package repository

import (
	"encoding/json"
	"log"
	"roomres/utils"
	"time"
)

type LoyaltyPromotion struct {
	Id int `gorm:"primary_key;column:id"`

	Details string `gorm:"column:details"`

	LoyaltyPromotionDetails *LoyaltyPromotionDetails `json:"loyaltyPromotionDetails"`

	CreatedAt time.Time `gorm:"column:created_at"`
}

func (m *LoyaltyPromotion) TableName() string {
	return "loyalty_promotion"
}

type LoyaltyPromotionDetails struct {
	ProviderRule *ProviderRule `json:"providerRule"`

	DestinationRule *DestinationRule `json:"destinationRule"`
	BookingRule     *BookingRule     `json:"bookingRule"`
	FlatRule        *FlatRule        `json:"flatRule"`

	PromotionExpirationRule *PromotionExpirationRule `json:"expirationRule"`

	Message string `json:"message"`
}

type FlatRule struct {
	Multiplier float32 `json:"multiplier"`
}

type BookingRule struct {
	ValueMultipliers []*BookingValueMultiplier `json:"multipliers"`
}

type BookingValueMultiplier struct {
	Value      float32 `json:"value"`
	Multiplier float32 `json:"multiplier"`
}

type ProviderRule struct {
	Multipliers []*ProviderMultiplier `json:"multipliers"`
}

type ProviderMultiplier struct {
	ProviderId int     `json:"providerId"`
	Multiplier float32 `json:"multiplier"`
}

type DestinationRule struct {
	Multipliers []*DestinationMultipler `json:"multipliers"`
}

type LoyaltyPromotionExpirationType int

const (
	LoyaltyPromotionExpirationTypeFloat LoyaltyPromotionExpirationType = 1
	LoyaltyPromotionExpirationTypeFixed LoyaltyPromotionExpirationType = 2
)

type PromotionExpirationRule struct {
	ExpirationType LoyaltyPromotionExpirationType `json:"expirationType"`
	ExpirationDate time.Time                      `json:"expirationDate"`
	ExpirationDays int                            `json:"expirationDays"`
}

type DestinationMultipler struct {
	Destinations []int   `json:"destinations"`
	Multiplier   float32 `json:"multiplier"`
}

type LoyaltyPromotionScope struct {
	Id int `gorm:"primary_key;column:id"`

	LoyaltyPromotionId int `gorm:"column:loyalty_promotion_id"`

	ProfileId          int `gorm:"column:profile_id"`
	AffiliateProfileId int `gorm:"column:affiliate_profile_id"`
	AgencyId           int `gorm:"column:agency_id"`
	UserId             int `gorm:"column:user_id"`

	StartDate time.Time `gorm:"column:start_date"`
	EndDate   time.Time `gorm:"column:end_date"`

	CreatedAt time.Time `gorm:"column:created_at"`

	RequireOptIn byte `gorm:"column:require_optin"`

	ScopeTypeId int `gorm:"column:scope_type_id"`
}

func (m *LoyaltyPromotionScope) TableName() string {
	return "loyalty_promotion_scope"
}

type LoyaltyPromotionOptIn struct {
	Id                      int       `gorm:"primary_key;column:id"`
	LoyaltyPromotionScopeId int       `gorm:"column:loyalty_promotion_scope_id"`
	CreatedAt               time.Time `gorm:"column:created_at"`
}

func (m *LoyaltyPromotionOptIn) TableName() string {
	return "loyalty_promotion_optin"
}

type ILoyaltyPromotionRepository interface {
	ListAvailableScopes(profileId, affiliateProfileId, agencyId, userId int, currentDate time.Time, scopeTypeId int) []*LoyaltyPromotionScope
	GetPromotionOptIn(loyaltyPromotionScopeId int) *LoyaltyPromotionOptIn
	ListPromotionById(loyaltyPromotionIds []int) []*LoyaltyPromotion
	SavePromoScope(promoRow *LoyaltyPromotionScope)
	SavePromo(promo *LoyaltyPromotion) *LoyaltyPromotion
	ListRegisteredPromoScope(profileId, affiliateProfileId, agencyId, userId int, startTime time.Time, endTime time.Time, scopeTypeI int) []*LoyaltyPromotionScope
}

type LoyaltyPromotionRepository struct {
	BaseRepository
}

func NewLoyaltyPromotionRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *LoyaltyPromotionRepository {

	rep := &LoyaltyPromotionRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func Encode(loyaltyPromotion *LoyaltyPromotion) *LoyaltyPromotion {

	b, err := json.Marshal(loyaltyPromotion.LoyaltyPromotionDetails)
	if err != nil {
		log.Print(err)
	} else {
		loyaltyPromotion.Details = string(b)
	}

	return loyaltyPromotion
}

func Decode(loyaltyPromotion *LoyaltyPromotion) *LoyaltyPromotion {

	err := json.Unmarshal([]byte(loyaltyPromotion.Details), &loyaltyPromotion.LoyaltyPromotionDetails)
	if err != nil {
		log.Print(err)
	}

	return loyaltyPromotion
}

func (m *LoyaltyPromotionRepository) ListAvailableScopes(profileId, affiliateProfileId, agencyId, userId int, currentDate time.Time, scopeTypeId int) []*LoyaltyPromotionScope {

	ormDb := m.GetConnection()

	var loyaltyPromotionScopes []*LoyaltyPromotionScope

	ormDb.Where(`profile_id = ? and affiliate_profile_id = ? and agency_id = ? and user_id = ? and ? between start_date and end_date and scope_type_id = ?`,
		profileId,
		affiliateProfileId,
		agencyId,
		userId,
		currentDate,
		scopeTypeId).Find(&loyaltyPromotionScopes)

	return loyaltyPromotionScopes
}

func (m *LoyaltyPromotionRepository) ListRegisteredPromoScope(profileId, affiliateProfileId, agencyId, userId int, startTime time.Time, endTime time.Time, scopeTypeId int) []*LoyaltyPromotionScope {
	ormDb := m.GetConnection()
	var loyaltyPromotionScopes []*LoyaltyPromotionScope
	ormDb.Where(`profile_id = ? and affiliate_profile_id = ? and agency_id = ? and user_id = ? and ? = start_date and ? = end_date and scope_type_id = ?`,
		profileId,
		affiliateProfileId,
		agencyId,
		userId,
		utils.TruncateToDay(startTime),
		utils.TruncateToDay(endTime),
		scopeTypeId).Find(&loyaltyPromotionScopes)
	return loyaltyPromotionScopes
}

func (m *LoyaltyPromotionRepository) GetPromotionOptIn(loyaltyPromotionScopeId int) *LoyaltyPromotionOptIn {

	ormDb := m.GetConnection()

	var loyaltyPromotionOptIn LoyaltyPromotionOptIn

	if ormDb.First(&loyaltyPromotionOptIn, loyaltyPromotionScopeId).RecordNotFound() {
		return nil
	} else {
		return &loyaltyPromotionOptIn
	}

}

func (m *LoyaltyPromotionRepository) ListPromotionById(loyaltyPromotionIds []int) []*LoyaltyPromotion {

	ormDb := m.GetConnection()

	var loyaltyPromotions []*LoyaltyPromotion

	ormDb.Where(`id in (?)`, loyaltyPromotionIds).Find(&loyaltyPromotions)

	for _, promotion := range loyaltyPromotions {
		Decode(promotion)
	}

	return loyaltyPromotions
}

func (m *LoyaltyPromotionRepository) SavePromoScope(promoScope *LoyaltyPromotionScope) {
	ormDb := m.GetConnection()
	ormDb.Save(promoScope)
}

func (m *LoyaltyPromotionRepository) SavePromo(promoDetails *LoyaltyPromotion) *LoyaltyPromotion {
	ormDb := m.GetConnection()
	return ormDb.Save(promoDetails).Value.(*LoyaltyPromotion)
}
