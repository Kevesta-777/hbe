package controller

import (
	agencyprofileaction "roomres/action/agencyprofile"
	"roomres/action/auth"
	"roomres/model/agencyprofile"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
)

type AgencyProfileController struct {
	Context *rrcontext.Context

	AgencyProfileAction     *agencyprofileaction.AgencyProfileAction
	AuthAction              *auth.AuthAction
	PaymentMethodRepository repository.IPaymentMethodRepository
}

func NewAgencyProfileController(context *rrcontext.Context) *AgencyProfileController {
	return &AgencyProfileController{
		Context:             context,
		AgencyProfileAction: agencyprofileaction.NewAgencyProfileAction(context),
		AuthAction:          auth.NewAuthAction(context),

		PaymentMethodRepository: context.RepositoryFactory.CreatePaymentMethodRepository(),
	}
}

func (m *AgencyProfileController) GetUserSettings(request *agencyprofile.UserSettingsRequest) *JsonResponse {

	var user = m.AuthAction.GetUser(request.UserId)

	if user == nil || user.AgencyId != m.Context.Agency.Id || m.Context.Agency.Id != request.AgencyId {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.GetUserSettings(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) GetResidencyCountries(request *agencyprofile.ResidencyCountryRequest) *JsonResponse {

	var user = m.AuthAction.GetUser(request.UserId)

	if user == nil || user.AgencyId != m.Context.Agency.Id || m.Context.Agency.Id != request.AgencyId {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.GetResidencyCountries(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) GetUserView(request *agencyprofile.UserViewRequest) *JsonResponse {

	var user = m.AuthAction.GetUser(request.UserId)

	if user == nil || user.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.GetUserView(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) UpdateUser(request *agencyprofile.UserUpdateRequest) *JsonResponse {

	var user = m.AuthAction.GetUser(request.UserId)

	if user == nil || user.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	if request.Password != "" && request.Password != request.PasswordConfirmation {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Password and Password Confirmation do not match"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.UpdateUser(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) GetAgencyInfoView(request *agencyprofile.AgencyViewRequest) *JsonResponse {

	var user = m.AuthAction.GetUser(request.UserId)
	var agencyBasic = m.AuthAction.GetAgencyBasic(request.AgencyId)

	if user == nil || agencyBasic == nil || !m.Context.User.IsAdmin() || user.AgencyId != m.Context.Agency.Id || user.AgencyId != agencyBasic.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.GetAgencyInfoView(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) UpdateAgencyInfo(request *agencyprofile.AgencyUpdateRequest) *JsonResponse {

	var user = m.AuthAction.GetUser(request.UserId)
	var agencyBasic = m.AuthAction.GetAgencyBasic(request.AgencyId)

	if user == nil || agencyBasic == nil || !m.Context.User.IsAdmin() || user.AgencyId != m.Context.Agency.Id || user.AgencyId != agencyBasic.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.UpdateAgencyInfo(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) GetAgencyAgentsForPayment(request *agencyprofile.AgencyAgentsForPaymentRequest) *JsonResponse {

	var user = m.AuthAction.GetUser(request.UserId)
	var agencyBasic = m.AuthAction.GetAgencyBasic(request.AgencyId)

	if user == nil || agencyBasic == nil ||
		m.Context.User.Id != request.UserId ||
		m.Context.Agency.Id != request.AgencyId ||
		!m.Context.User.IsAdmin() {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.GetAgencyAgentsForPayment(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) GetAgencyPaymentMethods(request *agencyprofile.PaymentMethodRequest) *JsonResponse {

	var user = m.AuthAction.GetUser(request.UserId)
	var agencyBasic = m.AuthAction.GetAgencyBasic(request.AgencyId)

	if user == nil || agencyBasic == nil ||
		/*!m.Context.User.IsAdmin() ||*/
		m.Context.User.Id != request.UserId ||
		m.Context.Agency.Id != request.AgencyId {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.GetAgencyPaymentMethods(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) CreateAgencyPaymentMethod(request *agencyprofile.PaymentMethodCreateRequest) *JsonResponse {

	var user = m.AuthAction.GetUser(request.UserId)
	var agencyBasic = m.AuthAction.GetAgencyBasic(request.AgencyId)

	if user == nil || agencyBasic == nil ||
		!m.Context.User.IsAdmin() ||
		m.Context.User.Id != request.UserId ||
		m.Context.Agency.Id != request.AgencyId {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.CreateAgencyPaymentMethod(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) RenameAgencyPaymentMethod(request *agencyprofile.PaymentMethodRenameRequest) *JsonResponse {

	var user = m.AuthAction.GetUser(request.UserId)
	var agencyBasic = m.AuthAction.GetAgencyBasic(request.AgencyId)
	var paymentMethod = m.PaymentMethodRepository.Get(request.PaymentMethodId)

	if user == nil || agencyBasic == nil || paymentMethod == nil ||
		!m.Context.User.IsAdmin() ||
		m.Context.User.Id != request.UserId ||
		m.Context.Agency.Id != request.AgencyId ||
		paymentMethod.AgencyId != request.AgencyId {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.RenameAgencyPaymentMethod(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) DisableAgencyPaymentMethod(request *agencyprofile.PaymentMethodDisableRequest) *JsonResponse {

	var user = m.AuthAction.GetUser(request.UserId)
	var agencyBasic = m.AuthAction.GetAgencyBasic(request.AgencyId)
	var paymentMethod = m.PaymentMethodRepository.Get(request.PaymentMethodId)

	if user == nil || agencyBasic == nil || paymentMethod == nil ||
		!m.Context.User.IsAdmin() ||
		m.Context.User.Id != request.UserId ||
		m.Context.Agency.Id != request.AgencyId ||
		paymentMethod.AgencyId != request.AgencyId {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.DisableAgencyPaymentMethod(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) ChangePaymentMethodUserPermission(request *agencyprofile.PaymentMethodUserPermissionRequest) *JsonResponse {

	var user = m.AuthAction.GetUser(request.UserId)
	var agencyBasic = m.AuthAction.GetAgencyBasic(request.AgencyId)
	var paymentMethod = m.PaymentMethodRepository.Get(request.PaymentMethodId)

	var permissionUser = m.AuthAction.GetUser(request.PermissionUserId)

	if user == nil || agencyBasic == nil || paymentMethod == nil || permissionUser == nil ||
		!m.Context.User.IsAdmin() ||
		m.Context.User.Id != request.UserId ||
		m.Context.Agency.Id != request.AgencyId ||
		paymentMethod.AgencyId != request.AgencyId ||
		permissionUser.AgencyId != request.AgencyId {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.ChangePaymentMethodUserPermission(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) RegisterUser(request *agencyprofile.UserRegisterRequest) *JsonResponse {

	var user = m.AuthAction.GetUser(request.UserId)
	var agencyBasic = m.AuthAction.GetAgencyBasic(request.AgencyId)

	if user == nil || agencyBasic == nil ||
		!m.Context.User.IsAdmin() ||
		m.Context.User.Id != request.UserId ||
		m.Context.Agency.Id != request.AgencyId {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	response := m.AgencyProfileAction.RegisterUser(request)

	if response.ErrorMessage != "" {
		return &JsonResponse{
			Body:  nil,
			Error: &JsonResponseError{Message: response.ErrorMessage},
		}
	}

	return &JsonResponse{
		Body:  response,
		Error: nil,
	}
}

func (m *AgencyProfileController) ImportUsers(request *agencyprofile.UserImportRequest) *JsonResponse {

	var agencyBasic = m.AuthAction.GetAgencyBasic(request.AgencyId)

	if agencyBasic == nil ||
		!m.Context.User.IsAdmin() ||
		m.Context.Agency.Id != request.AgencyId {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	response := m.AgencyProfileAction.ImportUsers(request)

	return &JsonResponse{
		Body:  response,
		Error: nil,
	}
}

func (m *AgencyProfileController) GetAgencyInviteInfo(request *agencyprofile.AgencyInviteInfoRequest) *JsonResponse {

	var agencyBasic = m.AuthAction.GetAgencyBasic(request.AgencyId)

	if agencyBasic == nil ||
		!m.Context.User.IsAdmin() ||
		m.Context.Agency.Id != request.AgencyId {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.GetAgencyInviteInfo(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) GenerateAgencyInviteLink(request *agencyprofile.AgencyInviteLinkRequest) *JsonResponse {

	var agencyBasic = m.AuthAction.GetAgencyBasic(request.AgencyId)

	if agencyBasic == nil ||
		!m.Context.User.IsAdmin() ||
		m.Context.Agency.Id != request.AgencyId {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.GenerateAgencyInviteLink(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) CheckInviteLink(request *agencyprofile.CheckInviteLinkRequest) *JsonResponse {

	// it is accessed by everyone

	if len(request.Token) == 0 {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.CheckInviteLink(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) CheckAgentInviteLink(request *agencyprofile.CheckInviteLinkRequest) *JsonResponse {

	// it is accessed by everyone

	if len(request.Token) == 0 {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.CheckAgentInviteLink(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) BasicData(request *agencyprofile.AgencyRegisterAURequest) *JsonResponse {

	response := m.AgencyProfileAction.BasicData(request)

	return &JsonResponse{
		Body:  response,
		Error: nil,
	}
}

// MARKET SPECIFIC LOGIC
func (m *AgencyProfileController) AgencyRegisterAu(request *agencyprofile.AgencyRegisterAURequest) *JsonResponse {

	if len(request.Password) == 0 || request.Password != request.PasswordConfirmation {
		return &JsonResponse{
			Body: &utils.ResponseApi{Error: &utils.ResponseApiError{Message: utils.PasswordErrorMessage}},
		}
	}

	if !utils.ValidatePassword(request.Password) {
		return &JsonResponse{
			Body: &utils.ResponseApi{Error: &utils.ResponseApiError{Message: utils.PasswordErrorMessage}},
		}
	}

	if _, err := m.AuthAction.GeneratePasswordHash(request.Password); err != nil {
		return &JsonResponse{
			Body: &utils.ResponseApi{Error: &utils.ResponseApiError{Message: "Invalid Password, please try different password."}},
		}
	}

	response := m.AgencyProfileAction.AgencyRegisterAu(request)

	return &JsonResponse{
		Body:  response,
		Error: nil,
	}
}

func (m *AgencyProfileController) AgencyRegisterUs(request *agencyprofile.AgencyRegisterUSRequest) *JsonResponse {

	if len(request.Password) == 0 || request.Password != request.PasswordConfirmation {
		return &JsonResponse{
			Body: &utils.ResponseApi{Error: &utils.ResponseApiError{Message: utils.PasswordErrorMessage}},
		}
	}

	if !utils.ValidatePassword(request.Password) {
		return &JsonResponse{
			Body: &utils.ResponseApi{Error: &utils.ResponseApiError{Message: utils.PasswordErrorMessage}},
		}
	}

	if _, err := m.AuthAction.GeneratePasswordHash(request.Password); err != nil {
		return &JsonResponse{
			Body: &utils.ResponseApi{Error: &utils.ResponseApiError{Message: "Invalid Password, please try different password."}},
		}
	}

	response := m.AgencyProfileAction.AgencyRegisterUs(request)

	return &JsonResponse{
		Body:  response,
		Error: nil,
	}
}

func (m *AgencyProfileController) AgencyRegisterNz(request *agencyprofile.AgencyRegisterNZRequest) *JsonResponse {

	if len(request.Password) == 0 || request.Password != request.PasswordConfirmation {
		return &JsonResponse{
			Body: &utils.ResponseApi{Error: &utils.ResponseApiError{Message: utils.PasswordErrorMessage}},
		}
	}

	if !utils.ValidatePassword(request.Password) {
		return &JsonResponse{
			Body: &utils.ResponseApi{Error: &utils.ResponseApiError{Message: utils.PasswordErrorMessage}},
		}
	}

	if _, err := m.AuthAction.GeneratePasswordHash(request.Password); err != nil {
		return &JsonResponse{
			Body: &utils.ResponseApi{Error: &utils.ResponseApiError{Message: "Invalid Password, please try different password."}},
		}
	}

	response := m.AgencyProfileAction.AgencyRegisterNz(request)

	return &JsonResponse{
		Body:  response,
		Error: nil,
	}
}
func (m *AgencyProfileController) AgencyRegisterIn(request *agencyprofile.AgencyRegisterINRequest) *JsonResponse {

	if len(request.Password) == 0 || request.Password != request.PasswordConfirmation {
		return &JsonResponse{
			Body: &utils.ResponseApi{Error: &utils.ResponseApiError{Message: utils.PasswordErrorMessage}},
		}
	}

	if !utils.ValidatePassword(request.Password) {
		return &JsonResponse{
			Body: &utils.ResponseApi{Error: &utils.ResponseApiError{Message: utils.PasswordErrorMessage}},
		}
	}

	if _, err := m.AuthAction.GeneratePasswordHash(request.Password); err != nil {
		return &JsonResponse{
			Body: &utils.ResponseApi{Error: &utils.ResponseApiError{Message: "Invalid Password, please try different password."}},
		}
	}

	response := m.AgencyProfileAction.AgencyRegisterIn(request)

	return &JsonResponse{
		Body:  response,
		Error: nil,
	}
}
func (m *AgencyProfileController) GetAgencyBankAccount(request *agencyprofile.AgencyBankGetRequest) *JsonResponse {

	var agencyBasic = m.AuthAction.GetAgencyBasic(request.AgencyId)

	if agencyBasic == nil ||
		!m.Context.User.IsAdmin() ||
		m.Context.Agency.Id != request.AgencyId {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.GetAgencyBankAccount(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) UpdateAgencyBankAccount(request *agencyprofile.AgencyBankUpdateRequest) *JsonResponse {

	var agencyBasic = m.AuthAction.GetAgencyBasic(request.AgencyId)

	if agencyBasic == nil ||
		!m.Context.User.IsAdmin() ||
		m.Context.Agency.Id != request.AgencyId {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.UpdateAgencyBankAccount(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) GetAgencyW9(request *agencyprofile.AgencyW9GetRequest) *JsonResponse {

	var agencyBasic = m.AuthAction.GetAgencyBasic(request.AgencyId)

	if agencyBasic == nil ||
		!m.Context.User.IsAdmin() ||
		m.Context.Agency.Id != request.AgencyId {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.GetAgencyW9(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) UpdateAgencyW9(request *agencyprofile.AgencyW9UpdateRequest) *JsonResponse {

	var agencyBasic = m.AuthAction.GetAgencyBasic(request.AgencyId)

	if agencyBasic == nil ||
		!m.Context.User.IsAdmin() ||
		m.Context.Agency.Id != request.AgencyId {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	if !(request.Accept == "1" && request.AcceptTax == "1") {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.UpdateAgencyW9(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) SearchUsersRequest(request *agencyprofile.UserSearchRequest) *JsonResponse {

	var agencyBasic = m.AuthAction.GetAgencyBasic(request.AgencyId)

	if agencyBasic == nil ||
		!m.Context.User.IsAdmin() ||
		m.Context.Agency.Id != request.AgencyId {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.SearchUsersRequest(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) SearchUsersDownloadRequest(request *agencyprofile.UserSearchRequest) *JsonResponse {

	var agencyBasic = m.AuthAction.GetAgencyBasic(request.AgencyId)

	if agencyBasic == nil ||
		!m.Context.User.IsAdmin() ||
		m.Context.Agency.Id != request.AgencyId {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.SearchUsersDownloadRequest(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) DeactivateUser(request *agencyprofile.UserActionRequest) *JsonResponse {

	var agencyBasic = m.AuthAction.GetAgencyBasic(request.AgencyId)

	if agencyBasic == nil ||
		!m.Context.User.IsAdmin() ||
		m.Context.Agency.Id != request.AgencyId {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.DeactivateUser(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) ActivateUser(request *agencyprofile.UserActionRequest) *JsonResponse {

	var agencyBasic = m.AuthAction.GetAgencyBasic(request.AgencyId)

	if agencyBasic == nil ||
		!m.Context.User.IsAdmin() ||
		m.Context.Agency.Id != request.AgencyId {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.ActivateUser(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) GetUserSavedSearches(request *agencyprofile.UserSavedSearchesRequest) *JsonResponse {

	var agencyBasic = m.AuthAction.GetAgencyBasic(request.AgencyId)
	var user = m.AuthAction.GetUser(request.UserId)

	if agencyBasic == nil || user == nil || user.AgencyId != agencyBasic.Id ||
		m.Context.Agency.Id != request.AgencyId {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.GetUserSavedSearches(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) RemoveUserSavedSearch(request *agencyprofile.UserSavedSearchRemoveRequest) *JsonResponse {

	var agencyBasic = m.AuthAction.GetAgencyBasic(request.AgencyId)
	var user = m.AuthAction.GetUser(request.UserId)

	if agencyBasic == nil || user == nil || user.AgencyId != agencyBasic.Id ||
		m.Context.Agency.Id != request.AgencyId {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.RemoveUserSavedSearch(request),
		Error: nil,
	}
}

func (m *AgencyProfileController) CreateUserSavedSearch(request *agencyprofile.UserSavedSearchCreateRequest) *JsonResponse {

	var agencyBasic = m.AuthAction.GetAgencyBasic(request.AgencyId)
	var user = m.AuthAction.GetUser(request.UserId)

	if agencyBasic == nil || user == nil || user.AgencyId != agencyBasic.Id ||
		m.Context.Agency.Id != request.AgencyId {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgencyProfileAction.CreateUserSavedSearch(request),
		Error: nil,
	}
}
