package action

import (
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"sort"
	"time"
)

const profileIdForUTC int = 1

type SupplierStatementBookingAction struct {
	Context                            *rrcontext.Context
	SupplierStatementBookingRepository repository.ISupplierStatementBookingRepository
}

func NewSupplierStatementBookingAction(context *rrcontext.Context) *SupplierStatementBookingAction {

	return &SupplierStatementBookingAction{
		Context: context,

		SupplierStatementBookingRepository: context.RepositoryFactory.CreateSupplierStatementBookingRepository(),
	}
}

func (m *SupplierStatementBookingAction) GetSupplierStatementBookings(searchRequest *model.SupplierStatementBookingSearch) ([]*model.SupplierStatementBooking, int, error) {

	supplierStatementBookings := []*model.SupplierStatementBooking{}

	supplierstatementId := searchRequest.SupplierStatementId
	query := searchRequest.Query
	limit := searchRequest.Limit
	offset := searchRequest.Offset

	res, total, err := m.SupplierStatementBookingRepository.List(supplierstatementId, query, limit, offset)
	for _, item := range res {
		supplierStatementBooking := &model.SupplierStatementBooking{}

		supplierStatementBooking.Id = item.Id
		supplierStatementBooking.SupplierStatementId = item.SupplierStatementId
		supplierStatementBooking.AmountPaid = item.AmountPaid
		supplierStatementBooking.BookingDate = utils.GetLocalCompanyTime(item.BookingDate)
		supplierStatementBooking.BookingId = item.BookingId
		supplierStatementBooking.RegisteredByUserId = item.RegisteredByUserId
		supplierStatementBooking.SupplierRef = item.SupplierRef
		supplierStatementBooking.CreatedAt = item.CreatedAt
		supplierStatementBooking.UpdatedAt = item.UpdatedAt
		supplierStatementBooking.Firstname = item.Firstname
		supplierStatementBooking.Lastname = item.Lastname

		supplierStatementBookings = append(supplierStatementBookings, supplierStatementBooking)
	}

	return supplierStatementBookings, total, err
}

func (m *SupplierStatementBookingAction) GetSupplierStatementBooking(searchRequest *model.SupplierStatementBooking) *model.SupplierStatementBooking {

	res := m.SupplierStatementBookingRepository.Get(searchRequest.Id)

	supplierStatementBooking := &model.SupplierStatementBooking{}

	supplierStatementBooking.Id = res.Id
	supplierStatementBooking.SupplierStatementId = res.SupplierStatementId
	supplierStatementBooking.AmountPaid = res.AmountPaid
	supplierStatementBooking.BookingDate = utils.GetLocalCompanyTime(res.BookingDate)
	supplierStatementBooking.BookingId = res.BookingId
	supplierStatementBooking.RegisteredByUserId = res.RegisteredByUserId
	supplierStatementBooking.SupplierRef = res.SupplierRef
	supplierStatementBooking.CreatedAt = res.CreatedAt
	supplierStatementBooking.UpdatedAt = res.UpdatedAt
	supplierStatementBooking.Firstname = res.Firstname
	supplierStatementBooking.Lastname = res.Lastname

	return supplierStatementBooking
}

func (m *SupplierStatementBookingAction) CreateSupplierStatementBooking(supplierStatementBooking *model.SupplierStatementBooking) *model.SupplierStatementBooking {

	request := &repository.SupplierStatementBookingForWrite{
		SupplierStatementId: supplierStatementBooking.SupplierStatementId,
		AmountPaid:          supplierStatementBooking.AmountPaid,
		BookingDate:         utils.GetLocalProfileTime(profileIdForUTC, supplierStatementBooking.BookingDate),
		BookingId:           supplierStatementBooking.BookingId,
		RegisteredByUserId:  supplierStatementBooking.RegisteredByUserId,
		SupplierRef:         supplierStatementBooking.SupplierRef,
		CreatedAt:           time.Now().UTC(),
		UpdatedAt:           time.Now().UTC(),
	}
	res := m.SupplierStatementBookingRepository.Save(request)

	supplierStatementBooking.Id = res.Id
	supplierStatementBooking.SupplierStatementId = res.SupplierStatementId
	supplierStatementBooking.AmountPaid = res.AmountPaid
	supplierStatementBooking.BookingDate = res.BookingDate
	supplierStatementBooking.BookingId = res.BookingId
	supplierStatementBooking.RegisteredByUserId = res.RegisteredByUserId
	supplierStatementBooking.SupplierRef = res.SupplierRef
	supplierStatementBooking.CreatedAt = res.CreatedAt
	supplierStatementBooking.UpdatedAt = res.UpdatedAt
	supplierStatementBooking.Firstname = res.Firstname
	supplierStatementBooking.Lastname = res.Lastname

	return supplierStatementBooking
}

