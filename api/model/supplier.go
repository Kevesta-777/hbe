package model

type Supplier struct {
	Id   int    `json:"id"`
	Name string `json:"name" gorm:"column:name"`
}

type SupplierPage struct {
	Total        int         `json:"total"`
	SupplierList []*Supplier `json:"supplierList"`
}

func (Supplier) TableName() string {
	return "providers"
}
