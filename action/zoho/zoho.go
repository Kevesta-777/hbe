package zoho

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	roomresutils "roomres/utils"
	"strconv"
	"strings"
	"time"
)

var commonHeaders = map[string]string{
	"User-Agent": "Room-Res_backend-script",
	"Host":       "accounts.zoho.com",
	"Connection": "keep-alive",
	"Accept":     "*/*",
}

type ZohoConnectionSecrets struct {
	ClientId           string `json:"client_id"`
	ClientSecret       string `json:"client_secret"`
	RefreshToken       string `json:"refresh_token"`
	AnalyticsOrgId     string `json:"analytics_org_id"`
	AnalyticsWorkspace string `json:"analytics_workspace"`
}

func NewZohoAction(context *rrcontext.Context) *ZohoAction {
	return &ZohoAction{
		ZohoConnectionSecrets:           getZohoSecrets(),
		ZohoPromoViews:                  getZohoViews(),
		PromoRepository:                 context.RepositoryFactory.CreateLoyaltyPromotionRepository(),
		LoyaltyEarningRepository:        context.RepositoryFactory.CreateLoyaltyEarningRepository(),
		LoyaltyPromotionUsageRepository: context.RepositoryFactory.CreateLoyaltyPromotionUsageRepository(),
	}
}

type ZohoAction struct {
	Context                         *rrcontext.Context
	ZohoConnectionSecrets           ZohoConnectionSecrets
	ZohoPromoViews                  []*repository.ZohoPromoView
	PromoRepository                 repository.ILoyaltyPromotionRepository
	LoyaltyEarningRepository        repository.ILoyaltyEarningRepository
	LoyaltyPromotionUsageRepository repository.ILoyaltyPromotionUsageRepository
}

func getZohoSecrets() ZohoConnectionSecrets {
	repositoryFactory := repository.NewRepositoryFactoryWithDefaults()
	var zohoSecrets ZohoConnectionSecrets
	err := json.Unmarshal([]byte(
		repositoryFactory.CreateProfileRepository().Get(
			1, true).Variables[repository.ZohoApiConnectionEnum].Value),
		&zohoSecrets,
	)
	if err != nil {
		fmt.Println("Error parsing zoho connection secrets from profile_variable table.")
	}

	return zohoSecrets
}

func getZohoViews() []*repository.ZohoPromoView {
	repositoryFactory := repository.NewRepositoryFactoryWithDefaults()
	return repositoryFactory.CreateZohoPromoViewRepository().GetAllViews()
}

func (m *ZohoAction) getNewTokenOAuth() string {

	refreshToken := m.ZohoConnectionSecrets.RefreshToken
	clientId := m.ZohoConnectionSecrets.ClientId
	clientSecret := m.ZohoConnectionSecrets.ClientSecret

	const url = "https://accounts.zoho.com/oauth/v2/token"

	urlParameters := fmt.Sprintf("?refresh_token=%s&client_id=%s&client_secret=%s&grant_type=refresh_token",
		refreshToken,
		clientId,
		clientSecret,
	)
	httpClient := roomresutils.NewIntegrationHttp(url, commonHeaders)
	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "POST",
			UrlParameters: urlParameters,
		})

	type ZohoAuthResponse struct {
		AccessToken string `json:"access_token"`
		ApiDomain   string `json:"api_domain"`
		TokenType   string `json:"token_type"`
		ExpiresIn   int    `json:"expires_in"`
	}
	var response *ZohoAuthResponse

	body := httpResponse.ResponseBody
	parseErr := json.Unmarshal(body, &response)

	if parseErr != nil {
		fmt.Printf("response %s /  %s \n", url+urlParameters, body)
		return ""
	}
	return response.AccessToken
}

