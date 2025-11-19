package loyalty

import (
	"database/sql"
	"roomres/model/loyalty"
	"roomres/repository"
	"time"
)

func (m *LoyaltyAction) ListLoyaltyEarning(request *loyalty.LoyaltyReportSearch) ([]*loyalty.LoyaltyEarning, int, error) {

	var agencyId, agentId int

	loyaltys := []*loyalty.LoyaltyEarning{}

	if request.QueryList != nil {
		agencyId = request.QueryList.AgencyId
		agentId = request.QueryList.AgentId
	} else {
		agencyId = 0
		agentId = 0
	}
	res, count, err := m.LoyaltyEarningRepository.ListForMarketingPoint(agencyId, agentId, request.Limit, request.Offset)

	for _, item := range res {
		loyalty := &loyalty.LoyaltyEarning{}

		loyalty.Id = item.Id
		loyalty.AgencyId = item.AgencyId
		loyalty.UserId = item.UserId
		loyalty.Points = item.Points
		if item.EarningMessage.Valid {
			loyalty.Message = item.EarningMessage.String
		}
		loyalty.Details = item.Details
		loyalty.ObjectType = item.ObjectType
		loyalty.ObjectId = item.ObjectId
		loyalty.SectionType = item.SectionType
		loyalty.ExpireAt = item.ExpireAt
		loyalty.CreatedAt = item.CreatedAt
		loyalty.FirstName = item.FirstName
		loyalty.LastName = item.LastName

		loyaltys = append(loyaltys, loyalty)
	}

	return loyaltys, count, err
}

func (m *LoyaltyAction) CreateLoyaltyEarning(inputReq *loyalty.LoyaltyEarning) *loyalty.LoyaltyEarning {

	request := &repository.LoyaltyEarning{
		AgencyId:    inputReq.AgencyId,
		UserId:      inputReq.UserId,
		Points:      inputReq.Points,
		ExpireAt:    inputReq.ExpireAt,
		ObjectType:  inputReq.ObjectType,
		SectionType: 1,
		EarningMessage: func() sql.NullString {

			if inputReq.Message != "" {
				return sql.NullString{Valid: true, String: inputReq.Message}
			}

			return sql.NullString{}
		}(),
		Status:          repository.LoyaltyEarningStatus(inputReq.Status),
		CreatedAt:       time.Now().UTC(),
		UserGrantedById: inputReq.UserGrantedById,
	}

	res := m.LoyaltyEarningRepository.Save(request)

	loyalty1 := &loyalty.LoyaltyEarning{}

	loyalty1.Id = res.Id
	loyalty1.AgencyId = res.AgencyId
	loyalty1.UserId = res.UserId
	loyalty1.Points = res.Points
	if res.EarningMessage.Valid {
		loyalty1.Message = res.EarningMessage.String
	}
	loyalty1.ObjectType = res.ObjectType
	loyalty1.ObjectId = res.ObjectId
	loyalty1.SectionType = res.SectionType
	loyalty1.ExpireAt = res.ExpireAt
	loyalty1.CreatedAt = res.CreatedAt
	loyalty1.Status = int(res.Status)
	loyalty1.UserGrantedById = res.UserGrantedById

	return loyalty1
}

func (m *LoyaltyAction) UpdateLoyaltyEarning(inputReq *loyalty.LoyaltyEarning) *loyalty.LoyaltyEarning {

	request := &repository.LoyaltyEarning{
		Id:          inputReq.Id,
		AgencyId:    inputReq.AgencyId,
		UserId:      inputReq.UserId,
		Points:      inputReq.Points,
		ObjectType:  inputReq.ObjectType,
		ObjectId:    inputReq.ObjectId,
		SectionType: inputReq.SectionType,
		ExpireAt:    inputReq.ExpireAt,
		CreatedAt:   inputReq.CreatedAt,
	}

	res := m.LoyaltyEarningRepository.Save(request)

	loyalty1 := &loyalty.LoyaltyEarning{}

	loyalty1.Id = res.Id
	loyalty1.AgencyId = res.AgencyId
	loyalty1.UserId = res.UserId
	loyalty1.Points = res.Points
	loyalty1.ObjectType = res.ObjectType
	loyalty1.ObjectId = res.ObjectId
	loyalty1.SectionType = res.SectionType
	loyalty1.ExpireAt = res.ExpireAt
	loyalty1.CreatedAt = res.CreatedAt

	return loyalty1
}
