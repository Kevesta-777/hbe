package controller

import (
	"net/http"
	"roomres/model"
)

func (m *AdminUserController) ListUserSaleTier() error {

	response := m.Controller.ListUserSaleTier()

	return m.Context.JSON(http.StatusOK, response)
}

func (m *AdminUserController) UpdateUserSaleTier() error {

	req := &model.UserSaleTierRequest{}
	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.UpdateUserSaleTier(req)

	return m.Context.JSON(http.StatusOK, response)
}
