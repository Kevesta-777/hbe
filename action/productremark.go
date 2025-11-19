package action

import (
	"roomres/rrcontext"

	"roomres/repository"
)

type ProductRemarkAction struct {
	Context *rrcontext.Context

	ProductRemarkRepository repository.IProductRemarkRepository
}

func NewProductRemarkAction(context *rrcontext.Context) *ProductRemarkAction {
	return &ProductRemarkAction{
		Context:                 context,
		ProductRemarkRepository: context.RepositoryFactory.CreateProductRemarkRepository(),
	}
}

func (m *ProductRemarkAction) GetProductRemark(id int) *repository.ProductRemark {
	return m.ProductRemarkRepository.Get(id)
}

func (m *ProductRemarkAction) Save(productRemark *repository.ProductRemark) *repository.ProductRemark {
	return m.ProductRemarkRepository.Save(productRemark)
}
