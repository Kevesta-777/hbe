package repository

import "time"

type AttractionIndex struct {
	Id                   int                   `gorm:"column:id"`
	DestinationCode      string                `gorm:"column:destination_code"`
	AttractionCode       string                `gorm:"column:attraction_code"`
	AttractionName       string                `gorm:"column:attraction_name"`
	UpdatedAt            time.Time             `gorm:"column:updated_at"`
	DetailsJson          string                `gorm:"column:details"`
	ActivityIndexDetails *ActivityIndexDetails `gorm:"-" json:"details"`
}

type ActivityIndexDetails struct {
	ActivitySimple *ActivitySimple `gorm:"column:activitySimple" json:"activitySimple"`
}

type ActivitySimple struct {
	Code            string                 `json:"code"`
	Name            string                 `json:"name"`
	ActivityCode    string                 `json:"activityCode"`
	TopModalityCode string                 `json:"topModalityCode"`
	Type            string                 `json:"type"`
	CountryCode     string                 `json:"countryCode"`
	CountryName     string                 `json:"countryName"`
	DestinationCode string                 `json:"destinationCode"`
	DestinationName string                 `json:"destinationName"`
	Currency        string                 `json:"currency"`
	CurrencyName    string                 `json:"currencyName"`
	ModalityCount   int                    `json:"modalityCount"`
	Content         *ActivityContentSimple `json:"content"`
	PaxAmounts      []*ActivityPaxAmount   `json:"amountsFrom"`
}

type ActivityImage struct {
	Urls []*ActivityImageUrl `json:"urls"`
}

type ActivityImageUrl struct {
	Dpi      int    `json:"dpi"`
	Height   int    `json:"height"`
	Width    int    `json:"width"`
	Resource string `json:"resource"`
	SizeType string `json:"sizeType"`
}

type ActivityScheduling struct {
	DurationValue  float32           `json:"durationValue"`
	DurationMetric string            `json:"durationMetric"`
	Opened         []*ActivityOpened `json:"opened"`
}

type ActivityOpened struct {
	OpeningTime string    `json:"openingTime"`
	CloseTime   string    `json:"closeTime"`
	WeekDays    []*string `json:"weekDays"`
}

type ActivityContentSimple struct {
	Name                  string              `json:"name"`
	Images                []*ActivityImage    `json:"images"`
	Scheduling            *ActivityScheduling `json:"scheduling"`
	ActivityFactsheetType string              `json:"activityFactsheetType"`
	ActivityCode          string              `json:"activityCode"`
	ModalityCode          string              `json:"modalityCode"`
	ModalityName          string              `json:"modalityName"`
	ContentId             string              `json:"contentId"`
	Description           string              `json:"description"`
	Summary               string              `json:"summary"`
}

type ActivityPaxAmount struct {
	PaxType              string  `json:"paxType"`
	AgeFrom              int     `json:"ageFrom"`
	AgeTo                int     `json:"ageTo"`
	Amount               float32 `json:"amount"`
	BoxOfficeAmount      float32 `json:"boxOfficeAmount"`
	MandatoryApplyAmount bool    `json:"mandatoryApplyAmount"`
}

func (m *AttractionIndex) TableName() string {
	return "attr_index"
}

type IAttractionIndexRepository interface {
	Search(destinationCode string, query string) []*AttractionIndex
	SearchByAdmin(query string) []*AttractionIndex
	SearchByDestinationCode(destinationCode string) []*AttractionIndex
	Save(attractionIndex *AttractionIndex) *AttractionIndex
	Get(attractionId int) *AttractionIndex
	UpdateIndexes()
}

type AttractionIndexRepository struct {
	BaseRepository
}

func NewAttractionIndexRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *AttractionIndexRepository {

	rep := &AttractionIndexRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *AttractionIndexRepository) Get(attractionId int) *AttractionIndex {

	ormDb := m.GetConnection()

	var attractionIndex *AttractionIndex = &AttractionIndex{}

	notFound := ormDb.Where(attractionId).First(attractionIndex).RecordNotFound()

	if notFound {
		return nil
	} else {
		return attractionIndex
	}
}

func (m *AttractionIndexRepository) Search(destinationCode string, query string) []*AttractionIndex {

	ormDb := m.GetConnection()

	var attractionIndexes []*AttractionIndex

	ormDb.Raw(`select a.id, a.destination_code, a.attraction_code, a.attraction_name, ts_rank_cd(search_tsv, q, 32)+1.0 as rank
				FROM 
					to_tsquery(
						'english', 
						regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
					) AS q, 
					attr_index a
				WHERE search_tsv @@ q and a.destination_code = ?
				order by rank desc limit 10`,
		query, destinationCode).Find(&attractionIndexes)

	return attractionIndexes
}

func (m *AttractionIndexRepository) SearchByAdmin(query string) []*AttractionIndex {

	ormDb := m.GetConnection()

	var attractionIndexes []*AttractionIndex

	ormDb.Raw(`select a.id, a.destination_code, a.attraction_code, a.attraction_name, ts_rank_cd(search_tsv, q, 32)+1.0 as rank
				FROM 
					to_tsquery(
						'english', 
						regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
					) AS q, 
					attr_index a
				WHERE search_tsv @@ q
				order by rank desc limit 10`,
		query).Find(&attractionIndexes)

	return attractionIndexes
}

func (m *AttractionIndexRepository) SearchByDestinationCode(destinationCode string) []*AttractionIndex {

	ormDb := m.GetConnection()

	var attractionIndexes []*AttractionIndex

	ormDb.Raw(`select a.id, a.destination_code, a.attraction_code, a.attraction_name
				FROM  attr_index a
				WHERE a.destination_code = ?`,
		destinationCode).Find(&attractionIndexes)

	return attractionIndexes
}

func (m *AttractionIndexRepository) Save(attrIndex *AttractionIndex) *AttractionIndex {

	ormDb := m.GetConnection()
	var temp AttractionIndex
	ormDb.Where(&AttractionIndex{
		DestinationCode: attrIndex.DestinationCode,
		AttractionCode:  attrIndex.AttractionCode,
	}).Assign(attrIndex).FirstOrCreate(&temp)
	return &temp
}

func (m *AttractionIndexRepository) UpdateIndexes() {
	ormDb := m.GetConnection()
	ormDb.Exec(`update attr_index set search_tsv = to_tsvector(destination_code || ' ' || attraction_code || ' ' || attraction_name)`)
}
