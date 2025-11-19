package action

import (
	"roomres/model/unicaapi"
	"roomres/repository"
	"roomres/rrcontext"
)

type VerificationBookingAction struct {
	Context                       *rrcontext.Context
	VerificationBookingRepository repository.IVerificationBookingRepository
}

func NewVerificationBookingAction(context *rrcontext.Context) *VerificationBookingAction {

	return &VerificationBookingAction{
		Context: context,

		VerificationBookingRepository: context.RepositoryFactory.CreateVerificationBookingRepository(),
	}
}

func (m *VerificationBookingAction) GetVerificationBookings(searchRequest *unicaapi.VerificationBookingSearch) ([]*unicaapi.VerifiedBooking, int, error) {

	var rrVerified bool

	verificationbookings := []*unicaapi.VerifiedBooking{}
	limit := searchRequest.Limit
	offset := searchRequest.Offset
	filterList := searchRequest.FilterList

	if filterList != nil {
		rrVerified = filterList.RrVerified
	}

	res, total, err := m.VerificationBookingRepository.List(limit, offset, rrVerified)
	for _, item := range res {
		verificationbooking := &unicaapi.VerifiedBooking{}

		verificationbooking.Id = item.Id
		verificationbooking.UnicaId = item.UnicaId
		verificationbooking.BookingRef = item.BookingRef
		verificationbooking.ProviderId = item.ProviderId
		verificationbooking.ProviderHotelId = item.ProviderHotelId
		verificationbooking.CheckIn = item.CheckIn
		verificationbooking.CheckOut = item.CheckOut
		verificationbooking.IsCorrectMapping = item.IsCorrectMapping
		verificationbooking.RrVerified = item.RrVerified
		verificationbooking.Comment = item.Comment
		verificationbooking.Status = item.Status
		verificationbooking.CreatedAt = item.CreatedAt
		verificationbooking.ProviderName = item.ProviderName
		verificationbooking.BookingId = item.BookingId

		verificationbooking.CheckInText = item.CheckIn.Format("2006-01-02")
		verificationbooking.CheckOutText = item.CheckOut.Format("2006-01-02")

		verificationbookings = append(verificationbookings, verificationbooking)
	}

	return verificationbookings, total, err
}

func (m *VerificationBookingAction) GetVerificationBooking(searchRequest *unicaapi.VerifiedBooking) *unicaapi.VerifiedBooking {

	res := m.VerificationBookingRepository.Get(searchRequest.Id)

	verificationbooking := &unicaapi.VerifiedBooking{}

	verificationbooking.Id = res.Id
	verificationbooking.UnicaId = res.UnicaId
	verificationbooking.BookingRef = res.BookingRef
	verificationbooking.ProviderId = res.ProviderId
	verificationbooking.ProviderHotelId = res.ProviderHotelId
	verificationbooking.CheckIn = res.CheckIn
	verificationbooking.CheckOut = res.CheckOut
	verificationbooking.IsCorrectMapping = res.IsCorrectMapping
	verificationbooking.RrVerified = res.RrVerified
	verificationbooking.Comment = res.Comment
	verificationbooking.CreatedAt = res.CreatedAt
	verificationbooking.ProviderName = res.ProviderName
	verificationbooking.BookingId = res.BookingId

	return verificationbooking
}

func (m *VerificationBookingAction) CreateVerificationBooking(verificationbooking *unicaapi.VerifiedBooking) *unicaapi.VerifiedBooking {

	request := &repository.VerifiedBooking{
		UnicaId:          verificationbooking.UnicaId,
		BookingRef:       verificationbooking.BookingRef,
		ProviderId:       verificationbooking.ProviderId,
		ProviderHotelId:  verificationbooking.ProviderHotelId,
		CheckIn:          verificationbooking.CheckIn,
		CheckOut:         verificationbooking.CheckOut,
		IsCorrectMapping: verificationbooking.IsCorrectMapping,
		RrVerified:       verificationbooking.RrVerified,
		Comment:          verificationbooking.Comment,
		CreatedAt:        verificationbooking.CreatedAt,
	}
	res := m.VerificationBookingRepository.Create(request)

	verificationbooking1 := &unicaapi.VerifiedBooking{}

	verificationbooking1.Id = res.Id
	verificationbooking1.UnicaId = res.UnicaId
	verificationbooking1.BookingRef = res.BookingRef
	verificationbooking1.ProviderId = res.ProviderId
	verificationbooking1.ProviderHotelId = res.ProviderHotelId
	verificationbooking1.CheckIn = res.CheckIn
	verificationbooking1.CheckOut = res.CheckOut
	verificationbooking1.IsCorrectMapping = res.IsCorrectMapping
	verificationbooking1.RrVerified = res.RrVerified
	verificationbooking1.Comment = res.Comment
	verificationbooking1.CreatedAt = res.CreatedAt
	verificationbooking1.ProviderName = res.ProviderName
	verificationbooking1.BookingId = res.BookingId

	return verificationbooking1
}

func (m *VerificationBookingAction) UpdateVerificationBooking(verificationbooking *unicaapi.VerifiedBooking) *unicaapi.VerifiedBooking {

	request := &repository.VerifiedBooking{
		Id:               verificationbooking.Id,
		UnicaId:          verificationbooking.UnicaId,
		BookingRef:       verificationbooking.BookingRef,
		ProviderId:       verificationbooking.ProviderId,
		ProviderHotelId:  verificationbooking.ProviderHotelId,
		CheckIn:          verificationbooking.CheckIn,
		CheckOut:         verificationbooking.CheckOut,
		IsCorrectMapping: verificationbooking.IsCorrectMapping,
		RrVerified:       verificationbooking.RrVerified,
		Comment:          verificationbooking.Comment,
		CreatedAt:        verificationbooking.CreatedAt,
	}

	res := m.VerificationBookingRepository.Update(request)

	verificationbooking1 := &unicaapi.VerifiedBooking{}

	verificationbooking1.Id = res.Id
	verificationbooking1.UnicaId = res.UnicaId
	verificationbooking1.BookingRef = res.BookingRef
	verificationbooking1.ProviderId = res.ProviderId
	verificationbooking1.ProviderHotelId = res.ProviderHotelId
	verificationbooking1.CheckIn = res.CheckIn
	verificationbooking1.CheckOut = res.CheckOut
	verificationbooking1.IsCorrectMapping = res.IsCorrectMapping
	verificationbooking1.RrVerified = res.RrVerified
	verificationbooking1.Comment = res.Comment
	verificationbooking1.CreatedAt = res.CreatedAt
	verificationbooking1.ProviderName = res.ProviderName
	verificationbooking1.BookingId = res.BookingId

	return verificationbooking1
}