func (m *ZohoAction) zohoStartAsyncRequest(token string, viewID string) string {
	var Authorization = "Zoho-oauthtoken " + token
	const config = "%7BresponseFormat:json%7D"
	headers := map[string]string{
		"ZANALYTICS-ORGID": m.ZohoConnectionSecrets.AnalyticsOrgId,
		"Authorization":    Authorization,
	}
	utils.CopyMap(headers, commonHeaders)

	var url = "https://analyticsapi.zoho.com/restapi/v2/bulk/workspaces/" +
		m.ZohoConnectionSecrets.AnalyticsWorkspace + "/views/" + viewID + "/data"
	urlParameters := fmt.Sprintf("?CONFIG=%s", config)

	httpClient := roomresutils.NewIntegrationHttp(url, headers)
	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	type ZohoAsyncDataJobResponse struct {
		Status  string `json:"status"`
		Summary string `json:"summary"`
		Data    struct {
			JobId string `json:"jobId"`
		} `json:"data"`
	}
	var response *ZohoAsyncDataJobResponse
	body := httpResponse.ResponseBody
	parseErr := json.Unmarshal(body, &response)
	if parseErr != nil {
		fmt.Printf("response %s /  %s \n", url+urlParameters, body)
		return ""
	}

	return response.Data.JobId
}

func (m *ZohoAction) checkZohoJobStatus(token string, jobID string) string {
	var Authorization = "Zoho-oauthtoken " + token
	headers := map[string]string{
		"ZANALYTICS-ORGID": m.ZohoConnectionSecrets.AnalyticsOrgId,
		"Authorization":    Authorization,
	}
	utils.CopyMap(headers, commonHeaders)

	var url = "https://analyticsapi.zoho.com/restapi/v2/bulk/workspaces/" + m.ZohoConnectionSecrets.AnalyticsWorkspace + "/exportjobs/" + jobID
	httpClient := roomresutils.NewIntegrationHttp(url, headers)
	httpResponse := httpClient.SendRequest(&roomresutils.IntegrationHttpRequest{Method: "GET"})

	type ZohoAsyncJobStatus struct {
		Status  string `json:"status"`
		Summary string `json:"summary"`
		Data    struct {
			JobId       string `json:"jobId"`
			JobCode     string `json:"jobCode"`
			JobStatus   string `json:"jobStatus"`
			DownloadUrl string `json:"downloadUrl"`
			ExpiryTime  string `json:"expiryTime"`
		} `json:"data"`
	}
	var response *ZohoAsyncJobStatus
	body := httpResponse.ResponseBody
	parseErr := json.Unmarshal(body, &response)
	if parseErr != nil {
		fmt.Printf("response %s /  %s \n", url, body)
		return ""
	}

	return response.Status
}

type PromoTierMultiplierZoho struct {
	AgentID           string `json:"Agent ID"`
	AgentEmail        string `json:"Agent Email"`
	StartDate         string `json:"Start Date"`
	PromoDuration     string `json:"Promo Duration"`
	EarningGradeBoost string `json:"Earning Grade Boost"`
	Message           string `json:"Message"`
}

type TierMultiplierDataResponse struct {
	Data []PromoTierMultiplierZoho `json:"data"`
}

type FlatAmountPromoZoho struct {
	AgentID         string `json:"AgentID"`
	AgencyID        string `json:"AgencyID"`
	CampaignName    string `json:"CampaignName"`
	PromoRewards    string `json:"PromoRewards"`
	RewardsDuration string `json:"RewardsDuration"`
	PromoDeadline   string `json:"PromoDeadline"`
}

type FlatAmountDataResponse struct {
	Data []FlatAmountPromoZoho `json:"data"`
}

func (m *ZohoAction) zohoGetAsyncJobDataRawHttp(token string, jobID string) *utils.IntegrationHttpResponse {
	var url = "https://analyticsapi.zoho.com/restapi/v2/bulk/workspaces/" + m.ZohoConnectionSecrets.AnalyticsWorkspace + "/exportjobs/" + jobID + "/data"
	var Authorization = "Zoho-oauthtoken " + token
	headers := map[string]string{
		"ZANALYTICS-ORGID": m.ZohoConnectionSecrets.AnalyticsOrgId,
		"Authorization":    Authorization,
	}
	utils.CopyMap(headers, commonHeaders)
	httpClient := roomresutils.NewIntegrationHttp(url, headers)
	return httpClient.SendRequest(&roomresutils.IntegrationHttpRequest{Method: "GET"})
}

func (m *ZohoAction) downloadTierMultiplierJobData(token string, jobID string) *TierMultiplierDataResponse {
	var response = &TierMultiplierDataResponse{}
	m.downloadZohoJobData(token, jobID, response)
	return response
}

