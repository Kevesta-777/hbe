package repository

type ProductRemark struct {
	Id int `gorm:"primary_key;column:id"`

	ProviderId int `gorm:"column:provider_id"`

	HotelCode     string `gorm:"column:hotel_code"`
	RateCode      string `gorm:"column:rate_code"`
	ProductRemark string `gorm:"column:product_remark"`
}

func (m *ProductRemark) TableName() string {
	return "product_remark"
}

type IProductRemarkRepository interface {
	Get(id int) *ProductRemark
	Save(productRemark *ProductRemark) *ProductRemark
	GetProductRemark(providerId int, hotelCode string, rateCode string) string
	GetProductRemarkForRoom(providerId int, hotelCode string, rateCode string) string
}

type ProductRemarkRepository struct {
	BaseRepository
}

func NewProductRemarkRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *ProductRemarkRepository {

	rep := &ProductRemarkRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *ProductRemarkRepository) Get(id int) *ProductRemark {

	ormDb := m.GetConnection()

	var productRemark ProductRemark

	if ormDb.First(&productRemark, id).RecordNotFound() {
		return nil
	} else {

		return &productRemark
	}
}

func (m *ProductRemarkRepository) Save(productRemark *ProductRemark) *ProductRemark {

	ormDb := m.GetConnection()
	var temp ProductRemark
	ormDb.Where(&ProductRemark{
		ProviderId: productRemark.ProviderId,
		HotelCode:  productRemark.HotelCode,
		RateCode:   productRemark.RateCode,
	}).Assign(productRemark).FirstOrCreate(&temp)

	return productRemark
}

func (m *ProductRemarkRepository) GetProductRemark(providerId int, hotelCode string, rateCode string) string {

	//fmt.Printf("GetProductRemark = %d, %s, %s\n", providerId, hotelCode, rateCode)
	ormDb := m.GetConnection()
	var temp ProductRemark
	notFound := ormDb.Where(`provider_id=? and hotel_code = ? and rate_code = ?`, providerId, hotelCode, rateCode).First(&temp).RecordNotFound()

	//fmt.Printf("result = %v\n", temp, notFound)

	if !notFound && temp.ProductRemark != "" {
		//fmt.Printf("Found remark = %s\n", temp.ProductRemark)
		return temp.ProductRemark
	}

	if notFound || temp.ProductRemark == "" {
		var temp2 ProductRemark
		notFound = ormDb.Where(`provider_id=? and hotel_code = ? and rate_code = ?`, providerId, hotelCode, "").First(&temp2).RecordNotFound()
		//fmt.Printf("result = %v\n", temp2, notFound)

		if !notFound && temp2.ProductRemark != "" {
			//fmt.Printf("Found remark = %s\n", temp2.ProductRemark)
			return temp2.ProductRemark
		}
	}

	return ""
}

func (m *ProductRemarkRepository) GetProductRemarkForRoom(providerId int, hotelCode string, rateCode string) string {

	//fmt.Printf("GetProductRemark = %d, %s, %s\n", providerId, hotelCode, rateCode)
	ormDb := m.GetConnection()
	var temp ProductRemark
	notFound := ormDb.Where(`provider_id=? and hotel_code = ? and rate_code = ?`, providerId, hotelCode, rateCode).First(&temp).RecordNotFound()

	///fmt.Printf("result = %v\n", temp, notFound)

	if !notFound && temp.ProductRemark != "" {
		//fmt.Printf("Found remark = %s\n", temp.ProductRemark)
		return temp.ProductRemark
	}

	return ""
}
