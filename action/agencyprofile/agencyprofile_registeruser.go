package agencyprofile

import (
	"bufio"
	"errors"
	"fmt"
	"net/mail"
	"roomres/action"
	"roomres/model/agencyprofile"
	"roomres/repository"
	"roomres/utils"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

func (m *AgencyProfileAction) RegisterUser(request *agencyprofile.UserRegisterRequest) *agencyprofile.UserRegisterResponse {

	request.Email = strings.ToLower(request.Email)

	if len(m.UserRepository.ListByUserName(request.Email)) > 0 ||
		len(m.UserRepository.ListByEmail(request.Email)) > 0 {

		return &agencyprofile.UserRegisterResponse{ErrorMessage: "The email address is already registered to another account."}
	}

	userRegistration := &agencyprofile.UserRegistration{
		AgencyId:  request.AgencyId,
		FirstName: request.FirstName,
		LastName:  request.LastName,
		Email:     request.Email,
		Phone:     request.Phone,

		HashedPassword: action.DefaultPassword,
	}

	var user = m.AuthAction.RegisterSingleUser(userRegistration)
	m.ActivateSingleUser(user)

	return &agencyprofile.UserRegisterResponse{}
}

func (m *AgencyProfileAction) ActivateSingleUser(user *repository.User) {
	//send activation email
	m.EmailAction.SendAgentInvite(user.Id)
	//userRegistration.ActivationEmailSent = true

	user.InviteSent = utils.NullTime{
		Time:  time.Now().UTC(),
		Valid: true,
	}

	m.UserRepository.UpdateInviteSentAt(user)
}

func (m *AgencyProfileAction) ImportUsers(request *agencyprofile.UserImportRequest) *agencyprofile.UserImportResponse {

	errors := []string{}
	successes := []string{}

	err, missingHeaders, userRegistrations := m.ReadUsersFromFile(request)

	if err != nil {

		if err.Error() == "wrongheaders" {
			errors = append(errors, "The following headers are missing from your uploaded file: "+strings.Join(missingHeaders, ", "))
		} else {
			errors = append(errors, "Unable to read the file.")
		}
	} else {

		for _, userRegistration := range userRegistrations {

			_, err := mail.ParseAddress(userRegistration.Email)

			if err != nil {
				errors = append(errors,
					fmt.Sprintf("Row %d could not be imported: %s",
						userRegistration.ImportRowId,
						userRegistration.Email))

				continue
			}

			if userRegistration.Registered {

				if userRegistration.DifferentAgency == "" {

					errors = append(errors,
						fmt.Sprintf(
							"Row %d could not be imported: The email address is already registered to another account.",
							userRegistration.ImportRowId))

				} else {

					errors = append(errors,
						fmt.Sprintf(
							"Row %d could not be imported: The email address is already registered.",
							userRegistration.ImportRowId))

				}
			} else {

				var user = m.AuthAction.RegisterSingleUser(userRegistration)
				m.ActivateSingleUser(user)

				if userRegistration.Registered {
					successes = append(successes,
						fmt.Sprintf("Row %d imported successfully (%s)",
							userRegistration.ImportRowId,
							userRegistration.Email))
				} else {
					errors = append(errors,
						fmt.Sprintf("Row %d could not be imported: %s",
							userRegistration.ImportRowId,
							userRegistration.Email))
				}
			}
		}
	}

	if len(errors) > 0 {
		errors = append(errors, fmt.Sprintf("TOTAL: %d %s", len(errors), utils.Plural("error", len(errors))))
	}

	if len(successes) > 0 {
		successes = append(successes, fmt.Sprintf("TOTAL: %d imported", len(successes)))
	}

	return &agencyprofile.UserImportResponse{Errors: errors, Successes: successes}
}

func (m *AgencyProfileAction) ReadUsersFromFile(request *agencyprofile.UserImportRequest) (error, []string, []*agencyprofile.UserRegistration) {

	agents := []*agencyprofile.UserRegistration{}

	file, err := request.File.Open()
	if err != nil {
		m.Context.Log.LogEvent(utils.EventTypeError, "ReadUsersFromFile -> fileHeader.Open", fmt.Sprintf("The file is not found || wrong root %s", err))
		return err, nil, agents
	}
	defer file.Close()

	excelFile, err := excelize.OpenReader(bufio.NewReader(file))

	if err != nil {
		m.Context.Log.LogEvent(utils.EventTypeError, "ReadUsersFromFile -> excelize.OpenReader", fmt.Sprintf("The file is not found || wrong root %s", err))
		return err, nil, agents
	}

	rows, err := excelFile.GetRows(excelFile.GetSheetName(0))

	indexedHeaderNames := utils.GetIndexedHeaderNames(rows)
	missingHeaders := utils.CheckHeaderNames([]string{
		"First Name",
		"Last Name",
		"Email",
		"Phone",
	}, indexedHeaderNames)

	if len(missingHeaders) > 0 {

		return errors.New("wrongheaders"), missingHeaders, agents
	}

	for i, row := range rows {
		if i == 0 {
			continue
		}

		agent := &agencyprofile.UserRegistration{
			AgencyId:  request.AgencyId,
			FirstName: row[utils.GetIndexByHeaderName("First Name", rows)],
			LastName:  row[utils.GetIndexByHeaderName("Last Name", rows)],
			Email:     strings.ToLower(row[utils.GetIndexByHeaderName("Email", rows)]),
			Phone:     strings.TrimSpace(row[utils.GetIndexByHeaderName("Phone", rows)]),

			HashedPassword: action.DefaultPassword,

			ImportRowId: i + 1,
		}

		if len(m.UserRepository.ListByEmail(agent.Email)) > 0 {
			agent.Registered = true
		} else {
			agent.Registered = false
		}

		agent.AgentStatus, agent.Id, agent.DifferentAgency, agent.Status = m.UserRepository.IsRegisteredtoAgency(request.AgencyId, agent.Email)

		agents = append(agents, agent)

		//fmt.Printf("%v \n", agent)
	}
	return err, nil, agents
}
