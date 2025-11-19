package repository

type UserSegmentationHistory struct {
	Id     int `gorm:"primary_key;column:id"`
	UserId int `gorm:"column:user_id"`
	RowNum int `gorm:"row_num"`
	ColNum int `gorm:"col_num"`
}

func (m *UserSegmentationHistory) TableName() string {
	return "user_segmentation_history"
}

type IUserSegmentationHistoryRepository interface {
	FindLatestSegment(UserId int) UserSegmentationHistory
}

type UserSegmentationHistoryRepository struct {
	BaseRepository
}

func NewUserSegmentationHistoryRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *UserSegmentationHistoryRepository {
	rep := &UserSegmentationHistoryRepository{}
	rep.RepositoryConnectionSettings = repositoryConnectionSettings
	return rep
}
func (m *UserSegmentationHistoryRepository) FindLatestSegment(UserId int) UserSegmentationHistory {
	ormDb := m.GetConnection()

	var userSegmentationHistory UserSegmentationHistory
	ormDb.Where("user_id = ?", UserId).Order("created_at desc").First(&userSegmentationHistory)

	return userSegmentationHistory
}
