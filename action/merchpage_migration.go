package action

import (
	"encoding/json"
	"roomres/model"
	"roomres/repository"
)

func (m *MerchpageAction) MigrationMerchpageList() []*model.Merchpage {
	merchpages := m.MerchpageRepository.GetList()
	resMerchpages := []*model.Merchpage{}
	for _, merchpage := range merchpages {
		merchPageDb, err := model.NewMerchPageDb(merchpage)
		merchpageDetail := merchPageDb.PageDetails
		if err != nil {
			continue
		}

		if len(merchpageDetail.PageConfiguratons) > 0 {
			pageConf := merchpageDetail.PageConfiguratons[0]
			if pageConf.PageConfigurationTypeId == 1 {
				if len(pageConf.ProductIds) == 0 {
					productIds := make([]*model.ProductId, len(pageConf.HotelIds))
					for i, hotelId := range pageConf.HotelIds {
						productIds[i] = &model.ProductId{Id: hotelId, TypeId: 1}
					}

					pageConf.ProductIds = productIds
					// pageConf.HotelIds = nil
					// for _, hotelId := range merchpageDetail.PageConfiguratons[0].HotelIds {
					// 	// itemMap := item.(map[string]interface{})
					// 	fmt.Println("hotelId:", hotelId)
					// 	newMerchpage := &repository.Merchpage{
					// 		Id:          merchpage.Id,
					// 		PageDetails: string(""),
					// 	}

					// 	merchPage := m.MerchpageRepository.Save(newMerchpage)
					// 	resMerchpages = append(resMerchpages, &model.Merchpage{
					// 		Id: merchPage.Id,
					// 	})
					// }
				}
			}
		}
		updatedPageDetails, err := json.Marshal(merchpageDetail)
		if err != nil {
			return nil
		}
		newMerchpage := &repository.Merchpage{
			Id:                merchpage.Id,
			AgencyCreatedById: merchpage.AgencyCreatedById,
			UserCreatedById:   merchpage.UserCreatedById,
			PageName:          merchpage.PageName,
			PageUuid:          merchpage.PageUuid,
			PageDetails:       string(updatedPageDetails),
		}

		merchPage := m.MerchpageRepository.Save(newMerchpage)
		resMerchpages = append(resMerchpages, &model.Merchpage{
			Id: merchPage.Id,
		})

	}
	return resMerchpages
}
