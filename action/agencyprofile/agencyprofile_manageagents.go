package agencyprofile

import (
	"roomres/model/agencyprofile"
	"roomres/repository"
	"roomres/utils"

	"github.com/xuri/excelize/v2"
)

func (m *AgencyProfileAction) SearchUsersRequest(request *agencyprofile.UserSearchRequest) *agencyprofile.UserSearchResponse {

	response := &agencyprofile.UserSearchResponse{Users: []*agencyprofile.User{}}

	statues := []int{request.Status}

	if request.Status == -1 {
		statues = []int{0, 2, 1, 10, 5}
	}

	users := m.UserRepository.SearchByUserName(request.AgencyId, statues, request.Query)

	for _, user := range users {

		response.Users = append(response.Users, m.GenerateUser(user))
	}

	return response
}

func (m *AgencyProfileAction) GenerateUser(user *repository.User) *agencyprofile.User {

	statuesMap := map[int]string{
		0:  "Pending",
		2:  "Invited",
		1:  "Approved",
		10: "Declined",
		5:  "Deleted",
	}

	return &agencyprofile.User{
		Id:                  user.Id,
		FirstName:           user.FirstName,
		LastName:            user.LastName,
		Status:              user.Status,
		StatusDisplay:       statuesMap[user.Status],
		BookingTotalRevenue: user.TotalRevenue,
		NumBookings:         user.TotalNumberOfBookings,
		Phone:               user.Phone,
		ActivatedAt: func() string {

			if user.ActivatedAt.Valid {

				return user.ActivatedAt.Time.Format(utils.LayoutDDMMYYYY_HH_MM_Backslash)
			}

			return ""
		}(),
	}
}

func (m *AgencyProfileAction) SearchUsersDownloadRequest(request *agencyprofile.UserSearchRequest) *agencyprofile.UserSearchDownloadResponse {

	const sheetName = "Sheet1"

	const (
		columnName_ID                 = "ID"
		columnName_FirstName          = "First Name"
		columnName_LastName           = "Last Name"
		columnName_Status             = "Status"
		columnName_Email              = "Email"
		columnName_Phone              = "Phone"
		columnName_DateActivated      = "Date Activated"
		columnName_NumBookings        = "Num Bookings"
		columnName_TotalBookingsSpend = "Total Bookings Spend"
	)

	headersMap := map[string]string{
		columnName_ID:                 "A",
		columnName_FirstName:          "B",
		columnName_LastName:           "C",
		columnName_Status:             "D",
		columnName_Email:              "E",
		columnName_Phone:              "F",
		columnName_DateActivated:      "G",
		columnName_NumBookings:        "H",
		columnName_TotalBookingsSpend: "I",
	}

	searchUsersResponse := m.SearchUsersRequest(request)

	usersFile := excelize.NewFile()
	//usersFile.NewSheet(sheetName)

	for header, columnIndex := range headersMap {
		usersFile.SetCellValue(sheetName, utils.GetExcelIndex(columnIndex, 1), header)
	}

	for i, user := range searchUsersResponse.Users {

		rowIndex := i + 2

		usersFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_ID], rowIndex), user.Id)
		usersFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_FirstName], rowIndex), user.FirstName)
		usersFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_LastName], rowIndex), user.LastName)
		usersFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_Status], rowIndex), user.StatusDisplay)
		usersFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_Phone], rowIndex), user.Phone)
		usersFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_DateActivated], rowIndex), user.ActivatedAt)
		usersFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_NumBookings], rowIndex), user.NumBookings)
		usersFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_TotalBookingsSpend], rowIndex), user.BookingTotalRevenue)
	}

	buf, err := usersFile.WriteToBuffer()

	if err != nil {
		m.Context.Log.LogEvent(utils.EventTypeError, "SearchUsersDownloadRequest write to buffer ->", err.Error())
	}

	return &agencyprofile.UserSearchDownloadResponse{Body: buf.Bytes()}
}

func (m *AgencyProfileAction) DeactivateUser(request *agencyprofile.UserActionRequest) *agencyprofile.UserActionResponse {

	var user = m.UserRepository.Get(request.ActionUserId)

	if user == nil || user.AgencyId != request.AgencyId || user.Status != repository.USER_STATUS_ACTIVE {
		return &agencyprofile.UserActionResponse{}
	}

	m.UserRepository.UpdateUserStatus(request.AgencyId, request.ActionUserId, repository.USER_STATUS_DELETED)

	user = m.UserRepository.Get(request.ActionUserId)

	return &agencyprofile.UserActionResponse{
		User: *m.GenerateUser(user),
	}
}

func (m *AgencyProfileAction) ActivateUser(request *agencyprofile.UserActionRequest) *agencyprofile.UserActionResponse {

	var user = m.UserRepository.Get(request.ActionUserId)

	if user == nil || user.AgencyId != request.AgencyId || user.Status != repository.USER_STATUS_DELETED {
		return &agencyprofile.UserActionResponse{}
	}

	m.UserRepository.UpdateUserStatus(request.AgencyId, request.ActionUserId, repository.USER_STATUS_ACTIVE)

	user = m.UserRepository.Get(request.ActionUserId)

	return &agencyprofile.UserActionResponse{
		User: *m.GenerateUser(user),
	}
}
