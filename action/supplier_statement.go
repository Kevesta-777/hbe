package action

import (
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"time"
)

type SupplierStatementAction struct {
	Context                     *rrcontext.Context
	SupplierStatementRepository repository.ISupplierStatementRepository
}

func NewSupplierStatementAction(context *rrcontext.Context) *SupplierStatementAction {

	return &SupplierStatementAction{
		Context: context,

		SupplierStatementRepository: context.RepositoryFactory.CreateSupplierStatementRepository(),
	}
}

func (m *SupplierStatementAction) GetSupplierStatements(searchRequest *model.SupplierStatementSearch) ([]*model.SupplierStatement, int, error) {

	supplierStatements := []*model.SupplierStatement{}

	query := searchRequest.Query
	limit := searchRequest.Limit
	offset := searchRequest.Offset
	providerId := searchRequest.ProviderId

	res, total, err := m.SupplierStatementRepository.List(query, limit, offset, providerId)
	for _, item := range res {
		supplierStatement := &model.SupplierStatement{}

		supplierStatement.Id = item.Id
		supplierStatement.ProviderId = item.ProviderId
		supplierStatement.StatementRef = item.StatementRef
		supplierStatement.AmountPaid = item.AmountPaid
		supplierStatement.StatementDate = item.StatementDate
		supplierStatement.RegisteredByUserId = item.RegisteredByUserId
		supplierStatement.CreatedAt = item.CreatedAt
		supplierStatement.UpdatedAt = item.UpdatedAt
		supplierStatement.Firstname = item.Firstname
		supplierStatement.Lastname = item.Lastname
		supplierStatement.Providername = item.Providername
		supplierStatement.TotalPrice = item.TotalPrice

		supplierStatements = append(supplierStatements, supplierStatement)
	}

	return supplierStatements, total, err
}

func (m *SupplierStatementAction) GetSupplierStatement(searchRequest *model.SupplierStatement) *model.SupplierStatement {

	res := m.SupplierStatementRepository.Get(searchRequest.Id)

	supplierStatement := &model.SupplierStatement{}

	supplierStatement.Id = res.Id
	supplierStatement.ProviderId = res.ProviderId
	supplierStatement.StatementRef = res.StatementRef
	supplierStatement.AmountPaid = res.AmountPaid
	supplierStatement.StatementDate = res.StatementDate
	supplierStatement.RegisteredByUserId = res.RegisteredByUserId
	supplierStatement.CreatedAt = res.CreatedAt
	supplierStatement.UpdatedAt = res.UpdatedAt
	supplierStatement.Firstname = res.Firstname
	supplierStatement.Lastname = res.Lastname
	supplierStatement.Providername = res.Providername
	supplierStatement.TotalPrice = res.TotalPrice

	return supplierStatement
}

func (m *SupplierStatementAction) CreateSupplierStatement(supplierStatement *model.SupplierStatement) *model.SupplierStatement {

	request := &repository.SupplierStatementForWrite{
		ProviderId:         supplierStatement.ProviderId,
		StatementRef:       supplierStatement.StatementRef,
		AmountPaid:         supplierStatement.AmountPaid,
		StatementDate:      supplierStatement.StatementDate,
		RegisteredByUserId: supplierStatement.RegisteredByUserId,
		CreatedAt:          time.Now().UTC(),
		UpdatedAt:          time.Now().UTC(),
	}
	res := m.SupplierStatementRepository.Save(request)

	supplierStatement.Id = res.Id
	supplierStatement.ProviderId = res.ProviderId
	supplierStatement.StatementRef = res.StatementRef
	supplierStatement.AmountPaid = res.AmountPaid
	supplierStatement.StatementDate = res.StatementDate
	supplierStatement.RegisteredByUserId = res.RegisteredByUserId
	supplierStatement.CreatedAt = res.CreatedAt
	supplierStatement.UpdatedAt = res.UpdatedAt
	supplierStatement.Firstname = res.Firstname
	supplierStatement.Lastname = res.Lastname
	supplierStatement.Providername = res.Providername
	supplierStatement.TotalPrice = res.TotalPrice

	return supplierStatement
}

func (m *SupplierStatementAction) UpdateSupplierStatement(supplierStatement *model.SupplierStatement) *model.SupplierStatement {

	request := &repository.SupplierStatementForWrite{
		Id:                 supplierStatement.Id,
		ProviderId:         supplierStatement.ProviderId,
		StatementRef:       supplierStatement.StatementRef,
		AmountPaid:         supplierStatement.AmountPaid,
		StatementDate:      supplierStatement.StatementDate,
		RegisteredByUserId: supplierStatement.RegisteredByUserId,
		CreatedAt:          time.Now().UTC(),
		UpdatedAt:          time.Now().UTC(),
	}
	res := m.SupplierStatementRepository.Save(request)

	supplierStatement.Id = res.Id
	supplierStatement.ProviderId = res.ProviderId
	supplierStatement.StatementRef = res.StatementRef
	supplierStatement.AmountPaid = res.AmountPaid
	supplierStatement.StatementDate = res.StatementDate
	supplierStatement.RegisteredByUserId = res.RegisteredByUserId
	supplierStatement.CreatedAt = res.CreatedAt
	supplierStatement.UpdatedAt = res.UpdatedAt
	supplierStatement.Firstname = res.Firstname
	supplierStatement.Lastname = res.Lastname
	supplierStatement.Providername = res.Providername
	supplierStatement.TotalPrice = res.TotalPrice

	return supplierStatement
}
