package action

import (
	"database/sql"
	"fmt"
	"roomres/model"
	"roomres/model/agencyprofile"
	"roomres/repository"
	"roomres/utils"
	"strings"
	"time"
)

const (
	DefaultPassword string = "$2y$10$rr.WIuvGjAKB9ZsjdzJBtuiK4tg2DrGWQhIbNhh6ugDLZBiibD9OO"
)

func (m *AuthAction) RegisterSingleUser(userRegistration *agencyprofile.UserRegistration) *repository.User {

	inviteToken := m.UserRepository.GenerateInviteToken()

	newUser := m.UserRepository.Save(&repository.User{
		AgencyId:    userRegistration.AgencyId,
		FirstName:   userRegistration.FirstName,
		LastName:    userRegistration.LastName,
		Email:       userRegistration.Email,
		UserName:    userRegistration.Email,
		Status:      repository.USER_STATUS_INVITED,
		Phone:       userRegistration.Phone,
		InviteToken: inviteToken,
		Password:    userRegistration.HashedPassword, //"$2y$10$rr.WIuvGjAKB9ZsjdzJBtuiK4tg2DrGWQhIbNhh6ugDLZBiibD9OO", //Test67543 //"$2y$10$4xwN3cYVutN36OlvDx4ssO2Uys3i9HIL0uwGgJ0.sJQ8Qk3RQX71." //TestTest
		InviteSource: sql.NullString{
			String: fmt.Sprintf("https://room-res.com/agent/invite/%s", inviteToken),
			Valid:  true,
		},
		UserSettings:         &repository.UserSettings{},
		UserDetails:          &repository.UserDetails{},
		PermissionObject:     &repository.PermissionObject{Permissions: []int{}},
		Role:                 repository.ROLE_AGENT,
		CreatedAt:            time.Now().UTC(),
		UpdatedAt:            time.Now().UTC(),
		LoyaltyTierLevelId:   repository.LoyaltyTierLevelEnumSilver,
		LoyaltyTierLevelDate: time.Now().UTC(),
	})

	userRegistration.Registered = true

	/*
		//send activation email
		m.EmailAction.SendAgentInvite(newUser.Id)
		userRegistration.ActivationEmailSent = true

		newUser.InviteSent = utils.NullTime{
			Time:  time.Now().UTC(),
			Valid: true,
		}

		m.UserRepository.UpdateInviteSentAt(newUser)

	*/

	return newUser
}

func (m *AuthAction) ActivateUserAccount(request *agencyprofile.UserActiveAccountRequest, authKey string) *agencyprofile.UserActiveAccountResponse {

	var agency = m.AgencyRepository.Get(request.AgencyId)

	if agency == nil || !agency.IsActive() {
		return &agencyprofile.UserActiveAccountResponse{Error: "Invalid agency"}
	}

	var user *repository.User

	if request.IsAgentInvite == 1 {

		// get agent for activation

		// get user by an activation token
		users := m.UserRepository.ListByInviteToken(request.InviteToken)

		if len(users) > 0 {
			user = users[0]
		} else {

			return &agencyprofile.UserActiveAccountResponse{Error: "Unable to activate agent"}
		}

	} else {

		agencyInviteCodes := m.AgencyInviteCodeRepository.ListByCode(request.InviteToken)

		if len(agencyInviteCodes) == 0 {
			return &agencyprofile.UserActiveAccountResponse{Error: "Invalid invite token."}
		}

		var agencyByInviteCode = m.AgencyRepository.Get(agencyInviteCodes[0].AgencyId)

		if agencyByInviteCode == nil || !agencyByInviteCode.IsActive() {
			return &agencyprofile.UserActiveAccountResponse{Error: "Invalid invite token."}
		}

		if agencyInviteCodes[0].DeletedAt.Valid {
			return &agencyprofile.UserActiveAccountResponse{Error: "Your invitation to register has expired. Please contact your agency to get the latest campaign link."}
		}

		userEmail := strings.TrimSpace(strings.ToLower(request.Email))

		if len(m.UserRepository.ListByUserName(userEmail)) > 0 ||
			len(m.UserRepository.ListByEmail(userEmail)) > 0 {

			return &agencyprofile.UserActiveAccountResponse{Error: "Unable to activate agent"}
		}

		// register agent

		userRegistration := &agencyprofile.UserRegistration{
			AgencyId:  agencyByInviteCode.Id,
			FirstName: request.FirstName,
			LastName:  request.LastName,
			Email:     userEmail,
			Phone:     request.Phone,

			HashedPassword: DefaultPassword,
		}

		user = m.RegisterSingleUser(userRegistration)

	}

	if user != nil {
		//m.ActivateSingleUser(user)

		if request.Password != "" {

			newPasswordHash, err := utils.BcryptPasswordHashDefault(request.Password)

			if err == nil {
				user.Password = newPasswordHash
			} else {
				fmt.Println("ActivateUserAccount -> utils.BcryptPasswordHashDefault", err)
			}
		}

		user.ActivatedAt = utils.NullTime{
			Time:  time.Now().UTC(),
			Valid: true,
		}
		user.Status = repository.USER_STATUS_ACTIVE
		m.UserRepository.UpdateActivatedAt(user)
	}

	authResponse := m.Login(&model.AuthRequest{
		Email:    user.UserName,
		Password: request.Password,
	}, authKey)

	return &agencyprofile.UserActiveAccountResponse{AuthResponse: *authResponse}
}
