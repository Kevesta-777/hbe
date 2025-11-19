package controller

import (
	"fmt"
	"net/http"
	roomres_action "roomres/action"
	"roomres/action/email"
	"roomres/api/model"
	rrcontroller "roomres/controller"
	rrmodel "roomres/model"
	roomres_repository "roomres/repository"
	"roomres/rrcontext"
	"strconv"
	"strings"

	jwt "github.com/dgrijalva/jwt-go"

	"roomres/api/action"
	. "roomres/api/model"

	"github.com/labstack/echo"
)

type AdminAgencyController struct {
	Context           echo.Context
	RRContext         *rrcontext.Context
	Controller        *rrcontroller.AgencyController
	AgencyAction      *action.AgencyAction
	UserAction        *action.UserAction
	EmailAction       *email.EmailAction
	ExcelReportAction *roomres_action.ExcelReportAction
}

func NewAgencyController(context echo.Context, rrContext *rrcontext.Context) *AdminAgencyController {
	return &AdminAgencyController{
		Context:           context,
		RRContext:         rrContext,
		Controller:        rrcontroller.NewAgencyController(rrContext),
		AgencyAction:      action.NewAgencyAction(context, rrContext),
		UserAction:        action.NewUserAction(context),
		EmailAction:       email.NewEmailAction(rrContext),
		ExcelReportAction: roomres_action.NewExcelReportAction(rrContext),
	}
}

func (m *AdminAgencyController) PaymentResetOfAgency() error {
	request := &model.AgencyPaymentResetRequest{}
	var err error
	// check permissions
	token := m.Context.Get("user").(*jwt.Token)
	claims := token.Claims.(jwt.MapClaims)
	var username string

	// retrieve role: admin, user
	if claims["username"] != nil {
		username = claims["username"].(string)
	}

	curUser, err := m.UserAction.GetUserByName(username)
	if err != nil {
		return m.Context.JSON(http.StatusNotFound, "cannot find user")
	}

	if curUser.Role != "admin" && curUser.Role != "agent-admin" {
		return m.Context.JSON(http.StatusNotFound, "Role error")
	}

	if err = m.Context.Bind(request); err != nil {
		return err
	}
	m.Controller.AgencyAction.ResetStripeById(request.AgencyId)
	response := m.AgencyAction.RegisterForPaymentReset(request)

	return m.Context.JSON(http.StatusOK, response)
}

func (m *AdminAgencyController) GetAgencies() error {
	searchItem := &AgencySearch{}
	searchItem.Offset = 0
	searchItem.Limit = 10

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	agencies, totalCount, err := m.AgencyAction.GetAgencies(searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Agencies do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &AgencylistPage{
		Total:      totalCount,
		Offset:     searchItem.Offset,
		PageSize:   searchItem.Limit,
		AgencyList: agencies,
	})
}

func (m *AdminAgencyController) GetAllAgencies() error {

	agencies, totalCount, err := m.AgencyAction.GetAllAgencies()

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Agencies do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &AgencyListShortPage{
		Total:      totalCount,
		AgencyList: agencies,
	})
}

func (m *AdminAgencyController) GetAllAgencyType() error {

	agencyTypes, totalCount, err := m.AgencyAction.GetAllAgencyType()

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Agency typeid do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &AgencyTypelistPage{
		Total:          totalCount,
		AgencyTypeList: agencyTypes,
	})
}

func (m *AdminAgencyController) GetAllAgencyBuyingGroup() error {

	agencyBuyingGroups, err := m.AgencyAction.GetAllAgencyBuyingGroup()

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Agency typeid do not exist.")
	}

	return m.Context.JSON(http.StatusOK, agencyBuyingGroups)
}

func (m *AdminAgencyController) GetAllMarketingChannels() error {

	marketingGroups, err := m.AgencyAction.GetAllMarketingChannels()

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Agency typeid do not exist.")
	}

	return m.Context.JSON(http.StatusOK, marketingGroups)
}