func (m *SupplierStatementBookingAction) UpdateSupplierStatementBooking(supplierStatementBooking *model.SupplierStatementBooking) *model.SupplierStatementBooking {

	request := &repository.SupplierStatementBookingForWrite{
		Id:                  supplierStatementBooking.Id,
		SupplierStatementId: supplierStatementBooking.SupplierStatementId,
		AmountPaid:          supplierStatementBooking.AmountPaid,
		BookingDate:         supplierStatementBooking.BookingDate,
		BookingId:           supplierStatementBooking.BookingId,
		RegisteredByUserId:  supplierStatementBooking.RegisteredByUserId,
		SupplierRef:         supplierStatementBooking.SupplierRef,
		CreatedAt:           time.Now().UTC(),
		UpdatedAt:           time.Now().UTC(),
	}
	res := m.SupplierStatementBookingRepository.Save(request)

	supplierStatementBooking.Id = res.Id
	supplierStatementBooking.SupplierStatementId = res.SupplierStatementId
	supplierStatementBooking.AmountPaid = res.AmountPaid
	supplierStatementBooking.BookingDate = res.BookingDate
	supplierStatementBooking.BookingId = res.BookingId
	supplierStatementBooking.RegisteredByUserId = res.RegisteredByUserId
	supplierStatementBooking.SupplierRef = res.SupplierRef
	supplierStatementBooking.CreatedAt = res.CreatedAt
	supplierStatementBooking.UpdatedAt = res.UpdatedAt
	supplierStatementBooking.Firstname = res.Firstname
	supplierStatementBooking.Lastname = res.Lastname

	return supplierStatementBooking
}

func (m *SupplierStatementBookingAction) DeleteSupplierStatementBooking(searchRequest *model.SupplierStatementBooking) error {

	err := m.SupplierStatementBookingRepository.Delete(searchRequest.Id)

	return err
}

func (m *SupplierStatementBookingAction) ListSupplierBookingStatementsByBookingId(bookingId int) []*model.SupplierStatementBookingFlat {

	statements := []*model.SupplierStatementBookingFlat{}

	items := m.SupplierStatementBookingRepository.ListFlatByBookingId(bookingId)

	sort.Slice(items, func(i, j int) bool {

		itemI := items[i]
		itemJ := items[j]

		return itemI.CreatedAt.Before(itemJ.CreatedAt)
	})

	for _, item := range items {

		supplierStatementBooking := &model.SupplierStatementBookingFlat{

			Id:                  item.Id,
			SupplierStatementId: item.SupplierStatementId,
			AmountPaid:          item.AmountPaid,
			BookingDate:         utils.GetLocalCompanyTime(item.BookingDate),
			BookingId:           item.BookingId,
			RegisteredByUserId:  item.RegisteredByUserId,
			SupplierRef:         item.SupplierRef,
			CreatedAt:           item.CreatedAt,
			UpdatedAt:           item.UpdatedAt,
			Firstname:           item.Firstname,
			Lastname:            item.Lastname,

			SupplierStatementRef: item.SupplierStatementRef,
			ProviderName:         item.ProviderName,
		}

		statements = append(statements, supplierStatementBooking)
	}

	return statements
}