func (m *ZohoAction) downloadFlatAmountJobData(token string, jobID string) *FlatAmountDataResponse {
	var response = &FlatAmountDataResponse{}
	m.downloadZohoJobData(token, jobID, response)
	return response
}

func (m *ZohoAction) downloadZohoJobData(token string, jobID string, response interface{}) {
	httpResponse := m.zohoGetAsyncJobDataRawHttp(token, jobID)
	json.Unmarshal(httpResponse.ResponseBody, &response)
}

func convertZohoRateMultiplierToRRScope(zohoPromo PromoTierMultiplierZoho, promoId int) *repository.LoyaltyPromotionScope {
	agentId, err := strconv.Atoi(zohoPromo.AgentID)
	if err != nil {
		fmt.Println("error parsing agent id. Value:", zohoPromo.AgentID)
	}

	startDate, err := time.Parse("02 Jan, 2006 15:04:05", zohoPromo.StartDate)
	if err != nil {
		fmt.Println("error parsing date. Value: ", zohoPromo.StartDate)
	}
	duration, err := strconv.Atoi(zohoPromo.PromoDuration)
	if err != nil {
		fmt.Println("error parsing duration. Value: ", zohoPromo.PromoDuration)
	}
	endDate := startDate.Add(time.Hour * 24 * time.Duration(duration))

	return &repository.LoyaltyPromotionScope{
		LoyaltyPromotionId: promoId,
		ProfileId:          0,
		AffiliateProfileId: 0,
		AgencyId:           0,
		UserId:             agentId,
		StartDate:          utils.TruncateToDay(startDate),
		EndDate:            utils.TruncateToDay(endDate),
		CreatedAt:          roomresutils.GetCurrentLocalCompanyTime(),
		RequireOptIn:       0,
		ScopeTypeId:        1,
	}
}

func convertZohoRateMultiplierToRRPromo(zohoPromo PromoTierMultiplierZoho) *repository.LoyaltyPromotion {
	rate, err := strconv.ParseFloat(zohoPromo.EarningGradeBoost, 32)
	rate = rate / 100
	if err != nil {
		fmt.Printf("Couldn't parse earning rate for item:", zohoPromo)
	}

	promoDetails := &repository.LoyaltyPromotionDetails{
		FlatRule: &repository.FlatRule{
			Multiplier: float32(rate) + 1,
		},
		Message: zohoPromo.Message,
	}
	var promoDetailsStr []byte
	promoDetailsStr, _ = json.Marshal(promoDetails)
	return &repository.LoyaltyPromotion{
		Details:                 string(promoDetailsStr),
		LoyaltyPromotionDetails: promoDetails,
		CreatedAt:               roomresutils.GetCurrentLocalCompanyTime(),
	}
}

func (m *ZohoAction) GetRateMultiplierZohoPromoData(zohoViewId string) *TierMultiplierDataResponse {
	oAuthToken := m.getNewTokenOAuth()
	jobID := m.zohoStartAsyncRequest(
		oAuthToken,
		zohoViewId,
	)
	time.Sleep(time.Second)
	for m.checkZohoJobStatus(oAuthToken, jobID) != "success" {
		time.Sleep(time.Second)
	}
	return m.downloadTierMultiplierJobData(oAuthToken, jobID)
}

func (m *ZohoAction) GetFlatAmountZohoPromoData(viewId string) *FlatAmountDataResponse {
	oAuthToken := m.getNewTokenOAuth()
	jobID := m.zohoStartAsyncRequest(
		oAuthToken,
		viewId,
	)
	time.Sleep(time.Second)
	for m.checkZohoJobStatus(oAuthToken, jobID) != "success" {
		time.Sleep(time.Second)
	}
	return m.downloadFlatAmountJobData(oAuthToken, jobID)
}

