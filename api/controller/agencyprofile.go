package controller

import (
	"net/http"
	rrcontroller "roomres/controller"
	"roomres/model/agencyprofile"
	"roomres/rrcontext"
	"strconv"

	"github.com/labstack/echo"
)

type AgencyProfileController struct {
	Context    echo.Context
	Controller *rrcontroller.AgencyProfileController
}

func NewAgencyProfileController(context echo.Context, rrContext *rrcontext.Context) *AgencyProfileController {
	return &AgencyProfileController{
		Context:    context,
		Controller: rrcontroller.NewAgencyProfileController(rrContext),
	}
}

func (m *AgencyProfileController) GetUserSettings() error {

	req := &agencyprofile.UserSettingsRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.GetUserSettings(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) GetResidencyCountries() error {

	req := &agencyprofile.ResidencyCountryRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.GetResidencyCountries(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) GetUserView() error {

	req := &agencyprofile.UserViewRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.GetUserView(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) UpdateUser() error {

	req := &agencyprofile.UserUpdateRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.UpdateUser(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) GetAgencyInfoView() error {

	req := &agencyprofile.AgencyViewRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.GetAgencyInfoView(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) UpdateAgencyInfo() error {

	req := &agencyprofile.AgencyUpdateRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.UpdateAgencyInfo(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) GetAgencyAgentsForPayment() error {

	req := &agencyprofile.AgencyAgentsForPaymentRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.GetAgencyAgentsForPayment(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) GetAgencyPaymentMethods() error {

	req := &agencyprofile.PaymentMethodRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.GetAgencyPaymentMethods(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) CreateAgencyPaymentMethod() error {

	req := &agencyprofile.PaymentMethodCreateRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.CreateAgencyPaymentMethod(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) RenameAgencyPaymentMethod() error {

	req := &agencyprofile.PaymentMethodRenameRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.RenameAgencyPaymentMethod(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) DisableAgencyPaymentMethod() error {

	req := &agencyprofile.PaymentMethodDisableRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.DisableAgencyPaymentMethod(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) ChangePaymentMethodUserPermission() error {

	req := &agencyprofile.PaymentMethodUserPermissionRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.ChangePaymentMethodUserPermission(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) RegisterUser() error {

	req := &agencyprofile.UserRegisterRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.RegisterUser(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response)
	}
}

func (m *AgencyProfileController) ImportUsers() error {

	agencyId, err := strconv.Atoi(m.Context.Param("agencyId"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "AgencyId Id must be int")
	}

	file, err := m.Context.FormFile("file")

	if err != nil {
		return m.Context.JSON(http.StatusInternalServerError, "File load fail!")
	}

	response := m.Controller.ImportUsers(&agencyprofile.UserImportRequest{
		AgencyId: agencyId,
		File:     file,
	})

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response)
	}

}

func (m *AgencyProfileController) GetAgencyInviteInfo() error {

	req := &agencyprofile.AgencyInviteInfoRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.GetAgencyInviteInfo(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) GenerateAgencyInviteLink() error {

	req := &agencyprofile.AgencyInviteLinkRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.GenerateAgencyInviteLink(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) CheckInviteLink() error {

	req := &agencyprofile.CheckInviteLinkRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.CheckInviteLink(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) CheckAgentInviteLink() error {

	req := &agencyprofile.CheckInviteLinkRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.CheckAgentInviteLink(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) AgencyRegisterAu() error {

	req := &agencyprofile.AgencyRegisterAURequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.AgencyRegisterAu(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) BasicData() error {

	req := &agencyprofile.AgencyRegisterAURequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.BasicData(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) AgencyRegisterUs() error {

	req := &agencyprofile.AgencyRegisterUSRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.AgencyRegisterUs(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) AgencyRegisterNz() error {

	req := &agencyprofile.AgencyRegisterNZRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.AgencyRegisterNz(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
func (m *AgencyProfileController) AgencyRegisterIn() error {

	req := &agencyprofile.AgencyRegisterINRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.AgencyRegisterIn(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
func (m *AgencyProfileController) GetAgencyBankAccount() error {

	req := &agencyprofile.AgencyBankGetRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.GetAgencyBankAccount(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) UpdateAgencyBankAccount() error {

	req := &agencyprofile.AgencyBankUpdateRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.UpdateAgencyBankAccount(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) GetAgencyW9() error {

	req := &agencyprofile.AgencyW9GetRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.GetAgencyW9(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) UpdateAgencyW9() error {

	req := &agencyprofile.AgencyW9UpdateRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.UpdateAgencyW9(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) SearchUsersRequest() error {

	req := &agencyprofile.UserSearchRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.SearchUsersRequest(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) SearchUsersDownloadRequest() error {

	req := &agencyprofile.UserSearchRequest{}
	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.SearchUsersDownloadRequest(req)

	return m.Context.String(http.StatusOK, (string(response.Body.(*agencyprofile.UserSearchDownloadResponse).Body)))
}

func (m *AgencyProfileController) DeactivateUser() error {

	req := &agencyprofile.UserActionRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.DeactivateUser(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) ActivateUser() error {

	req := &agencyprofile.UserActionRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.ActivateUser(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) GetUserSavedSearches() error {

	req := &agencyprofile.UserSavedSearchesRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.GetUserSavedSearches(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) RemoveUserSavedSearch() error {

	req := &agencyprofile.UserSavedSearchRemoveRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.RemoveUserSavedSearch(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgencyProfileController) CreateUserSavedSearch() error {

	req := &agencyprofile.UserSavedSearchCreateRequest{}

	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.CreateUserSavedSearch(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
