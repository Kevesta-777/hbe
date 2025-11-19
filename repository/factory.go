package repository

import (
	"fmt"
	"log"

	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/postgres"
)

type RepositoryConnectionSettings struct {
	DatabaseType string
	Host         string
	Port         string
	DatabaseName string
	UserName     string
	Password     string
	Options      string
}

type BaseRepository struct {
	RepositoryConnectionSettings *RepositoryConnectionSettings
	RepositoryFactory            *RepositoryFactory

	ActiveTransaction *gorm.DB
}

func (m *BaseRepository) SetConnection(repositoryConnectionSettings *RepositoryConnectionSettings) {
	m.RepositoryConnectionSettings = repositoryConnectionSettings
}

func (m *BaseRepository) SetActiveTransaction(activeTransaction *gorm.DB) {
	m.ActiveTransaction = activeTransaction
}

func (m *BaseRepository) ResetActiveTransaction() {
	m.ActiveTransaction = nil
}

func (m *BaseRepository) GetConnection() *gorm.DB {

	if m.ActiveTransaction != nil {
		return m.ActiveTransaction
	}

	return m.RepositoryFactory.Db
}

type RepositoryFactory struct {
	ConnectionSettings *RepositoryConnectionSettings
	Db                 *gorm.DB
}

func (m *RepositoryFactory) GetConnection() *gorm.DB {
	return m.Db
}

func (m *RepositoryFactory) Open() {

	if m.Db != nil {
		m.Db.Close()
	}

	cnnStr := fmt.Sprintf("host=%[1]s port=%[2]s user=%[3]s password=%[4]s dbname=%[5]s %[6]s",
		m.ConnectionSettings.Host,
		m.ConnectionSettings.Port,
		m.ConnectionSettings.UserName,
		m.ConnectionSettings.Password,
		m.ConnectionSettings.DatabaseName,
		m.ConnectionSettings.Options,
	)

	//fmt.Printf("DB connection111 %s", cnnStr)

	ormDb, ormErr := gorm.Open("postgres", cnnStr)

	if ormErr != nil {

		log.Fatal(ormErr)
	}

	m.Db = ormDb

	m.Db.DB().SetMaxIdleConns(5)

	//m.Db.LogMode(true)
}

func (m *RepositoryFactory) Close() {
	if m.Db != nil {
		m.Db.Close()
	}
}

func NewRepositoryFactory(connectionSettings *RepositoryConnectionSettings) *RepositoryFactory {

	factory := &RepositoryFactory{ConnectionSettings: connectionSettings}
	factory.Open()

	return factory
}

func NewRepositoryFactoryWithDefaults() *RepositoryFactory {
	return NewRepositoryFactory(GetDefaultConnectionSettings())
}

func NewRepositoryFactoryByName(name string) *RepositoryFactory {
	return NewRepositoryFactory(GetNamedConnectionSettings(name))
}

func (m *RepositoryFactory) CreateProviderHotelContentRepository() IProviderHotelContentRepository {

	repository := NewProviderHotelContentRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IProviderHotelContentRepository(repository)
}

func (m *RepositoryFactory) CreateCommissionRepository() ICommissionRepository {

	repository := NewCommissionRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ICommissionRepository(repository)
}

func (m *RepositoryFactory) CreateContentblockRepository() IContentblockRepository {

	repository := NewContentblockRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IContentblockRepository(repository)
}

func (m *RepositoryFactory) CreateProviderlogRepository() IProviderlogRepository {

	repository := NewProviderlogRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IProviderlogRepository(repository)
}

func (m *RepositoryFactory) CreateAlertReportRepository() IAlertReportRepository {

	repository := NewAlertReportRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IAlertReportRepository(repository)
}

func (m *RepositoryFactory) CreateExternalHashTableRepository() IExternalHashTableRepository {

	repository := NewExternalHashTableRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IExternalHashTableRepository(repository)
}

func (m *RepositoryFactory) CreateExcelReportRepository() IExcelReportRepository {

	repository := NewExcelReportRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IExcelReportRepository(repository)
}

