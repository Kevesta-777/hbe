package action

import (
	"bufio"
	"database/sql"
	"encoding/csv"
	"fmt"
	"mime/multipart"
	rr_repository "roomres/repository"
	"roomres/utils"
	"strings"
	"time"

	"roomres/api/model"
	. "roomres/api/model"

	//rrcontext "roomres/rrcontext"

	"github.com/xuri/excelize/v2"
)

func (m *AgencyAction) GetAgentsFromFileImport(agencyId int, file *multipart.FileHeader) (error, []*AgentsForFileImport) {
	var err error
	response := []*AgentsForFileImport{}
	if strings.Contains(file.Filename, ".csv") || strings.Contains(file.Filename, ".txt") {
		err, response = m.GetAgentsFromCsv(agencyId, file)
	} else if strings.Contains(file.Filename, ".xlsx") {
		err, response = m.GetAgentsFromExcel(agencyId, file)
	} else {

	}
	return err, response
}

func (m *AgencyAction) GetAgentsFromCsv(agencyId int, file *multipart.FileHeader) (error, []*AgentsForFileImport) {

	agents := []*AgentsForFileImport{}

	csvFile, err := file.Open()
	if err != nil {
		m.RRContext.Log.LogEvent(utils.EventTypeError, "GetAgentsFromCsv -> excelize.OpenReader", fmt.Sprintf("The file is not found || wrong root %s", err))
		return err, agents
	}
	defer csvFile.Close()

	reader := csv.NewReader(csvFile)
	reader.Comma = '\t'

	tableReader := utils.NewTableReader(0, reader)

	for tableReader.Read() {
		agent := &AgentsForFileImport{Agent: &User{}}

		agent.Agent.Firstname = strings.TrimSpace(tableReader.GetValue("First Name"))

		agent.Agent.Lastname = strings.TrimSpace(tableReader.GetValue("Last Name"))

		agent.Agent.Email = strings.ToLower(strings.TrimSpace(tableReader.GetValue("Email")))
		agent.Agent.Phone = strings.TrimSpace(tableReader.GetValue("Phone"))

		if len(m.UserRoomresRepository.ListByEmail(agent.Agent.Email)) > 0 {
			agent.RegisterationStatus = true
		} else {
			agent.RegisterationStatus = false
		}

		agent.AgentStatus, agent.Agent.Id, agent.DifferentAgency, agent.Status = m.UserRoomresRepository.IsRegisteredtoAgency(agencyId, agent.Agent.Email)

		agents = append(agents, agent)

		fmt.Printf("%v \n", agent)
	}
	return err, agents
}

func (m *AgencyAction) GetAgentsFromExcel(agencyId int, fileHeader *multipart.FileHeader) (error, []*AgentsForFileImport) {

	agents := []*AgentsForFileImport{}

	file, err := fileHeader.Open()
	if err != nil {
		m.RRContext.Log.LogEvent(utils.EventTypeError, "GetAgentsFromExcel -> fileHeader.Open", fmt.Sprintf("The file is not found || wrong root %s", err))
		return err, agents
	}
	defer file.Close()

	excelFile, err := excelize.OpenReader(bufio.NewReader(file))

	if err != nil {
		m.RRContext.Log.LogEvent(utils.EventTypeError, "GetAgentsFromExcel -> excelize.OpenReader", fmt.Sprintf("The file is not found || wrong root %s", err))
		return err, agents
	}

	rows, err := excelFile.GetRows(excelFile.GetSheetName(0))
	for i, row := range rows {
		if i == 0 {
			continue
		}

		agent := &AgentsForFileImport{Agent: &User{}}
		agent.Agent.Firstname = row[getIndexByHeaderName("First Name", rows)]
		agent.Agent.Lastname = row[getIndexByHeaderName("Last Name", rows)]
		agent.Agent.Email = strings.ToLower(row[getIndexByHeaderName("Email", rows)])
		agent.Agent.Phone = strings.TrimSpace(row[getIndexByHeaderName("Phone", rows)])

		if len(m.UserRoomresRepository.ListByEmail(agent.Agent.Email)) > 0 {
			agent.RegisterationStatus = true
		} else {
			agent.RegisterationStatus = false
		}

		agent.AgentStatus, agent.Agent.Id, agent.DifferentAgency, agent.Status = m.UserRoomresRepository.IsRegisteredtoAgency(agencyId, agent.Agent.Email)

		agents = append(agents, agent)

		fmt.Printf("%v \n", agent)
	}
	return err, agents
}

func (m *AgencyAction) RegisterAgents(request *model.AgentsRegisterRequest) *AgentsRegisterResponse {
	results := &AgentsRegisterResponse{
		AgentItems: []*AgentRegisterItem{},
	}

	for _, agent := range request.Agents {
		result := &AgentRegisterItem{
			User:                agent,
			Registered:          false,
			ActivationEmailSent: false,
		}

		inviteToken := m.UserRoomresRepository.GenerateInviteToken()

		newUser := m.UserRoomresRepository.Save(&rr_repository.User{
			AgencyId:    request.AgencyId,
			FirstName:   agent.Firstname,
			LastName:    agent.Lastname,
			Email:       agent.Email,
			UserName:    agent.Email,
			Status:      rr_repository.USER_STATUS_INVITED,
			Phone:       agent.Phone,
			InviteToken: inviteToken,
			Password:    "$2y$10$rr.WIuvGjAKB9ZsjdzJBtuiK4tg2DrGWQhIbNhh6ugDLZBiibD9OO", //Test67543 //"$2y$10$4xwN3cYVutN36OlvDx4ssO2Uys3i9HIL0uwGgJ0.sJQ8Qk3RQX71." //TestTest
			InviteSource: sql.NullString{
				String: fmt.Sprintf("https://room-res.com/agent/invite/%s", inviteToken),
				Valid:  true,
			},
			UserSettings:         &rr_repository.UserSettings{},
			UserDetails:          &rr_repository.UserDetails{},
			PermissionObject:     &rr_repository.PermissionObject{Permissions: []int{}},
			Role:                 rr_repository.ROLE_AGENT,
			CreatedAt:            time.Now().UTC(),
			UpdatedAt:            time.Now().UTC(),
			LoyaltyTierLevelId:   rr_repository.LoyaltyTierLevelEnumSilver,
			LoyaltyTierLevelDate: time.Now().UTC(),
		})

		fmt.Println("newUser", newUser)
		result.Registered = true

		//send activation email
		m.EmailAction.SendAgentInvite(newUser.Id)
		result.ActivationEmailSent = true

		newUser.InviteSent = utils.NullTime{
			Time:  time.Now().UTC(),
			Valid: true,
		}

		m.UserRoomresRepository.UpdateInviteSentAt(newUser)

		results.AgentItems = append(results.AgentItems, result)
	}

	return results
}

func (m *AgencyAction) UpdateAgentToActivate(request *model.UpdateAgentToActivateRequest) *model.UpdateAgentToActivateResponse {

	result, status := m.UserRoomresRepository.UpdateAgentToActivate(request.AgencyId, request.UserId, request.FirstName, request.LastName, request.Phone)

	response := &model.UpdateAgentToActivateResponse{
		Result: result,
		Status: status,
	}
	return response
}
