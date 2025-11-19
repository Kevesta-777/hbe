package deferred

import (
	"database/sql"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"time"
)

type DeferRuleAction struct {
	Context *rrcontext.Context

	DeferRuleRepository repository.IDeferRuleRepository
	AgencyRepository    repository.IAgencyRepository
}

func NewDeferRuleAction(context *rrcontext.Context) *DeferRuleAction {
	return &DeferRuleAction{
		Context:             context,
		DeferRuleRepository: context.RepositoryFactory.CreateDeferRuleRepository(),
		AgencyRepository:    context.RepositoryFactory.CreateAgencyRepository(),
	}
}

func (m *DeferRuleAction) GetDeferRule(profileId, providerId int, providerExt string, agencyId int) *repository.DeferRule {

	rules := m.DeferRuleRepository.ListByProfileIdProviderIdAgencyId(profileId, providerId, providerExt, agencyId)

	if len(rules) == 0 && agencyId != 0 {
		rules = m.DeferRuleRepository.ListByProfileIdProviderIdAgencyId(profileId, providerId, providerExt, 0)
	}

	if len(rules) > 0 {
		return rules[0]
	}

	return nil
}

func (m *DeferRuleAction) GetDeferRuleAgencyDefault(profileId, providerId int, providerExt string, agencyId int) *repository.DeferRule {

	var rule = m.GetDeferRule(profileId, providerId, providerExt, agencyId)

	if rule != nil {
		return rule
	}

	/*
		agency := m.AgencyRepository.Get(agencyId)

		return &repository.DeferRule{
			Id:          0,
			ProfileId:   profileId,
			ProviderId:  providerId,
			ProviderExt: providerExt,
			AgencyId:    agencyId,
			DeferDays: sql.NullInt32{
				Int32: int32(agency.DeferDays),
				Valid: true,
			},
			PayInDays: sql.NullInt32{
				Valid: false,
			},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

	*/

	return m.GetDefaultAgencyDeferRule(agencyId)
}