func (m *RepositoryFactory) CreateProviderRepository() IProviderRepository {

	repository := NewProviderRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IProviderRepository(repository)
}

func (m *RepositoryFactory) CreateHotelMappingRepository() IHotelMappingRepository {

	//repository := NewHotelMappingRepository(m.ConnectionSettings)
	repository := NewHotelMappingUnicaRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IHotelMappingRepository(repository)
}

func (m *RepositoryFactory) CreateAutocompleteRepository() IAutocompleteRepository {

	repository := NewAutocompleteRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IAutocompleteRepository(repository)
}

func (m *RepositoryFactory) CreateHotelRepository() IHotelRepository {

	repository := NewHotelRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IHotelRepository(repository)
}

func (m *RepositoryFactory) CreateHotelImageRepository() IHotelImageRepository {

	repository := NewHotelImageRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IHotelImageRepository(repository)
}

func (m *RepositoryFactory) CreateHotelAttributeRepository() IHotelAttributeRepository {

	repository := NewHotelAttributeRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IHotelAttributeRepository(repository)
}

func (m *RepositoryFactory) CreateEanAllocationRepository() IEanAllocationRepository {

	repository := NewEanAllocationRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IEanAllocationRepository(repository)
}

func (m *RepositoryFactory) CreateHotelDescriptionRepository() IHotelDescriptionRepository {

	repository := NewHotelDescriptionRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IHotelDescriptionRepository(repository)
}

func (m *RepositoryFactory) CreateCountryRepository() ICountryRepository {

	repository := NewCountryRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ICountryRepository(repository)
}

func (m *RepositoryFactory) CreateCountrySimpleRepository() ICountrySimpleRepository {

	repository := NewCountrySimpleRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ICountrySimpleRepository(repository)
}

func (m *RepositoryFactory) CreateRegionRepository() IRegionRepository {

	repository := NewRegionRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IRegionRepository(repository)
}

func (m *RepositoryFactory) CreateMappingUtilsRepository() IMappingUtilsRepository {

	repository := NewMappingUtilsRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IMappingUtilsRepository(repository)
}

func (m *RepositoryFactory) CreateItineraryRepository() IItineraryRepository {

	repository := NewItineraryRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IItineraryRepository(repository)
}

func (m *RepositoryFactory) CreateAgencyRepository() IAgencyRepository {

	repository := NewAgencyRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IAgencyRepository(repository)
}

func (m *RepositoryFactory) CreateUserRepository() IUserRepository {

	repository := NewUserRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IUserRepository(repository)
}

func (m *RepositoryFactory) CreateSecurityTokenRepository() ISecurityTokenRepository {

	repository := NewSecurityTokenRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ISecurityTokenRepository(repository)
}

func (m *RepositoryFactory) CreateBookingRepository() IBookingRepository {

	repository := NewBookingRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IBookingRepository(repository)
}

func (m *RepositoryFactory) CreateRefundRepository() IRefundRepository {

	repository := NewRefundRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IRefundRepository(repository)
}

func (m *RepositoryFactory) CreateDsRoomRepository() IDsRoomRepository {

	repository := NewDsRoomRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IDsRoomRepository(repository)
}

func (m *RepositoryFactory) CreateDsRateRepository() IDsRateRepository {

	repository := NewDsRateRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IDsRateRepository(repository)
}

func (m *RepositoryFactory) CreateDsAvailabilityRepository() IDsAvailabilityRepository {

	repository := NewDsAvailabilityRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IDsAvailabilityRepository(repository)
}

func (m *RepositoryFactory) CreateDsAvailabilityUsedRepository() IDsAvailabilityUsedRepository {

	repository := NewDsAvailabilityUsedRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IDsAvailabilityUsedRepository(repository)
}

func (m *RepositoryFactory) CreateDsHotelRepository() IDsHotelRepository {

	repository := NewDsHotelRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IDsHotelRepository(repository)
}

func (m *RepositoryFactory) CreateDsSoldRepository() IDsSoldRepository {

	repository := NewDsSoldRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IDsSoldRepository(repository)
}

