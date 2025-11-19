package agencyprofile

import (
	"fmt"
	"roomres/model/agencyprofile"
	"roomres/repository"
	"roomres/utils"
	"sort"
	"strings"
)

func (m *AgencyProfileAction) GetAgencyAgentsForPayment(request *agencyprofile.AgencyAgentsForPaymentRequest) *agencyprofile.AgencyAgentsForPaymentResponse {

	users := m.UserRepository.ListByAgencyId(request.AgencyId)

	agents := []*agencyprofile.Agent{}

	for _, user := range users {

		agents = append(agents, &agencyprofile.Agent{
			Id:        user.Id,
			FirstName: user.FirstName,
			LastName:  user.LastName,
		})
	}

	sort.Slice(agents, func(i, j int) bool {
		return agents[i].Id > agents[j].Id
	})

	return &agencyprofile.AgencyAgentsForPaymentResponse{
		AgencyId: request.AgencyId,
		UserId:   request.UserId,
		Agents:   agents,
	}
}

func (m *AgencyProfileAction) GetAgencyPaymentMethods(request *agencyprofile.PaymentMethodRequest) *agencyprofile.PaymentMethodResponse {

	var agencySettings = m.AgencyRepository.GetSettings(request.AgencyId)
	var user = m.UserRepository.Get(request.UserId)

	var paymentMethods []*repository.PaymentMethod

	if agencySettings.AgentAccessOwnCC {

		paymentMethods = m.PaymentMethodRepository.DecodeItems(m.PaymentMethodRepository.ListByAgencyIdUserId(request.AgencyId, request.UserId))
	} else {

		paymentMethodsAll := m.PaymentMethodRepository.DecodeItems(m.PaymentMethodRepository.ListByAgencyId(request.AgencyId))

		if user.IsAdmin() {
			paymentMethods = paymentMethodsAll
		} else {

			for _, method := range paymentMethodsAll {

				if method.PaymentMethodData != nil {

					for _, userid := range method.PaymentMethodData.Permissions {

						if request.UserId == userid {
							paymentMethods = append(paymentMethods, method)
							break
						}
					}
				}
			}
		}
	}

	sort.Slice(paymentMethods, func(i, j int) bool {
		return paymentMethods[i].Default > paymentMethods[j].Default
	})

	response := &agencyprofile.PaymentMethodResponse{PaymentMethods: []*agencyprofile.PaymentMethod{}}

	for _, paymentMethod := range paymentMethods {

		response.PaymentMethods = append(response.PaymentMethods, m.MapPaymentMethod(paymentMethod))
	}

	return response
}

func (m *AgencyProfileAction) MapPaymentMethod(paymentMethod *repository.PaymentMethod) *agencyprofile.PaymentMethod {

	return &agencyprofile.PaymentMethod{
		Id:         paymentMethod.Id,
		AgencyId:   paymentMethod.AgencyId,
		CardDigits: paymentMethod.CardDigits,
		CardType:   paymentMethod.CardType,
		CreatedAt:  paymentMethod.CreatedAt.Format(utils.LayoutDDMMYYYY_HH_MM_SS_Backslash),
		Default:    paymentMethod.Default == 1,
		Description: func() string {

			if paymentMethod.Description == "" {

				return fmt.Sprintf("%s %s", strings.ToUpper(paymentMethod.CardType), paymentMethod.CardDigits)
			}

			return paymentMethod.Description
		}(),
		ExpMonth: paymentMethod.ExpMonth,
		ExpYear:  paymentMethod.ExpYear,
		Provider: paymentMethod.Provider,
		Users: func() []int {

			if paymentMethod.PaymentMethodData == nil {
				return []int{}
			}
			return paymentMethod.PaymentMethodData.Permissions
		}(),
	}
}

func (m *AgencyProfileAction) CreateAgencyPaymentMethod(request *agencyprofile.PaymentMethodCreateRequest) *agencyprofile.PaymentMethodCreateResponse {

	paymentMethod, err := m.PaymentAction.CreatePaymentMethodWithStripe(request.AgencyId, request.StripeToken)

	if err != nil {

		m.Context.Log.LogEvent(utils.EventTypeError,
			fmt.Sprintf("CreateAgencyPaymentMethod -> Stripe Payment Method Creation"),
			fmt.Sprintf("%s", err),
		)

		return nil
	}

	paymentMethod.Description = request.Description

	paymentMethod = m.PaymentAction.RegisterPaymentMethodAdmins(m.Context.User, paymentMethod)

	return &agencyprofile.PaymentMethodCreateResponse{PaymentMethod: m.MapPaymentMethod(paymentMethod)}
}

func (m *AgencyProfileAction) RenameAgencyPaymentMethod(request *agencyprofile.PaymentMethodRenameRequest) *agencyprofile.PaymentMethodRenameResponse {

	var paymentMethod = m.PaymentMethodRepository.Get(request.PaymentMethodId)

	paymentMethod.Description = request.Description
	m.PaymentMethodRepository.Save(paymentMethod)

	return &agencyprofile.PaymentMethodRenameResponse{}
}

func (m *AgencyProfileAction) DisableAgencyPaymentMethod(request *agencyprofile.PaymentMethodDisableRequest) *agencyprofile.PaymentMethodDisableResponse {

	m.PaymentMethodRepository.DisablePaymentMethod(request.PaymentMethodId, request.AgencyId)

	return &agencyprofile.PaymentMethodDisableResponse{}
}

func (m *AgencyProfileAction) ChangePaymentMethodUserPermission(request *agencyprofile.PaymentMethodUserPermissionRequest) *agencyprofile.PaymentMethodUserPermissionResponse {

	var paymentMethod = m.PaymentMethodRepository.Get(request.PaymentMethodId)

	if paymentMethod.PaymentMethodData == nil {
		paymentMethod.PaymentMethodData = &repository.PaymentMethodData{}
	}

	updatedPermissions := []int{}

	if request.PermissionRequest == agencyprofile.PaymentMethodUserPermissionRequest_ADD {
		updatedPermissions = append(updatedPermissions, request.PermissionUserId)
	}

	for _, userId := range paymentMethod.PaymentMethodData.Permissions {

		if userId != request.PermissionUserId {

			updatedPermissions = append(updatedPermissions, userId)
		}
	}

	paymentMethod.PaymentMethodData.Permissions = updatedPermissions
	m.PaymentMethodRepository.Save(paymentMethod)

	return &agencyprofile.PaymentMethodUserPermissionResponse{}
}
