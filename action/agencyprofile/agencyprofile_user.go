package agencyprofile

import (
	"fmt"
	"roomres/model/agencyprofile"
	"roomres/repository"
	"roomres/utils"
)

func (m *AgencyProfileAction) GetUserView(userViewRequest *agencyprofile.UserViewRequest) *agencyprofile.UserViewResponse {

	user := m.UserRepository.Get(userViewRequest.UserId)

	avatarUrl := ""

	if user.UserSettings != nil && user.UserSettings.Avatar != nil {
		avatarUrl = user.UserSettings.Avatar.ImgUrl
	}

	userViewResponse := &agencyprofile.UserViewResponse{
		AgencyId:  user.AgencyId,
		UserId:    user.Id,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Email:     user.Email,
		Phone:     user.Phone,
		Avatar:    avatarUrl,
	}

	return userViewResponse
}

func (m *AgencyProfileAction) UpdateUser(userUpdateRequest *agencyprofile.UserUpdateRequest) *agencyprofile.UserUpdateResponse {

	user := m.UserRepository.Get(userUpdateRequest.UserId)

	user.FirstName = userUpdateRequest.FirstName
	user.LastName = userUpdateRequest.LastName
	// user.Email = userUpdateRequest.Email
	user.Phone = userUpdateRequest.Phone

	if userUpdateRequest.Password != "" {

		newPasswordHash, err := utils.BcryptPasswordHashDefault(userUpdateRequest.Password)

		if err == nil {
			user.Password = newPasswordHash
		} else {
			fmt.Println("UpdateUser -> utils.BcryptPasswordHashDefault", err)
		}
	}

	if user.UserSettings != nil {

		if user.UserSettings.Avatar == nil {
			user.UserSettings.Avatar = &repository.UserAvatar{}
		}

		user.UserSettings.Avatar.ImgUrl = userUpdateRequest.Avatar
	}

	m.UserRepository.Save(user)

	return &agencyprofile.UserUpdateResponse{}
}