func (m *RepositoryFactory) CreateDsPartnerRepository() IDsPartnerRepository {

	repository := NewDsPartnerRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IDsPartnerRepository(repository)
}

func (m *RepositoryFactory) CreateMerchpageRepository() IMerchpageRepository {

	repository := NewMerchpageRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IMerchpageRepository(repository)
}

func (m *RepositoryFactory) CreateProfileRepository() IProfileRepository {

	repository := NewProfileRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IProfileRepository(repository)
}

func (m *RepositoryFactory) CreateBookingAgentRequestRepository() IBookingAgentRequestRepository {

	repository := NewBookingAgentRequestRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IBookingAgentRequestRepository(repository)
}

func (m *RepositoryFactory) CreateCountryIntRepository() ICountryIntRepository {

	repository := NewCountryIntRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ICountryIntRepository(repository)
}

func (m *RepositoryFactory) CreateAirportRepository() IAirportRepository {

	repository := NewAirportRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IAirportRepository(repository)
}

func (m *RepositoryFactory) CreateParentregionRepository() IParentregionRepository {

	repository := NewParentregionRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IParentregionRepository(repository)
}

func (m *RepositoryFactory) CreateAffiliateProfileRepository() IAffiliateProfileRepository {

	repository := NewAffiliateProfileRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IAffiliateProfileRepository(repository)
}

func (m *RepositoryFactory) CreateBookingItineraryRepository() IBookingItineraryRepository {

	repository := NewBookingItineraryRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IBookingItineraryRepository(repository)
}

func (m *RepositoryFactory) CreatePriceChangeLogRepository() IPriceChangeLogRepository {

	repository := NewPriceChangeLogRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IPriceChangeLogRepository(repository)
}

func (m *RepositoryFactory) CreateItineraryReportRepository() IItineraryReportRepository {

	repository := NewItineraryReportRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IItineraryReportRepository(repository)
}

func (m *RepositoryFactory) CreatePaymentMethodRepository() IPaymentMethodRepository {

	repository := NewPaymentMethodRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IPaymentMethodRepository(repository)
}

func (m *RepositoryFactory) CreatePayableInvoicePoaRepository() IPayableInvoicePoaRepository {

	repository := NewPayableInvoicePoaRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IPayableInvoicePoaRepository(repository)
}

func (m *RepositoryFactory) CreatePayableInvoiceGroupRepository() IPayableInvoiceGroupRepository {

	repository := NewPayableInvoiceGroupRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IPayableInvoiceGroupRepository(repository)
}

func (m *RepositoryFactory) CreatePayableInvoiceRepository() IPayableInvoiceRepository {

	repository := NewPayableInvoiceRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IPayableInvoiceRepository(repository)
}

func (m *RepositoryFactory) CreatePayableInvoiceGroupBookingRepository() IPayableInvoiceGroupBookingRepository {

	repository := NewPayableInvoiceGroupBookingRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IPayableInvoiceGroupBookingRepository(repository)
}

func (m *RepositoryFactory) CreateDashboardRepository() IDashboardRepository {

	repository := NewDashboardRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IDashboardRepository(repository)
}

func (m *RepositoryFactory) CreateReportRepository() IReportRepository {

	repository := NewReportRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IReportRepository(repository)
}

func (m *RepositoryFactory) CreateLoyaltyEarningRepository() ILoyaltyEarningRepository {

	repository := NewLoyaltyEarningRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ILoyaltyEarningRepository(repository)
}
func (m *RepositoryFactory) CreateSegmentataionRepository() ILoyaltySegmentRepository {

	repository := NewLoyaltySegmentRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ILoyaltySegmentRepository(repository)
}
func (m *RepositoryFactory) CreateUserTransactionRepository() IUserTransactionRepository {

	repository := NewUserTransactionRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IUserTransactionRepository(repository)
}

func (m *RepositoryFactory) CreateUserProfileExtendRepository() IUserProfileExtendRepository {

	repository := NewUserProfileExtendRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IUserProfileExtendRepository(repository)
}

func (m *RepositoryFactory) CreateLoyaltyTierRepository() ILoyaltyTierRepository {

	repository := NewLoyaltyTierRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ILoyaltyTierRepository(repository)
}

