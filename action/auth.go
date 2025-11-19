package action

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"roomres/api/controller/auth"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type AuthAction struct {
	Context *rrcontext.Context

	UserRepository             repository.IUserRepository
	AgencyRepository           repository.IAgencyRepository
	AgencyInviteCodeRepository repository.IAgencyInviteCodeRepository
	PasswordResetRepository    repository.IPasswordResetRepository
	MfaRepository              repository.IMfaRepository

	LegacyPhpAction *LegacyPhpAction
}

func NewAuthAction(context *rrcontext.Context) *AuthAction {
	return &AuthAction{
		Context: context,

		UserRepository:             context.RepositoryFactory.CreateUserRepository(),
		AgencyRepository:           context.RepositoryFactory.CreateAgencyRepository(),
		AgencyInviteCodeRepository: context.RepositoryFactory.CreateAgencyInviteCodeRepository(),
		PasswordResetRepository:    context.RepositoryFactory.CreatePasswordResetRepository(),
		MfaRepository:              context.RepositoryFactory.CreateMfaRepository(),

		LegacyPhpAction: NewLegacyPhpAction(context),
	}
}

func (m *AuthAction) Login(request *model.AuthRequest, authKey string) *model.AuthResponse {

	response := &model.AuthResponse{}

	request.Email = strings.TrimSpace(strings.ToLower(request.Email))

	users := m.UserRepository.ListByUserName(request.Email)
	if len(users) == 0 {
		response.Error = &model.AuthError{
			Status:     400,
			StatusText: "Username or password is wrong",
		}

		return response
	}

	user := m.UserRepository.Get(users[0].Id)
	agency := m.AgencyRepository.Get(user.AgencyId)

	if user.Status != repository.USER_STATUS_ACTIVE || agency.Status != repository.AGENCY_STATUS_APPROVED {

		response.Error = &model.AuthError{
			Status:     400,
			StatusText: "Agent account is not active.",
		}

		return response
	}

	//fmt.Printf("passwrds >>%s<< ,  >>%s<< \n", admin.Password, user.Password)

	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.Password))
	if err != nil {
		response.Error = &model.AuthError{
			Status:     400,
			StatusText: "Username or password is wrong",
		}

		return response
	}

	t, err := auth.GenerateToken(user.UserName, authKey, user.Id)
	if err != nil {
		response.Error = &model.AuthError{
			Status:     http.StatusExpectationFailed,
			StatusText: "Something is wrong",
		}
	}

	response.Token = t
	if user.ActivatedAt.Valid {
		response.Activated = user.ActivatedAt.Time.Format(utils.LayoutDDMMYYYY_HH_MM_SS_Backslash)
	}
	response.Id = user.Id
	if user.UserSettings != nil && user.UserSettings.Avatar != nil {
		response.Avatar = user.UserSettings.Avatar.ImgUrl
	}
	response.Created_at = user.CreatedAt.Format(utils.LayoutDDMMYYYY_HH_MM_SS_Backslash)
	response.Email = user.Email
	response.UserName = user.UserName
	response.Firstname = user.FirstName
	response.Lastname = user.LastName

	if user.InviteSent.Valid {
		response.InviteSent = user.InviteSent.Time.Format(utils.LayoutDDMMYYYY_HH_MM_SS_Backslash)
		response.InviteSource = user.InviteSource.String
		response.InviteToken = user.InviteToken
	}
	response.IsAdmin = user.IsAdmin()
	response.Phone = user.Phone
	response.Role = user.Role
	response.RoleDisplay = user.Role
	response.Status = user.Status
	response.AgentSettings = user.AgentSettings

	if user.Status == repository.USER_STATUS_ACTIVE {
		response.StatusDisplay = "Approved"
	}

	agencySettings := m.AgencyRepository.GetSettings(user.AgencyId)

	// response.Timezone  =
	bio := ""
	enableInvite := false
	logo := ""

	if agencySettings != nil {
		bio = agencySettings.Bio
		enableInvite = agencySettings.EnableInvite

		if agencySettings.AgencyLogo != nil {
			logo = agencySettings.AgencyLogo.Url
		}
	}

	response.AuthAgency = &model.AuthAgency{
		Id:                 agency.Id,
		Email:              agency.Email,
		Name:               agency.Name,
		Phone:              agency.Phone,
		Address:            "",
		Address1:           agency.Address1,
		Address2:           agency.Address2,
		AffiliateProfileId: agency.AffiliateProfileId,
		AgencySettings:     agency.AgencySettings,
		Bio:                bio,
		Country:            agency.Country,
		Postcode:           agency.PostCode,
		State:              agency.State,
		Suburb:             agency.Suburb,
		EnableInvite:       enableInvite,
		// InviteLink:         agency.AgencySettingsParams.Bio,
		Logo:      logo,
		ProfileId: agency.ProfileId,
	}

	response.PasswordExpired = m.PasswordExpired(user.LastPasswordChangeAt)
	if agency.SettingsCheckMfa() {
		m.MfaRepository.ClearMfa(user.Id)
	}
	return response
}

func (m *AuthAction) PasswordExpired(lastPasswordChange utils.NullTime) bool {

	if !lastPasswordChange.Valid {
		return false
	}

	return lastPasswordChange.Time.Before(time.Now().Add(-time.Hour * 24 * 45))
}

func (m AuthAction) AutoAnonymize(numberOfMonth int) error {
	error := m.UserRepository.AutoAnonyUser(numberOfMonth)
	return error
}

func GenerateHash(value string) string {
	// value = strings.ToLower(strings.TrimSpace(value))
	hash := sha256.New()
	hash.Write([]byte(value))
	return fmt.Sprintf("%x", hash.Sum(nil))
}
