package models

import (
	"roomres/repository"
)

func GetPriceCategories(profileId int) *PriceCategories {

	if profileId == repository.ProfileIdInEnum {

		return &PriceCategories{
			PriceCategoryItems: []*PriceCategory{
				{From: 0, To: 9000},
				{From: 9000, To: 18000},
				{From: 18000, To: 27000},
				{From: 27000, To: 31500},
				{From: 31500, To: 45000},
				{From: 45000, To: 900000},
			},
		}
	}

	return &PriceCategories{
		PriceCategoryItems: []*PriceCategory{
			{From: 0, To: 100},
			{From: 100, To: 200},
			{From: 200, To: 300},
			{From: 300, To: 450},
			{From: 450, To: 600},
			{From: 600, To: 10000},
		},
	}
}