func (m *AdminAgencyController) GetAgency() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Agency Id must be int")
	}

	agency, err := m.AgencyAction.GetAgency(id)
	if err != nil {

		return echo.NewHTTPError(http.StatusNotFound, "Agency does not exist.")
	}

	return m.Context.JSON(http.StatusOK, agency)
}

func (m *AdminAgencyController) DownloadAgencyReport() error {
	name := m.Context.Param("name")

	searchItem := &roomres_repository.AgencyReportRequest{}
	if err := m.Context.Bind(searchItem); err != nil {
		fmt.Println("Error", err)
		return err
	}

	err, content := m.ExcelReportAction.CreateAgencyReport(name, searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Report can not create.")
	}

	return m.Context.JSONBlob(http.StatusOK, content)
}

func (m *AdminAgencyController) DownloadAgencyByAgencyIdReport() error {
	name := m.Context.Param("name")

	searchItem := &roomres_repository.AgencyByAgencyIdReportRequest{}
	if err := m.Context.Bind(searchItem); err != nil {
		fmt.Println("Error", err)
		return err
	}

	err, content := m.ExcelReportAction.CreateAgencyByAgencyIdReport(name, searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Report can not create.")
	}

	return m.Context.JSONBlob(http.StatusOK, content)
}

func (m *AdminAgencyController) CreateAgency() error {
	agency := &AgencyForWrite{}
	if err := m.Context.Bind(agency); err != nil {
		return err
	}

	if err := m.AgencyAction.CreateAgency(agency); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Agency can not Create.")
	}

	return m.Context.JSON(http.StatusOK, agency)
}

func (m *AdminAgencyController) UpdateAgency() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Agency Id must be int")
	}

	agency := &Agency{Id: id}
	if err := m.Context.Bind(agency); err != nil {
		return err
	}
	var activated bool
	if err, activated = m.AgencyAction.UpdateAgency(agency); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Agency can not update.")
	}
	agency.Activated = activated
	return m.Context.JSON(http.StatusOK, agency)
}

func (m *AdminAgencyController) UpdateAgencyPayment() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Agency Id must be int")
	}

	agency := &Agency{Id: id}
	if err := m.Context.Bind(agency); err != nil {
		return err
	}
	var activated bool
	if err, activated = m.AgencyAction.UpdateAgencyPayment(agency); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Agency can not update.")
	}
	agency.Activated = activated
	return m.Context.JSON(http.StatusOK, agency)
}

func (m *AdminAgencyController) UpdateAgencyOperationSetting() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Agency Id must be int")
	}

	operationSetting := &AgencyOperationSetting{AgencyId: id}
	if err := m.Context.Bind(operationSetting); err != nil {
		return err
	}

	if err := m.AgencyAction.UpdateAgencyOperationSetting(operationSetting); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Agency operation setting can not update.")
	}

	return m.Context.JSON(http.StatusOK, operationSetting)
}

func (m *AdminAgencyController) UpdateAgencyPaymentDetail() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Agency Id must be int")
	}

	paymentDetail := &AgencyPaymentDetail{AgencyId: id}
	if err := m.Context.Bind(paymentDetail); err != nil {
		return err
	}

	// if err := m.AgencyAction.UpdateAgencyPaymentDetail(paymentDetail); err != nil {
	// 	return echo.NewHTTPError(http.StatusInternalServerError, "Agency payment detail can not update.")
	// }
	if err := m.AgencyAction.UpdateAgencyPaymentDetail(paymentDetail); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Agency payment detail can not update.")
	}

	return m.Context.JSON(http.StatusOK, paymentDetail)
}

func (m *AdminAgencyController) GetCreditLimitReport() error {

	profileId := m.Context.QueryParam("profileId")

	results := m.AgencyAction.GetCreditLimitReport(profileId)

	return m.Context.JSON(http.StatusOK, results)
}

func (m *AdminAgencyController) GenerateReports() error {

	profileId := m.Context.QueryParam("profileId")

	err, content := m.AgencyAction.GenerateReports(profileId)

	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Report can not create.")
	}

	return m.Context.JSONBlob(http.StatusOK, content)
}