func (m *RepositoryFactory) CreateLoyaltyTierLevelRepository() ILoyaltyTierLevelRepository {

	repository := NewLoyaltyTierLevelRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ILoyaltyTierLevelRepository(repository)
}

func (m *RepositoryFactory) CreateLoyaltyPromotionRepository() ILoyaltyPromotionRepository {

	repository := NewLoyaltyPromotionRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ILoyaltyPromotionRepository(repository)
}

func (m *RepositoryFactory) CreateLoyaltyPromotionUsageRepository() ILoyaltyPromotionUsageRepository {
	repository := NewLoyaltyPromotionUsageRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ILoyaltyPromotionUsageRepository(repository)
}

func (m *RepositoryFactory) CreateUserSegmentationHistory() IUserSegmentationHistoryRepository {
	repository := NewUserSegmentationHistoryRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IUserSegmentationHistoryRepository(repository)
}

func (m *RepositoryFactory) CreateTransferDestinationRepository() ITransferDestinationRepository {

	repository := NewTransferDestinationRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ITransferDestinationRepository(repository)
}

func (m *RepositoryFactory) CreateTransferRepository() ITransferRepository {

	repository := NewTransferRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ITransferRepository(repository)
}

func (m *RepositoryFactory) CreateTransferBookingRepository() ITransferBookingRepository {

	repository := NewTransferBookingRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ITransferBookingRepository(repository)
}

func (m *RepositoryFactory) CreateProductRemarkRepository() IProductRemarkRepository {

	repository := NewProductRemarkRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IProductRemarkRepository(repository)
}

func (m *RepositoryFactory) CreateSupplierBookingRepository() ISupplierBookingRepository {

	repository := NewSupplierBookingRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ISupplierBookingRepository(repository)
}

func (m *RepositoryFactory) CreatePaymentTransactionBookingRepository() IPaymentTransactionBookingRepository {

	repository := NewPaymentTransactionBookingRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IPaymentTransactionBookingRepository(repository)
}

func (m *RepositoryFactory) CreateSupplierStatementRepository() ISupplierStatementRepository {

	repository := NewSupplierStatementRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ISupplierStatementRepository(repository)
}

func (m *RepositoryFactory) CreateSupplierStatementBookingRepository() ISupplierStatementBookingRepository {

	repository := NewSupplierStatementBookingRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ISupplierStatementBookingRepository(repository)
}

func (m *RepositoryFactory) CreateProviderCountryGstRepository() IProviderCountryGstRepository {

	repository := NewProviderCountryGstRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IProviderCountryGstRepository(repository)
}

func (m *RepositoryFactory) CreateProviderInventoryRuleRepository() IProviderInventoryRuleRepository {

	repository := NewProviderInventoryRuleRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IProviderInventoryRuleRepository(repository)
}

func (m *RepositoryFactory) CreateBookingErrorRepository() IBookingErrorRepository {

	repository := NewBookingErrorRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IBookingErrorRepository(repository)
}

func (m *RepositoryFactory) CreateRapidHotelSpecificRepository() IRapidHotelSpecificRepository {

	repository := NewRapidHotelSpecificRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IRapidHotelSpecificRepository(repository)
}

func (m *RepositoryFactory) CreateRapidRegionRepository() IRapidRegionRepository {

	repository := NewRapidRegionRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IRapidRegionRepository(repository)
}

