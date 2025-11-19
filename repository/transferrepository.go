package repository

import "time"

type Transfer struct {
	Id                 string    `gorm:"column:id" json:"id"`
	AgencyId           int       `gorm:"column:agency_id"`
	UserId             int       `gorm:"column:user_id"`
	TransferOrder      int       `gorm:"column:transfer_order" json:"transferOrder"`
	TransferId         int       `gorm:"column:transfer_id" json:"transferId"`
	TransferStatus     string    `gorm:"column:transfer_status" json:"transferStatus"`
	DateBooked         string    `gorm:"column:booking_date" json:"dateBooked"`
	DateModified       string    `gorm:"column:modify_date" json:"dateModified"`
	DateCancelled      string    `gorm:"column:cancel_date" json:"dateCancelled"`
	ProductId          int       `gorm:"column:product_id" json:"productId"`
	BookingTypeId      int       `gorm:"column:booking_type_id" json:"bookingTypeId"`
	ProductType        string    `gorm:"column:product_type" json:"productType"`
	Transferimage      string    `gorm:"column:transfer_image" json:"transferImage"`
	ProductCategory    string    `gorm:"column:product_category" json:"productCategory"`
	ProductTypeId      int       `gorm:"column:product_type_id" json:"productTypeId"`
	TransportProvider  string    `gorm:"column:transport_provider" json:"transportProvider"`
	TransferTime       int       `gorm:"column:transfer_time" json:"transferTime"`
	Saleprice          float32   `gorm:"column:sale_price" json:"salePrice"`
	NoAdults           int       `gorm:"column:no_adults" json:"noAdults"`
	NoChildren         int       `gorm:"column:no_children" json:"noChildren"`
	NoInfants          int       `gorm:"column:no_infants" json:"noInfants"`
	NoPax              int       `gorm:"column:no_pax" json:"noPax"`
	FromCodeType       string    `gorm:"column:from_code_type" json:"fromCodeType"`
	FromCode           string    `gorm:"column:from_code" json:"fromCode"`
	FromId             int       `gorm:"column:from_id" json:"fromId"`
	FromName           string    `gorm:"column:from_name" json:"fromName"`
	FromDate           time.Time `gorm:"column:from_date" json:"fromDate"`
	FromDetails        string    `gorm:"column:from_details" json:"fromDetails"`
	ToCodeType         string    `gorm:"column:to_code_type" json:"toCodeType"`
	ToCode             string    `gorm:"column:to_code" json:"toCode"`
	ToId               int       `gorm:"column:to_id" json:"toId"`
	ToName             string    `gorm:"column:to_name" json:"toName"`
	ToDate             time.Time `gorm:"column:to_date" json:"toDate"`
	ToDetails          string    `gorm:"column:to_details" json:"toDetails"`
	ProductDescription string    `gorm:"column:product_description" json:"productDescription"`
	Note               string    `gorm:"column:note" json:"note"`
	CreatedAt          time.Time `gorm:"column:created_at"`
	UpdatedAt          time.Time `gorm:"column:updated_at"`
}

func (m *Transfer) TableName() string {
	return "transfers"
}

type ITransferRepository interface {
	Search(query string) []*Transfer
}

type TransferRepository struct {
	BaseRepository
}

func NewTransferRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *TransferRepository {

	rep := &TransferRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *TransferRepository) Search(query string) []*Transfer {

	ormDb := m.GetConnection()

	var transfers []*Transfer

	ormDb.Raw(`select * from transfers where name like ?`,
		"%"+query+"%").Find(&transfers)

	return transfers
}
