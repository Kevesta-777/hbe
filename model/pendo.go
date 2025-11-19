package model

type CheckUserTrackingRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`
}

type UserTrackingForRead struct {
	AgencyId              int    `json:"agencyId"`
	UserId                int    `json:"userId"`
	ProfileId             int    `json:"profileId"`
	ProfileName           string `json:"profileName"`
	AffiliateProfileId    int    `json:"affiliateProfileId"`
	AffiliateProfileName  string `json:"affiliateProfileName"`
	P30S                  int    `json:"P30S"`
	P30H                  int    `json:"P30H"`
	P30T                  int    `json:"P30T"`
	P30A                  int    `json:"P30A"`
	P30C                  int    `json:"P30C"`
	P30Q                  int    `json:"P30Q"`
	AllowToTrack          bool   `json:"allowToTrack"`
	EarningGradeMessage   string `json:"earningGradeMessage"`
	FlatRateCampaignName  string `json:"flatRateCampaignName"`
	SegmentationReportCol int    `json:"segmentationReportCol"`
	SegmentationReportRow int    `json:"segmentationReportRow"`
}
