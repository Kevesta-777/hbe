package repository

type MarketingChannel struct {
	Id          int    `gorm:"primary_key;column:id"`
	ChannelName string `gorm:"column:channel_name"`
}

func (m *MarketingChannel) TableName() string {
	return "marketing_channel"
}

type IMarketingChannelRepository interface {
	GetList() []*MarketingChannel
}

type MarketingChannelRepository struct {
	BaseRepository
}

func NewMarketingChannelRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *MarketingChannelRepository {

	rep := &MarketingChannelRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *MarketingChannelRepository) GetList() []*MarketingChannel {

	ormDb := m.GetConnection()

	var marketingChannels []*MarketingChannel

	ormDb.Find(&marketingChannels)

	return marketingChannels
}
