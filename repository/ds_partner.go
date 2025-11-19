package repository

type DsPartner struct {
	Id                         int    `gorm:"primary_key;column:id"`
	Name                       string `gorm:"column:name"`
	ReservationEmailRecipients string `gorm:"column:reservation_email_recipients"`
}

func (m *DsPartner) TableName() string {
	return "ds_partner"
}

type IDsPartnerRepository interface {
	ListAll() []*DsPartner
	Get(id int) *DsPartner
	Save(partner *DsPartner) *DsPartner
}

type DsPartnerRepository struct {
	BaseRepository
}

func NewDsPartnerRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *DsPartnerRepository {

	rep := &DsPartnerRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *DsPartnerRepository) ListAll() []*DsPartner {

	ormDb := m.GetConnection()

	var results []*DsPartner

	ormDb.Find(&results)

	return results
}

func (m *DsPartnerRepository) Get(id int) *DsPartner {

	ormDb := m.GetConnection()

	var partner *DsPartner = &DsPartner{}

	ormDb.Where(`id=?`, id).First(&partner)

	return partner
}

func (m *DsPartnerRepository) Save(partner *DsPartner) *DsPartner {

	ormDb := m.GetConnection()
	currentDsPartner := m.Get(partner.Id)
	if currentDsPartner == nil {
		ormDb.Create(partner)
	} else {
		ormDb.Save(partner)
	}

	return partner
}
