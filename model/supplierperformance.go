package model

import (
	"time"
)

type SupplierPerformance struct {
	Id                               int        `json:"id,omitempty"`
	ProfileId                        int        `json:"profileId,omitempty"`
	RoomResDestinationId             int        `json:"roomresdestinationid"`
	ExpediaRegionId                  int        `json:"expediaregionid"`
	State                            string     `json:"state"`
	Country                          string     `json:"country"`
	Type                             string     `json:"type"`
	AirportCode                      string     `json:"airportCode"`
	DestinationCountryCode           string     `json:"destination_country_code,omitempty"`
	DestinationId                    int        `json:"destination_id,omitempty"`
	DestinationHotelId               int        `json:"destination_hotel_id,omitempty"`
	ProviderId                       int        `json:"provider_id,omitempty"`
	DateId                           int        `json:"date_id,omitempty"`
	CounterSearch                    int        `json:"counter_search"`
	CounterLead                      int        `json:"counter_lead"`
	CounterHotel                     int        `json:"counter_hotel"`
	CounterHotelOta                  int        `json:"counter_hotel_ota"`
	CounterLowestLead                int        `json:"counter_lowest_lead"`
	CounterLeadKpiTotal              float32    `json:"counter_lead_kpi_total"`
	CounterLeadKpiOtaTotal           float32    `json:"counter_lead_kpi_ota_total"`
	CounterLowestLeadAllProviders    float32    `json:"counter_lowest_lead_allproviders"`
	CounterLowestLeadOtaAllProviders float32    `json:"counter_lowest_lead_ota_allproviders"`
	ProviderLeadApi                  float32    `json:"provider_lead_api"`
	ProviderLeadOtaApi               float32    `json:"provider_lead_ota_api"`
	LeadLossLess1                    float32    `json:"lead_loss_less_1"`
	LeadLoss1To3                     float32    `json:"lead_loss_1_to_3"`
	LeadLoss3To5                     float32    `json:"lead_loss_3_to_5"`
	LeadLoss5To10                    float32    `json:"lead_loss_5_to_10"`
	LeadLossMore10                   float32    `json:"lead_loss_more_10"`
	LeadLossLess1Ota                 float32    `json:"lead_loss_less_1_ota"`
	LeadLoss1To3Ota                  float32    `json:"lead_loss_1_to_3_ota"`
	LeadLoss3To5Ota                  float32    `json:"lead_loss_3_to_5_ota"`
	LeadLoss5To10Ota                 float32    `json:"lead_loss_5_to_10_ota"`
	LeadLossMore10Ota                float32    `json:"lead_loss_more_10_ota"`
	UpdatedAt                        *time.Time `json:"updated_at,omitempty"`

	ProfileName  string     `json:"profilename"`
	DateValueUtc *time.Time `json:"date_value_utc"`
	ProviderName string     `json:"providername"`
	Destination  string     `json:"destination"`
	Kpi          float32    `json:kpi"`
	KpiOta       float32    `json:kpiota"`
}

type SupplierPerformancePage struct {
	Total                   int                    `json:"total"`
	Offset                  int                    `json:"offset"`
	PageSize                int                    `json:"pageSize"`
	SupplierPerformanceList []*SupplierPerformance `json:"supplierPerformanceList"`
}

type SupplierPerformanceSearch struct {
	QueryList *SupplierPerformanceRequest `json:"queryList"`
	Limit     int                         `json:"limit"`
	Offset    int                         `json:"offset"`
}

type SupplierPerformanceRequest struct {
	ProviderId int       `json:"providerId"`
	ProfileId  int       `json:"profileId"`
	DateFrom   time.Time `json:"dateFrom"`
	DateTo     time.Time `json:"dateTo"`
}