func (m *RepositoryFactory) CreateRapidAncestorRepository() IRapidAncestorRepository {

	repository := NewRapidAncestorRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IRapidAncestorRepository(repository)
}
func (m *RepositoryFactory) CreateRapidDescendantRepository() IRapidDescendantRepository {

	repository := NewRapidDescendantRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IRapidDescendantRepository(repository)
}
func (m *RepositoryFactory) CreateRapidPropertyRepository() IRapidPropertyRepository {

	repository := NewRapidPropertyRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IRapidPropertyRepository(repository)
}
func (m *RepositoryFactory) CreateRapidPropertyContentRepository() IRapidPropertyContentRepository {

	repository := NewRapidPropertyContentRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IRapidPropertyContentRepository(repository)
}
func (m *RepositoryFactory) CreateRapidPropertyAddressRepository() IRapidPropertyAddressRepository {

	repository := NewRapidPropertyAddressRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IRapidPropertyAddressRepository(repository)
}
func (m *RepositoryFactory) CreateRapidPropertyAmenityRepository() IRapidPropertyAmenityRepository {

	repository := NewRapidPropertyAmenityRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IRapidPropertyAmenityRepository(repository)
}
func (m *RepositoryFactory) CreateRapidPropertyAttributeRepository() IRapidPropertyAttributeRepository {

	repository := NewRapidPropertyAttributeRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IRapidPropertyAttributeRepository(repository)
}
func (m *RepositoryFactory) CreateDashbaordReportRepository() IDashboardReportRepository {

	repository := NewDashboardReportRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IDashboardReportRepository(repository)
}
func (m *RepositoryFactory) CreateUsersTimecountRepository() IUsersTimecountRepository {

	repository := NewUsersTimecountRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IUsersTimecountRepository(repository)
}
func (m *RepositoryFactory) CreateSupplierPerformanceRepository() ISupplierPerformanceRepository {

	repository := NewSupplierPerformanceRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ISupplierPerformanceRepository(repository)
}
func (m *RepositoryFactory) CreatePriceLogRepository() IPriceLogRepository {

	repository := NewPriceLogRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IPriceLogRepository(repository)
}
func (m *RepositoryFactory) CreateProviderActivityLogRepository() IProviderActivityLogRepository {

	repository := NewProviderActivityLogRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IProviderActivityLogRepository(repository)
}

func (m *RepositoryFactory) CreateUserStatsRepository() IUserStatsRepository {

	repository := NewUserStatsRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IUserStatsRepository(repository)
}

func (m *RepositoryFactory) CreateBdDateRepository() IBdDateRepository {

	repository := NewBdDateRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IBdDateRepository(repository)
}

func (m *RepositoryFactory) CreateBdSupplierPerformanceRepository() IBdSupplierPerformanceRepository {

	repository := NewBdSupplierPerformanceRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IBdSupplierPerformanceRepository(repository)
}

func (m *RepositoryFactory) CreateBdSupplierHotelPerformanceRepository() IBdSupplierHotelPerformanceRepository {

	repository := NewBdSupplierHotelPerformanceRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IBdSupplierHotelPerformanceRepository(repository)
}

func (m *RepositoryFactory) CreateLoyaltyReportRepository() ILoyaltyReportRepository {

	repository := NewLoyaltyReportRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ILoyaltyReportRepository(repository)
}

func (m *RepositoryFactory) CreateBookingSupplierInfoRepository() IBookingSupplierInfoRepository {

	repository := NewBookingSupplierInfoRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IBookingSupplierInfoRepository(repository)
}

func (m *RepositoryFactory) CreateAttractionDestinationRepository() IAttractionDestinationRepository {

	repository := NewAttractionDestinationRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IAttractionDestinationRepository(repository)
}

func (m *RepositoryFactory) CreateAttractionBookingRepository() IAttractionBookingRepository {

	repository := NewAttractionBookingRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IAttractionBookingRepository(repository)
}

func (m *RepositoryFactory) CreateHotelStatRepository() IHotelStatRepository {

	repository := NewHotelStatRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IHotelStatRepository(repository)
}

func (m *RepositoryFactory) CreateHotelProviderContentRepository() IHotelProviderContentRepository {

	repository := NewHotelProviderContentRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IHotelProviderContentRepository(repository)
}

func (m *RepositoryFactory) CreateAttractionIndexRepository() IAttractionIndexRepository {

	repository := NewAttractionIndexRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IAttractionIndexRepository(repository)
}

func (m *RepositoryFactory) CreateHotelRapidMappingRepository() IHotelRapidMappingRepository {

	repository := NewHotelRapidMappingRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IHotelRapidMappingRepository(repository)
}

func (m *RepositoryFactory) CreateItineraryQuotaRepository() IItineraryQuotaRepository {

	repository := NewItineraryQuotaRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IItineraryQuotaRepository(repository)
}

