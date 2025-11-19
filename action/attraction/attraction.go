package attraction

import (
	"encoding/json"
	"fmt"
	"log"
	"roomres/action/deferred"
	"roomres/action/gst"
	"roomres/action/loyalty"
	"roomres/action/margin"
	"roomres/attraction"
	"roomres/model"
	"roomres/rrcontext"
	"time"

	"roomres/repository"

	. "github.com/ahmetb/go-linq"
)

const (
	AttractionProviderId int = 20
)

type AttractionAction struct {
	Context *rrcontext.Context

	MarginAction                    *margin.MarginAction
	LoyaltyAction                   *loyalty.LoyaltyAction
	GstAction                       *gst.GstAction
	AttractionDestinationRepository repository.IAttractionDestinationRepository
	AgencyRepository                repository.IAgencyRepository
	UserRepository                  repository.IUserRepository
	BookingRepository               repository.IBookingRepository
	AttractionIndexRepository       repository.IAttractionIndexRepository
	DeferRuleAction                 *deferred.DeferRuleAction
	AttractionClient                *attraction.AttractionClient
}

func NewAttractionAction(context *rrcontext.Context) *AttractionAction {
	attractionSettings := context.Profile.GetVariableValueOrEmpty(repository.AttractionSettingsEnum)

	return &AttractionAction{
		Context:                         context,
		AttractionDestinationRepository: context.RepositoryFactory.CreateAttractionDestinationRepository(),
		AgencyRepository:                context.RepositoryFactory.CreateAgencyRepository(),
		UserRepository:                  context.RepositoryFactory.CreateUserRepository(),
		BookingRepository:               context.RepositoryFactory.CreateBookingRepository(),
		AttractionIndexRepository:       context.RepositoryFactory.CreateAttractionIndexRepository(),

		AttractionClient: attraction.NewAttractionBookingProviderByDbProfileSecond(attractionSettings, context.Log, context.RepositoryFactory),

		MarginAction:  margin.NewMarginAction(context),
		LoyaltyAction: loyalty.NewLoyaltyAction(context),
		GstAction:     gst.NewGstAction(context),
	}
}

func (m *AttractionAction) SearchAttractionDestination(query string) []*repository.AttractionDestination {

	return m.AttractionDestinationRepository.Search(query)
}

func (m *AttractionAction) GetSegments() []*model.SegmentationGroup {

	return m.AttractionClient.GetSegments()
}

/*
func (m *AttractionAction) MakeBooking(request *model.AttractionBookingRequest) *model.AttractionBookingResponse {
	//TODO :
	//1. Create attraction booking Record
	//2. Create normal booking Record with attraction type
	return m.AttractionClient.MakeBooking(request)
}
*/

func (m *AttractionAction) ImportDestinations() {

	destinations := m.AttractionClient.GetDestinations()

	if destinations != nil && len(destinations) > 0 {
		for _, dest := range destinations {
			m.AttractionDestinationRepository.Save(&repository.AttractionDestination{
				Type:        dest.Type,
				Code:        dest.Code,
				Name:        dest.Name,
				CountryCode: dest.CountryCode,
				CountryName: dest.CountryName,
			})
		}
	}

	m.AttractionDestinationRepository.UpdateIndexes()
}

func (m *AttractionAction) ImportAttrationNames() {

	destinations := m.AttractionDestinationRepository.SearchAll()

	if destinations != nil && len(destinations) > 0 {
		for _, dest := range destinations {
			from := time.Now().AddDate(0, 0, 30)
			to := time.Now().AddDate(0, 0, 31)
			searchResponses := m.SearchAttractionsAllPages(&model.AttractionSearchRequest{
				From:        from.Format("2006-01-02"),
				To:          to.Format("2006-01-02"),
				Destination: dest.Code,
				PageIndex:   1,
				PageSize:    500,
			})
			for _, searchResponse := range searchResponses {
				if searchResponse.Result != nil && len(searchResponse.Result.Activities) > 0 {
					attrIndexes := m.AttractionIndexRepository.SearchByDestinationCode(dest.Code)
					for _, attr := range searchResponse.Result.Activities {
						old := From(attrIndexes).Where(func(c interface{}) bool {
							return c.(*repository.AttractionIndex).AttractionCode == attr.Code
						}).Select(func(c interface{}) interface{} {
							return c.(*repository.AttractionIndex)
						}).First()

						var result *repository.AttractionIndex

						if old == nil {
							result = &repository.AttractionIndex{
								DestinationCode: dest.Code,
								AttractionCode:  attr.Code,
								AttractionName:  attr.Name,
							}
						} else {
							result = old.(*repository.AttractionIndex)
							result.AttractionName = attr.Name
						}

						if attr.Content != nil {
							result.ActivityIndexDetails = &repository.ActivityIndexDetails{
								&repository.ActivitySimple{
									Code:            attr.Code,
									Name:            attr.Name,
									ActivityCode:    attr.ActivityCode,
									TopModalityCode: attr.TopModalityCode,
									Type:            attr.Type,
									CountryCode:     attr.CountryCode,
									CountryName:     attr.CountryName,
									DestinationCode: attr.DestinationCode,
									DestinationName: attr.DestinationName,
									Currency:        attr.Currency,
									CurrencyName:    attr.CurrencyName,
									ModalityCount:   attr.ModalityCount,
									Content:         &repository.ActivityContentSimple{},
								},
							}

							if attr.Content != nil {
								result.ActivityIndexDetails.ActivitySimple.Content = &repository.ActivityContentSimple{
									Name:                  attr.Content.Name,
									ActivityFactsheetType: attr.Content.ActivityFactsheetType,
									ActivityCode:          attr.Content.ActivityCode,
									ModalityCode:          attr.Content.ModalityCode,
									ModalityName:          attr.Content.ModalityName,
									ContentId:             attr.Content.ContentId,
									Description:           attr.Content.Description,
									Summary:               attr.Content.Summary,
									Images:                []*repository.ActivityImage{},
								}

								if attr.Content.Images != nil {
									for _, img := range attr.Content.Images {
										urls := []*repository.ActivityImageUrl{}
										for _, url := range img.Urls {
											urls = append(urls, &repository.ActivityImageUrl{
												Resource: url.Resource,
												SizeType: url.SizeType,
											})
										}
										result.ActivityIndexDetails.ActivitySimple.Content.Images = append(result.ActivityIndexDetails.ActivitySimple.Content.Images, &repository.ActivityImage{
											Urls: urls,
										})
									}
								}
							}
						}

						b, err := json.Marshal(result.ActivityIndexDetails)
						if err != nil {
							log.Print(err)
						} else {
							result.DetailsJson = string(b)

							fmt.Printf("Attraction Details %s ---- %v \n", string(b), result.DetailsJson)
						}

						m.AttractionIndexRepository.Save(result)

					}
				}
			}
		}

		m.AttractionIndexRepository.UpdateIndexes()
	}

	m.AttractionIndexRepository.UpdateIndexes()
}