func (m *DeferRuleAction) GetDefaultAgencyDeferRule(agencyId int) *repository.DeferRule {

	agency := m.AgencyRepository.GetBasic(agencyId)

	return &repository.DeferRule{
		Id:          0,
		ProfileId:   agency.ProfileId,
		ProviderId:  0,
		ProviderExt: "",
		AgencyId:    agencyId,
		DeferDays: sql.NullInt32{
			Int32: int32(agency.DeferDays),
			Valid: true,
		},
		PayInDays: sql.NullInt32{
			Valid: false,
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func (m *DeferRuleAction) LoadDeferRuleAgencyDefault(profileId, agencyId int) []*repository.DeferRule {

	deferAgencyRules := m.DeferRuleRepository.ListByProfileIdAgencyId(profileId, agencyId)
	defaultAgencyDeferRule := m.GetDefaultAgencyDeferRule(agencyId)

	deferRules := []*repository.DeferRule{}

	for _, deferRule := range deferAgencyRules {
		deferRules = append(deferRules, deferRule)
	}

	deferRules = append(deferRules, defaultAgencyDeferRule)

	return deferRules
}

func (m *DeferRuleAction) LoadDeferRuleAgencyDefaultIntoContext(ruleContext *DeferRuleContext, profileId, agencyId int) *DeferRuleContext {

	deferRules := m.LoadDeferRuleAgencyDefault(profileId, agencyId)

	for _, deferRule := range deferRules {

		if deferRule == nil {
			continue
		}

		ruleContext.SetRule(deferRule)
	}

	return ruleContext
}

func (m *DeferRuleAction) GetDeferRuleWithContext(
	ruleContext *DeferRuleContext,
	profileId, providerId int, providerExt string, agencyId int) (*DeferRuleContext, *repository.DeferRule) {

	if ruleContext == nil {
		ruleContext = NewDeferRuleContext(utils.GetLocalProfileTime(profileId, time.Now().UTC()))
	}

	//var rule = ruleContext.GetRule(profileId, providerId, providerExt, agencyId)
	var rule = ruleContext.GetRuleDefault(profileId, providerId, providerExt, agencyId)

	if rule != nil {
		return ruleContext, rule
	}

	/*
		rule = m.GetDeferRuleAgencyDefault(profileId, providerId, providerExt, agencyId)

		ruleContext.SetRule(rule)

	*/

	ruleContext = m.LoadDeferRuleAgencyDefaultIntoContext(ruleContext, profileId, agencyId)

	//fmt.Println("RULES ->>", ruleContext.Rules)

	rule = ruleContext.GetRuleDefault(profileId, providerId, providerExt, agencyId)

	return ruleContext, rule
}

func CalculateDeferPayInDays(
	currentDate time.Time,
	deferDays sql.NullInt32,
	deferPayInDays sql.NullInt32,
	cancellationDeadline time.Time) int {
	var payInDays float64

	if deferDays.Valid && deferPayInDays.Valid {

		if currentDate.AddDate(0, 0, int(deferPayInDays.Int32)+int(deferDays.Int32)).After(cancellationDeadline) {

			payInDays = cancellationDeadline.AddDate(0, 0, -int(deferDays.Int32)).Sub(currentDate).Hours() / 24.0

		} else {

			payInDays = float64(deferPayInDays.Int32)
		}

	} else if deferDays.Valid {

		payInDays = cancellationDeadline.AddDate(0, 0, -int(deferDays.Int32)).Sub(currentDate).Hours() / 24.0

	} else if deferPayInDays.Valid {

		if currentDate.AddDate(0, 0, int(deferPayInDays.Int32)).After(cancellationDeadline) {

			payInDays = 0

		} else {

			payInDays = float64(deferPayInDays.Int32)
		}
	}

	if payInDays < 0 {
		payInDays = 0
	}

	return int(payInDays)
}

func (m *DeferRuleAction) GetDeferPayInDaysWithContext(
	ruleContext *DeferRuleContext,
	profileId, providerId int, providerExt string, agencyId int,
	cancellationDeadline time.Time) (*DeferRuleContext, int) {

	deferRuleContext, deferRule := m.GetDeferRuleWithContext(ruleContext, profileId, providerId, providerExt, agencyId)

	/*
		var payInDays float64

		if deferRule.DeferDays.Valid {

			payInDays = cancellationDeadline.AddDate(0, 0, -int(deferRule.DeferDays.Int32)).Sub(deferRuleContext.CurrentDate).Hours() / 24.0

		} else if deferRule.PayInDays.Valid {

			if deferRuleContext.CurrentDate.AddDate(0, 0, int(deferRule.PayInDays.Int32)).After(cancellationDeadline) {

				payInDays = 0

			} else {

				payInDays = float64(deferRule.PayInDays.Int32)
			}
		}

		if payInDays < 0 {
			payInDays = 0
		}*/

	return deferRuleContext,
		CalculateDeferPayInDays(
			deferRuleContext.CurrentDate,
			deferRule.DeferDays,
			deferRule.PayInDays,
			cancellationDeadline,
		)
}

func (m *DeferRuleAction) GetDeferPayInDaysWithContextCxlDeadline(
	ruleContext *DeferRuleContext,
	profileId, providerId int, providerExt string, agencyId int,
	cancellationDeadlineStr string) (*DeferRuleContext, int) {

	cancellationDeadline, err := time.Parse(utils.LayoutYYYYMMDD, cancellationDeadlineStr)

	if err != nil {
		return ruleContext, 0
	}

	return m.GetDeferPayInDaysWithContext(ruleContext, profileId, providerId, providerExt, agencyId, cancellationDeadline)
}

func (m *DeferRuleAction) CalculatePayInDaysFromPayByDate(
	profileId int, payByDate time.Time) int {

	var payInDays float64

	currentLocalDate := utils.GetLocalProfileTime(profileId, time.Now().UTC())
	payInDays = payByDate.Sub(currentLocalDate).Hours() / 24.0

	if payInDays < 0 {
		payInDays = 0
	}

	return int(payInDays)
}

func ProduceBNPLCxlAndProviderExt(cancellationDeadline, providerBookNowPayLater string) (bnplDate, providerExt string) {

	if cancellationDeadline == "" {
		return cancellationDeadline, ""
	}

	if providerBookNowPayLater == "" {
		return cancellationDeadline, ""
	}

	cancellationDeadlineDate, _ := time.Parse(utils.LayoutYYYYMMDD, cancellationDeadline)
	providerBookNowPayLaterDate, _ := time.Parse(utils.LayoutYYYYMMDD, providerBookNowPayLater)

	if providerBookNowPayLaterDate.Before(cancellationDeadlineDate) {
		return providerBookNowPayLater, "bnpl"
	}

	return cancellationDeadline, ""
}