func (m *RepositoryFactory) CreateMerchpageClientRepository() IMerchpageClientRepository {

	repository := NewMerchpageClientRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IMerchpageClientRepository(repository)
}

func (m *RepositoryFactory) CreateDestinationImageRepository() IDestinationImageRepository {

	repository := NewDestinationImageRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IDestinationImageRepository(repository)
}

func (m *RepositoryFactory) CreateItineraryRangeRepository() IItineraryRangeRepository {

	repository := NewItineraryRangeRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IItineraryRangeRepository(repository)
}

func (m *RepositoryFactory) CreateMetaRepository() IMetaRepository {

	repository := NewMetaRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IMetaRepository(repository)
}

func (m *RepositoryFactory) CreateBookingItineraryTemplateRepository() IBookingItineraryTemplateRepository {

	repository := NewBookingItineraryTemplateRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IBookingItineraryTemplateRepository(repository)
}

func (m *RepositoryFactory) CreateHotelProviderMappingRepository() IHotelProviderMappingRepository {

	repository := NewHotelProviderMappingRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IHotelProviderMappingRepository(repository)
}

func (m *RepositoryFactory) CreateActionTimestampRepository() IActionTimestampRepository {

	repository := NewActionTimestampRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IActionTimestampRepository(repository)
}

func (m *RepositoryFactory) CreatePasswordResetRepository() IPasswordResetRepository {

	repository := NewPasswordResetRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IPasswordResetRepository(repository)
}

func (m *RepositoryFactory) CreateUserEventTrackerRepository() IUserEventTrackerRepository {

	repository := NewUserEventTrackerRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IUserEventTrackerRepository(repository)
}

func (m *RepositoryFactory) CreateCommonRepository() ICommonRepository {

	repository := NewCommonRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ICommonRepository(repository)
}

func (m *RepositoryFactory) CreateStrategyRepository() IStrategyRepository {

	repository := NewStrategyRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IStrategyRepository(repository)
}

func (m *RepositoryFactory) CreateHotelFacilityRepository() IHotelFacilityRepository {

	repository := NewHotelFacilityRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IHotelFacilityRepository(repository)
}

func (m *RepositoryFactory) CreateHotelCategoryRepository() IHotelCategoryRepository {

	repository := NewHotelCategoryRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IHotelCategoryRepository(repository)
}

func (m *RepositoryFactory) CreateHotelAccessibilityRepository() IHotelAccessibilityRepository {

	repository := NewHotelAccessibilityRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IHotelAccessibilityRepository(repository)
}

func (m *RepositoryFactory) CreateRefundLogRepository() IRefundLogRepository {

	repository := NewRefundLogRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IRefundLogRepository(repository)
}

func (m *RepositoryFactory) CreateHotelCollectionRepository() IHotelCollectionRepository {

	repository := NewHotelCollectionRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IHotelCollectionRepository(repository)
}

func (m *RepositoryFactory) CreateCarRentalLocationRepository() ICarRentalLocationRepository {

	repository := NewCarRentalLocationRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ICarRentalLocationRepository(repository)
}

func (m *RepositoryFactory) CreateCarRentalBookingRepository() ICarRentalBookingRepository {

	repository := NewCarRentalBookingRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ICarRentalBookingRepository(repository)
}

func (m *RepositoryFactory) CreateAgencyInviteCodeRepository() IAgencyInviteCodeRepository {

	repository := NewAgencyInviteCodeRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IAgencyInviteCodeRepository(repository)
}

func (m *RepositoryFactory) CreateUserSavedSearchesRepository() IUserSavedSearchesRepository {

	repository := NewUserSavedSearchesRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IUserSavedSearchesRepository(repository)
}

func (m *RepositoryFactory) CreateVerificationBookingRepository() IVerificationBookingRepository {

	repository := NewVerificationBookingRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IVerificationBookingRepository(repository)
}

func (m *RepositoryFactory) CreateUserSaleTierRepository() IUserSaleTierRepository {

	repository := NewUserSaleTierRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IUserSaleTierRepository(repository)
}