func (m *AdminAgencyController) UpdateAgencyNotes() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Agency Id must be int")
	}

	agency := &Agency{Id: id}
	if err := m.Context.Bind(agency); err != nil {
		return err
	}

	if len(agency.Notes) > 5000 {
		return m.Context.JSON(http.StatusInternalServerError, "Notes can't be over 5000 characters.")
	}
	var activated bool
	if activated = m.AgencyAction.UpdateAgencyNotes(agency); !activated {
		return echo.NewHTTPError(http.StatusInternalServerError, "Agency can not update.")
	}
	agency.Activated = activated
	return m.Context.JSON(http.StatusOK, agency)
}

func (m *AdminAgencyController) UpdateAgencyLogoLibrary() error {
	request := &rrmodel.RequestAgencyLogos{}
	if err := m.Context.Bind(request); err != nil {
		return m.Context.JSON(http.StatusInternalServerError, err.Error())
	}

	if err := m.Controller.AgencyAction.UpdateAgencyLogos(request); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Agency can not update.")
	}

	return m.Context.JSON(http.StatusOK, "Success")
}

func (m *AdminAgencyController) UpdateAgencyLogo() error {
	request := &rrmodel.RequestAgencyLogo{}
	if err := m.Context.Bind(request); err != nil {
		return m.Context.JSON(http.StatusInternalServerError, err.Error())
	}

	if err := m.Controller.AgencyAction.UpdateAgencyLogo(request); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Agency logo can not update.")
	}

	return m.Context.JSON(http.StatusOK, "Success")
}

func (m *AdminAgencyController) FetchAgencyLogoLibrary() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Agency Id must be int")
	}
	err, res := m.Controller.AgencyAction.FetchAgencyLogos(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Agency can not update.")
	}

	return m.Context.JSON(http.StatusOK, res)
}

func (m *AdminAgencyController) DeleteAgency() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Agency Id must be int")
	}

	if err := m.AgencyAction.DeleteAgency(id); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Agency can not delete.")
	}

	return m.Context.JSON(http.StatusOK, nil)
}

func (m *AdminAgencyController) GetAgenciesByRequest() error {

	req := &rrmodel.AgencySearchRequest{}
	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.GetAgencies(req)

	return m.Context.JSON(http.StatusOK, response)
}

func (m *AdminAgencyController) EmailIsAvailable() error {
	request := &EmailIsAvailableRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.AgencyAction.EmailIsAvailable(request)

	return m.Context.JSON(http.StatusOK, response)
}

func (m *AdminAgencyController) DeactiveAvailableAgent() error {
	request := &DeactiveAvailableAgentRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.AgencyAction.DeactiveAvailableAgent(request)

	return m.Context.JSON(http.StatusOK, response)
}

func (m *AdminAgencyController) RegisterAgencies() error {
	request := &AgenciesRegisterRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.AgencyAction.RegisterAgencies(request)

	return m.Context.JSON(http.StatusOK, response)
}

func (m *AdminAgencyController) GetAgenciesFromFileImport() error {
	file, err := m.Context.FormFile("file")

	if err != nil {
		return m.Context.JSON(http.StatusInternalServerError, "File load fail!")
	}

	if strings.Contains(file.Filename, ".csv") {
		err, response := m.AgencyAction.GetAgenciesFromCsv(file)
		if err != nil {
			return m.Context.JSON(http.StatusInternalServerError, "Csv file format is wrong!")
		}
		return m.Context.JSON(http.StatusOK, response)
	} else if strings.Contains(file.Filename, ".xlsx") {
		err, response := m.AgencyAction.GetAgenciesFromExcel(file)
		if err != nil {
			return m.Context.JSON(http.StatusInternalServerError, "Excel file format is wrong!")
		}
		return m.Context.JSON(http.StatusOK, response)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, "File format is invalidate.")
	}
}
