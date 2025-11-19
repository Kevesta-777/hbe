package controller

import (
	"fmt"
	"net/http"
	rrcontroller "roomres/controller"
	rrmodel "roomres/model"
	php "roomres/model/php"
	"strconv"

	roomres_action "roomres/action"
	"roomres/model/loyalty"
	roomres_repository "roomres/repository"

	"roomres/api/action"
	. "roomres/api/model"

	// roomres_repository "roomres/repository"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type AdminUserController struct {
	Context            echo.Context
	UserAction         *action.UserAction
	AgentAction        *action.AgencyAction
	RoomResAgentAction *roomres_action.AgentAction
	ExcelReportAction  *roomres_action.ExcelReportAction
	Controller         *rrcontroller.AgentController
}

func NewUserController(context echo.Context, rrContext *rrcontext.Context) *AdminUserController {
	return &AdminUserController{
		Context:            context,
		UserAction:         action.NewUserAction(context),
		AgentAction:        action.NewAgencyAction(context, rrContext),
		ExcelReportAction:  roomres_action.NewExcelReportAction(rrContext),
		RoomResAgentAction: roomres_action.NewAgentAction(rrContext),
		Controller:         rrcontroller.NewAgentController(rrContext),
	}
}

func (m *AdminUserController) GetUsers() error {
	searchItem := &UserSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 10

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	users, totalCount, err := m.UserAction.GetUsers(searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Users do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &UserPage{
		Total:    totalCount,
		Offset:   searchItem.Offset,
		PageSize: searchItem.Limit,
		UserList: users,
	})
}

func (m *AdminUserController) GetUsersByFilter() error {
	users := []*User{}
	searchItem := &UserSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 10

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	users, totalCount, err := m.UserAction.GetUsersByFilter(searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Users do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &UserPage{
		Total:    totalCount,
		Offset:   searchItem.Offset,
		PageSize: searchItem.Limit,
		UserList: users,
	})
}

func (m *AdminUserController) GetUser() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "User Id must be int")
	}

	user, err := m.UserAction.GetUser(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "User does not exist.")
	}

	return m.Context.JSON(http.StatusOK, user)
}

func (m *AdminUserController) CreateUser() error {
	user := &User{}
	if err := m.Context.Bind(user); err != nil {
		return err
	}

	if err := m.UserAction.CreateUser(user); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "User can not Create.")
	}

	return m.Context.JSON(http.StatusOK, user)
}

func (m *AdminUserController) UpdateUser() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "User Id must be int")
	}

	user := &User{Id: id}
	if err := m.Context.Bind(user); err != nil {
		return err
	}

	if err := m.UserAction.UpdateUser(user); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "User can not update.")
	}

	return m.Context.JSON(http.StatusOK, user)
}

func (m *AdminUserController) UpdateUserRole() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "User Id must be int")
	}

	user := &User{Id: id}
	if err := m.Context.Bind(user); err != nil {
		return err
	}

	if err := m.UserAction.UpdateUserRole(user); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "User can not update.")
	}

	return m.Context.JSON(http.StatusOK, user)
}

func (m *AdminUserController) UpdateDup() error {
	request := &rrmodel.UpdateDupRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}
	if err := m.AgentAction.UpdateDup(request.UserId, request.AgencyId); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Dup Update failed")
	} else {
		return m.Context.JSON(http.StatusOK, "Success")
	}

}

func (m *AdminUserController) UpdateEmail() error {
	request := &rrmodel.UpdateEmailRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}
	if res := m.RoomResAgentAction.UpdateEmail(request); res != "success" {
		return m.Context.JSON(http.StatusOK, res)
	} else {
		return m.Context.JSON(http.StatusOK, "Success")
	}

}

func (m *AdminUserController) UpdatePassword() error {
	request := &rrmodel.UpdatePasswordRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}
	if res := m.RoomResAgentAction.UpdatePassword(request); res != "success" {
		return m.Context.JSON(http.StatusOK, res)
	} else {
		return m.Context.JSON(http.StatusOK, "Success")
	}

}

func (m *AdminUserController) SendEmailUpdateActionMfa() error {
	if res := m.RoomResAgentAction.SendEmailUpdateActionMfa(); res == false {
		return echo.NewHTTPError(http.StatusInternalServerError, "Error")
	} else {
		return m.Context.JSON(http.StatusOK, "Success")
	}

}

func (m *AdminUserController) DeleteUser() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "User Id must be int")
	}

	if err := m.UserAction.DeleteUser(id); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "User can not delete.")
	}

	return m.Context.JSON(http.StatusOK, nil)
}

func (m *AdminUserController) DownloadUserReport() error {
	name := m.Context.Param("name")

	searchItem := &roomres_repository.UserReportRequest{}
	if err := m.Context.Bind(searchItem); err != nil {
		fmt.Println("Error", err)
		return err
	}

	err, content := m.ExcelReportAction.CreateUserReport(name, searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Report can not create.")
	}

	return m.Context.JSONBlob(http.StatusOK, content)
}

func (m *AdminUserController) DownloadLoyaltyReport() error {
	name := m.Context.Param("name")

	searchItem := &loyalty.LoyaltyReportRequest{}
	if err := m.Context.Bind(searchItem); err != nil {
		fmt.Println("Error", err)
		return err
	}

	err, content := m.ExcelReportAction.CreateLoyaltyReport(name, searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Report can not create.")
	}

	return m.Context.JSONBlob(http.StatusOK, content)
}

func (m *AdminUserController) GetMatrix() error {

	req := &rrmodel.UserMatrixRequest{}
	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.GetMatrix(req)

	return m.Context.JSON(http.StatusOK, response)
}

func (m *AdminUserController) GetAgencyUsers() error {

	req := &rrmodel.UserSearchRequest{}
	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.GetAgencyUsers(req)

	return m.Context.JSON(http.StatusOK, response)
}

func (m *AdminUserController) GetAgencyUsersWithAdmin() error {

	response := m.Controller.GetAgencyUsersWithAdmin()

	return m.Context.JSON(http.StatusOK, response)
}

func (m *AdminUserController) SendPasswordResetEmail() error {
	request := &php.AgentPasswordResetEmailRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SendPasswordResetEmail(request)

	return m.Context.JSON(http.StatusOK, response)
}