func (m *RepositoryFactory) CreateRptBookingReportRepository() IRptBookingReportRepository {

	repository := NewRptBookingReportRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IRptBookingReportRepository(repository)
}

func (m *RepositoryFactory) CreateRptDateRepository() IRptDateRepository {

	repository := NewRptDateRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IRptDateRepository(repository)
}

func (m *RepositoryFactory) CreateFutureReportRepository() IFutureReportRepository {

	repository := NewFutureReportRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IFutureReportRepository(repository)
}

func (m *RepositoryFactory) CreatePendoRepository() IPendoRepository {

	repository := NewPendoRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IPendoRepository(repository)
}

func (m *RepositoryFactory) CreateLoyaltySummaryReportRepository() ILoyaltySummaryReportRepository {

	repository := NewLoyaltySummaryReportRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ILoyaltySummaryReportRepository(repository)
}

func (m *RepositoryFactory) CreateBookingNotificationRepository() IBookingNotificationRepository {

	repository := NewBookingNotificationRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IBookingNotificationRepository(repository)
}

func (m *RepositoryFactory) CreateExchangeRateRepository() IExchangeRateRepository {

	repository := NewExchangeRateRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IExchangeRateRepository(repository)
}

func (m *RepositoryFactory) CreateCountryStateRepository() ICountryStateRepository {

	repository := NewCountryStateRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ICountryStateRepository(repository)
}

func (m *RepositoryFactory) CreateUserRoleRepository() IUserRoleRepository {

	repository := NewUserRoleRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IUserRoleRepository(repository)
}

func (m *RepositoryFactory) CreateAgencyBuyingGroupRepository() IAgencyBuyingGroupRepository {

	repository := NewAgencyBuyingGroupRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IAgencyBuyingGroupRepository(repository)
}

func (m *RepositoryFactory) CreateAgencyTypeRepository() IAgencyTypeRepository {

	repository := NewAgencyTypeRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IAgencyTypeRepository(repository)
}

func (m *RepositoryFactory) CreateMarketingChannelRepository() IMarketingChannelRepository {

	repository := NewMarketingChannelRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IMarketingChannelRepository(repository)
}

func (m *RepositoryFactory) CreateAcquisitionSourceRepository() IAcquisitionSourceRepository {

	repository := NewAcquisitionSourceRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IAcquisitionSourceRepository(repository)
}

func (m *RepositoryFactory) CreateMultitourDestinationRepository() IMultitourDestinationRepository {

	repository := NewMultitourDestinationRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IMultitourDestinationRepository(repository)
}

func (m *RepositoryFactory) CreateMfaRepository() IMfaRepository {

	repository := NewMfaRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IMfaRepository(repository)
}
func (m *RepositoryFactory) CreateExternalAPIRepository() IExternalAPIRepository {

	repository := NewExternalAPIRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IExternalAPIRepository(repository)
}
func (m *RepositoryFactory) CreateMultitourCityRepository() IMultitourCityRepository {

	repository := NewMultitourCityRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IMultitourCityRepository(repository)
}
func (m *RepositoryFactory) CreateMerchpageDestinationRepository() IMerchpageDestinationRepository {

	repository := NewMerchpageDestinationRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IMerchpageDestinationRepository(repository)
}
func (m *RepositoryFactory) CreateEventScheduleRepository() IEventScheduleRepository {

	repository := NewEventScheduleRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IEventScheduleRepository(repository)
}
func (m *RepositoryFactory) CreateLoyaltySegmentRepository() ILoyaltySegmentRepository {

	repository := NewLoyaltySegmentRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ILoyaltySegmentRepository(repository)
}

func (m *RepositoryFactory) CreateZohoPromoViewRepository() IZohoPromoViewRepository {
	repository := NewZohoPromoViewRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IZohoPromoViewRepository(repository)
}

func (m *RepositoryFactory) CreateSearchRestrictionRuleRepository() ISearchRestrictionRuleRepository {
	repository := NewSearchRestrictionRuleRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ISearchRestrictionRuleRepository(repository)
}