func (m *ZohoAction) PushRateMultiplierPromoToRRDB(data []PromoTierMultiplierZoho) {

	for _, d := range data {
		promoDetails := convertZohoRateMultiplierToRRPromo(d)
		promoScope := convertZohoRateMultiplierToRRScope(d, 0)
		existingScopes := m.PromoRepository.ListRegisteredPromoScope(
			0,
			0,
			0,
			promoScope.UserId,
			utils.TruncateToDay(promoScope.StartDate),
			utils.TruncateToDay(promoScope.EndDate),
			1,
		)

		if len(existingScopes) == 0 {
			promoScope.LoyaltyPromotionId = m.PromoRepository.SavePromo(promoDetails).Id
			m.PromoRepository.SavePromoScope(promoScope)
		}

	}
}

func (m *ZohoAction) PushFlatAmountPromoToRRDB(data []FlatAmountPromoZoho) {
	var err error = nil
	for _, p := range data {
		if err != nil {
			fmt.Println("error: ", err)
			err = nil
		}
		if p.CampaignName == "" {
			continue
		}
		var userId, duration, agencyId int
		var points float64
		now := roomresutils.GetCurrentLocalCompanyTime()
		var promoDeadline time.Time
		trimmedPDL := strings.Replace(p.PromoDeadline, ",", "", 1)
		promoDeadline, err = time.Parse("02 Jan 2006 15:04:05", trimmedPDL)

		if (err == nil && now.Before(promoDeadline)) || err != nil {
			continue
		}

		userId, err = strconv.Atoi(p.AgentID)
		if err != nil {
			fmt.Errorf("error parsing user id: %s", err.Error())
		}

		promoUsage := m.LoyaltyPromotionUsageRepository.FindPromoUsage(userId, p.CampaignName)
		if len(promoUsage) > 0 {
			var grantedSum = 0
			for _, found := range promoUsage {
				grantedSum += found.GrantedNum
			}
			if grantedSum > 0 {
				continue
			}
		}

		agencyId, err = strconv.Atoi(p.AgencyID)
		if err != nil {
			fmt.Errorf("error parsing agency id: %s", err.Error())
			continue
		}
		points, err = strconv.ParseFloat(p.PromoRewards, 32)
		if err != nil {
			fmt.Errorf("error parsing promo rewards amount: %s", err.Error())
			continue
		}
		duration, err = strconv.Atoi(p.RewardsDuration)
		if err != nil {
			fmt.Errorf("error parsing reward duration: %s", err.Error())
			continue
		}

		m.LoyaltyPromotionUsageRepository.SavePromotionUsage(&repository.LoyaltyPromotionUsage{
			UserId:               userId,
			LoyaltyPromotionId:   sql.NullInt64{Int64: 0, Valid: false},
			LoyaltyPromotionName: p.CampaignName,
			GrantedNum:           1,
			CreatedAt:            now,
		})

		earning := &repository.LoyaltyEarning{
			AgencyId:        agencyId,
			UserId:          userId,
			Points:          float32(points),
			EarningMessage:  sql.NullString{String: p.CampaignName, Valid: true},
			ObjectType:      2,
			ObjectId:        0,
			SectionType:     1,
			Status:          1,
			ExpireAt:        now.AddDate(0, 0, duration),
			CreatedAt:       now,
			UserGrantedById: 1,
		}
		m.LoyaltyEarningRepository.Save(earning)
		fmt.Printf("saved flat amount to loyalty_earning: %+v\n", earning)
		err = nil
	}
}

func (m *ZohoAction) SaveRateMultiplierZohoPromoToRRDB(viewId string) {
	rateMultiplierPromo := m.GetRateMultiplierZohoPromoData(viewId)
	m.PushRateMultiplierPromoToRRDB(rateMultiplierPromo.Data)
}

func (m *ZohoAction) SaveFixedAmountZohoPromoToRRDB(viewId string) {
	rateMultiplierPromo := m.GetFlatAmountZohoPromoData(viewId)
	m.PushFlatAmountPromoToRRDB(rateMultiplierPromo.Data)
}

func (m *ZohoAction) ApplyAllZohoPromoViews() {
	for _, v := range m.ZohoPromoViews {
		switch v.PromoType {
		case repository.ZohoPromoRateMultiplier:
			m.SaveRateMultiplierZohoPromoToRRDB(v.ViewId)
			break
		case repository.ZohoPromoFixedAmount:
			m.SaveFixedAmountZohoPromoToRRDB(v.ViewId)
			break
		}
	}
}
