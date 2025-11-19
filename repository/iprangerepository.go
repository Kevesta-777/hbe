package repository

type IpRange struct {
	IpFrom      string `gorm:"column:ip_from"`
	IpTo        string `gorm:"column:ip_to"`
	CountryCode string `gorm:"column:country_code"`
}

func (m *IpRange) TableName() string {
	return "iprange"
}

type IIpRangeRepository interface {
	List(ipFrom string, ipTo string) []*IpRange
}

type IpRangeRepository struct {
	BaseRepository
}

func NewIpRangeRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *IpRangeRepository {

	rep := &IpRangeRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *IpRangeRepository) List(ipFrom string, ipTo string) []*IpRange {

	ormDb := m.GetConnection()

	var ipRanges []*IpRange

	ormDb.Find(&ipRanges)

	return ipRanges
}
