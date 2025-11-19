package attraction

import (
	"fmt"
	model "roomres/model"
	"roomres/model/attraction"
	roomresutils "roomres/utils"
	"sort"
	"time"
)

func GenerateSignature(apiKey, secretKey string) string {

	return roomresutils.GetSHA256Hash(fmt.Sprintf("%s%s%d", apiKey, secretKey, time.Now().Unix()))
}

func GetDurationText(duration *attraction.Duration) string {
	return fmt.Sprintf("%d%s", int(duration.Value), duration.Metric)
}

func ConvertPaxAmount(paxAmounts []*attraction.PaxAmount) []*model.ActivityPaxAmount {
	rrPaxAmounts := []*model.ActivityPaxAmount{}
	if paxAmounts != nil {
		for _, paxAmount := range paxAmounts {
			rrPaxAmounts = append(rrPaxAmounts, &model.ActivityPaxAmount{
				PaxType:              paxAmount.PaxType,
				AgeFrom:              paxAmount.AgeFrom,
				AgeTo:                paxAmount.AgeTo,
				Amount:               paxAmount.Amount,
				BoxOfficeAmount:      paxAmount.BoxOfficeAmount,
				MandatoryApplyAmount: paxAmount.MandatoryApplyAmount,
			})
		}
	}

	sort.Slice(rrPaxAmounts, func(i, j int) bool {

		paxI := rrPaxAmounts[i]
		paxJ := rrPaxAmounts[j]

		if model.IsAdult(paxI) && !model.IsAdult(paxJ) {
			return true
		}

		if paxI.PaxType == paxJ.PaxType {
			return paxI.Amount < paxJ.Amount
		}

		return false
	})

	return rrPaxAmounts
}

func ConvertSessions(sessions []*attraction.CodeNameData) []*model.Session {

	sessionItems := []*model.Session{}

	for _, session := range sessions {

		sessionItems = append(sessionItems, &model.Session{
			Code: session.Code,
			Name: session.Name,
		})
	}

	return sessionItems
}

func ConvertLanguages(languages []*attraction.CodeNameData) []*model.Language {

	languageItems := []*model.Language{}

	for _, language := range languages {

		languageItems = append(languageItems, &model.Language{
			Code: language.Code,
			Name: language.Name,
		})
	}

	return languageItems
}

func ConvertCancellationPolicies(cancellationPolicies []*attraction.CancellationPolicy) []*model.ActivityCancellationPolicy {
	rrCancellationPolicies := []*model.ActivityCancellationPolicy{}
	if cancellationPolicies != nil {
		for _, cancellationPolicy := range cancellationPolicies {
			rrCancellationPolicies = append(rrCancellationPolicies, &model.ActivityCancellationPolicy{
				DateFrom: cancellationPolicy.DateFrom,
				Amount:   cancellationPolicy.Amount,
			})
		}
	}

	return rrCancellationPolicies
}
